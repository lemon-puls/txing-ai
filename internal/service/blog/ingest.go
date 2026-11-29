package blog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"txing-ai/internal/domain"
	wikisvc "txing-ai/internal/service/wiki"
	"txing-ai/internal/vo"
)

// 知识库汇入状态（与前端列状态机一一对应）
const (
	IngestStateNotIngested   = "not_ingested"   // 无 source，且文章有汇入资格
	IngestStateNotEligible   = "not_eligible"   // 无 source，且文章不满足汇入资格
	IngestStateCompiling     = "compiling"      // source 为 pending/ingesting
	IngestStateFailed        = "failed"         // source 为 failed
	IngestStatePendingReview = "pending_review" // 编译完成且仍有未审核草稿
	IngestStateOutdated      = "outdated"       // 编译完成、草稿已处理，但正文已变化
	IngestStateStored        = "stored"         // 编译完成、草稿已处理、正文未变化
)

// 不满足汇入资格的原因码
const (
	IngestReasonNotPublished   = "not_published"
	IngestReasonNotPublic      = "not_public"
	IngestReasonIngestDisabled = "ingest_disabled"
)

// ingestEligibility 判断文章是否可汇入知识库（与 CreateWikiSourceForArticle 的校验保持一致）
func ingestEligibility(a domain.BlogArticle) (bool, string) {
	switch {
	case a.Status != domain.BlogStatusPublished:
		return false, IngestReasonNotPublished
	case a.Visibility != domain.BlogVisibilityPublic:
		return false, IngestReasonNotPublic
	case !a.AllowIngest:
		return false, IngestReasonIngestDisabled
	}
	return true, ""
}

// fillIngestStatus 为管理端列表批量填充 ingest 状态。
// 固定 3 条查询：知识库解析 + 本页最新 source + 该库全部草稿 source_refs，避免 N+1。
func (s *Service) fillIngestStatus(ctx context.Context, records []domain.BlogArticle, items []vo.BlogArticleBriefVO) error {
	if len(records) == 0 || len(items) != len(records) {
		return nil
	}

	kbKey := wikisvc.BlogKBKey()
	kbID, err := wikisvc.ResolveKBID(ctx, s.db, kbKey)
	if err != nil {
		return err
	}

	articleIDs := make([]int64, 0, len(records))
	for _, a := range records {
		articleIDs = append(articleIDs, a.Id)
	}

	latest, err := s.latestBlogSources(ctx, kbID, articleIDs)
	if err != nil {
		return err
	}

	sourceIDs := make(map[int64]struct{}, len(latest))
	for _, src := range latest {
		sourceIDs[src.Id] = struct{}{}
	}
	draftCounts, err := s.draftCountsBySource(ctx, kbID, sourceIDs)
	if err != nil {
		return err
	}

	for i, a := range records {
		items[i].Ingest = buildIngestStatus(a, kbKey, kbID, latest[a.Id], draftCounts)
	}
	return nil
}

// latestBlogSources 一次查出本页文章的全部博客来源，Go 内保留每篇 id 最大（最新）的一条
func (s *Service) latestBlogSources(ctx context.Context, kbID int64, articleIDs []int64) (map[int64]*domain.WikiSource, error) {
	var rows []domain.WikiSource
	err := s.db.WithContext(ctx).
		Where("kb_id = ? AND source_type = ? AND source_ref_id IN ?", kbID, domain.WikiSourceTypeBlog, articleIDs).
		Order("id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	latest := make(map[int64]*domain.WikiSource, len(articleIDs))
	for i := range rows {
		if _, ok := latest[rows[i].SourceRefId]; ok {
			continue // 已按 id DESC 排序，首次出现即最新
		}
		latest[rows[i].SourceRefId] = &rows[i]
	}
	return latest, nil
}

// draftRefRow 只取草稿的 source_refs 原始 JSON，避免整页正文加载
type draftRefRow struct {
	SourceRefs *string `gorm:"column:source_refs"`
}

// draftCountsBySource 统计当前知识库内 status=draft 的页面按 sourceId 的出现次数。
// 草稿量级可控，全部取回后在 Go 内聚合；同一草稿重复引用同一 source 只计一次。
func (s *Service) draftCountsBySource(ctx context.Context, kbID int64, sourceIDs map[int64]struct{}) (map[int64]int, error) {
	counts := make(map[int64]int)
	if len(sourceIDs) == 0 {
		return counts, nil
	}

	var rows []draftRefRow
	err := s.db.WithContext(ctx).
		Model(&domain.WikiPage{}).
		Select("source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusDraft).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if row.SourceRefs == nil || *row.SourceRefs == "" || *row.SourceRefs == "null" {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*row.SourceRefs), &refs); err != nil {
			// 单条脏数据不应拖垮整页状态；跳过该草稿
			continue
		}
		seen := make(map[int64]struct{}, len(refs))
		for _, ref := range refs {
			if _, wanted := sourceIDs[ref.SourceId]; !wanted {
				continue
			}
			if _, dup := seen[ref.SourceId]; dup {
				continue
			}
			seen[ref.SourceId] = struct{}{}
			counts[ref.SourceId]++
		}
	}
	return counts, nil
}

// buildIngestStatus 按状态机推导单篇文章的 ingest 对象
func buildIngestStatus(a domain.BlogArticle, kbKey string, kbID int64, src *domain.WikiSource, draftCounts map[int64]int) *vo.BlogIngestStatusVO {
	eligible, reason := ingestEligibility(a)
	st := &vo.BlogIngestStatusVO{
		Eligible:  eligible,
		Reason:    reason,
		WikiKBKey: kbKey,
		WikiKBID:  kbID,
	}

	if src == nil {
		if eligible {
			st.State = IngestStateNotIngested
		} else {
			st.State = IngestStateNotEligible
		}
		return st
	}

	st.SourceID = src.Id
	st.SourceStatus = src.Status
	st.ErrorMsg = src.ErrorMsg

	switch src.Status {
	case domain.WikiSourceStatusPending, domain.WikiSourceStatusIngesting:
		st.State = IngestStateCompiling
	case domain.WikiSourceStatusFailed:
		st.State = IngestStateFailed
	case domain.WikiSourceStatusIngested:
		st.DraftCount = draftCounts[src.Id]
		st.ContentChanged = articleContentChanged(a.ContentMD, src.ContentHash)
		switch {
		case st.DraftCount > 0:
			st.State = IngestStatePendingReview
		case st.ContentChanged:
			st.State = IngestStateOutdated
		default:
			st.State = IngestStateStored
		}
	default:
		// 未知状态（理论上不存在）：按未汇入处理，至少保留可操作入口
		st.State = IngestStateNotIngested
	}
	return st
}

// articleContentChanged 用本页已加载的 content_md 与 source 的 sha256 比较，不额外查库
func articleContentChanged(contentMD, sourceHash string) bool {
	if sourceHash == "" {
		return true
	}
	sum := sha256.Sum256([]byte(contentMD))
	return hex.EncodeToString(sum[:]) != sourceHash
}
