package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
)

// 技能工具名
const (
	SkillListToolName   = "skill_list_tool"
	SkillReadToolName   = "skill_read_tool"
	SkillSaveToolName   = "skill_save_tool"
	SkillDeleteToolName = "skill_delete_tool"
)

var skillSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)

// builtinSkillDef 内置运营技能定义
type builtinSkillDef struct {
	Slug         string
	Name         string
	Description  string
	Triggers     string
	Tools        string
	Instructions string
}

var builtinSkills = []builtinSkillDef{
	{
		Slug:        "blog-publish-ingest",
		Name:        "博客文章批量发布并汇入知识库",
		Description: "按条件筛选文章，批量发布、开启 allow_ingest、汇入博客知识库，并可自动确认知识页草稿。",
		Triggers:    "发布文章,汇入知识库,未发布文章,批量发布,博客知识库",
		Tools:       "blog_list_articles,blog_get_article,blog_publish_ingest,blog_confirm_drafts",
		Instructions: `# 博客文章批量发布并汇入知识库

## 何时使用
用户要求发布文章、把文章汇入知识库、或同时完成两者时。

## 步骤
1. 先调用 blog_list_articles 查询真实文章，禁止臆测 ID、标题和数量。
   - 未发布文章：status="unpublished"；已发布文章：status="published"；全部：status="all"。
   - 用户说“前 N 篇”：sort="id_asc", limit=N；按实际返回的 articles 为准。
   - 同一工具一次最多返回 50 篇；需要更多时使用 keyword/status 组合或分批读取，但不要漏项。
2. 对已有文章状态做核对时，可调用 blog_get_article 获取详情。
3. 选定目标后调用 blog_publish_ingest（写操作工具）：articleIds 必须来自 list 结果；confirmDrafts 按用户意图设置（“发布并汇入知识库/自动完成”→true；“草稿待我审核”→false）。
4. 工具会返回 pending_interaction，并由系统渲染统一确认卡片；此时绝不能声称已发布/已汇入，只需说明计划并请用户确认。
5. 用户确认后后端执行并返回结果；如实汇报成功/失败数量与失败原因。
6. 如果只需要汇入已有文章的草稿确认，可调用 blog_confirm_drafts。

## 注意
- 已发布但 allow_ingest=false 的文章也属于“可汇入”，可用 status="all" 或 keyword 查找。
- 禁止绕过确认卡片直接声称完成；只有执行结果 status 表示已执行时才能说完成。
- 若确认卡片尚未出现，不要假装已经生成卡片。`,
	},
	{
		Slug:        "content-health-audit",
		Name:        "博客与知识库健康巡检",
		Description: "检查文章发布状态、汇入状态、知识页数量、失败来源与孤立页面，输出体检报告。",
		Triggers:    "知识库健康,巡检,检查文章,核对,状态,体检,异常",
		Tools:       "blog_list_articles,blog_get_article,wiki_stats,wiki_list_sources,wiki_list_pages,blog_confirm_drafts",
		Instructions: `# 博客与知识库健康巡检

## 步骤
1. 调用 wiki_stats 获取知识库统计（来源状态、页面状态、孤立页等）；必要时调用 wiki_list_sources 查失败来源。
2. 调用 blog_list_articles 检查文章状态分布；对疑似遗漏的文章调用 blog_get_article 核对 allow_ingest / source / 页面数。
3. 如用户要求修复（例如确认草稿或汇入遗漏文章），再调用对应写操作工具，等待统一确认卡片确认。
4. 汇报时给出明确数字与异常清单，不得臆测未查询到的数据。`,
	},
	{
		Slug:        "wiki-operations",
		Name:        "知识库运营",
		Description: "查询知识库页面/来源、定位失败编译、确认草稿或下线页面。",
		Triggers:    "知识库,wiki,知识页,草稿,来源,编译失败,下线页面",
		Tools:       "wiki_stats,wiki_list_sources,wiki_list_pages,wiki_get_page,blog_confirm_drafts,wiki_offline_page",
		Instructions: `# 知识库运营

## 要点
- 查询页面用 wiki_list_pages / wiki_get_page；查询来源与编译失败用 wiki_list_sources。
- 确认草稿优先用 blog_confirm_drafts（按文章 ID，只影响这些文章的来源草稿），避免影响其他草稿。
- 下线已发布页面属于高风险写操作（wiki_offline_page），必须经过统一确认并输入确认文本。
- 修改任何内容前先读取实际数据，禁止编造 pageId/sourceId/slug。`,
	},
	{
		Slug:        "website-curation",
		Name:        "网站导航收录与优化",
		Description: "抓取网站/GitHub 信息，生成站点资料并录入或优化网站导航。",
		Triggers:    "收录网站,网站导航,收录,优化网站,GitHub,网址",
		Tools:       "website_list,website_fetch,website_save",
		Instructions: `# 网站导航收录与优化

## 步骤
1. 先调用 website_list 查询已有网址，避免重复；优化时先获取目标网站 ID。
2. 调用 website_fetch 抓取真实标题/描述/图标（GitHub 仓库使用 GitHub API）；抓取失败如实说明，不要编造。
3. 整理 name/description/url/tags/avatar/status 后调用 website_save（若上下文 draft 带 id 则传 id 表示优化）。
4. 写操作会显示统一确认卡片；确认前后端不会写入，确认后才会保存。`,
	},
	{
		Slug:        "model-channel-ops",
		Name:        "模型与渠道配置",
		Description: "管理平台模型资料与渠道配置（模型列表、映射、优先级权重），密钥安全填写。",
		Triggers:    "模型,渠道,渠道配置,模型映射,API Key,密钥",
		Tools:       "model_list,model_save,channel_list,channel_save",
		Instructions: `# 模型与渠道配置

## 规则
- 写操作前先调用 model_list / channel_list 了解已有条目，避免重名与重复模型。
- 渠道的 models 与映射 sourceModel 只能选择 channel_list 返回的 availableModels（或已有渠道原值）；严禁编造模型名。
- 密钥安全：channel_save 的确认卡片会提供 secret 输入框，由管理员在卡片中填写；不要在对话中要求或粘贴密钥。更新已有渠道时不要覆盖原密钥，除非管理员明确要求重置。
- 所有保存都必须通过统一确认卡片确认后才会执行。`,
	},
	{
		Slug:        "preset-authoring",
		Name:        "AI 助手预设创作",
		Description: "创建或优化 AI 助手预设（名称、简介、系统提示词、标签）。",
		Triggers:    "AI 助手,助手预设,预设,系统提示词,新建助手,优化助手",
		Tools:       "preset_list,preset_save",
		Instructions: `# AI 助手预设创作

## 步骤
1. 先调用 preset_list 查看已有助手，避免重名，优化时先确定 id。
2. 按用户需求编写结构清晰的系统提示词（角色定位/能力边界/输出要求），description 精简。
3. 调用 preset_save 生成统一确认卡片；确认后才会写入数据库。`,
	},
	{
		Slug:        "skill-authoring",
		Name:        "从对话沉淀 Skill",
		Description: "将用户需求或已完成的复杂流程提炼为可复用的自定义 skill，并保存。",
		Triggers:    "沉淀skill,保存skill,记住这个流程,以后都这样做,新建skill,技能",
		Tools:       "skill_list,skill_read,skill_save,skill_delete",
		Instructions: `# 从对话沉淀 Skill

## 何时使用
用户明确说“把刚才的流程保存为 skill / 记住这个做法 / 以后都这样做”，或你在完成一个可复用复杂流程后询问用户是否要沉淀为 skill 并获得同意时。

## 步骤
1. 先调用 skill_list 查看已有 skill，避免重复；如需更新已有自定义 skill，先用 skill_read 查看原文。
2. 提炼 instructions：目标、适用场景、前置条件、步骤（明确要调用的工具名与参数规则）、禁用/注意事项、输出要求；不要写入密钥或临时数据。
3. 调用 skill_save；系统会生成统一确认卡片，确认后保存。
4. 自定义 skill 的 slug 使用小写字母、数字、短横线；不得覆盖内置 skill（builtin=true）；删除 skill 属于高风险操作，需明确确认。`,
	},
}

// SeedBuiltinSkills 启动时写入/更新内置技能（幂等）
func SeedBuiltinSkills(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	for _, def := range builtinSkills {
		var existing domain.OpsAgentSkill
		err := db.Where("slug = ?", def.Slug).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			skill := domain.OpsAgentSkill{
				Slug:         def.Slug,
				Name:         def.Name,
				Description:  def.Description,
				Instructions: def.Instructions,
				Triggers:     def.Triggers,
				Tools:        def.Tools,
				Builtin:      true,
				Enabled:      true,
				Version:      1,
			}
			if err := db.Create(&skill).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		// 内置技能说明随版本升级同步更新，保留 usage_count 等运行数据
		if err := db.Model(&existing).Updates(map[string]interface{}{
			"name":         def.Name,
			"description":  def.Description,
			"instructions": def.Instructions,
			"triggers":     def.Triggers,
			"tools":        def.Tools,
			"builtin":      true,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// SkillCatalogForPrompt 生成注入系统提示词的技能目录（仅摘要，详情由 skill_read_tool 按需加载）
func SkillCatalogForPrompt(ctx context.Context, db *gorm.DB, limit int) string {
	if db == nil {
		return ""
	}
	if limit <= 0 || limit > 50 {
		limit = 30
	}
	var skills []domain.OpsAgentSkill
	if err := db.WithContext(ctx).
		Where("enabled = ?", true).
		Order("builtin DESC, usage_count DESC, id ASC").
		Limit(limit).Find(&skills).Error; err != nil {
		return ""
	}
	if len(skills) == 0 {
		return ""
	}
	var b strings.Builder
	for i := range skills {
		s := &skills[i]
		kind := "custom"
		if s.Builtin {
			kind = "builtin"
		}
		fmt.Fprintf(&b, "- %s | %s | %s | [%s]", s.Slug, s.Name, s.Description, kind)
		if s.Triggers != "" {
			b.WriteString(" | 触发:" + s.Triggers)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// skillListRequest skill_list_tool 参数
type skillListRequest struct {
	Keyword string `json:"keyword,omitempty"`
	Builtin *bool  `json:"builtin,omitempty"`
	// 返回条数，缺省 20，最大 50
	Limit int `json:"limit,omitempty"`
}

type skillItem struct {
	Id          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Triggers    string `json:"triggers,omitempty"`
	Tools       string `json:"tools,omitempty"`
	Builtin     bool   `json:"builtin"`
	Enabled     bool   `json:"enabled"`
	UsageCount  int64  `json:"usageCount"`
}

type skillListResult struct {
	Total  int64       `json:"total"`
	Skills []skillItem `json:"skills"`
}

func (d OpsToolDeps) listSkills(ctx context.Context, req *skillListRequest) (skillListResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	q := d.DB.WithContext(ctx).Model(&domain.OpsAgentSkill{})
	if req.Builtin != nil {
		q = q.Where("builtin = ?", *req.Builtin)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeBlogLike(kw) + "%"
		q = q.Where("(slug LIKE ? OR name LIKE ? OR description LIKE ? OR triggers LIKE ?)", like, like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return skillListResult{}, fmt.Errorf("查询 skill 总数失败: %w", err)
	}
	var rows []domain.OpsAgentSkill
	if err := q.Order("builtin DESC, usage_count DESC, id ASC").Limit(limit).Find(&rows).Error; err != nil {
		return skillListResult{}, fmt.Errorf("查询 skill 列表失败: %w", err)
	}
	items := make([]skillItem, 0, len(rows))
	for i := range rows {
		s := &rows[i]
		items = append(items, skillItem{
			Id: s.Id, Slug: s.Slug, Name: s.Name, Description: s.Description,
			Triggers: s.Triggers, Tools: s.Tools, Builtin: s.Builtin,
			Enabled: s.Enabled, UsageCount: s.UsageCount,
		})
	}
	return skillListResult{Total: total, Skills: items}, nil
}

// skillReadRequest skill_read_tool 参数
type skillReadRequest struct {
	Slug string `json:"slug,omitempty"`
	Id   int64  `json:"id,omitempty"`
}

type skillReadResult struct {
	Id           int64  `json:"id"`
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Instructions string `json:"instructions"`
	Triggers     string `json:"triggers,omitempty"`
	Tools        string `json:"tools,omitempty"`
	Builtin      bool   `json:"builtin"`
	Version      int    `json:"version"`
}

func (d OpsToolDeps) readSkill(ctx context.Context, req *skillReadRequest) (skillReadResult, error) {
	var skill domain.OpsAgentSkill
	q := d.DB.WithContext(ctx).Where("enabled = ?", true)
	switch {
	case req.Id > 0:
		q = q.Where("id = ?", req.Id)
	case strings.TrimSpace(req.Slug) != "":
		q = q.Where("slug = ?", strings.TrimSpace(req.Slug))
	default:
		return skillReadResult{}, fmt.Errorf("请提供 skill 的 slug 或 id")
	}
	if err := q.First(&skill).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return skillReadResult{}, fmt.Errorf("skill 不存在或已禁用")
		}
		return skillReadResult{}, err
	}
	now := time.Now()
	_ = d.DB.WithContext(ctx).Model(&domain.OpsAgentSkill{}).Where("id = ?", skill.Id).Updates(map[string]interface{}{
		"usage_count":  gorm.Expr("usage_count + 1"),
		"last_used_at": now,
	}).Error
	return skillReadResult{
		Id: skill.Id, Slug: skill.Slug, Name: skill.Name, Description: skill.Description,
		Instructions: skill.Instructions, Triggers: skill.Triggers, Tools: skill.Tools,
		Builtin: skill.Builtin, Version: skill.Version,
	}, nil
}

// skillSaveRequest skill_save_tool 参数（写操作，经统一确认后保存）
type skillSaveRequest struct {
	Id           int64  `json:"id,omitempty"`
	Slug         string `json:"slug,omitempty"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Instructions string `json:"instructions"`
	Triggers     string `json:"triggers,omitempty"`
	Tools        string `json:"tools,omitempty"`
}

type skillDeleteRequest struct {
	Id   int64  `json:"id,omitempty"`
	Slug string `json:"slug,omitempty"`
}

// saveSkill 写工具：校验并生成统一确认交互（不直接保存）
func (d OpsToolDeps) saveSkill(ctx context.Context, req *skillSaveRequest) (AgentToolResult, error) {
	name := strings.TrimSpace(req.Name)
	instructions := strings.TrimSpace(req.Instructions)
	slug := strings.TrimSpace(req.Slug)
	if name == "" {
		return AgentToolResult{}, fmt.Errorf("skill 名称不能为空")
	}
	if len([]rune(name)) > 100 {
		return AgentToolResult{}, fmt.Errorf("skill 名称不能超过 100 字")
	}
	if instructions == "" {
		return AgentToolResult{}, fmt.Errorf("skill instructions 不能为空")
	}
	if len(instructions) > 30000 {
		return AgentToolResult{}, fmt.Errorf("skill instructions 过长（最多 30000 字符）")
	}
	if req.Id > 0 {
		var existing domain.OpsAgentSkill
		if err := d.DB.WithContext(ctx).First(&existing, req.Id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return AgentToolResult{}, fmt.Errorf("要更新的 skill 不存在（id=%d）", req.Id)
			}
			return AgentToolResult{}, err
		}
		if existing.Builtin {
			return AgentToolResult{}, fmt.Errorf("内置 skill 不能修改；请另建自定义 slug")
		}
		if slug == "" {
			slug = existing.Slug
		}
	}
	if slug == "" {
		slug = "custom-skill-" + time.Now().Format("20060102-150405")
	}
	if !skillSlugPattern.MatchString(slug) {
		return AgentToolResult{}, fmt.Errorf("slug 需为小写字母开头，仅含小写字母/数字/短横线，长度 2-64")
	}
	var dup domain.OpsAgentSkill
	if err := d.DB.WithContext(ctx).Where("slug = ? AND id <> ?", slug, req.Id).First(&dup).Error; err == nil {
		if dup.Builtin {
			return AgentToolResult{}, fmt.Errorf("slug %q 已被内置 skill 占用，请换一个 slug", slug)
		}
		return AgentToolResult{}, fmt.Errorf("slug %q 已存在，如需更新请带上 id=%d", slug, dup.Id)
	} else if err != gorm.ErrRecordNotFound {
		return AgentToolResult{}, err
	}

	args := map[string]interface{}{
		"id": req.Id, "slug": slug, "name": name, "description": strings.TrimSpace(req.Description),
		"instructions": instructions, "triggers": strings.TrimSpace(req.Triggers), "tools": strings.TrimSpace(req.Tools),
	}
	sectionText := instructions
	if len([]rune(sectionText)) > 4000 {
		sectionText = string([]rune(sectionText)[:4000]) + "\n…（已截断预览，完整内容确认后将保存）"
	}
	interaction := domain.OpsInteraction{
		Title:       fmt.Sprintf("保存 Skill：%s", name),
		Description: "Skill 保存后会进入可用技能目录，供后续会话按需加载。",
		Sections: []domain.OpsInteractionSection{
			{Kind: "kv", Items: []domain.OpsInteractionKV{
				{Label: "Slug", Value: slug},
				{Label: "名称", Value: name},
				{Label: "描述", Value: strings.TrimSpace(req.Description)},
				{Label: "触发词", Value: strings.TrimSpace(req.Triggers)},
				{Label: "建议工具", Value: strings.TrimSpace(req.Tools)},
			}},
			{Kind: "markdown", Title: "Instructions 预览", Text: sectionText},
		},
	}
	return d.newConfirmationInteraction(ctx, SkillSaveToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

// deleteSkill 写工具：高风险删除自定义 skill
func (d OpsToolDeps) deleteSkill(ctx context.Context, req *skillDeleteRequest) (AgentToolResult, error) {
	var skill domain.OpsAgentSkill
	q := d.DB.WithContext(ctx)
	switch {
	case req.Id > 0:
		q = q.Where("id = ?", req.Id)
	case strings.TrimSpace(req.Slug) != "":
		q = q.Where("slug = ?", strings.TrimSpace(req.Slug))
	default:
		return AgentToolResult{}, fmt.Errorf("请提供要删除的 skill id 或 slug")
	}
	if err := q.First(&skill).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return AgentToolResult{}, fmt.Errorf("skill 不存在")
		}
		return AgentToolResult{}, err
	}
	if skill.Builtin {
		return AgentToolResult{}, fmt.Errorf("内置 skill 不能删除")
	}
	args := map[string]interface{}{"id": skill.Id, "slug": skill.Slug}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("删除 Skill：%s", skill.Name),
		Description:         "删除后该技能将无法再被 Agent 加载，此操作不可恢复。",
		ConfirmTextRequired: "确认删除",
		Sections: []domain.OpsInteractionSection{
			{Kind: "alert", Tone: "danger", Text: fmt.Sprintf("将删除自定义 skill「%s」（slug: %s）", skill.Name, skill.Slug)},
		},
	}
	return d.newConfirmationInteraction(ctx, SkillDeleteToolName, domain.OpsRiskLevelHigh, args, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  SkillSaveToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			raw, _ := json.Marshal(args)
			var req skillSaveRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				return "", err
			}
			// 执行时再次校验 slug/内置保护，防止确认期间状态变化
			slug := strings.TrimSpace(req.Slug)
			if !skillSlugPattern.MatchString(slug) {
				return "", fmt.Errorf("slug 不合法")
			}
			if req.Id > 0 {
				var existing domain.OpsAgentSkill
				if err := deps.DB.WithContext(ctx).First(&existing, req.Id).Error; err != nil {
					return "", fmt.Errorf("skill 不存在")
				}
				if existing.Builtin {
					return "", fmt.Errorf("内置 skill 不能修改")
				}
				updates := map[string]interface{}{
					"slug": req.Slug, "name": req.Name, "description": req.Description,
					"instructions": req.Instructions, "triggers": req.Triggers, "tools": req.Tools,
					"version": gorm.Expr("version + 1"),
				}
				if err := deps.DB.WithContext(ctx).Model(&existing).Updates(updates).Error; err != nil {
					return "", err
				}
				return fmt.Sprintf("✅ Skill「%s」（%s）已更新，版本 %d。", req.Name, req.Slug, existing.Version+1), nil
			}
			var dup domain.OpsAgentSkill
			if err := deps.DB.WithContext(ctx).Where("slug = ?", slug).First(&dup).Error; err == nil {
				return "", fmt.Errorf("slug %q 已存在", slug)
			} else if err != gorm.ErrRecordNotFound {
				return "", err
			}
			skill := &domain.OpsAgentSkill{
				Slug: slug, Name: req.Name, Description: req.Description,
				Instructions: req.Instructions, Triggers: req.Triggers, Tools: req.Tools,
				Builtin: false, Enabled: true, Version: 1,
				CreatedBy: deps.UserID, SourceSessionId: deps.SessionID,
			}
			if err := deps.DB.WithContext(ctx).Create(skill).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ Skill「%s」已保存（slug: %s），后续可在技能目录中加载使用。", req.Name, req.Slug), nil
		},
	})
	RegisterAgentAction(AgentAction{
		ToolName:  SkillDeleteToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			var id int64
			if v, ok := args["id"].(float64); ok {
				id = int64(v)
			}
			var skill domain.OpsAgentSkill
			if err := deps.DB.WithContext(ctx).Where("id = ?", id).First(&skill).Error; err != nil {
				return "", fmt.Errorf("skill 不存在")
			}
			if skill.Builtin {
				return "", fmt.Errorf("内置 skill 不能删除")
			}
			if err := deps.DB.WithContext(ctx).Unscoped().Delete(&skill).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 已删除自定义 skill「%s」。", skill.Name), nil
		},
	})
}

// skillsTools 构建 Skill 相关工具（供通用 Agent 使用）
func skillsTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	listTool := must(toolutils.InferTool(
		SkillListToolName,
		"查询可用 Skills（内置与自定义）。支持关键词筛选；返回 slug、名称、描述、触发词、建议工具、是否内置。用户要求沉淀/查找/更新 Skill 或需要匹配工作流时先调用本工具。",
		deps.listSkills))
	readTool := must(toolutils.InferTool(
		SkillReadToolName,
		"读取指定 Skill 的完整工作流说明（Markdown）。在执行与该 Skill 匹配的任务前调用，按 instructions 规划并调用对应工具。传入 slug 或 id。",
		deps.readSkill))
	saveTool := must(toolutils.InferTool(
		SkillSaveToolName,
		"创建或更新自定义 Skill（写操作）：传入名称、instructions（可复用工作流说明）、描述、触发词建议工具、slug；更新时带 id。不会直接保存，而是生成统一确认卡片，管理员确认后才写入。内置 skill 不可修改。",
		deps.saveSkill))
	deleteTool := must(toolutils.InferTool(
		SkillDeleteToolName,
		"删除自定义 Skill（高风险写操作）：传入 id 或 slug；不会直接删除，会生成带确认文本要求的高风险确认卡片。内置 skill 不可删除。",
		deps.deleteSkill))
	return []tool.BaseTool{listTool, readTool, saveTool, deleteTool}
}
