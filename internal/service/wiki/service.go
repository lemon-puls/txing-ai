// Package wiki LLM Wiki 知识库 service 层（设计文档 docs/llmwiki_design.md）。
//
// 职责：源管理、异步 ingest 编排、草稿审核流、出入链与 index 维护、面试官问答、md 导出。
// DB 写入全部在本层完成；agent 引擎只通过 iface/wikiagent 契约产出结构化数据（D14）。
package wiki

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/config"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface/wikiagent"
	mytool "txing-ai/internal/tool"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/searchtext"
	wikibuiltin "txing-ai/internal/wiki/agent/builtin"
)

// 问答限流默认值（config wiki 段缺省时生效）
const (
	defaultRateLimitPerIPPerHour = 10
	defaultDailyQuota            = 200
	// askHistoryWindow 面试官多轮对话历史窗口
	askHistoryWindow = 10
	// ingestTimeout 单次 ingest 编译的最长耗时（大文档分片逐片调用 LLM，需放宽）
	ingestTimeout = 30 * time.Minute
	// maxStoredToolResultChars 持久化的单条工具结果最大字符数（对齐 ops）
	maxStoredToolResultChars = 4000
)

// Service 知识库服务（handler 按请求构造，DB/COS 来自 gin context，对齐 ops 范式）
type Service struct {
	db     *gorm.DB
	cos    *utils.COSClient
	engine wikiagent.Port
	qa     wikiagent.QAEngine
	// kbID 当前知识库作用域（0 = 不限定，仅供知识库列表等无库操作使用）
	kbID int64
}

// WithKB 返回绑定指定知识库的副本（共享 db/cos/engine，仅改变隔离范围）
func (s *Service) WithKB(kbID int64) *Service {
	if s == nil {
		return nil
	}
	clone := *s
	clone.kbID = kbID
	return &clone
}

// KBID 当前作用域知识库 ID
func (s *Service) KBID() int64 { return s.kbID }

// scoped 返回带知识库隔离条件的查询
func (s *Service) scoped(ctx context.Context) *gorm.DB {
	q := s.db.WithContext(ctx)
	if s.kbID > 0 {
		q = q.Where("kb_id = ?", s.kbID)
	}
	return q
}

// NewService 构造服务并按配置装配 agent 引擎
func NewService(db *gorm.DB, cos *utils.COSClient) (*Service, error) {
	engine, err := wikibuiltin.NewFromConfig(db, global.LoadConfig().WikiConfig)
	if err != nil {
		return nil, err
	}
	return &Service{db: db, cos: cos, engine: engine, qa: engine}, nil
}

// --- 源管理（Raw 层） ---

// CreateMDSource 新建 markdown 源（原文经预签名 PUT 上传 COS，只存 key）
func (s *Service) CreateMDSource(ctx context.Context, title, content string) (*domain.WikiSource, error) {
	if s.cos == nil {
		return nil, fmt.Errorf("COS 未配置，无法存储 markdown 原文")
	}
	sum := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(sum[:])

	key := fmt.Sprintf("wiki/raw/%s/%s.md", time.Now().Format("200601"), hash[:16])
	uploadURL, err := s.cos.GenerateUploadPresignedURL(key)
	if err != nil {
		return nil, fmt.Errorf("生成 COS 上传凭证失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, strings.NewReader(content))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/markdown; charset=utf-8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("上传原文到 COS 失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("上传原文到 COS 失败, status=%d", resp.StatusCode)
	}

	src := &domain.WikiSource{
		KBID:        s.kbID,
		Title:       title,
		SourceType:  domain.WikiSourceTypeMD,
		COSKey:      key,
		ContentHash: hash,
		Status:      domain.WikiSourceStatusPending,
	}
	if err := s.db.WithContext(ctx).Create(src).Error; err != nil {
		return nil, err
	}
	return src, nil
}

// CreateURLSource 新建网页 URL 源（ingest 时抓取正文）
func (s *Service) CreateURLSource(ctx context.Context, title, url string) (*domain.WikiSource, error) {
	src := &domain.WikiSource{
		KBID:       s.kbID,
		Title:      title,
		SourceType: domain.WikiSourceTypeURL,
		URL:        url,
		Status:     domain.WikiSourceStatusPending,
	}
	if err := s.db.WithContext(ctx).Create(src).Error; err != nil {
		return nil, err
	}
	return src, nil
}

// ListSources 分页列出源
func (s *Service) ListSources(ctx context.Context, page, pageSize int) ([]domain.WikiSource, int64, error) {
	var (
		list  []domain.WikiSource
		total int64
	)
	if err := s.scoped(ctx).Model(&domain.WikiSource{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := s.scoped(ctx).Order("update_time DESC").
		Scopes(config.Paginate(page, pageSize)).
		Find(&list).Error
	return list, total, err
}

// DeleteSource 删除源（软删；COS 原文保留作审计）
func (s *Service) DeleteSource(ctx context.Context, id int64) error {
	return s.scoped(ctx).Delete(&domain.WikiSource{}, id).Error
}

// --- Ingest 编排（异步） ---

// TriggerIngest 触发一次源的异步编译（ingesting → ingested/failed）
func (s *Service) TriggerIngest(sourceID int64) error {
	var src domain.WikiSource
	if err := s.scoped(context.Background()).First(&src, sourceID).Error; err != nil {
		return fmt.Errorf("源不存在: %w", err)
	}
	if src.Status == domain.WikiSourceStatusIngesting {
		return fmt.Errorf("该源正在编译中")
	}
	if src.Status == domain.WikiSourceStatusIngested {
		return fmt.Errorf("该源已完成编译，无需重复编译")
	}

	// 原子占位：只有 pending/failed 能进入 ingesting，防止并发重复触发
	res := s.scoped(context.Background()).Model(&domain.WikiSource{}).
		Where("id = ? AND status <> ?", src.Id, domain.WikiSourceStatusIngesting).
		Update("status", domain.WikiSourceStatusIngesting)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("该源正在编译中")
	}

	// 后台执行：不继承请求 ctx（handler 返回后 gin ctx 会被取消）
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("wiki ingest panic", zap.Int64("sourceId", src.Id), zap.Any("panic", r))
				s.markSourceFailed(src.Id, fmt.Sprintf("panic: %v", r))
			}
		}()
		s.WithKB(src.KBID).runIngest(src)
	}()
	return nil
}

// runIngest 同步执行一次编译（取正文 → 引擎编译 → 草稿落库）
func (s *Service) runIngest(src domain.WikiSource) {
	ctx, cancel := context.WithTimeout(context.Background(), ingestTimeout)
	defer cancel()

	fail := func(msg string, err error) {
		log.Error("wiki ingest failed", zap.Int64("sourceId", src.Id), zap.Error(err))
		s.markSourceFailed(src.Id, msg+": "+err.Error())
	}

	// 1. 取正文
	content, err := s.loadSourceContent(ctx, &src)
	if err != nil {
		fail("获取源内容失败", err)
		return
	}

	// URL 源的正文可能变化：刷新 hash
	if src.SourceType == domain.WikiSourceTypeURL {
		sum := sha256.Sum256([]byte(content))
		hash := hex.EncodeToString(sum[:])
		if hash != src.ContentHash {
			if uerr := s.scoped(ctx).Model(&domain.WikiSource{}).Where("id = ?", src.Id).
				Update("content_hash", hash).Error; uerr == nil {
				src.ContentHash = hash
			}
		}
	}

	// 2. 现有已发布页概览（引擎据此决定新建/更新）
	briefs, err := s.listPublishedBriefs(ctx)
	if err != nil {
		fail("查询已有页面失败", err)
		return
	}

	// 2.5 更新编译：该来源旧版本曾编译出的已发布页（全文）交给引擎做外科手术式修订。
	// 博客来源按文章历史 source 关联；首次汇入无旧来源，保持原行为。
	var prevAffected []wikiagent.PrunePageInput
	var prevSourceIDs []int64
	if src.SourceType == domain.WikiSourceTypeBlog {
		ids, perr := s.prevArticleSourceIDs(ctx, src.KBID, src.SourceRefId, src.Id)
		if perr != nil {
			log.Warn("查询历史来源失败，按首次编译处理", zap.Int64("sourceId", src.Id), zap.Error(perr))
		}
		prevSourceIDs = ids
		if len(ids) > 0 {
			pages, perr2 := s.publishedPagesBySourceIDs(ctx, src.KBID, ids)
			if perr2 != nil {
				log.Warn("查询上一版本受影响页失败，按首次编译处理", zap.Int64("sourceId", src.Id), zap.Error(perr2))
			}
			for _, p := range pages {
				prevAffected = append(prevAffected, wikiagent.PrunePageInput{Slug: p.Slug, Title: p.Title, Content: p.Content})
			}
		}
	}

	// 3. 引擎编译（D14：只产出结构化草稿）
	result, err := s.engine.Ingest(ctx, &wikiagent.IngestTask{
		TaskID:       src.Id,
		Title:        src.Title,
		Kind:         src.SourceType,
		URL:          src.URL,
		Content:      content,
		Existing:     briefs,
		PrevAffected: prevAffected,
	})
	if err != nil {
		fail("编译失败", err)
		return
	}
	if len(result.Drafts) == 0 && len(result.DroppedSlugs) == 0 {
		fail("编译未产出任何草稿", fmt.Errorf("empty drafts, notes: %s", result.Notes))
		return
	}

	// 4a. 更新编译的下线建议：受影响页的支撑内容已被新版本整体移除 → archived
	//     （与删除联动同款安全围栏：仅限本次 affected 范围 + 本文章来源独占的页）
	droppedSlugs := s.archiveIngestDrops(ctx, &src, prevSourceIDs, prevAffected, result.DroppedSlugs)

	// 4. 草稿落库（service 层持有全部写权限）
	//    同一 slug 的草稿按 upsert 处理，避免重复编译产生重复草稿
	now := time.Now()
	seenSlugs := make(map[string]bool)
	var touchedDraftIDs []int64 // 本次编译落库/更新的草稿（编译期间文章可能被删，需可整体丢弃）
	for _, d := range result.Drafts {
		if d.Slug == "" || seenSlugs[d.Slug] || droppedSlugs[d.Slug] {
			continue
		}
		seenSlugs[d.Slug] = true

		// 目标页解析（更新语义）：先已发布，其次 archived（曾被来源联动下线，确认时复活）。
		// 同时继承目标页既有溯源——确认草稿会整体覆盖 published.SourceRefs，
		// 不继承就会丢失其他文章的来源记录。
		var targetID int64
		var targetRefs []domain.WikiSourceRef
		targetSlug := d.TargetSlug
		if targetSlug == "" {
			targetSlug = d.Slug // slug 相同即按更新处理（ConfirmDraft 也按 slug 匹配）
		}
		if targetSlug != "" {
			var target domain.WikiPage
			err := s.scoped(ctx).Where("slug = ? AND status = ?", targetSlug, domain.WikiPageStatusPublished).
				First(&target).Error
			if err != nil {
				err = s.scoped(ctx).Where("slug = ? AND status = ?", targetSlug, domain.WikiPageStatusArchived).
					Order("id DESC").First(&target).Error
			}
			if err == nil {
				targetID = target.Id
				targetRefs = target.SourceRefs
			}
		}

		var existing domain.WikiPage
		err := s.scoped(ctx).Where("slug = ? AND status = ?", d.Slug, domain.WikiPageStatusDraft).
			First(&existing).Error
		if err == nil {
			existing.Title = d.Title
			existing.PageType = normalizePageType(d.PageType)
			existing.Aliases = d.Aliases
			existing.Summary = d.Summary
			existing.Content = d.Content
			existing.SourceRefs = mergeRefsUnion(mergeSourceRefs(existing.SourceRefs, src.Id, d.Changes), targetRefs)
			if targetID > 0 {
				existing.TargetPageId = targetID
			}
			if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
				fail("草稿更新失败", err)
				return
			}
			touchedDraftIDs = append(touchedDraftIDs, existing.Id)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			fail("查询已有草稿失败", err)
			return
		}

		page := &domain.WikiPage{
			KBID:         s.kbID,
			Slug:         d.Slug,
			Title:        d.Title,
			PageType:     normalizePageType(d.PageType),
			Aliases:      d.Aliases,
			Summary:      d.Summary,
			Content:      d.Content,
			Status:       domain.WikiPageStatusDraft,
			Version:      1,
			SourceRefs:   mergeRefsUnion([]domain.WikiSourceRef{{SourceId: src.Id, Note: d.Changes}}, targetRefs),
			TargetPageId: targetID,
		}
		if err := s.db.WithContext(ctx).Create(page).Error; err != nil {
			fail("草稿落库失败", err)
			return
		}
		touchedDraftIDs = append(touchedDraftIDs, page.Id)
	}

	if err := s.scoped(ctx).Model(&domain.WikiSource{}).Where("id = ?", src.Id).
		Updates(map[string]interface{}{
			"status":      domain.WikiSourceStatusIngested,
			"error_msg":   "",
			"ingested_at": now,
		}).Error; err != nil {
		log.Error("wiki ingest 状态更新失败", zap.Int64("sourceId", src.Id), zap.Error(err))
	}

	// 孤儿草稿防护：编译期间（LLM 可能持续数十秒）文章被删除时，删除联动只清理了删除时刻
	// 已存在的草稿；本次编译刚落库的草稿指向已无主体的来源，确认后会「复活」出无源页面，
	// 这里整体丢弃。文章已恢复（取消删除）则保留。
	if src.SourceType == domain.WikiSourceTypeBlog && len(touchedDraftIDs) > 0 {
		var cnt int64
		if err := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
			Where("id = ?", src.SourceRefId).Count(&cnt).Error; err == nil && cnt == 0 {
			if err := s.db.WithContext(ctx).Delete(&domain.WikiPage{}, touchedDraftIDs).Error; err != nil {
				log.Warn("丢弃孤儿编译草稿失败", zap.Int64("sourceId", src.Id), zap.Error(err))
			} else {
				log.Warn("[wiki-ingest] 文章在编译期间被删除，已丢弃本次编译草稿",
					zap.Int64("sourceId", src.Id), zap.Int("drafts", len(touchedDraftIDs)))
			}
		}
	}

	if len(droppedSlugs) > 0 {
		s.refreshIndexQuiet(ctx)
	}
	log.Info("wiki ingest 完成", zap.Int64("sourceId", src.Id), zap.Int("drafts", len(result.Drafts)),
		zap.Strings("dropped", result.DroppedSlugs),
		zap.String("notes", result.Notes))
}

// loadSourceContent 按类型取源正文：md 经预签名 URL 从 COS 拉回；url 走网页抓取
func (s *Service) loadSourceContent(ctx context.Context, src *domain.WikiSource) (string, error) {
	switch src.SourceType {
	case domain.WikiSourceTypeMD:
		if s.cos == nil || src.COSKey == "" {
			return "", fmt.Errorf("COS 未配置或源缺少 cos_key")
		}
		downloadURL, err := s.cos.GenerateDownloadPresignedURL(src.COSKey)
		if err != nil {
			return "", err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
		if err != nil {
			return "", err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("下载原文失败, status=%d", resp.StatusCode)
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		if err != nil {
			return "", err
		}
		return string(b), nil
	case domain.WikiSourceTypeBlog:
		var article domain.BlogArticle
		if err := s.db.WithContext(ctx).
			Where("id = ? AND status = ? AND visibility = ?", src.SourceRefId,
				domain.BlogStatusPublished, domain.BlogVisibilityPublic).
			First(&article).Error; err != nil {
			return "", fmt.Errorf("博客文章不存在或不可汇入: %w", err)
		}
		return article.ContentMD, nil
	case domain.WikiSourceTypeURL:
		resp, err := mytool.ScrapeWebPage(ctx, &mytool.WebScrapingRequest{
			URL:           src.URL,
			MaxTextLength: 24000,
		})
		if err != nil {
			if resp.Content != "" { // 抓取器部分成功时仍返回已得内容
				return resp.Content, nil
			}
			return "", err
		}
		if resp.Truncated {
			log.Warn("wiki URL 源正文被截断", zap.Int64("sourceId", src.Id), zap.String("url", src.URL))
		}
		return resp.Content, nil
	default:
		return "", fmt.Errorf("未知来源类型: %s", src.SourceType)
	}
}

func (s *Service) markSourceFailed(id int64, msg string) {
	s.db.Model(&domain.WikiSource{}).Where("id = ? AND kb_id = ?", id, s.kbID).
		Updates(map[string]interface{}{
			"status":    domain.WikiSourceStatusFailed,
			"error_msg": truncateStr(msg, 1000),
		})
}

// listPublishedBriefs 已发布页概览（引擎上下文用）
func (s *Service) listPublishedBriefs(ctx context.Context) ([]wikiagent.PageBrief, error) {
	var pages []domain.WikiPage
	err := s.scoped(ctx).
		Where("status = ?", domain.WikiPageStatusPublished).
		Order("update_time DESC").Limit(200).Find(&pages).Error
	if err != nil {
		return nil, err
	}
	briefs := make([]wikiagent.PageBrief, 0, len(pages))
	for _, p := range pages {
		briefs = append(briefs, wikiagent.PageBrief{
			Slug: p.Slug, Title: p.Title, PageType: p.PageType,
			Summary: p.Summary, Aliases: p.Aliases, Version: p.Version,
		})
	}
	return briefs, nil
}

// --- 草稿审核流 ---

// applyPageFilters 列表通用过滤：keyword 模糊匹配标题/slug/摘要/正文，pageType 精确匹配类型。
// 关键词统一转义 LIKE 通配符，避免 `%`、`_` 被当成模式；正文也参与匹配，
// 否则只在正文出现的概念（如具体命令、类名）搜不到。
func applyPageFilters(q *gorm.DB, keyword, pageType string) *gorm.DB {
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		like := "%" + searchtext.EscapeLike(keyword) + "%"
		q = q.Where("(title LIKE ? OR slug LIKE ? OR summary LIKE ? OR content LIKE ?)", like, like, like, like)
	}
	if pageType != "" {
		q = q.Where("page_type = ?", pageType)
	}
	return q
}

// ListDrafts 分页列出草稿（keyword 匹配标题/slug/摘要，pageType 过滤页面类型，
// sourceID>0 时只看 source_refs 包含该来源的草稿）。
// source_refs 为 MySQL JSON 列，用 JSON_CONTAINS 在 SQL 层过滤；SQL 报错直接向上返回，避免筛选静默失效。
func (s *Service) ListDrafts(ctx context.Context, page, pageSize int, keyword, pageType string, sourceID int64) ([]domain.WikiPage, int64, error) {
	var (
		list  []domain.WikiPage
		total int64
	)
	q := s.scoped(ctx).Model(&domain.WikiPage{}).Where("status = ?", domain.WikiPageStatusDraft)
	q = applyPageFilters(q, keyword, pageType)
	if sourceID > 0 {
		q = q.Where("JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))", sourceID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("update_time DESC").
		Scopes(config.Paginate(page, pageSize)).
		Find(&list).Error
	return list, total, err
}

// UpdateDraft 编辑草稿（审核人可直接改稿）
func (s *Service) UpdateDraft(ctx context.Context, id int64, req *dto.WikiUpdateDraftReq) error {
	var draft domain.WikiPage
	if err := s.scoped(ctx).Where("id = ? AND status = ?", id, domain.WikiPageStatusDraft).First(&draft).Error; err != nil {
		return fmt.Errorf("草稿不存在")
	}
	updates := map[string]interface{}{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.PageType != nil {
		updates["page_type"] = normalizePageType(*req.PageType)
	}
	if req.Aliases != nil {
		// json 列经 map 更新时需手动序列化（serializer 只作用于 struct 字段）
		if b, err := json.Marshal(req.Aliases); err == nil {
			updates["aliases"] = string(b)
		}
	}
	if req.Summary != nil {
		updates["summary"] = *req.Summary
	}
	if req.Content != nil {
		updates["content"] = *req.Content
	}
	if len(updates) == 0 {
		return nil
	}
	return s.db.Model(&draft).Updates(updates).Error
}

// ConfirmDraft 确认草稿：按 slug upsert 到已发布（同 slug 即更新，version+1），重建出入链与 index。
// 同 slug 只存在已下线（archived）页时复活该行而不是新建——避免库里出现两条同 slug 记录
// （旧 archived 行会干扰恢复补偿的「已有已发布行」判断，且页面 id 变化会断开引用）。
func (s *Service) ConfirmDraft(ctx context.Context, id int64) error {
	if err := s.confirmDraftCore(ctx, id); err != nil {
		return err
	}
	return s.RefreshIndex(ctx)
}

// confirmDraftCore 确认单篇草稿但不刷新 index（供批量确认最后统一刷新，避免 N 次全量重建）
func (s *Service) confirmDraftCore(ctx context.Context, id int64) error {
	var draft domain.WikiPage
	if err := s.scoped(ctx).Where("id = ? AND status = ?", id, domain.WikiPageStatusDraft).First(&draft).Error; err != nil {
		return fmt.Errorf("草稿不存在")
	}

	var target domain.WikiPage
	mergeIntoExisting := false
	revive := false
	if err := s.scoped(ctx).Where("slug = ? AND status = ?", draft.Slug, domain.WikiPageStatusPublished).
		First(&target).Error; err == nil {
		mergeIntoExisting = true
	} else if err := s.scoped(ctx).Where("slug = ? AND status = ?", draft.Slug, domain.WikiPageStatusArchived).
		Order("id DESC").First(&target).Error; err == nil {
		mergeIntoExisting = true
		revive = true
	}

	if mergeIntoExisting {
		target.Title = draft.Title
		target.PageType = normalizePageType(draft.PageType)
		target.Aliases = draft.Aliases
		target.Summary = draft.Summary
		target.Content = draft.Content
		target.SourceRefs = draft.SourceRefs
		target.Version++
		if revive {
			target.Status = domain.WikiPageStatusPublished
			target.ArchiveReason = ""
		}
	} else {
		draft.Status = domain.WikiPageStatusPublished
		target = draft
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&target).Error; err != nil {
			return err
		}
		if mergeIntoExisting {
			if err := tx.Delete(&draft).Error; err != nil { // 更新语义：草稿已合并，删除
				return err
			}
		}
		return rebuildLinks(tx, &target)
	})
}

// ConfirmDraftsBySources 仅确认与指定 sourceId 关联的草稿，所有草稿处理完后只刷新一次 index。
// 返回确认的草稿数量；用于“批量发布并汇入”等大 batch 场景，避免逐篇重建 index 造成长耗时。
func (s *Service) ConfirmDraftsBySources(ctx context.Context, sourceIDs []int64) (int, error) {
	if len(sourceIDs) == 0 {
		return 0, nil
	}
	sourceSet := make(map[int64]struct{}, len(sourceIDs))
	for _, id := range sourceIDs {
		sourceSet[id] = struct{}{}
	}
	var drafts []domain.WikiPage
	if err := s.scoped(ctx).Where("status = ?", domain.WikiPageStatusDraft).Find(&drafts).Error; err != nil {
		return 0, err
	}
	ids := make([]int64, 0, len(drafts))
	for i := range drafts {
		for _, ref := range drafts[i].SourceRefs {
			if _, ok := sourceSet[ref.SourceId]; ok {
				ids = append(ids, drafts[i].Id)
				break
			}
		}
	}
	confirmed := 0
	for _, id := range ids {
		if err := s.confirmDraftCore(ctx, id); err != nil {
			return confirmed, err
		}
		confirmed++
	}
	if confirmed > 0 {
		if err := s.RefreshIndex(ctx); err != nil {
			return confirmed, err
		}
	}
	return confirmed, nil
}

// ConfirmAllDrafts 全部确认（逐条执行，最后统一刷新一次 index）
func (s *Service) ConfirmAllDrafts(ctx context.Context) (int, error) {
	var ids []int64
	if err := s.scoped(ctx).Model(&domain.WikiPage{}).
		Where("status = ?", domain.WikiPageStatusDraft).
		Order("update_time ASC").Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	confirmed := 0
	for _, id := range ids {
		if err := s.confirmDraftCore(ctx, id); err != nil {
			return confirmed, err
		}
		confirmed++
	}
	if confirmed > 0 {
		if err := s.RefreshIndex(ctx); err != nil {
			return confirmed, err
		}
	}
	return confirmed, nil
}

// DeleteDraft 丢弃草稿（软删）
func (s *Service) DeleteDraft(ctx context.Context, id int64) error {
	res := s.scoped(ctx).Where("id = ? AND status = ?", id, domain.WikiPageStatusDraft).
		Delete(&domain.WikiPage{})
	if res.RowsAffected == 0 {
		return fmt.Errorf("草稿不存在")
	}
	return res.Error
}

// rebuildLinks 重建某页的出入链记录（[[slug|text]] 解析，悬空允许——lint 检测用）
func rebuildLinks(tx *gorm.DB, page *domain.WikiPage) error {
	if err := tx.Where("from_page_id = ?", page.Id).Delete(&domain.WikiLink{}).Error; err != nil {
		return err
	}
	links := domain.ParseWikiLinks(page.Content)
	if len(links) == 0 {
		return nil
	}
	rows := make([]domain.WikiLink, 0, len(links))
	for _, l := range links {
		rows = append(rows, domain.WikiLink{KBID: page.KBID, FromPageId: page.Id, ToSlug: l.Slug, AnchorText: l.Text})
	}
	return tx.Create(&rows).Error
}

// --- 已发布页管理 ---

// ListPublished 分页列出已发布页（keyword 匹配标题/slug/摘要，pageType 过滤页面类型）
func (s *Service) ListPublished(ctx context.Context, page, pageSize int, keyword, pageType string) ([]domain.WikiPage, int64, error) {
	var (
		list  []domain.WikiPage
		total int64
	)
	q := s.scoped(ctx).Model(&domain.WikiPage{}).Where("status = ?", domain.WikiPageStatusPublished)
	q = applyPageFilters(q, keyword, pageType)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("update_time DESC").
		Scopes(config.Paginate(page, pageSize)).
		Find(&list).Error
	return list, total, err
}

// PublishedPageBrief 公开知识库列表项（不返回正文，控制响应体积）
type PublishedPageBrief struct {
	Id         int64     `json:"id"`
	Slug       string    `json:"slug"`
	Title      string    `json:"title"`
	PageType   string    `json:"pageType"`
	Summary    string    `json:"summary"`
	Version    int       `json:"version"`
	UpdateTime time.Time `json:"updateTime"`
}

// PublicListPublished 公开分页列出已发布知识页
func (s *Service) PublicListPublished(ctx context.Context, pageNum, pageSize int, keyword, pageType string) ([]PublishedPageBrief, int64, error) {
	var (
		list  []PublishedPageBrief
		total int64
	)
	q := s.scoped(ctx).Model(&domain.WikiPage{}).Where("status = ?", domain.WikiPageStatusPublished)
	q = applyPageFilters(q, keyword, pageType)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	finder := q.Select("id, slug, title, page_type, summary, version, update_time")
	// 标题命中优先，其余按更新时间；Count 之后再排序，避免 ORDER BY 混进计数查询
	if kw := strings.TrimSpace(keyword); kw != "" {
		finder = finder.Order(clause.Expr{
			SQL:  "CASE WHEN title LIKE ? THEN 0 ELSE 1 END",
			Vars: []interface{}{"%" + searchtext.EscapeLike(kw) + "%"},
		})
	}
	err := finder.Order("update_time DESC").
		Scopes(config.Paginate(pageNum, pageSize)).
		Scan(&list).Error
	return list, total, err
}

// GetPublishedBySlug 公开读取已发布知识页
func (s *Service) GetPublishedBySlug(ctx context.Context, slug string) (*domain.WikiPage, error) {
	var page domain.WikiPage
	err := s.scoped(ctx).
		Where("slug = ? AND status = ?", slug, domain.WikiPageStatusPublished).
		First(&page).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("页面不存在")
		}
		return nil, err
	}
	return &page, nil
}

// GetPublished 取单个已发布页
func (s *Service) GetPublished(ctx context.Context, id int64) (*domain.WikiPage, error) {
	var page domain.WikiPage
	if err := s.scoped(ctx).Where("id = ? AND status = ?", id, domain.WikiPageStatusPublished).First(&page).Error; err != nil {
		return nil, fmt.Errorf("页面不存在")
	}
	return &page, nil
}

// UpdatePublished 管理员直接编辑已发布页（version+1，重建链与 index）
func (s *Service) UpdatePublished(ctx context.Context, id int64, req *dto.WikiUpdateDraftReq) error {
	var page domain.WikiPage
	if err := s.scoped(ctx).Where("id = ? AND status = ?", id, domain.WikiPageStatusPublished).First(&page).Error; err != nil {
		return fmt.Errorf("页面不存在")
	}
	if req.Title != nil {
		page.Title = *req.Title
	}
	if req.PageType != nil {
		page.PageType = normalizePageType(*req.PageType)
	}
	if req.Aliases != nil {
		page.Aliases = req.Aliases
	}
	if req.Summary != nil {
		page.Summary = *req.Summary
	}
	if req.Content != nil {
		page.Content = *req.Content
	}
	page.Version++
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&page).Error; err != nil {
			return err
		}
		return rebuildLinks(tx, &page)
	}); err != nil {
		return err
	}
	return s.RefreshIndex(ctx)
}

// OfflinePage 下线已发布页（人工下线：清空自动下线标记，不参与来源恢复补偿）
func (s *Service) OfflinePage(ctx context.Context, id int64) error {
	res := s.scoped(ctx).Model(&domain.WikiPage{}).
		Where("id = ? AND status = ?", id, domain.WikiPageStatusPublished).
		Updates(map[string]interface{}{
			"status":         domain.WikiPageStatusArchived,
			"archive_reason": "",
		})
	if res.RowsAffected == 0 {
		return fmt.Errorf("页面不存在或已下线")
	}
	if res.Error != nil {
		return res.Error
	}
	return s.RefreshIndex(ctx)
}

// --- Index 渲染（WeKnora ② 范式） ---

// RefreshIndex 渲染已发布页 index 并写入 wiki_kv 缓存
func (s *Service) RefreshIndex(ctx context.Context) error {
	index, err := s.RenderIndex(ctx)
	if err != nil {
		return err
	}
	var kv domain.WikiKV
	err = s.scoped(ctx).Where("`key` = ?", domain.WikiKVKeyIndexCache).First(&kv).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return s.scoped(ctx).Create(&domain.WikiKV{KBID: s.kbID, Key: domain.WikiKVKeyIndexCache, Value: index}).Error
		}
		return err
	}
	kv.Value = index
	return s.db.WithContext(ctx).Save(&kv).Error
}

// RenderIndex 按类型分组渲染 index（路由目录，非证据）
func (s *Service) RenderIndex(ctx context.Context) (string, error) {
	var pages []domain.WikiPage
	err := s.scoped(ctx).
		Where("status = ?", domain.WikiPageStatusPublished).
		Order("page_type ASC, title ASC").Find(&pages).Error
	if err != nil {
		return "", err
	}
	if len(pages) == 0 {
		return "(the knowledge base is currently empty)", nil
	}
	var b strings.Builder
	lastType := ""
	for _, p := range pages {
		if p.PageType != lastType {
			b.WriteString("\n### " + p.PageType + "\n")
			lastType = p.PageType
		}
		b.WriteString(fmt.Sprintf("- [[%s|%s]]", p.Slug, p.Title))
		if p.Summary != "" {
			b.WriteString(" — " + p.Summary)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n(Use wiki_search_pages when the topic is not obviously covered above.)\n")
	return b.String(), nil
}

// GetIndexForQA 问答用 index：优先 wiki_kv 缓存，缺失时即时渲染
func (s *Service) GetIndexForQA(ctx context.Context) string {
	var kv domain.WikiKV
	if err := s.scoped(ctx).Where("`key` = ?", domain.WikiKVKeyIndexCache).First(&kv).Error; err == nil && kv.Value != "" {
		return kv.Value
	}
	index, err := s.RenderIndex(ctx)
	if err != nil {
		log.Error("wiki index 渲染失败", zap.Error(err))
		return "(the knowledge base is currently empty)"
	}
	return index
}

// --- 面试官问答 ---

// AskEnabled 功能总开关
func AskEnabled() bool {
	cfg := global.LoadConfig().WikiConfig
	return cfg != nil && cfg.Enabled
}

// CheckAskLimit 问答限流：单 IP 每小时 + 全站每日（IP 只作计数，不落明文）
func CheckAskLimit(ctx context.Context, rdb *redis.Client, ip string) error {
	if rdb == nil {
		return nil // redis 不可用时放行（可用性优先，防刷靠部署层）
	}
	perIP := defaultRateLimitPerIPPerHour
	quota := defaultDailyQuota
	if cfg := global.LoadConfig().WikiConfig; cfg != nil {
		if cfg.RateLimitPerIPPerHour > 0 {
			perIP = cfg.RateLimitPerIPPerHour
		}
		if cfg.DailyQuota > 0 {
			quota = cfg.DailyQuota
		}
	}

	// 全站日配额
	dayKey := fmt.Sprintf("wiki:ask:quota:%s", time.Now().Format("20060102"))
	count, err := rdb.Incr(ctx, dayKey).Result()
	if err != nil {
		log.Error("wiki ask 日配额计数失败", zap.Error(err))
	} else {
		if count == 1 {
			rdb.Expire(ctx, dayKey, 25*time.Hour)
		}
		if count > int64(quota) {
			return fmt.Errorf("今日提问额度已用完，请明天再来")
		}
	}

	// 单 IP 小时限流
	ipKey := fmt.Sprintf("wiki:ask:ip:%s:%s", ip, time.Now().Format("2006010215"))
	ipCount, err := rdb.Incr(ctx, ipKey).Result()
	if err != nil {
		log.Error("wiki ask IP 计数失败", zap.Error(err))
		return nil
	}
	if ipCount == 1 {
		rdb.Expire(ctx, ipKey, time.Hour)
	}
	if ipCount > int64(perIP) {
		return fmt.Errorf("提问太频繁，请稍后再试")
	}
	return nil
}

// Ask 面试官问答（SSE）：index 注入 + 引擎流式回答 + 完整问答对落库（D10）
func (s *Service) Ask(ctx context.Context, req *dto.WikiAskReq, ip string, onChunk func(chunk *global.Chunk) error) error {
	// 历史窗口（从最新往前截断）
	history := req.History
	if len(history) > askHistoryWindow {
		history = history[len(history)-askHistoryWindow:]
	}

	// IP 哈希（不留明文，D10）
	ipSum := sha256.Sum256([]byte("wiki-ask:" + ip))
	ipHash := hex.EncodeToString(ipSum[:8])

	qaLog := &domain.WikiQALog{
		KBID:      s.kbID,
		SessionId: req.SessionId,
		Question:  req.Question,
		IpHash:    ipHash,
		Status:    "running",
	}
	if err := s.db.Create(qaLog).Error; err != nil {
		log.Error("wiki qa log 创建失败", zap.Error(err))
	}

	start := time.Now()
	traces := make([]domain.WikiToolTrace, 0, 4)
	wrapped := func(chunk *global.Chunk) error {
		if chunk.ToolCallId != "" && chunk.ToolStatus != "running" {
			result := chunk.ToolResult
			if len([]rune(result)) > maxStoredToolResultChars {
				result = truncateStr(result, maxStoredToolResultChars) + "…（已截断）"
			}
			traces = append(traces, domain.WikiToolTrace{
				Id: chunk.ToolCallId, Name: chunk.ToolName,
				Params: chunk.ToolParams, Result: result,
				Status: chunk.ToolStatus,
			})
		}
		if onChunk != nil {
			return onChunk(chunk)
		}
		return nil
	}

	answer, err := s.qa.Answer(ctx, &wikiagent.QARequest{
		Question: req.Question,
		History:  history,
		Index:    s.GetIndexForQA(ctx),
		KBID:     s.kbID,
	}, wrapped)

	// 问答留存（失败也记录，便于发现恶意使用与模型问题）
	updates := map[string]interface{}{
		"duration_ms": time.Since(start).Milliseconds(),
	}
	if b, tErr := json.Marshal(traces); tErr == nil {
		updates["tool_traces"] = string(b)
	}
	if err != nil {
		updates["status"] = "failed"
		updates["error_msg"] = truncateStr(err.Error(), 1000)
	} else {
		updates["status"] = "completed"
		updates["answer_md"] = answer
	}
	if uerr := s.db.Model(&domain.WikiQALog{}).Where("id = ? AND kb_id = ?", qaLog.Id, s.kbID).Updates(updates).Error; uerr != nil {
		log.Error("wiki qa log 更新失败", zap.Int64("id", qaLog.Id), zap.Error(uerr))
	}
	return err
}

// --- 导出（md 资产退出保险） ---

// ExportAll 打包全部已发布页为 md 压缩包（含 index.md，Obsidian 可直接打开）
func (s *Service) ExportAll(ctx context.Context) ([]byte, string, error) {
	var pages []domain.WikiPage
	if err := s.scoped(ctx).
		Where("status = ?", domain.WikiPageStatusPublished).
		Order("page_type ASC, title ASC").Find(&pages).Error; err != nil {
		return nil, "", err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// index.md
	if idx, err := s.RenderIndex(ctx); err == nil {
		if w, err := zw.Create("index.md"); err == nil {
			_, _ = w.Write([]byte("# Wiki Index\n" + idx))
		}
	}
	for _, p := range pages {
		w, err := zw.Create(p.Slug + ".md")
		if err != nil {
			continue
		}
		header := fmt.Sprintf("---\ntitle: %s\ntype: %s\nslug: %s\nversion: %d\n---\n\n",
			p.Title, p.PageType, p.Slug, p.Version)
		_, _ = w.Write([]byte(header + p.Content))
	}
	if err := zw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), fmt.Sprintf("wiki-export-%s.zip", time.Now().Format("20060102")), nil
}

// --- 小工具 ---

// normalizePageType 页面类型归一（默认 concept）
func normalizePageType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	if t == "" {
		return "concept"
	}
	return t
}

// mergeSourceRefs 合并来源溯源（同源更新 note，不同源追加）
func mergeSourceRefs(refs []domain.WikiSourceRef, sourceID int64, note string) []domain.WikiSourceRef {
	for i := range refs {
		if refs[i].SourceId == sourceID {
			refs[i].Note = note
			return refs
		}
	}
	return append(refs, domain.WikiSourceRef{SourceId: sourceID, Note: note})
}

// mergeRefsUnion 按 sourceId 取并集：base 顺序优先，extra 中不存在的来源追加。
// 用途：更新编译的草稿必须继承目标页既有溯源，否则确认时会覆盖丢失其他文章的来源
// （导致自动溯源展示断层、删除联动漏判）。base 内部重复也会去重。
func mergeRefsUnion(base, extra []domain.WikiSourceRef) []domain.WikiSourceRef {
	if len(base) == 0 && len(extra) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(base)+len(extra))
	out := make([]domain.WikiSourceRef, 0, len(base)+len(extra))
	for _, r := range base {
		if _, dup := seen[r.SourceId]; dup {
			continue
		}
		seen[r.SourceId] = struct{}{}
		out = append(out, r)
	}
	for _, r := range extra {
		if _, dup := seen[r.SourceId]; dup {
			continue
		}
		seen[r.SourceId] = struct{}{}
		out = append(out, r)
	}
	return out
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
