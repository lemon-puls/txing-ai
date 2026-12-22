package ops

import (
	"github.com/cloudwego/eino/components/tool"

	mytool "txing-ai/internal/tool"
)

// generalAgentToolNames 通用运营 Agent 暴露给模型的全部工具名（用于 ExecuteLLM 绑定）
func generalAgentToolNames() []string {
	return []string{
		AskUserQuestionToolName,
		SkillListToolName, SkillReadToolName, SkillSaveToolName, SkillDeleteToolName,
		BlogListArticlesToolName, BlogGetArticleToolName, BlogPublishIngestToolName, BlogConfirmDraftsToolName, BlogUnpublishArticlesToolName,
		WikiStatsToolName, WikiListSourcesToolName, WikiListPagesToolName, WikiGetPageToolName, WikiOfflinePageToolName, OpsOverviewToolName,
		WebsiteListToolName, WebsiteFetchNewToolName, WebsiteSaveToolName, WebsiteDeleteToolName,
		ModelListNewToolName, ModelSaveToolName, ModelDeleteToolName,
		ChannelListNewToolName, ChannelSaveToolName, ChannelDeleteToolName,
		PresetListNewToolName, PresetSaveToolName, PresetDeleteToolName,
	}
}

// generalAgentTools 构建通用运营 Agent 工具集：
// - 只读工具直接执行并返回真实数据
// - 写操作工具只校验并生成统一确认交互（pending_interaction），绝不直接写库
// - 所有动作摘要与展示由通用 OpsInteraction 描述，不再需要为每个业务写死前端确认卡片
func generalAgentTools(deps OpsToolDeps) []tool.BaseTool {
	tools := make([]tool.BaseTool, 0, len(generalAgentToolNames()))
	tools = append(tools, askUserTools(deps)...)
	tools = append(tools, skillsTools(deps)...)
	tools = append(tools, blogAgentTools(deps)...)
	tools = append(tools, wikiAgentTools(deps)...)
	tools = append(tools, websiteAgentTools(deps)...)
	tools = append(tools, modelAgentTools(deps)...)
	tools = append(tools, channelAgentTools(deps)...)
	tools = append(tools, presetAgentTools(deps)...)
	return mytool.WrapSafeTools(tools)
}

// AvailableAgentToolNames 返回通用运营 Agent 可用的全部工具名（供后台 Skill 管理界面选择建议工具）
func AvailableAgentToolNames() []string {
	return generalAgentToolNames()
}
