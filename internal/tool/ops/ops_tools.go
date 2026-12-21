package ops

import (
	"gorm.io/gorm"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"

	mytool "txing-ai/internal/tool"
	"txing-ai/internal/utils"
)

// 工具名称
const (
	WebsiteFetchToolName   = "website_fetch_tool"
	WebsitePreviewToolName = "website_preview_tool"
)

// OpsPage 页面标识（与前端各管理页传入的 context.page 一致）
const (
	OpsPageWebsites  = "websites"
	OpsPageModels    = "models"
	OpsPageChannels  = "channels"
	OpsPagePresets   = "presets"
	OpsPageBlog      = "blog"
	OpsPageAssistant = "ops-assistant"
)

// OpsToolDeps 运营助手工具的依赖（按请求构造，非全局单例）
// OpsToolDeps holds the dependencies for ops tools. Tools are built per
// request (not via a global registry) so each request captures its own
// DB handle, COS client and the requesting admin's user id.
type OpsToolDeps struct {
	DB     *gorm.DB
	COS    *utils.COSClient
	UserID int64 // COS 对象路径前缀 / COS object path prefix
}

// ProvideOpsTools 按页面构建运营助手专用工具集（只读，不含任何写库/删除操作）。
// 每个页面只暴露该页相关的查询 + 预览校验工具；独立的综合运营助手页（ops-assistant）
// 可使用全部工具；未知页面回退为网站工具（兼容旧会话）。
// ProvideOpsTools builds the page-scoped ops tool set. Read-only by design:
// the agent proposes, the admin confirms and the existing admin API writes.
func ProvideOpsTools(deps OpsToolDeps, page string) []tool.BaseTool {
	var tools []tool.BaseTool
	switch page {
	case OpsPageModels:
		tools = modelOpsTools(deps)
	case OpsPageChannels:
		tools = channelOpsTools(deps)
	case OpsPagePresets:
		tools = presetOpsTools(deps)
	case OpsPageBlog:
		tools = blogOpsTools(deps)
	case OpsPageAssistant:
		tools = append(tools, websiteOpsTools(deps)...)
		tools = append(tools, modelOpsTools(deps)...)
		tools = append(tools, channelOpsTools(deps)...)
		tools = append(tools, presetOpsTools(deps)...)
		tools = append(tools, blogOpsTools(deps)...)
	default:
		// websites / 未知页面：保持原有网站工具（兼容旧会话）
		tools = websiteOpsTools(deps)
	}
	return mytool.WrapSafeTools(tools)
}

// PageToolNames 返回页面对应的工具名列表（供 ExecuteLLM 的 ToolNames 使用，与 ProvideOpsTools 的注册一一对应）
func PageToolNames(page string) []string {
	switch page {
	case OpsPageModels:
		return modelToolNames()
	case OpsPageChannels:
		return channelToolNames()
	case OpsPagePresets:
		return presetToolNames()
	case OpsPageBlog:
		return blogToolNames()
	case OpsPageAssistant:
		names := make([]string, 0, 10)
		names = append(names, websiteToolNames()...)
		names = append(names, modelToolNames()...)
		names = append(names, channelToolNames()...)
		names = append(names, presetToolNames()...)
		names = append(names, blogToolNames()...)
		return names
	default:
		return websiteToolNames()
	}
}

func websiteToolNames() []string {
	return []string{WebsiteFetchToolName, WebsitePreviewToolName}
}

func modelToolNames() []string {
	return []string{ModelListToolName, ModelPreviewToolName}
}

func channelToolNames() []string {
	return []string{ChannelListToolName, ChannelPreviewToolName}
}

func presetToolNames() []string {
	return []string{PresetListToolName, PresetPreviewToolName}
}

func blogToolNames() []string {
	return []string{BlogArticleListToolName, BlogPublishIngestPreviewName}
}

func websiteOpsTools(deps OpsToolDeps) []tool.BaseTool {
	return []tool.BaseTool{mustWebsiteFetchTool(deps), mustWebsitePreviewTool(deps)}
}

func modelOpsTools(deps OpsToolDeps) []tool.BaseTool {
	listTool, err := toolutils.InferTool(
		ModelListToolName,
		"查询已有的 AI 模型列表（id、名称、描述、标签、高上下文/多模态/默认标记）。"+
			"生成任何提案之前必须先调用本工具：了解已有模型、避免重名，并保持命名/描述/标签风格一致。",
		deps.listModels)
	if err != nil {
		panic(err)
	}
	previewTool, err := toolutils.InferTool(
		ModelPreviewToolName,
		"在向管理员呈现之前，校验并规范化模型录入/优化提案。"+
			"传入你拟提交的名称/描述/能力开关/标签；优化已有模型时必须带上 id。"+
			"工具会校验字段约束、对数据库查重，并返回规范化的提案 JSON。"+
			"呈现提案之前必须调用本工具；系统会把返回的提案 JSON 自动渲染为预览卡片，不要在回复中粘贴 JSON。",
		deps.previewModel)
	if err != nil {
		panic(err)
	}
	return []tool.BaseTool{listTool, previewTool}
}

func channelOpsTools(deps OpsToolDeps) []tool.BaseTool {
	listTool, err := toolutils.InferTool(
		ChannelListToolName,
		"查询已有的渠道列表（id、名称、类型、服务地址、模型列表、优先级/权重/重试、状态、模型映射）。"+
			"密钥已脱敏：只能看到 secretConfigured/secretKeyCount，永远不会拿到 API 密钥。"+
			"生成任何提案之前必须先调用本工具：了解已有渠道、避免重名。",
		deps.listChannels)
	if err != nil {
		panic(err)
	}
	previewTool, err := toolutils.InferTool(
		ChannelPreviewToolName,
		"在向管理员呈现之前，校验并规范化渠道录入/优化提案。"+
			"传入你拟提交的名称/类型/服务地址/模型列表/优先级/权重/重试/状态/映射；优化已有渠道时必须带上 id。"+
			"模型列表只能从 channel_list_tool 返回的 availableModels 中选择，未在平台录入的模型会被本工具拒绝。"+
			"本工具没有密钥参数：密钥由管理员在确认卡片中手动填写。"+
			"工具会校验字段约束、映射结构与查重，并返回规范化的提案 JSON。"+
			"呈现提案之前必须调用本工具；系统会把返回的提案 JSON 自动渲染为预览卡片，不要在回复中粘贴 JSON。",
		deps.previewChannel)
	if err != nil {
		panic(err)
	}
	return []tool.BaseTool{listTool, previewTool}
}

func presetOpsTools(deps OpsToolDeps) []tool.BaseTool {
	listTool, err := toolutils.InferTool(
		PresetListToolName,
		"查询已有的 AI 助手预设列表（id、名称、描述、截断的系统提示词、标签、官方标记）。"+
			"生成任何提案之前必须先调用本工具：了解已有助手、避免重名，并保持命名/描述/标签风格一致。",
		deps.listPresets)
	if err != nil {
		panic(err)
	}
	previewTool, err := toolutils.InferTool(
		PresetPreviewToolName,
		"在向管理员呈现之前，校验并规范化 AI 助手预设录入/优化提案。"+
			"传入你拟提交的名称/描述/上下文设定（系统提示词）/标签/官方标记；优化已有助手时必须带上 id。"+
			"工具会校验字段约束、标签枚举与查重，并返回规范化的提案 JSON。"+
			"呈现提案之前必须调用本工具；系统会把返回的提案 JSON 自动渲染为预览卡片，不要在回复中粘贴 JSON。",
		deps.previewPreset)
	if err != nil {
		panic(err)
	}
	return []tool.BaseTool{listTool, previewTool}
}

func blogOpsTools(deps OpsToolDeps) []tool.BaseTool {
	listTool, err := toolutils.InferTool(
		BlogArticleListToolName,
		"查询博客文章列表（支持按发布状态 draft/published/archived/unpublished/all、可见性、关键词筛选，支持排序 id_asc/id_desc/updated_desc/created_desc 与 limit）。"+
			"默认按 id_asc 排序，即“前 N 篇”。返回文章 id、标题、slug、状态、可见性、是否允许汇入知识库等字段。"+
			"用户要求发布/汇入文章前必须先调用本工具获取真实文章 ID，严禁臆测 ID 或标题。",
		deps.listBlogArticles)
	if err != nil {
		panic(err)
	}
	previewTool, err := toolutils.InferTool(
		BlogPublishIngestPreviewName,
		"在向管理员呈现之前，校验并规范化“批量发布文章并汇入知识库”提案。"+
			"传入文章 ID 列表 articleIds（必须来自 blog_article_list_tool 的返回值）与 confirmDrafts（编译完成后是否自动确认生成的草稿，用户要求完整自动完成时传 true，否则 false）。"+
			"工具只校验不写库；仅公开（public）文章可汇入。返回 status=ok 的提案会由系统自动渲染为确认卡片，确认后由后端执行发布、开启 allow_ingest、提交知识库编译与确认草稿。请不要在回复中粘贴提案 JSON。",
		deps.previewBlogPublishIngest)
	if err != nil {
		panic(err)
	}
	return []tool.BaseTool{listTool, previewTool}
}

// mustWebsiteFetchTool 构建网站抓取工具
func mustWebsiteFetchTool(deps OpsToolDeps) tool.BaseTool {
	fetchTool, err := toolutils.InferTool(
		WebsiteFetchToolName,
		"获取网站或 GitHub 仓库的真实信息。github.com/{owner}/{repo} 形式的地址会调用 GitHub API"+
			"（名称、描述、topics、主页、头像）；其他地址会抓取页面（标题、描述、正文摘要）。"+
			"同时会提取站点图标并上传 COS，以 avatarCandidate 返回预签名地址。"+
			"生成任何提案之前必须先调用本工具，且提案只能基于它返回的数据。",
		deps.fetchWebsite)
	if err != nil {
		panic(err)
	}
	return fetchTool
}

// mustWebsitePreviewTool 构建网站提案校验工具
func mustWebsitePreviewTool(deps OpsToolDeps) tool.BaseTool {
	previewTool, err := toolutils.InferTool(
		WebsitePreviewToolName,
		"在向管理员呈现之前，校验并规范化网站录入提案。"+
			"传入你拟提交的名称/描述/网址/头像/标签。工具会校验字段约束、规范化 URL、对数据库查重，"+
			"并返回规范化的提案 JSON（匹配内定分类的标签会被排到前面）。"+
			"呈现提案之前必须调用本工具；系统会把返回的提案 JSON 自动渲染为预览卡片，不要在回复中粘贴 JSON。",
		deps.previewWebsite)
	if err != nil {
		panic(err)
	}
	return previewTool
}
