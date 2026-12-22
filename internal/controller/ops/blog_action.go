package ops

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/service/blog"
	"txing-ai/internal/service/wiki"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"
)

const maxOpsBlogBatch = 50

// ExecuteBlogPublishIngest 运营助手：批量发布文章并提交知识库编译（第一段动作）
// @Summary 运营助手：批量发布文章并汇入知识库
// @Description 管理员在确认卡片确认后调用：逐篇开启 allow_ingest、发布未发布文章、登记 wiki source 并触发异步编译。编译完成后由前端轮询状态接口，需要时再调用确认草稿接口
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param data body dto.OpsBlogArticleIDsReq true "目标文章 ID"
// @Success 200 {object} utils.Response{data=vo.OpsBlogExecuteVO}
// @Router /api/admin/ops/blog/publish-ingest [post]
func ExecuteBlogPublishIngest(ctx *gin.Context) {
	var req dto.OpsBlogArticleIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	ids, err := normalizeOpsArticleIDs(req.ArticleIds)
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	blogSvc := blog.NewService(db, cosClient)
	wikiSvc, err := wiki.NewService(db, cosClient)
	if err != nil {
		utils.ErrorWithMsg(ctx, "知识库服务初始化失败", err)
		return
	}

	resp := vo.OpsBlogExecuteVO{Results: make([]vo.OpsBlogExecuteItemVO, 0, len(ids))}
	for _, id := range ids {
		item := vo.OpsBlogExecuteItemVO{ArticleId: id}
		var article domain.BlogArticle
		if err := db.WithContext(ctx).
			Select("id, title, status, visibility, allow_ingest").
			First(&article, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				item.Error = "文章不存在"
			} else {
				item.Error = "查询文章失败: " + err.Error()
			}
			resp.Failed++
			resp.Results = append(resp.Results, item)
			continue
		}
		item.Title = article.Title
		item.ArticleStatus = article.Status
		item.AllowIngest = article.AllowIngest

		if article.Visibility != domain.BlogVisibilityPublic {
			item.Error = fmt.Sprintf("仅公开（public）文章可汇入知识库，当前可见性为 %s", article.Visibility)
			resp.Failed++
			resp.Results = append(resp.Results, item)
			continue
		}

		// 1. 开启允许汇入知识库
		if err := blogSvc.SetAllowIngest(ctx, id, true); err != nil {
			item.Error = "开启允许汇入失败: " + err.Error()
			resp.Failed++
			resp.Results = append(resp.Results, item)
			continue
		}
		item.AllowIngest = true

		// 2. 未发布文章执行发布（已发布文章跳过，避免重复生成版本快照）
		if article.Status != domain.BlogStatusPublished {
			if _, err := blogSvc.Publish(ctx, id); err != nil {
				item.Error = "发布失败: " + err.Error()
				resp.Failed++
				resp.Results = append(resp.Results, item)
				continue
			}
			item.PublishedNow = true
			item.ArticleStatus = domain.BlogStatusPublished
		}

		// 3. 登记 wiki source 并触发异步编译
		src, skipped, err := blogSvc.CreateWikiSourceForArticle(ctx, id)
		if err != nil {
			item.Error = "创建知识库来源失败: " + err.Error()
			resp.Failed++
			resp.Results = append(resp.Results, item)
			continue
		}
		item.SourceId = src.Id
		item.Skipped = skipped
		if skipped {
			// 内容未变化：读取现有来源状态
			var existing domain.WikiSource
			if err := db.WithContext(ctx).First(&existing, src.Id).Error; err == nil {
				item.SourceStatus = existing.Status
			} else {
				item.SourceStatus = src.Status
			}
		} else {
			if err := wikiSvc.TriggerIngest(src.Id); err != nil {
				// 并发场景下可能已被触发/已完成，不算失败，交给状态接口反映真实状态
				if !isBenignTriggerError(err) {
					item.Error = "提交知识库编译失败: " + err.Error()
					resp.Failed++
					resp.Results = append(resp.Results, item)
					continue
				}
			}
			var latest domain.WikiSource
			if err := db.WithContext(ctx).First(&latest, src.Id).Error; err == nil {
				item.SourceStatus = latest.Status
			} else {
				item.SourceStatus = domain.WikiSourceStatusIngesting
			}
		}

		resp.Succeeded++
		resp.Results = append(resp.Results, item)
	}

	log.Info("ops blog publish-ingest executed",
		zap.Int64("userId", utils.GetUIDFromContext(ctx)),
		zap.Int("succeeded", resp.Succeeded),
		zap.Int("failed", resp.Failed))
	utils.OkWithData(ctx, resp)
}

// GetBlogPublishIngestStatus 运营助手：查询批量发布并汇入知识库的编译/草稿状态
// @Summary 运营助手：查询文章汇入知识库状态
// @Description 返回每篇文章的最新 wiki source 状态、草稿数与已发布知识页数，供确认卡片轮询编译进度
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param data body dto.OpsBlogArticleIDsReq true "目标文章 ID"
// @Success 200 {object} utils.Response{data=vo.OpsBlogStatusVO}
// @Router /api/admin/ops/blog/publish-ingest/status [post]
func GetBlogPublishIngestStatus(ctx *gin.Context) {
	var req dto.OpsBlogArticleIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	ids, err := normalizeOpsArticleIDs(req.ArticleIds)
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	kbID, err := wiki.ResolveKBID(ctx, db, wiki.BlogKBKey())
	if err != nil {
		utils.ErrorWithMsg(ctx, "知识库不存在", err)
		return
	}

	resp := vo.OpsBlogStatusVO{Results: make([]vo.OpsBlogStatusItemVO, 0, len(ids))}
	allDone, allIngested, hasFailed := true, true, false
	for _, id := range ids {
		item := vo.OpsBlogStatusItemVO{ArticleId: id}
		var article domain.BlogArticle
		if err := db.WithContext(ctx).
			Select("id, title, status, allow_ingest").
			First(&article, id).Error; err != nil {
			item.SourceStatus = "none"
			item.ErrorMsg = "文章不存在"
			item.Done = true
			item.Failed = true
			allIngested = false
			hasFailed = true
			resp.Results = append(resp.Results, item)
			continue
		}
		item.Title = article.Title
		item.ArticleStatus = article.Status
		item.AllowIngest = article.AllowIngest

		var src domain.WikiSource
		err := db.WithContext(ctx).
			Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, id).
			Order("id DESC").
			First(&src).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				item.SourceStatus = "none"
				item.ErrorMsg = "尚未提交知识库编译"
				item.Done = true
				item.Failed = true
				allIngested = false
				hasFailed = true
				resp.Results = append(resp.Results, item)
				continue
			}
			utils.ErrorWithMsg(ctx, "查询知识库来源失败", err)
			return
		}
		item.SourceId = src.Id
		item.SourceStatus = src.Status
		item.ErrorMsg = src.ErrorMsg

		_ = db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))",
				kbID, domain.WikiPageStatusDraft, src.Id).
			Count(&item.DraftCount).Error
		_ = db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))",
				kbID, domain.WikiPageStatusPublished, src.Id).
			Count(&item.PublishedPageCount).Error

		switch src.Status {
		case domain.WikiSourceStatusIngested:
			item.Done = true
		case domain.WikiSourceStatusFailed:
			item.Done = true
			item.Failed = true
			hasFailed = true
			allIngested = false
		case domain.WikiSourceStatusPending, domain.WikiSourceStatusIngesting:
			item.Done = false
			allDone = false
			allIngested = false
		default:
			item.Done = true
			item.Failed = true
			hasFailed = true
			allIngested = false
		}
		if !item.Done {
			allDone = false
		}
		resp.Results = append(resp.Results, item)
	}
	resp.AllDone = allDone
	resp.AllIngested = allIngested && !hasFailed
	resp.HasFailed = hasFailed
	utils.OkWithData(ctx, resp)
}

// ConfirmBlogPublishIngestDrafts 运营助手：确认指定文章汇入生成的草稿
// @Summary 运营助手：确认文章汇入生成的知识页草稿
// @Description 仅确认这些文章最新 wiki source 产出的草稿（source_refs 包含该 sourceId），不会触碰知识库内其他草稿
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param data body dto.OpsBlogArticleIDsReq true "目标文章 ID"
// @Success 200 {object} utils.Response{data=vo.OpsBlogConfirmVO}
// @Router /api/admin/ops/blog/publish-ingest/confirm-drafts [post]
func ConfirmBlogPublishIngestDrafts(ctx *gin.Context) {
	var req dto.OpsBlogArticleIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	ids, err := normalizeOpsArticleIDs(req.ArticleIds)
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	kbID, err := wiki.ResolveKBID(ctx, db, wiki.BlogKBKey())
	if err != nil {
		utils.ErrorWithMsg(ctx, "知识库不存在", err)
		return
	}
	wikiSvc, err := wiki.NewService(db, cosClient)
	if err != nil {
		utils.ErrorWithMsg(ctx, "知识库服务初始化失败", err)
		return
	}
	scoped := wikiSvc.WithKB(kbID)

	resp := vo.OpsBlogConfirmVO{Results: make([]vo.OpsBlogConfirmItemVO, 0, len(ids))}
	var sourceIDs []int64
	validIndexes := map[int64]int{}
	expectedCounts := map[int64]int{}
	for _, id := range ids {
		item := vo.OpsBlogConfirmItemVO{ArticleId: id}
		var src domain.WikiSource
		err := db.WithContext(ctx).
			Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, id).
			Order("id DESC").
			First(&src).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				item.Error = "尚未提交知识库编译"
			} else {
				item.Error = "查询知识库来源失败: " + err.Error()
			}
			resp.Results = append(resp.Results, item)
			continue
		}
		item.SourceId = src.Id
		if src.Status != domain.WikiSourceStatusIngested {
			item.Error = fmt.Sprintf("知识库尚未编译完成（当前状态：%s）", src.Status)
			resp.Results = append(resp.Results, item)
			continue
		}
		var draftCount int64
		_ = db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))", kbID, domain.WikiPageStatusDraft, src.Id).
			Count(&draftCount).Error
		expectedCounts[id] = int(draftCount)
		validIndexes[id] = len(resp.Results)
		resp.Results = append(resp.Results, item)
		sourceIDs = append(sourceIDs, src.Id)
	}

	if len(sourceIDs) > 0 {
		if _, cerr := scoped.ConfirmDraftsBySources(ctx, sourceIDs); cerr != nil {
			for id := range validIndexes {
				resp.Results[validIndexes[id]].Error = "确认草稿失败: " + cerr.Error()
			}
		} else {
			for id, idx := range validIndexes {
				resp.Results[idx].Confirmed = expectedCounts[id]
				resp.TotalConfirmed += expectedCounts[id]
			}
		}
	}

	log.Info("ops blog drafts confirmed",
		zap.Int64("userId", utils.GetUIDFromContext(ctx)),
		zap.Int("articles", len(ids)),
		zap.Int("confirmed", resp.TotalConfirmed))
	utils.OkWithData(ctx, resp)
}

// normalizeOpsArticleIDs 去重保序并校验数量上限（DTO 已校验正整数与 50 上限）
func normalizeOpsArticleIDs(ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, fmt.Errorf("文章 ID 必须为正整数")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("请至少选择 1 篇文章")
	}
	if len(out) > maxOpsBlogBatch {
		return nil, fmt.Errorf("单次最多处理 %d 篇文章", maxOpsBlogBatch)
	}
	return out, nil
}

// isBenignTriggerError 触发编译时的幂等类错误（已被其他请求触发）无需视为失败
func isBenignTriggerError(err error) bool {
	if err == nil {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "正在编译中") || strings.Contains(msg, "已完成编译")
}
