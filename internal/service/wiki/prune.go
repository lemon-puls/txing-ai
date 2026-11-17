package wiki

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface/wikiagent"
)

// 来源移除联动（博客文章删除 → 知识库修剪）
//
// 文章软删后其编译来源（wiki_sources, source_type=blog）失去意义，联动分两类：
//  1. 唯一来源是该文章的已发布页 → 直接下线（archived），避免「无源之水」继续公开
//  2. 多来源页 → AI 修剪：移除该文章单独贡献的内容，产出修订草稿走既有审核流
//     （确认后 published.SourceRefs 自动移除该来源；AI 产物不直接上线，与 ingest 同闸门）
//
// 契约遵循 D14：引擎只返回草稿/下线建议，DB 写入全部在本层。

// pruneTimeout 修剪任务超时（含 LLM 多轮工具调用）
const pruneTimeout = 30 * time.Minute

// HandleArticleDeleted 博客文章软删后的知识库联动入口。
// 同步完成来源/受影响页分类（失败向上返回，供删除方记日志），AI 修剪在后台执行。
// 另会清理仅由该文章支撑的待审草稿（删除是永久的，草稿确认后会复活出无源页面）。
func (s *Service) HandleArticleDeleted(ctx context.Context, articleID int64) error {
	return s.handleArticleGone(ctx, articleID, true)
}

// HandleArticleWithdrawn 博客文章下线/转私密后的联动：与删除相同的来源移除处理
// （唯一来源页下线、多来源页 AI 修剪），但不清理待审草稿（下线可逆，文章可能回来）。
func (s *Service) HandleArticleWithdrawn(ctx context.Context, articleID int64) error {
	return s.handleArticleGone(ctx, articleID, false)
}

func (s *Service) handleArticleGone(ctx context.Context, articleID int64, cleanupDrafts bool) error {
	kbID, err := ResolveKBID(ctx, s.db, BlogKBKey())
	if err != nil {
		return fmt.Errorf("解析博客知识库失败: %w", err)
	}
	// 该文章的全部有效来源（历史重复汇入会产生多条，全部纳入移除集合）
	var sources []domain.WikiSource
	if err := s.db.WithContext(ctx).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, articleID).
		Find(&sources).Error; err != nil {
		return err
	}
	if len(sources) == 0 {
		return nil // 文章从未汇入过，无联动
	}
	sourceIDSet := make(map[int64]struct{}, len(sources))
	sourceIDs := make([]int64, 0, len(sources))
	for _, src := range sources {
		sourceIDSet[src.Id] = struct{}{}
		sourceIDs = append(sourceIDs, src.Id)
	}

	// 受影响已发布页：source_refs 含任一来源（原始 JSON 取回 + Go 内过滤，
	// 避免多条件 JSON_CONTAINS 拼 OR；不嵌模型结构体，防同列双字段扫描冲突）
	var rows []struct {
		Id         int64
		Slug       string
		Title      string
		Content    string
		SourceRefs *string `gorm:"column:source_refs"`
	}
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiPage{}).
		Select("id, slug, title, content, source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusPublished).
		Scan(&rows).Error; err != nil {
		return err
	}

	job := &pruneJob{articleID: articleID, kbID: kbID, sourceIDs: sourceIDs}
	for _, row := range rows {
		if row.SourceRefs == nil || *row.SourceRefs == "" || *row.SourceRefs == "null" {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*row.SourceRefs), &refs); err != nil {
			log.Warn("[wiki-prune] 页面 source_refs 解析失败，跳过", zap.String("slug", row.Slug))
			continue
		}
		if len(refs) == 0 {
			continue
		}
		// 只处理「至少引用了被删文章一个来源」的页面。其余页面与本次删除毫无关系，
		// 绝不能因「剩余引用非空」而混进修剪任务——否则引擎面对不相关页面可能误判并下线它们。
		hitCount := 0
		remaining := make([]domain.WikiSourceRef, 0, len(refs))
		for _, ref := range refs {
			if _, isHit := sourceIDSet[ref.SourceId]; isHit {
				hitCount++
				continue
			}
			remaining = append(remaining, ref)
		}
		if hitCount == 0 {
			continue
		}
		if len(remaining) == 0 {
			job.dropSlugs = append(job.dropSlugs, row.Slug)
		} else {
			job.pages = append(job.pages, prunePage{
				Slug: row.Slug, Title: row.Title, Content: row.Content, pruneRefs: remaining,
			})
		}
	}
	// 草稿清理与「有无已发布页受影响」无关：文章刚汇入、草稿尚未确认就被删的场景下
	// job.pages/dropSlugs 都是空的，但草稿必须清理，否则确认后会复活出无源页面。
	if cleanupDrafts {
		s.removeStaleArticleDrafts(ctx, kbID, sourceIDSet)
	}
	if len(job.pages) == 0 && len(job.dropSlugs) == 0 {
		return nil
	}
	go s.runPrune(job)
	return nil
}

// removeStaleArticleDrafts 软删除 source_refs 全部命中被删文章来源的待审草稿
func (s *Service) removeStaleArticleDrafts(ctx context.Context, kbID int64, sourceIDSet map[int64]struct{}) {
	var rows []struct {
		Id         int64
		Slug       string
		SourceRefs *string `gorm:"column:source_refs"`
	}
	if err := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
		Select("id, slug, source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusDraft).
		Scan(&rows).Error; err != nil {
		log.Warn("[wiki-prune] 查询待清理草稿失败", zap.Error(err))
		return
	}
	ids := make([]int64, 0, 4)
	for _, r := range rows {
		if r.SourceRefs == nil || *r.SourceRefs == "" || *r.SourceRefs == "null" {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*r.SourceRefs), &refs); err != nil || len(refs) == 0 {
			continue
		}
		pure := true
		for _, ref := range refs {
			if _, own := sourceIDSet[ref.SourceId]; !own {
				pure = false
				break
			}
		}
		if pure {
			ids = append(ids, r.Id)
		}
	}
	if len(ids) == 0 {
		return
	}
	if err := s.db.WithContext(ctx).Delete(&domain.WikiPage{}, ids).Error; err != nil {
		log.Warn("[wiki-prune] 清理失效草稿失败", zap.Error(err))
		return
	}
	log.Info("[wiki-prune] 已清理仅由被删文章支撑的待审草稿", zap.Int("count", len(ids)))
}

// prunePage 修剪任务里的多来源页（pruneRefs = 移除被删来源后的剩余引用，随草稿落库）
type prunePage struct {
	Slug      string
	Title     string
	Content   string
	pruneRefs []domain.WikiSourceRef
}

// pruneJob 一次文章删除联动的完整工作集
type pruneJob struct {
	articleID int64
	kbID      int64
	sourceIDs []int64
	pages     []prunePage // 需 AI 修剪的多来源页
	dropSlugs []string    // 直接下线的唯一来源页 slug
}

// archivePageWithReason 来源联动自动下线（标记原因，供来源恢复时补偿）；返回是否真的下线了。
// kbID 必须显式传入：调用方 service 可能未 WithKB（kbID=0），而 (kb_id, slug) 联合索引
// 允许跨库同 slug，缺 kb 条件会误下线其他知识库的同名页面。
func (s *Service) archivePageWithReason(ctx context.Context, kbID int64, slug string) (bool, error) {
	if kbID <= 0 {
		return false, fmt.Errorf("archivePageWithReason: 缺少知识库作用域")
	}
	res := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
		Where("kb_id = ? AND slug = ? AND status = ?", kbID, slug, domain.WikiPageStatusPublished).
		Updates(map[string]interface{}{
			"status":         domain.WikiPageStatusArchived,
			"archive_reason": domain.WikiArchiveReasonSourceWithdrawn,
		})
	return res.RowsAffected > 0, res.Error
}

// runPrune 后台执行：先下线唯一来源页，再 AI 修剪多来源页（失败只记日志，不重试——
// 来源已删，页面保持原样属保守降级，管理员可在后台手动处理）
func (s *Service) runPrune(task *pruneJob) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("wiki prune panic", zap.Int64("articleId", task.articleID), zap.Any("panic", r))
		}
	}()
	// 调用方 service 可能未 WithKB（kbID=0）；(kb_id, slug) 允许跨库同 slug，
	// 必须把作用域钉死到本次任务的知识库，否则会误动其他库的同名页面/草稿。
	s = s.WithKB(task.kbID)
	ctx, cancel := context.WithTimeout(context.Background(), pruneTimeout)
	defer cancel()

	// 1. 唯一来源页直接下线（与 OfflinePage 同语义，但标记来源撤下原因以便恢复补偿）
	offline := make([]string, 0, len(task.dropSlugs))
	for _, slug := range task.dropSlugs {
		ok, err := s.archivePageWithReason(ctx, task.kbID, slug)
		if err != nil {
			log.Error("[wiki-prune] 下线唯一来源页失败", zap.String("slug", slug), zap.Error(err))
			continue
		}
		if ok {
			offline = append(offline, slug)
		}
	}
	if len(offline) > 0 {
		log.Info("[wiki-prune] 唯一来源页已下线", zap.Int64("articleId", task.articleID), zap.Strings("slugs", offline))
	}

	if len(task.pages) == 0 {
		if len(offline) > 0 {
			s.refreshIndexQuiet(ctx)
		}
		return
	}

	// 2. 取被删文章正文（软删后数据仍在，Unscoped 读取供引擎判定贡献范围）
	var article domain.BlogArticle
	if err := s.db.Unscoped().First(&article, task.articleID).Error; err != nil {
		log.Error("[wiki-prune] 读取被删文章正文失败，修剪终止", zap.Int64("articleId", task.articleID), zap.Error(err))
		return
	}

	// 3. 引擎修剪（只返回草稿/下线建议，不落库）
	affected := make([]wikiagent.PrunePageInput, 0, len(task.pages))
	for _, p := range task.pages {
		affected = append(affected, wikiagent.PrunePageInput{Slug: p.Slug, Title: p.Title, Content: p.Content})
	}
	result, err := s.engine.Prune(ctx, &wikiagent.PruneTask{
		TaskID:        task.sourceIDs[0], // 日志贯穿：用最新一条 source id
		SourceTitle:   article.Title,
		SourceContent: article.ContentMD,
		Affected:      affected,
	})
	if err != nil {
		log.Error("[wiki-prune] AI 修剪失败，受影响页保持原样", zap.Int64("articleId", task.articleID), zap.Error(err))
		return
	}

	// 4. 引擎建议下线的页（多来源页中内容几乎全来自被删源）→ archived。
	//    防线：只接受本任务 affected 列表内的 slug，引擎越界建议一律忽略
	affectedSlugs := make(map[string]bool, len(task.pages))
	for _, p := range task.pages {
		affectedSlugs[p.Slug] = true
	}
	dropped := make(map[string]bool, len(result.DroppedSlugs))
	for _, slug := range result.DroppedSlugs {
		if !affectedSlugs[slug] {
			log.Warn("[wiki-prune] 引擎下线建议越界，忽略", zap.String("slug", slug))
			continue
		}
		ok, err := s.archivePageWithReason(ctx, task.kbID, slug)
		if err != nil {
			log.Error("[wiki-prune] 下线建议落地失败", zap.String("slug", slug), zap.Error(err))
			continue
		}
		if ok {
			dropped[slug] = true
			log.Info("[wiki-prune] 页面内容几乎全部来自被删来源，已下线", zap.String("slug", slug))
		}
	}

	// 5. 修订草稿落库（走既有审核流；同 slug 已有草稿时覆盖——草稿本就是未审核内容）
	pruneRefsBySlug := make(map[string][]domain.WikiSourceRef, len(task.pages))
	for _, p := range task.pages {
		pruneRefsBySlug[p.Slug] = p.pruneRefs
	}
	for _, d := range result.Drafts {
		if !affectedSlugs[d.Slug] {
			log.Warn("[wiki-prune] 引擎修订草稿越界，忽略", zap.String("slug", d.Slug))
			continue
		}
		if dropped[d.Slug] || (d.TargetSlug != "" && d.TargetSlug != d.Slug) {
			// 已建议下线的页不再落修订稿；TargetSlug 必须是自身 slug（修剪是原位修订）
			continue
		}
		if err := s.upsertPruneDraft(ctx, d, pruneRefsBySlug[d.Slug]); err != nil {
			log.Error("[wiki-prune] 修剪草稿落库失败", zap.String("slug", d.Slug), zap.Error(err))
		}
	}
	if len(offline) > 0 || len(result.DroppedSlugs) > 0 {
		s.refreshIndexQuiet(ctx)
	}
	log.Info("[wiki-prune] 来源移除联动完成",
		zap.Int64("articleId", task.articleID),
		zap.Int("revised", len(result.Drafts)),
		zap.Strings("dropped", result.DroppedSlugs),
		zap.String("notes", result.Notes))
}

func (s *Service) refreshIndexQuiet(ctx context.Context) {
	if err := s.RefreshIndex(ctx); err != nil {
		log.Warn("[wiki-prune] 刷新 index 失败", zap.Error(err))
	}
}

// RestoreArchivedPagesForArticle 文章重新发布/恢复公开时的补偿：把因本文章来源撤下而
// 自动下线（archive_reason=source_withdrawn 且 source_refs 全部属于本文章来源）的页面
// 重新发布。人工下线的页面不参与自动恢复。返回恢复页数。
func (s *Service) RestoreArchivedPagesForArticle(ctx context.Context, articleID int64) (int, error) {
	// 只有「已发布 + 公开」的文章才允许恢复知识页：私密/密码文章的页面必须保持下线，
	// 否则会把受限内容重新公开（AdminPublish 不校验 visibility，这里是最后一道闸门）。
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).Select("id", "status", "visibility").First(&article, articleID).Error; err != nil {
		return 0, nil // 文章不存在（已删）或无权限场景，无需补偿
	}
	if article.Status != domain.BlogStatusPublished || article.Visibility != domain.BlogVisibilityPublic {
		return 0, nil
	}
	kbID, err := ResolveKBID(ctx, s.db, BlogKBKey())
	if err != nil {
		return 0, err
	}
	var sources []domain.WikiSource
	if err := s.db.WithContext(ctx).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, articleID).
		Find(&sources).Error; err != nil {
		return 0, err
	}
	if len(sources) == 0 {
		return 0, nil // 从未汇入过，无补偿
	}
	sourceIDSet := make(map[int64]struct{}, len(sources))
	for _, src := range sources {
		sourceIDSet[src.Id] = struct{}{}
	}
	var pages []domain.WikiPage
	// kb_id 显式限定：调用方 service 可能未 WithKB，(kb_id, slug) 允许跨库同 slug
	if err := s.db.WithContext(ctx).
		Where("kb_id = ? AND status = ? AND archive_reason = ?",
			kbID, domain.WikiPageStatusArchived, domain.WikiArchiveReasonSourceWithdrawn).
		Find(&pages).Error; err != nil {
		return 0, err
	}
	restored := 0
	for _, p := range pages {
		if len(p.SourceRefs) == 0 {
			continue
		}
		sole := true
		for _, ref := range p.SourceRefs {
			if _, own := sourceIDSet[ref.SourceId]; !own {
				sole = false
				break
			}
		}
		if !sole {
			continue
		}
		// 防重复：同库同 slug 已有已发布行（例如草稿确认后生成的新行）时，
		// 直接恢复旧 archived 行会造成同 slug 两条已发布页，跳过并保留其归档态。
		var liveCount int64
		if err := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND slug = ? AND status = ?", kbID, p.Slug, domain.WikiPageStatusPublished).
			Count(&liveCount).Error; err != nil {
			log.Warn("[wiki-restore] 检查同 slug 已发布页失败", zap.String("slug", p.Slug), zap.Error(err))
			continue
		}
		if liveCount > 0 {
			log.Info("[wiki-restore] 同 slug 已有已发布页，跳过恢复旧归档行", zap.String("slug", p.Slug))
			continue
		}
		res := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("id = ? AND status = ?", p.Id, domain.WikiPageStatusArchived).
			Updates(map[string]interface{}{
				"status":         domain.WikiPageStatusPublished,
				"archive_reason": "",
			})
		if res.Error != nil {
			log.Warn("[wiki-restore] 恢复页面失败", zap.String("slug", p.Slug), zap.Error(res.Error))
			continue
		}
		if res.RowsAffected > 0 {
			restored++
		}
	}
	if restored > 0 {
		s.WithKB(kbID).refreshIndexQuiet(ctx)
		log.Info("[wiki-restore] 文章重新发布，已恢复其来源独占的知识页",
			zap.Int64("articleId", articleID), zap.Int("restored", restored))
	}
	return restored, nil
}

// prevArticleSourceIDs 查询该文章的历史 ingested 博客来源（不含本次新登记的来源）
func (s *Service) prevArticleSourceIDs(ctx context.Context, kbID, articleID, excludeSourceID int64) ([]int64, error) {
	var prevIDs []int64
	if err := s.db.WithContext(ctx).Model(&domain.WikiSource{}).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ? AND id <> ? AND status = ?",
			kbID, domain.WikiSourceTypeBlog, articleID, excludeSourceID, domain.WikiSourceStatusIngested).
		Pluck("id", &prevIDs).Error; err != nil {
		return nil, err
	}
	return prevIDs, nil
}

// publishedPagesBySourceIDs 查询 source_refs 命中任一给定来源的已发布页全文
// （原始 JSON 取回 + Go 内过滤，理由见 links.go 同款注释）
func (s *Service) publishedPagesBySourceIDs(ctx context.Context, kbID int64, sourceIDs []int64) ([]domain.WikiPage, error) {
	if len(sourceIDs) == 0 {
		return nil, nil
	}
	sourceSet := make(map[int64]struct{}, len(sourceIDs))
	for _, id := range sourceIDs {
		sourceSet[id] = struct{}{}
	}
	var rows []struct {
		Id         int64
		Slug       string
		Title      string
		Content    string
		SourceRefs *string `gorm:"column:source_refs"`
	}
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiPage{}).
		Select("id, slug, title, content, source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusPublished).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domain.WikiPage, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		if r.SourceRefs == nil || *r.SourceRefs == "" || *r.SourceRefs == "null" || seen[r.Slug] {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*r.SourceRefs), &refs); err != nil {
			continue
		}
		for _, ref := range refs {
			if _, hit := sourceSet[ref.SourceId]; hit {
				seen[r.Slug] = true
				out = append(out, domain.WikiPage{
					BaseModel: domain.BaseModel{Id: r.Id},
					Slug:      r.Slug, Title: r.Title, Content: r.Content,
				})
				break
			}
		}
	}
	return out, nil
}

// archiveIngestDrops 更新编译的下线建议落地：引擎报告「某受影响页的支撑内容已被新版本
// 整体移除」时，仅当 1) slug 在本次 affected 范围内 且 2) 页面 source_refs 全部属于本文章
// （历史来源 + 本次来源）时才执行 archived——页面还有其他文章贡献时必须走修订而非下线。
// 返回实际下线的 slug 集合。
func (s *Service) archiveIngestDrops(ctx context.Context, src *domain.WikiSource, prevSourceIDs []int64, prevAffected []wikiagent.PrunePageInput, suggestions []string) map[string]bool {
	if len(suggestions) == 0 {
		return map[string]bool{}
	}
	affectedSlugs := make(map[string]bool, len(prevAffected))
	for _, p := range prevAffected {
		affectedSlugs[p.Slug] = true
	}
	articleSourceIDs := make(map[int64]struct{}, len(prevSourceIDs)+1)
	for _, id := range prevSourceIDs {
		articleSourceIDs[id] = struct{}{}
	}
	articleSourceIDs[src.Id] = struct{}{}

	archived := make(map[string]bool, len(suggestions))
	for _, slug := range suggestions {
		if !affectedSlugs[slug] {
			log.Warn("[wiki-ingest] 下线建议越界（不在本次 affected 范围），忽略", zap.String("slug", slug))
			continue
		}
		var page domain.WikiPage
		if err := s.scoped(ctx).Select("id", "slug", "source_refs").
			Where("slug = ? AND status = ?", slug, domain.WikiPageStatusPublished).
			First(&page).Error; err != nil {
			continue // 页面不存在或已下线，无需处理
		}
		// SourceRefs 经 GORM serializer:json 已反序列化为切片
		refs := page.SourceRefs
		sole := len(refs) > 0
		for _, ref := range refs {
			if _, own := articleSourceIDs[ref.SourceId]; !own {
				sole = false
				break
			}
		}
		if !sole {
			log.Warn("[wiki-ingest] 页面含其他文章贡献，下线建议降级为忽略（应由修订稿处理）",
				zap.String("slug", slug))
			continue
		}
		ok, err := s.archivePageWithReason(ctx, src.KBID, slug)
		if err != nil {
			log.Error("[wiki-ingest] 下线受影响页失败", zap.String("slug", slug), zap.Error(err))
			continue
		}
		if ok {
			archived[slug] = true
			log.Info("[wiki-ingest] 页面支撑内容已被来源新版本移除，已下线", zap.String("slug", slug))
		}
	}
	return archived
}

// upsertPruneDraft 修剪修订稿落库：同 slug 草稿覆盖（与 runIngest 同模式），
// SourceRefs 写入「移除被删来源后」的剩余引用——确认时覆盖 published.SourceRefs
func (s *Service) upsertPruneDraft(ctx context.Context, d wikiagent.PageDraft, refs []domain.WikiSourceRef) error {
	if refs == nil {
		refs = []domain.WikiSourceRef{}
	}
	var existing domain.WikiPage
	err := s.scoped(ctx).Where("slug = ? AND status = ?", d.Slug, domain.WikiPageStatusDraft).First(&existing).Error
	if err == nil {
		existing.Title = d.Title
		existing.PageType = normalizePageType(d.PageType)
		existing.Aliases = d.Aliases
		existing.Summary = d.Summary
		existing.Content = d.Content
		existing.SourceRefs = refs
		return s.db.WithContext(ctx).Save(&existing).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	// 新草稿：挂到已发布目标页（P2 diff 审核）
	var published domain.WikiPage
	targetID := int64(0)
	if err := s.scoped(ctx).Select("id").Where("slug = ? AND status = ?", d.Slug, domain.WikiPageStatusPublished).
		First(&published).Error; err == nil {
		targetID = published.Id
	}
	draft := domain.WikiPage{
		KBID:         s.kbID,
		Slug:         d.Slug,
		Title:        d.Title,
		PageType:     normalizePageType(d.PageType),
		Aliases:      d.Aliases,
		Summary:      d.Summary,
		Content:      d.Content,
		Status:       domain.WikiPageStatusDraft,
		SourceRefs:   refs,
		TargetPageId: targetID,
	}
	return s.db.WithContext(ctx).Create(&draft).Error
}
