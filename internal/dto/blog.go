package dto

import "time"

// BlogListReq 博客列表查询参数（公开列表与后台列表共用）
type BlogListReq struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"pageSize" json:"pageSize"`
	Tag      string `form:"tag" json:"tag"`
	Series   string `form:"series" json:"series"`
	Year     int    `form:"year" json:"year"`
	Month    int    `form:"month" json:"month"`
	Keyword  string `form:"keyword" json:"keyword"`
	Status   string `form:"status" json:"status"`     // 仅后台列表使用
	Featured bool   `form:"featured" json:"featured"` // 公开列表：featured=1 仅返回精选
	// 后台列表：按第三方平台同步状态筛选（Platform + SyncState=unsynced/synced）
	Platform  string `form:"platform" json:"platform"`
	SyncState string `form:"syncState" json:"syncState"`
	// SyncFilters 多平台组合筛选，格式 "csdn:synced,juejin:unsynced"；
	// 未列出的平台不参与过滤，多个条件为 AND
	SyncFilters string `form:"syncFilters" json:"syncFilters"`
}

// ArticleIDsReq 批量操作的文章 ID 集合
type ArticleIDsReq struct {
	ArticleIds []int64 `json:"articleIds" binding:"required,min=1,max=200"`
	Platform   string  `json:"platform" binding:"required,max=32"`
	// Mode 批量推送：draft（默认）/ publish
	Mode string `json:"mode" binding:"omitempty,oneof=draft publish"`
}

// BlogImagePlanReq AI 配图计划
type BlogImagePlanReq struct {
	ArticleId   int64  `json:"articleId"`
	Title       string `json:"title" binding:"omitempty,max=200"`
	ContentMd   string `json:"contentMd" binding:"required"`
	Style       string `json:"style" binding:"omitempty,max=120"`
	OnlySection string `json:"onlySection" binding:"omitempty,max=255"`
	// Selection 编辑器里选中的任意内容：非空时只为这段内容出 1 条计划
	Selection string `json:"selection" binding:"omitempty,max=4000"`
}

// BlogImageGenerateReq AI 配图生成
type BlogImageGenerateReq struct {
	ArticleId     int64  `json:"articleId" binding:"required"`
	Kind          string `json:"kind" binding:"required,oneof=illustration diagram"`
	SectionAnchor string `json:"sectionAnchor" binding:"omitempty,max=255"`
	AnchorQuote   string `json:"anchorQuote" binding:"omitempty,max=500"`
	Intent        string `json:"intent" binding:"omitempty,max=500"`
	Prompt        string `json:"prompt" binding:"omitempty,max=4000"`
	MermaidSource string `json:"mermaidSource" binding:"omitempty,max=20000"`
	Alt           string `json:"alt" binding:"omitempty,max=500"`
	Style         string `json:"style" binding:"omitempty,max=120"`
	Size          string `json:"size" binding:"omitempty,oneof=1536x864 1024x1024"`
}

// BlogQuestionDraftReq 由读者提问生成知识页草稿
type BlogQuestionDraftReq struct {
	Question string `json:"question" binding:"required,max=500"`
}

// BlogRecommendReq 推荐阅读查询参数
type BlogRecommendReq struct {
	Exclude string `form:"exclude" json:"exclude"` // 当前文章 slug，可空
	Limit   int    `form:"limit" json:"limit"`     // 返回数量，默认 3，上限 10
}

// BlogSaveReq 新建/更新文章
type BlogSaveReq struct {
	Title        string   `json:"title" binding:"required,max=200"`
	Slug         string   `json:"slug" binding:"omitempty,max=160"`
	Summary      string   `json:"summary" binding:"omitempty,max=500"`
	CoverURL     string   `json:"coverUrl" binding:"omitempty,max=1024"`
	ContentMD    string   `json:"contentMd"`
	Visibility   string   `json:"visibility" binding:"omitempty,oneof=public private password"`
	Password     string   `json:"password" binding:"omitempty,max=128"`
	SeriesID     int64    `json:"seriesId"`
	SeriesOrder  int      `json:"seriesOrder"`
	ThemeKey     string   `json:"themeKey" binding:"omitempty,max=64"`
	CodeTheme    string   `json:"codeTheme" binding:"omitempty,max=64"`
	AllowIngest  bool     `json:"allowIngest"`
	Featured     bool     `json:"featured"`
	Tags         []string `json:"tags"`
	AiImageStyle string   `json:"aiImageStyle" binding:"omitempty,max=32"`
	// BaseUpdateTime 乐观锁基线：客户端上次读取到的 update_time；服务端发现已更新则拒绝写入
	BaseUpdateTime *time.Time `json:"baseUpdateTime,omitempty"`
}

// BlogSeriesSaveReq 新建/更新系列
type BlogSeriesSaveReq struct {
	Title       string `json:"title" binding:"required,max=200"`
	Slug        string `json:"slug" binding:"omitempty,max=160"`
	Description string `json:"description" binding:"omitempty,max=500"`
	SortOrder   int    `json:"sortOrder"`
}

// BlogSeriesOrderReq 系列内文章排序
type BlogSeriesOrderReq struct {
	Ids []int64 `json:"ids" binding:"required,min=1,dive,gt=0"`
}

// BlogThemeAIReq AI 生成/修改自定义主题
type BlogThemeAIReq struct {
	Name        string `json:"name" binding:"omitempty,max=96"`
	Instruction string `json:"instruction" binding:"required,max=1000"`
	CurrentCSS  string `json:"currentCss" binding:"omitempty,max=20000"`
}

// BlogThemeSaveReq 新建/更新自定义主题
type BlogThemeSaveReq struct {
	Name string `json:"name" binding:"required,max=96"`
	CSS  string `json:"css" binding:"required,max=200000"`
}

// BlogPasswordReq 密码文章校验请求
type BlogPasswordReq struct {
	Password string `json:"password" binding:"required,max=128"`
}

// BlogAIWritingReq 写作侧 AI 请求（摘要/标签/标题）
type BlogAIWritingReq struct {
	Title     string `json:"title" binding:"omitempty,max=200"`
	ContentMD string `json:"contentMd" binding:"omitempty,max=200000"`
}

// BlogAIPolishReq 选区润色请求
type BlogAIPolishReq struct {
	Text string `json:"text" binding:"required,max=8000"`
}

// BlogAIRewriteReq 编辑器选区改写请求
type BlogAIRewriteReq struct {
	Text        string `json:"text" binding:"required,max=8000"`
	Instruction string `json:"instruction" binding:"required,max=1000"`
	Title       string `json:"title" binding:"omitempty,max=200"`
}

// BlogAIDraftReq 从知识库生成初稿
type BlogAIDraftReq struct {
	PageIDs []int64 `json:"pageIds" binding:"required,min=1,max=10"`
}

// BlogQAHistoryItem 阅读伴侣多轮历史项
type BlogQAHistoryItem struct {
	Role    string `json:"role" binding:"required,oneof=user assistant"`
	Content string `json:"content" binding:"required,max=8000"`
}

// BlogQAReq 阅读伴侣提问请求
type BlogQAReq struct {
	SessionId string              `json:"sessionId" binding:"required,max=64"`
	Question  string              `json:"question" binding:"required,max=4000"`
	History   []BlogQAHistoryItem `json:"history,omitempty"`
}

// ==================== 多平台同步 ====================

// SyncCredentialReq 平台凭据（掘金为整串 Cookie）
type SyncCredentialReq struct {
	Cookie string `json:"cookie" binding:"omitempty,max=8000"`
}

// SyncPushReq 推送选项
type SyncPushReq struct {
	// Mode draft=平台草稿（默认）/ publish=直接发布
	Mode       string   `json:"mode" binding:"omitempty,oneof=draft publish"`
	CategoryID string   `json:"categoryId" binding:"omitempty,max=64"`
	TagIds     []string `json:"tagIds" binding:"omitempty,max=10"`
}

// SyncImportReq 导入平台文章
type SyncImportReq struct {
	// ArticleIds 勾选的文章（all=true 时忽略）
	ArticleIds []string `json:"articleIds" binding:"omitempty,max=200"`
	// All 全量导入（已存在自动跳过）
	All bool `json:"all"`
}

// SyncAgentTokenReq 生成扩展接入令牌
type SyncAgentTokenReq struct {
	Label string `json:"label" binding:"omitempty,max=60"`
}

// SyncAgentCredentialReq 扩展推送凭据（令牌走请求头）
type SyncAgentCredentialReq struct {
	Platform string `json:"platform" binding:"required,max=32"`
	Cookie   string `json:"cookie" binding:"required,max=20000"`
}
