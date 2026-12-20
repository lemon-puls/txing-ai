package blog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	blogsvc "txing-ai/internal/service/blog"
	wikisvc "txing-ai/internal/service/wiki"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"
)

func newService(ctx *gin.Context) *blogsvc.Service {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	// COS 客户端来自全局中间件；用于把封面 key 现签成可访问 URL
	return blogsvc.NewService(db, utils.GetFromContext[*utils.COSClient](ctx, "cos"))
}

func getRedis(ctx *gin.Context) *redis.Client {
	return utils.GetFromContext[*redis.Client](ctx, "redis")
}

func fail(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, blogsvc.ErrNotFound):
		utils.ErrorWithCode(ctx, global.CodeNotFound, nil)
	case errors.Is(err, blogsvc.ErrPasswordRequired):
		utils.ErrorWithCode(ctx, global.CodeBlogPasswordRequired, nil)
	case errors.Is(err, blogsvc.ErrPasswordInvalid):
		utils.ErrorWithCode(ctx, global.CodeBlogPasswordInvalid, nil)
	case errors.Is(err, blogsvc.ErrEditConflict):
		utils.ErrorWithCode(ctx, global.CodeBlogEditConflict, nil)
	default:
		utils.ErrorWithMsg(ctx, err.Error(), err)
	}
}

// --- 公开接口 ---

// ListPublic 公开文章列表
// @Summary 博客文章列表（公开）
// @Description 匿名可读，仅返回已发布且公开的文章；支持标签/系列/年份/关键词筛选
// @Tags 博客
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param tag query string false "标签 slug"
// @Param series query string false "系列 slug"
// @Param year query int false "年份"
// @Param keyword query string false "关键词"
// @Param featured query int false "传 1 仅返回精选文章"
// @Success 200 {object} utils.Response
// @Router /api/blog/articles [get]
func ListPublic(ctx *gin.Context) {
	var req dto.BlogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	result, err := newService(ctx).ListPublic(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, result)
}

// ListRecommendations 推荐阅读（公开）
// @Summary 博客推荐阅读（公开）
// @Description 仅返回已发布且公开的文章；排序优先级：精选 → 与 exclude 共享标签/同系列 → 其余最新
// @Tags 博客
// @Produce json
// @Param exclude query string false "排除的文章 slug（当前文章），可空"
// @Param limit query int false "返回数量，默认 3，上限 10"
// @Success 200 {object} utils.Response{data=[]vo.BlogArticleBriefVO}
// @Router /api/blog/recommendations [get]
func ListRecommendations(ctx *gin.Context) {
	var req dto.BlogRecommendReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	result, err := newService(ctx).Recommendations(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, result)
}

// GetPublic 公开文章详情
// @Summary 博客文章详情（公开）
// @Description 匿名可读；仅 public + published 的正文可访问
// @Tags 博客
// @Produce json
// @Param slug path string true "文章 slug"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/blog/articles/{slug} [get]
func GetPublic(ctx *gin.Context) {
	svc := newService(ctx)
	detail, err := svc.GetPublicBySlugWithAccess(
		ctx, ctx.Param("slug"), ctx.GetHeader("X-Blog-Access"), getRedis(ctx),
	)
	if err != nil {
		fail(ctx, err)
		return
	}
	// 登录的管理员访问自己的文章时，开放「编辑」入口（可选鉴权，匿名不受影响）
	if uid, ok := utils.GetUIDFromContextAllowEmpty(ctx); ok && utils.GetIsAdminFromContext(ctx) {
		detail.CanEdit = svc.CanEditArticle(ctx, detail.Id, uid)
	}
	// AI 生成的热点日报不进搜索索引：服务端响应头比前端 meta 更可靠
	if detail.AiGenerated {
		ctx.Header("X-Robots-Tag", "noindex, nofollow")
	}
	utils.OkWithData(ctx, detail)
}

// AccessPassword 校验密码文章访问密码
// @Summary 密码文章访问校验
// @Description 校验成功后返回短期访问令牌，后续请求放在 X-Blog-Access 头
// @Tags 博客
// @Accept json
// @Produce json
// @Param slug path string true "文章 slug"
// @Param data body dto.BlogPasswordReq true "访问密码"
// @Success 200 {object} utils.Response
// @Router /api/blog/articles/{slug}/access [post]
func AccessPassword(ctx *gin.Context) {
	var req dto.BlogPasswordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	svc := newService(ctx)
	rdb := getRedis(ctx)
	if err := svc.CheckAccessLimit(ctx, rdb, ctx.ClientIP()); err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), nil)
		return
	}
	ttl := 30 * time.Minute
	if cfg := global.LoadConfig().BlogConfig; cfg != nil && cfg.AccessTokenTTLMinutes > 0 {
		ttl = time.Duration(cfg.AccessTokenTTLMinutes) * time.Minute
	}
	token, err := svc.VerifyAccess(ctx, ctx.Param("slug"), req.Password, rdb, ttl)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"token": token})
}

// RecordView 记录一次阅读
// @Summary 记录文章阅读
// @Description 按 IP + 日期去重，公开文章有效
// @Tags 博客
// @Produce json
// @Param slug path string true "文章 slug"
// @Success 200 {object} utils.Response
// @Router /api/blog/articles/{slug}/view [post]
func RecordView(ctx *gin.Context) {
	if err := newService(ctx).RecordViewBySlug(
		ctx, ctx.Param("slug"), ctx.GetHeader("X-Blog-Access"), ctx.ClientIP(), getRedis(ctx),
	); err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// ListTags 公开标签列表
// @Summary 博客标签列表（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogTagVO}
// @Router /api/blog/tags [get]
func ListTags(ctx *gin.Context) {
	data, err := newService(ctx).ListTags(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// ListSeries 公开系列列表
// @Summary 博客系列列表（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogSeriesVO}
// @Router /api/blog/series [get]
func ListSeries(ctx *gin.Context) {
	data, err := newService(ctx).ListSeries(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// ListArchive 公开归档列表
// @Summary 博客归档（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogArchiveVO}
// @Router /api/blog/archive [get]
func ListArchive(ctx *gin.Context) {
	data, err := newService(ctx).ListArchive(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// ListThemesPublic 自定义主题列表
// @Summary 博客自定义主题（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogThemeVO}
// @Router /api/blog/themes [get]
func ListThemesPublic(ctx *gin.Context) {
	data, err := newService(ctx).ListThemes(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// siteBaseURL 站点对外地址（优先配置，回退请求 Host）
func siteBaseURL(ctx *gin.Context) string {
	if cfg := global.LoadConfig().BlogConfig; cfg != nil && strings.TrimSpace(cfg.SiteURL) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.SiteURL), "/")
	}
	scheme := "http"
	if ctx.Request.TLS != nil || strings.EqualFold(ctx.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + ctx.Request.Host
}

// RSS 全文 RSS
// @Summary 博客 RSS（公开）
// @Tags 博客
// @Produce application/rss+xml
// @Success 200 {string} string "RSS feed"
// @Router /api/blog/rss.xml [get]
func RSS(ctx *gin.Context) {
	content, err := newService(ctx).RSS(ctx, siteBaseURL(ctx))
	if err != nil {
		fail(ctx, err)
		return
	}
	ctx.Data(http.StatusOK, "application/rss+xml; charset=utf-8", []byte(content))
}

// Sitemap 站点地图
// @Summary 站点地图（公开）
// @Tags 博客
// @Produce application/xml
// @Success 200 {string} string "sitemap"
// @Router /sitemap.xml [get]
// Robots 爬虫协议：公开页可抓取，后台禁止；指向 sitemap
// @Summary 站点爬虫协议（公开）
// @Tags 博客
// @Produce text/plain
// @Success 200 {string} string "robots.txt"
// @Router /robots.txt [get]
func Robots(ctx *gin.Context) {
	body := strings.Join([]string{
		"User-agent: *",
		"Allow: /",
		"Disallow: /admin",
		"",
		"Sitemap: " + siteBaseURL(ctx) + "/sitemap.xml",
		"",
	}, "\n")
	ctx.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(body))
}

func Sitemap(ctx *gin.Context) {
	content, err := newService(ctx).Sitemap(ctx, siteBaseURL(ctx))
	if err != nil {
		fail(ctx, err)
		return
	}
	ctx.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(content))
}

// AskCompanion 文章阅读伴侣（SSE）
// @Summary 文章 AI 阅读伴侣
// @Description 基于当前文章全文与相关知识页摘要回答；SSE 流式；匿名限流；密码文章需先通过访问校验
// @Tags 博客
// @Accept json
// @Produce text/event-stream
// @Param slug path string true "文章 slug"
// @Param data body dto.BlogQAReq true "问题与历史"
// @Success 200 {string} string "SSE stream"
// @Router /api/blog/articles/{slug}/qa [post]
func AskCompanion(ctx *gin.Context) {
	if !blogsvc.QAEnabled() {
		utils.ErrorWithMsg(ctx, "阅读伴侣暂未开放", nil)
		return
	}
	var req dto.BlogQAReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	svc := newService(ctx)
	rdb := getRedis(ctx)
	// 超管不参与公开问答限流（前端会带上登录 token）；
	// 匿名请求没有 role 上下文，必须先判断 userId 是否存在，避免类型断言 panic
	_, hasUID := utils.GetUIDFromContextAllowEmpty(ctx)
	if hasUID {
		if !utils.GetIsAdminFromContext(ctx) {
			if err := svc.CheckQALimit(ctx, rdb, ctx.ClientIP()); err != nil {
				ctx.JSON(http.StatusTooManyRequests, utils.Response{
					Code: global.CodeServerInternalError,
					Msg:  err.Error(),
				})
				return
			}
		}
	} else if strings.HasPrefix(ctx.GetHeader("Authorization"), "Bearer ") {
		// 带了 token 但验证失败（过期/伪造）：返回 401 让前端刷新后重试，
		// 否则过期超管会被当成匿名限流，用户无法自愈
		ctx.JSON(http.StatusUnauthorized, utils.Response{
			Code: global.CodeServerInternalError,
			Msg:  "登录已过期，请重试",
		})
		return
	}
	article, err := svc.GetPublicBySlugWithAccess(ctx, ctx.Param("slug"), ctx.GetHeader("X-Blog-Access"), rdb)
	if err != nil {
		fail(ctx, err)
		return
	}

	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("Transfer-Encoding", "chunked")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no")

	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()

	writeFrame := func(data map[string]interface{}) error {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(ctx.Writer, "data: %s\n\n", jsonData); err != nil {
			cancel()
			return err
		}
		ctx.Writer.Flush()
		return nil
	}

	_ = writeFrame(map[string]interface{}{"type": "start"})

	callback := func(chunk *global.Chunk) error {
		// 工具调用事件（联网搜索/抓取等）：透传给前端展示调用过程
		if chunk.ToolCallId != "" {
			if chunk.ToolStatus == "running" {
				return writeFrame(map[string]interface{}{
					"type": "tool_call", "toolCallId": chunk.ToolCallId,
					"toolName": chunk.ToolName, "toolParams": chunk.ToolParams,
					"status": "running", "showMsg": chunk.ShowMsg,
				})
			}
			return writeFrame(map[string]interface{}{
				"type": "tool_result", "toolCallId": chunk.ToolCallId,
				"toolName": chunk.ToolName, "toolResult": chunk.ToolResult,
				"status": chunk.ToolStatus, "showMsg": chunk.ShowMsg,
			})
		}
		if chunk.Content != "" || chunk.ReasoningContent != "" {
			return writeFrame(map[string]interface{}{
				"type":             "content",
				"content":          chunk.Content,
				"reasoningContent": chunk.ReasoningContent,
			})
		}
		if chunk.ShowMsg != "" {
			return writeFrame(map[string]interface{}{"type": "show_msg", "showMsg": chunk.ShowMsg})
		}
		return nil
	}

	if _, err := svc.AskCompanion(ctxWithCancel, article, &req, ctx.ClientIP(), callback); err != nil {
		_ = writeFrame(map[string]interface{}{"type": "error", "error": err.Error(), "end": true})
		return
	}
	_ = writeFrame(map[string]interface{}{"type": "end", "end": true})
}

// AskBlog 博客 + 知识库联合问答（SSE）
// @Summary 博客与知识库联合问答（公开）
// @Description 在全站已发布公开文章与知识库页面中检索并回答；SSE 流式；匿名限流
// @Tags 博客
// @Accept json
// @Produce text/event-stream
// @Param data body dto.BlogQAReq true "问题与历史"
// @Success 200 {string} string "SSE stream"
// @Router /api/blog/ask [post]
func AskBlog(ctx *gin.Context) {
	if !blogsvc.QAEnabled() {
		utils.ErrorWithMsg(ctx, "AI 问答暂未开放", nil)
		return
	}
	var req dto.BlogQAReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	svc := newService(ctx)
	rdb := getRedis(ctx)
	if err := svc.CheckQALimit(ctx, rdb, ctx.ClientIP()); err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), nil)
		return
	}

	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("Transfer-Encoding", "chunked")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no")

	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()

	writeFrame := func(data map[string]interface{}) error {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(ctx.Writer, "data: %s\n\n", jsonData); err != nil {
			cancel()
			return err
		}
		ctx.Writer.Flush()
		return nil
	}

	_ = writeFrame(map[string]interface{}{"type": "start"})

	callback := func(chunk *global.Chunk) error {
		if chunk.ToolCallId != "" {
			if chunk.ToolStatus == "running" {
				return writeFrame(map[string]interface{}{
					"type": "tool_call", "toolCallId": chunk.ToolCallId,
					"toolName": chunk.ToolName, "toolParams": chunk.ToolParams,
					"status": "running", "showMsg": chunk.ShowMsg,
				})
			}
			return writeFrame(map[string]interface{}{
				"type": "tool_result", "toolCallId": chunk.ToolCallId,
				"toolName": chunk.ToolName, "toolResult": chunk.ToolResult,
				"status": chunk.ToolStatus, "showMsg": chunk.ShowMsg,
			})
		}
		if chunk.Content != "" || chunk.ReasoningContent != "" {
			return writeFrame(map[string]interface{}{
				"type": "content", "content": chunk.Content, "reasoningContent": chunk.ReasoningContent,
			})
		}
		if chunk.ShowMsg != "" {
			return writeFrame(map[string]interface{}{"type": "show_msg", "showMsg": chunk.ShowMsg})
		}
		return nil
	}

	if _, err := svc.AskBlog(ctxWithCancel, &req, ctx.ClientIP(), callback); err != nil {
		_ = writeFrame(map[string]interface{}{"type": "error", "error": err.Error(), "end": true})
		return
	}
	_ = writeFrame(map[string]interface{}{"type": "end", "end": true})
}

// --- 管理端 ---

// AdminAISummary 生成摘要
// @Summary 生成文章摘要（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIWritingReq true "标题与正文"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/summary [post]
func AdminAISummary(ctx *gin.Context) {
	var req dto.BlogAIWritingReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if strings.TrimSpace(req.ContentMD) == "" {
		utils.ErrorWithMsg(ctx, "正文为空，无法生成摘要", nil)
		return
	}
	out, err := newService(ctx).GenerateSummary(ctx, req.Title, req.ContentMD)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"summary": out})
}

// AdminAITags 生成标签
// @Summary 生成文章标签（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIWritingReq true "标题与正文"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/tags [post]
func AdminAITags(ctx *gin.Context) {
	var req dto.BlogAIWritingReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if strings.TrimSpace(req.ContentMD) == "" {
		utils.ErrorWithMsg(ctx, "正文为空，无法生成标签", nil)
		return
	}
	tags, err := newService(ctx).GenerateTags(ctx, req.Title, req.ContentMD)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"tags": tags})
}

// AdminAIProofread 全文校对（B2）
// @Summary AI 校对：检查错别字/语病/标点/用词（管理端）
// @Description 返回以「原文逐字片段」为锚点的建议列表，前端定位后进入行内 diff 审阅；长文按段落分块逐块送检
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIWritingReq true "标题与正文"
// @Success 200 {object} utils.Response{data=map[string]interface{}}
// @Router /api/admin/blog/ai/proofread [post]
func AdminAIProofread(ctx *gin.Context) {
	var req dto.BlogAIWritingReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if strings.TrimSpace(req.ContentMD) == "" {
		utils.ErrorWithMsg(ctx, "正文为空，无法校对", nil)
		return
	}
	findings, err := newService(ctx).Proofread(ctx, req.Title, req.ContentMD)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"findings": findings})
}

// AdminAITitles 生成标题候选
// @Summary 生成文章标题候选（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIWritingReq true "正文"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/titles [post]
func AdminAITitles(ctx *gin.Context) {
	var req dto.BlogAIWritingReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if strings.TrimSpace(req.ContentMD) == "" {
		utils.ErrorWithMsg(ctx, "正文为空，无法生成标题", nil)
		return
	}
	titles, err := newService(ctx).GenerateTitles(ctx, req.ContentMD)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"titles": titles})
}

// AdminAIPolish 润色选区文本
// @Summary 润色文本（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIPolishReq true "待润色文本"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/polish [post]
func AdminAIPolish(ctx *gin.Context) {
	var req dto.BlogAIPolishReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	out, err := newService(ctx).Polish(ctx, req.Text)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"text": out})
}

// AdminAIRewrite 选区改写
// @Summary 改写选中文本（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIRewriteReq true "选中文本与修改要求"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/rewrite [post]
func AdminAIRewrite(ctx *gin.Context) {
	var req dto.BlogAIRewriteReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	out, err := newService(ctx).Rewrite(ctx, req.Text, req.Instruction, req.Title)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"text": out})
}

// AdminAIDraftFromWiki 从知识库生成初稿
// @Summary 从知识库生成博客初稿（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogAIDraftReq true "知识库页面 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/ai/draft-from-wiki [post]
func AdminAIDraftFromWiki(ctx *gin.Context) {
	var req dto.BlogAIDraftReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	markdown, err := newService(ctx).DraftFromWiki(ctx, req.PageIDs)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"markdown": markdown})
}

// AdminList 管理端文章列表
// @Summary 文章列表（管理端）
// @Description 每条记录额外返回 ingest（知识库汇入状态，由 wiki_sources/wiki_pages 推导）；公开列表不返回该字段
// @Tags 博客管理
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param status query string false "draft/published/archived"
// @Param keyword query string false "标题或 slug 关键词"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/articles [get]
func AdminList(ctx *gin.Context) {
	var req dto.BlogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	result, err := newService(ctx).AdminList(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, result)
}

// AdminCreate 新建文章
// @Summary 新建文章（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogSaveReq true "文章内容"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles [post]
func AdminCreate(ctx *gin.Context) {
	var req dto.BlogSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	detail, err := newService(ctx).Create(ctx, utils.GetUIDFromContext(ctx), &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminGet 文章详情
// @Summary 文章详情（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id} [get]
func AdminGet(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).GetByID(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminUpdate 更新文章
// @Summary 更新文章（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "文章 ID"
// @Param data body dto.BlogSaveReq true "文章内容"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id} [put]
func AdminUpdate(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	var req dto.BlogSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	detail, err := newService(ctx).Update(ctx, id, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminDelete 删除文章
// @Summary 删除文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/articles/{id} [delete]
func AdminDelete(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	if err := newService(ctx).Delete(ctx, id); err != nil {
		fail(ctx, err)
		return
	}
	// 知识库来源移除联动：唯一来源页自动下线，多来源页 AI 修剪出审核草稿（异步执行）。
	// 触发失败只记日志，不影响删除本身（文章从未汇入时是 no-op）
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if wikiSvc, werr := wikisvc.NewService(db, utils.GetCosClientFromContext[*utils.COSClient](ctx)); werr == nil {
		if terr := wikiSvc.HandleArticleDeleted(ctx, id); terr != nil {
			log.Warn("[blog] 知识库来源移除联动触发失败", zap.Int64("articleId", id), zap.Error(terr))
		}
	} else {
		log.Warn("[blog] 知识库服务构造失败，跳过来源移除联动", zap.Int64("articleId", id), zap.Error(werr))
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// AdminListVersions 发布快照列表
// @Summary 文章发布快照列表（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=[]vo.BlogArticleVersionVO}
// @Router /api/admin/blog/articles/{id}/versions [get]
func AdminListVersions(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	data, err := newService(ctx).ListVersions(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminGetVersion 发布快照详情（含正文）
// @Summary 文章发布快照详情（管理端）
// @Description 返回指定快照的标题、摘要与正文；versionId 必须属于该文章
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Param versionId path int true "快照 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVersionDetailVO}
// @Router /api/admin/blog/articles/{id}/versions/{versionId} [get]
func AdminGetVersion(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	versionID, err := strconv.ParseInt(ctx.Param("versionId"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的快照 ID", err)
		return
	}
	detail, err := newService(ctx).GetVersion(ctx, id, versionID)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminRestoreVersion 恢复发布快照
// @Summary 恢复文章快照（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Param versionId path int true "快照 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id}/versions/{versionId}/restore [post]
func AdminRestoreVersion(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	versionID, err := strconv.ParseInt(ctx.Param("versionId"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的快照 ID", err)
		return
	}
	detail, err := newService(ctx).RestoreVersion(ctx, id, versionID)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminIngestToWiki 将文章汇入知识库
// @Summary 汇入知识库（管理端）
// @Description 仅已发布、公开且开启 allowIngest 的文章可汇入；内容未变化时跳过
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/articles/{id}/ingest-wiki [post]
func AdminIngestToWiki(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	svc := newService(ctx)
	src, skipped, err := svc.CreateWikiSourceForArticle(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	if skipped {
		utils.OkWithData(ctx, gin.H{"sourceId": src.Id, "skipped": true, "message": "内容未变化，无需重复汇入"})
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	wikiService, err := wikisvc.NewService(db, cosClient)
	if err != nil {
		utils.ErrorWithMsg(ctx, "知识库服务初始化失败", err)
		return
	}
	if err := wikiService.TriggerIngest(src.Id); err != nil {
		// 直接把底层原因（正在编译中/已完成编译等）返回前端，供“进行中”降级判断
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}
	utils.OkWithData(ctx, gin.H{"sourceId": src.Id, "skipped": false, "message": "已提交知识库编译，请到知识库后台审核草稿"})
}

// AdminArticlesByWiki 查询引用了某个知识页的文章
// @Summary 知识页相关文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param slug path string true "知识页 slug"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/by-wiki/{slug} [get]
func AdminArticlesByWiki(ctx *gin.Context) {
	data, err := newService(ctx).ArticlesByWikiSlug(ctx, ctx.Param("slug"))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminStatsOverview 博客总览统计
// @Summary 博客总览统计（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.BlogStatsOverviewVO}
// @Router /api/admin/blog/stats/overview [get]
func AdminStatsOverview(ctx *gin.Context) {
	data, err := newService(ctx).StatsOverview(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminQuestions 读者高频提问（最近 N 天）
// @Summary 读者高频提问（管理端）
// @Tags 博客管理
// @Produce json
// @Param days query int false "统计天数，默认 90"
// @Param limit query int false "返回数量，默认 20"
// @Success 200 {object} utils.Response{data=[]vo.BlogQuestionVO}
// @Router /api/admin/blog/questions [get]
func AdminQuestions(ctx *gin.Context) {
	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "90"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	data, err := newService(ctx).ListQuestions(ctx, days, limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminQuestionDraft 由读者提问生成知识页草稿
// @Summary 提问转知识页草稿（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=vo.BlogQuestionDraftVO}
// @Router /api/admin/blog/questions/draft [post]
func AdminQuestionDraft(ctx *gin.Context) {
	var req dto.BlogQuestionDraftReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithMsg(ctx, "参数错误", err)
		return
	}
	title, summary, content, err := newService(ctx).QuestionDraft(ctx, req.Question)
	if err != nil {
		fail(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	wsvc, err := wikisvc.NewService(db, utils.GetCosClientFromContext[*utils.COSClient](ctx))
	if err != nil {
		fail(ctx, err)
		return
	}
	kbID, err := wikisvc.ResolveKBID(ctx, db, wikisvc.BlogKBKey())
	if err != nil || kbID <= 0 {
		utils.ErrorWithMsg(ctx, "博客知识库不可用", err)
		return
	}
	page, err := wsvc.WithKB(kbID).CreateManualDraft(ctx, title, summary, content, "concept")
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, vo.BlogQuestionDraftVO{Id: page.Id, Slug: page.Slug, Title: page.Title})
}

// AdminAIImagePlan 生成 AI 配图计划
// @Summary AI 配图计划（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=vo.BlogAIPlanVO}
// @Router /api/admin/blog/ai/image/plan [post]
func AdminAIImagePlan(ctx *gin.Context) {
	var req dto.BlogImagePlanReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithMsg(ctx, "参数错误", err)
		return
	}
	data, err := newService(ctx).PlanAIImages(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminAIImageGenerate 生成一张配图/示意图
// @Summary AI 配图生成（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=vo.BlogAIImageVO}
// @Router /api/admin/blog/ai/image/generate [post]
func AdminAIImageGenerate(ctx *gin.Context) {
	var req dto.BlogImageGenerateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithMsg(ctx, "参数错误", err)
		return
	}
	userID := utils.GetFromContext[int64](ctx, "userId")
	isAdmin := utils.GetIsAdminFromContext(ctx)
	data, err := newService(ctx).GenerateAIImage(ctx, userID, isAdmin, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminAIImageQuota 生图额度与可用性
// @Summary AI 配图额度（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.BlogAIQuotaVO}
// @Router /api/admin/blog/ai/image/quota [get]
func AdminAIImageQuota(ctx *gin.Context) {
	userID := utils.GetFromContext[int64](ctx, "userId")
	isAdmin := utils.GetIsAdminFromContext(ctx)
	data, err := newService(ctx).ImageQuota(ctx, userID, isAdmin)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminAIImageList 配图生成记录
// @Summary AI 配图记录（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogAIImageVO}
// @Router /api/admin/blog/ai/images [get]
func AdminAIImageList(ctx *gin.Context) {
	articleID, _ := strconv.ParseInt(ctx.Query("articleId"), 10, 64)
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "30"))
	data, err := newService(ctx).ListAIImages(ctx, articleID, limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminAIImageRegenerate 按原参数重生成
// @Summary AI 配图重生成（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "图片 ID"
// @Success 200 {object} utils.Response{data=vo.BlogAIImageVO}
// @Router /api/admin/blog/ai/images/{id}/regenerate [post]
func AdminAIImageRegenerate(ctx *gin.Context) {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	userID := utils.GetFromContext[int64](ctx, "userId")
	isAdmin := utils.GetIsAdminFromContext(ctx)
	data, err := newService(ctx).RegenerateAIImage(ctx, userID, isAdmin, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminSeriesArticles 系列内文章列表（排序用）
// @Summary 系列内文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "系列 ID"
// @Success 200 {object} utils.Response{data=[]vo.BlogSeriesArticleVO}
// @Router /api/admin/blog/series/{id}/articles [get]
func AdminSeriesArticles(ctx *gin.Context) {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	data, err := newService(ctx).SeriesArticles(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminSeriesOrder 保存系列内文章顺序
// @Summary 系列内排序（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "系列 ID"
// @Param data body dto.BlogSeriesOrderReq true "文章排序"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/series/{id}/order [put]
func AdminSeriesOrder(ctx *gin.Context) {
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	var req dto.BlogSeriesOrderReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithMsg(ctx, "参数错误", err)
		return
	}
	if err := newService(ctx).ReorderSeriesArticles(ctx, id, req.Ids); err != nil {
		fail(ctx, err)
		return
	}
	utils.Ok(ctx)
}

// AdminThemeAI 用 AI 生成/修改自定义主题 CSS
// @Summary AI 生成自定义主题（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=map[string]string}
// @Router /api/admin/blog/themes/ai [post]
func AdminThemeAI(ctx *gin.Context) {
	var req dto.BlogThemeAIReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithMsg(ctx, "参数错误", err)
		return
	}
	css, err := newService(ctx).GenerateThemeCSS(ctx, req.Name, req.Instruction, req.CurrentCSS)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"css": css})
}

// AdminMediaList 图片库列表（后台复用已上传图片）
// @Summary 图片库列表（管理端）
// @Tags 博客管理
// @Produce json
// @Param prefix query string false "目录前缀：blog/ media/ image/"
// @Param marker query string false "续页游标"
// @Param limit query int false "数量，默认 48，最大 96"
// @Success 200 {object} utils.Response{data=vo.BlogMediaPageVO}
// @Router /api/admin/blog/media [get]
func AdminMediaList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "48"))
	data, err := newService(ctx).ListMedia(ctx, ctx.Query("prefix"), ctx.Query("marker"), limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminViewsTrend 每日阅读趋势
// @Summary 每日阅读趋势（管理端）
// @Tags 博客管理
// @Produce json
// @Param days query int false "天数，默认 30，最大 180"
// @Success 200 {object} utils.Response{data=[]vo.BlogViewsTrendPointVO}
// @Router /api/admin/blog/stats/views-trend [get]
func AdminViewsTrend(ctx *gin.Context) {
	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "30"))
	data, err := newService(ctx).ViewsTrend(ctx, days)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminTopArticles 阅读排行
// @Summary 文章阅读排行（管理端）
// @Tags 博客管理
// @Produce json
// @Param limit query int false "数量，默认 10"
// @Success 200 {object} utils.Response{data=[]vo.BlogTopArticleVO}
// @Router /api/admin/blog/stats/articles [get]
func AdminTopArticles(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	data, err := newService(ctx).TopArticles(ctx, limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminListSeries 系列列表（管理端）
// @Summary 系列列表（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogSeriesVO}
// @Router /api/admin/blog/series [get]
func AdminListSeries(ctx *gin.Context) {
	data, err := newService(ctx).AdminListSeries(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminCreateSeries 新建系列
// @Summary 新建系列（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogSeriesSaveReq true "系列信息"
// @Success 200 {object} utils.Response{data=vo.BlogSeriesVO}
// @Router /api/admin/blog/series [post]
func AdminCreateSeries(ctx *gin.Context) {
	var req dto.BlogSeriesSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	data, err := newService(ctx).CreateSeries(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminUpdateSeries 更新系列
// @Summary 更新系列（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "系列 ID"
// @Param data body dto.BlogSeriesSaveReq true "系列信息"
// @Success 200 {object} utils.Response{data=vo.BlogSeriesVO}
// @Router /api/admin/blog/series/{id} [put]
func AdminUpdateSeries(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的系列 ID", err)
		return
	}
	var req dto.BlogSeriesSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	data, err := newService(ctx).UpdateSeries(ctx, id, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminDeleteSeries 删除系列
// @Summary 删除系列（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "系列 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/series/{id} [delete]
func AdminDeleteSeries(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的系列 ID", err)
		return
	}
	if err := newService(ctx).DeleteSeries(ctx, id); err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// AdminListThemes 自定义主题列表（管理端）
// @Summary 自定义主题列表（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogThemeVO}
// @Router /api/admin/blog/themes [get]
func AdminListThemes(ctx *gin.Context) {
	data, err := newService(ctx).ListThemes(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminCreateTheme 新建自定义主题
// @Summary 新建自定义主题（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogThemeSaveReq true "主题信息"
// @Success 200 {object} utils.Response{data=vo.BlogThemeVO}
// @Router /api/admin/blog/themes [post]
func AdminCreateTheme(ctx *gin.Context) {
	var req dto.BlogThemeSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	data, err := newService(ctx).CreateTheme(ctx, utils.GetUIDFromContext(ctx), &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminUpdateTheme 更新自定义主题
// @Summary 更新自定义主题（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "主题 ID"
// @Param data body dto.BlogThemeSaveReq true "主题信息"
// @Success 200 {object} utils.Response{data=vo.BlogThemeVO}
// @Router /api/admin/blog/themes/{id} [put]
func AdminUpdateTheme(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的主题 ID", err)
		return
	}
	var req dto.BlogThemeSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	data, err := newService(ctx).UpdateTheme(ctx, id, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminDeleteTheme 删除自定义主题
// @Summary 删除自定义主题（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "主题 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/themes/{id} [delete]
func AdminDeleteTheme(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的主题 ID", err)
		return
	}
	if err := newService(ctx).DeleteTheme(ctx, id); err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// AdminPublish 发布文章
// @Summary 发布文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id}/publish [post]
func AdminPublish(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).Publish(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	// 来源恢复补偿：文章（重新）发布时，恢复此前因来源撤下而自动下线的知识页
	// （archive_reason=source_withdrawn 且来源独占的页；人工下线的不动）
	if wikiSvc, werr := wikisvc.NewService(utils.GetDBFromContext[*gorm.DB](ctx),
		utils.GetCosClientFromContext[*utils.COSClient](ctx)); werr == nil {
		if n, rerr := wikiSvc.RestoreArchivedPagesForArticle(ctx, id); rerr != nil {
			log.Warn("[blog] 知识页恢复补偿失败", zap.Int64("articleId", id), zap.Error(rerr))
		} else if n > 0 {
			log.Info("[blog] 文章发布，已恢复来源撤下期间下线的知识页", zap.Int64("articleId", id), zap.Int("count", n))
		}
	} else {
		log.Warn("[blog] 知识库服务构造失败，跳过知识页恢复补偿", zap.Int64("articleId", id), zap.Error(werr))
	}
	utils.OkWithData(ctx, detail)
}

// AdminUnpublish 下线文章
// @Summary 下线文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id}/unpublish [post]
func AdminUnpublish(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).Unpublish(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	// 与删除同款联动：唯一来源知识页自动下线、多来源页 AI 修剪出修订草稿；
	// 不清理待审草稿（下线可逆）。重新发布时 RestoreArchivedPagesForArticle 自动恢复。
	if wikiSvc, werr := wikisvc.NewService(utils.GetDBFromContext[*gorm.DB](ctx),
		utils.GetCosClientFromContext[*utils.COSClient](ctx)); werr == nil {
		if terr := wikiSvc.HandleArticleWithdrawn(ctx, id); terr != nil {
			log.Warn("[blog] 文章下线联动触发失败", zap.Int64("articleId", id), zap.Error(terr))
		}
	} else {
		log.Warn("[blog] 知识库服务构造失败，跳过文章下线联动", zap.Int64("articleId", id), zap.Error(werr))
	}
	utils.OkWithData(ctx, detail)
}
