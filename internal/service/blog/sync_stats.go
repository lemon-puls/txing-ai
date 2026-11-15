package blog

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/vo"
)

// ==================== 平台数据分析（与平台无关） ====================
// 数据来源：PlatformImporter.ListArticles（累计值）。掘金只给累计值，没有每日趋势接口，
// 所以趋势靠「每日快照」：每天首次访问/定时任务把当日累计存一行，图上换算为每日新增。

// 缓存策略：平台文章列表落库缓存 6 小时；force=true（手动刷新）绕过。
const platformStatsTTL = 6 * time.Hour

// maxStatPages 拉取账号全部文章的页数上限（20 × 20 = 400 篇）
const maxStatPages = 20

// refreshPlatformArticles 拉取并缓存平台文章；顺带回填与本站文章的对应关系。
func (s *Service) refreshPlatformArticles(ctx context.Context, platform string) ([]domain.BlogPlatformArticle, error) {
	adapter, err := s.getPlatformAdapter(platform)
	if err != nil {
		return nil, err
	}
	importer, ok := adapter.(PlatformImporter)
	if !ok {
		return nil, ErrSyncUnsupported
	}
	cred, err := s.loadSyncCredential(ctx, platform)
	if err != nil {
		return nil, err
	}

	var items []PlatformArticle
	cursor := ""
	for page := 0; page < maxStatPages; page++ {
		list, err := importer.ListArticles(ctx, cred, cursor, 20)
		if err != nil {
			return nil, err
		}
		items = append(items, list.Items...)
		if !list.HasMore || list.Cursor == "" {
			break
		}
		cursor = list.Cursor
	}

	now := time.Now()
	// 对应关系：先按同步/导入记录精确匹配，再按唯一标题兜底（推送后未回填文章 ID 的情况）
	syncMap, importMap, draftMap := s.platformArticleMappings(ctx, platform)
	titleMap := s.siteArticleTitles(ctx)
	detailBudget := 10 // 同名/未匹配时按 draft_id 精确反查，限制单次刷新次数

	rows := make([]domain.BlogPlatformArticle, 0, len(items))
	for _, it := range items {
		articleID := syncMap[it.ID]
		if articleID == 0 {
			articleID = importMap[it.ID]
		}
		if articleID == 0 {
			if id, ok := titleMap[strings.TrimSpace(it.Title)]; ok {
				articleID = id
				// 标题唯一匹配成功：把平台文章 ID 回填到推送记录，后续精确匹配
				s.backfillSyncPostID(ctx, platform, it.ID, articleID)
			}
		}
		if articleID == 0 && detailBudget > 0 && len(draftMap) > 0 {
			// 同名文章导致标题匹配被放弃时，用平台文章关联的 draft_id 精确匹配
			detailBudget--
			if adapter, aerr := s.getPlatformAdapter(platform); aerr == nil {
				if resolver, ok := adapter.(PlatformDraftResolver); ok {
					if draftID, derr := resolver.ResolveArticleDraftID(ctx, cred, it.ID); derr == nil && draftID != "" {
						if id, ok := draftMap[draftID]; ok {
							articleID = id
							s.backfillSyncPostID(ctx, platform, it.ID, articleID)
						}
					}
				}
			}
		}
		rows = append(rows, domain.BlogPlatformArticle{
			Platform:       platform,
			PlatformPostId: it.ID,
			Title:          it.Title,
			URL:            it.URL,
			CoverURL:       it.CoverURL,
			Views:          it.Views,
			Diggs:          it.Diggs,
			Comments:       it.Comments,
			Collects:       it.Collects,
			PublishedAt:    it.PublishedAt,
			FetchedAt:      now,
			ArticleId:      articleID,
		})
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range rows {
			var existing domain.BlogPlatformArticle
			err := tx.Where("platform = ? AND platform_post_id = ?", platform, rows[i].PlatformPostId).First(&existing).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := tx.Create(&rows[i]).Error; err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			existing.Title = rows[i].Title
			existing.URL = rows[i].URL
			existing.CoverURL = rows[i].CoverURL
			existing.Views = rows[i].Views
			existing.Diggs = rows[i].Diggs
			existing.Comments = rows[i].Comments
			existing.Collects = rows[i].Collects
			existing.PublishedAt = rows[i].PublishedAt
			existing.FetchedAt = now
			// 已有明确对应关系时不覆盖为空
			if rows[i].ArticleId > 0 {
				existing.ArticleId = rows[i].ArticleId
			}
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
			rows[i] = existing
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// platformArticleMappings 平台文章 ID → 本站文章 ID（同步记录 + 导入记录）
func (s *Service) platformArticleMappings(ctx context.Context, platform string) (map[string]int64, map[string]int64, map[string]int64) {
	syncMap := map[string]int64{}
	draftMap := map[string]int64{}
	var allRecords []domain.BlogSyncRecord
	if err := s.db.WithContext(ctx).Where("platform = ?", platform).Find(&allRecords).Error; err == nil {
		for _, r := range allRecords {
			if r.PlatformPostId != "" {
				syncMap[r.PlatformPostId] = r.ArticleId
			}
			if r.PlatformDraftId != "" {
				draftMap[r.PlatformDraftId] = r.ArticleId
			}
		}
	}
	importMap := map[string]int64{}
	var imports []domain.BlogImportRecord
	if err := s.db.WithContext(ctx).Where("platform = ?", platform).Find(&imports).Error; err == nil {
		for _, r := range imports {
			importMap[r.PlatformPostId] = r.ArticleId
		}
	}
	return syncMap, importMap, draftMap
}

// siteArticleTitles 标题 → 文章 ID（只收唯一标题，避免同名误配）
func (s *Service) siteArticleTitles(ctx context.Context) map[string]int64 {
	var rows []struct {
		Id    int64  `gorm:"column:id"`
		Title string `gorm:"column:title"`
	}
	titleMap := map[string]int64{}
	if err := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Select("id, title").Find(&rows).Error; err != nil {
		return titleMap
	}
	dup := map[string]bool{}
	for _, r := range rows {
		title := strings.TrimSpace(r.Title)
		if title == "" {
			continue
		}
		if _, exists := titleMap[title]; exists {
			dup[title] = true
			continue
		}
		titleMap[title] = r.Id
	}
	for title := range dup {
		delete(titleMap, title)
	}
	return titleMap
}

// backfillSyncPostID 标题唯一匹配后，把平台文章 ID 写回同步记录（幂等）
func (s *Service) backfillSyncPostID(ctx context.Context, platform, postID string, articleID int64) {
	var record domain.BlogSyncRecord
	err := s.db.WithContext(ctx).Where("article_id = ? AND platform = ?", articleID, platform).First(&record).Error
	if err != nil || (record.PlatformPostId != "" && record.PlatformPostId != postID) {
		return
	}
	s.db.WithContext(ctx).Model(&domain.BlogSyncRecord{}).
		Where("id = ?", record.Id).
		Updates(map[string]any{"platform_post_id": postID})
}

// cachedPlatformArticles 读缓存；过期或 force 时刷新
func (s *Service) cachedPlatformArticles(ctx context.Context, platform string, force bool) ([]domain.BlogPlatformArticle, error) {
	if !force {
		var latest domain.BlogPlatformArticle
		err := s.db.WithContext(ctx).Where("platform = ?", platform).Order("fetched_at DESC").First(&latest).Error
		if err == nil && time.Since(latest.FetchedAt) < platformStatsTTL {
			var rows []domain.BlogPlatformArticle
			if err := s.db.WithContext(ctx).Where("platform = ?", platform).Find(&rows).Error; err == nil {
				return rows, nil
			}
		}
	}
	return s.refreshPlatformArticles(ctx, platform)
}

// CapturePlatformDailyStat 记录当日累计快照（同日重复调用为覆盖更新）
func (s *Service) CapturePlatformDailyStat(ctx context.Context, platform string) error {
	rows, err := s.cachedPlatformArticles(ctx, platform, false)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	stat := domain.BlogPlatformStatDaily{
		Platform:     platform,
		StatDate:     time.Now().Format("2006-01-02"),
		ArticleCount: len(rows),
		FetchedAt:    time.Now(),
	}
	for _, r := range rows {
		stat.TotalViews += int64(r.Views)
		stat.TotalDiggs += int64(r.Diggs)
		stat.TotalComments += int64(r.Comments)
		stat.TotalCollects += int64(r.Collects)
	}
	var existing domain.BlogPlatformStatDaily
	err = s.db.WithContext(ctx).
		Where("platform = ? AND stat_date = ?", platform, stat.StatDate).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s.db.WithContext(ctx).Create(&stat).Error
	}
	if err != nil {
		return err
	}
	existing.ArticleCount = stat.ArticleCount
	existing.TotalViews = stat.TotalViews
	existing.TotalDiggs = stat.TotalDiggs
	existing.TotalComments = stat.TotalComments
	existing.TotalCollects = stat.TotalCollects
	existing.FetchedAt = stat.FetchedAt
	return s.db.WithContext(ctx).Save(&existing).Error
}

// EnsureDailyStats 供定时任务调用：为所有已连接的平台补当日快照
func (s *Service) EnsureDailyStats(ctx context.Context) {
	var accounts []domain.BlogSyncAccount
	if err := s.db.WithContext(ctx).Where("enabled = ? AND credential <> ''", true).Find(&accounts).Error; err != nil {
		return
	}
	today := time.Now().Format("2006-01-02")
	for _, acc := range accounts {
		var count int64
		s.db.WithContext(ctx).Model(&domain.BlogPlatformStatDaily{}).
			Where("platform = ? AND stat_date = ?", acc.Platform, today).Count(&count)
		if count > 0 {
			continue
		}
		// 单平台失败不影响其它平台
		_ = s.CapturePlatformDailyStat(ctx, acc.Platform)
	}
}

// PlatformDashboard 平台数据看板
func (s *Service) PlatformDashboard(ctx context.Context, platform string, days int, force bool) (*vo.PlatformDashboardVO, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	rows, err := s.cachedPlatformArticles(ctx, platform, force)
	if err != nil {
		return nil, err
	}
	// 刷新后确保当日快照存在（趋势图今天有点）
	if err := s.CapturePlatformDailyStat(ctx, platform); err != nil {
		// 快照失败不影响看板主体
		_ = err
	}

	out := &vo.PlatformDashboardVO{
		Platform:     platform,
		ArticleCount: len(rows),
		TopArticles:  make([]vo.PlatformArticleStatVO, 0, 10),
		Trend:        make([]vo.PlatformTrendPointVO, 0, days),
		Recent:       s.recentSyncActivity(ctx, platform, 8),
	}
	for _, r := range rows {
		out.TotalViews += int64(r.Views)
		out.TotalDiggs += int64(r.Diggs)
		out.TotalComments += int64(r.Comments)
		out.TotalCollects += int64(r.Collects)
	}

	// 阅读 Top10
	top := make([]domain.BlogPlatformArticle, len(rows))
	copy(top, rows)
	sort.Slice(top, func(i, j int) bool { return top[i].Views > top[j].Views })
	if len(top) > 10 {
		top = top[:10]
	}
	for _, r := range top {
		out.TopArticles = append(out.TopArticles, vo.PlatformArticleStatVO{
			ID: r.PlatformPostId, Title: r.Title, URL: r.URL,
			Views: r.Views, Diggs: r.Diggs, Comments: r.Comments, Collects: r.Collects,
			PublishedAt: r.PublishedAt, ArticleId: r.ArticleId,
		})
	}

	// 同步覆盖率：本站已发布文章中，已同步（推送记录或导入记录）的比例
	var publishedTotal int64
	s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Where("status = ?", domain.BlogStatusPublished).Count(&publishedTotal)
	syncedIDs := map[int64]bool{}
	for _, r := range rows {
		if r.ArticleId > 0 {
			syncedIDs[r.ArticleId] = true
		}
	}
	var publishedRows []domain.BlogArticle
	s.db.WithContext(ctx).Select("id", "title").Where("status = ?", domain.BlogStatusPublished).
		Order("update_time DESC").Find(&publishedRows)
	unsynced := make([]vo.PlatformUnsyncedArticleVO, 0, 8)
	for _, a := range publishedRows {
		if syncedIDs[a.Id] {
			continue
		}
		if len(unsynced) < 20 {
			unsynced = append(unsynced, vo.PlatformUnsyncedArticleVO{ArticleID: a.Id, Title: a.Title})
		}
	}
	out.PublishedCount = publishedTotal
	out.SyncedCount = int64(len(publishedRows)) - int64(lenOfUnsynced(publishedRows, syncedIDs))
	out.UnsyncedArticles = unsynced

	// 趋势：读每日快照，返回最近 N 天（缺失日期补 0 增量）
	var stats []domain.BlogPlatformStatDaily
	since := time.Now().AddDate(0, 0, -days).Format("2006-01-02")
	s.db.WithContext(ctx).Where("platform = ? AND stat_date >= ?", platform, since).
		Order("stat_date ASC").Find(&stats)
	prevViews, prevDiggs := int64(0), int64(0)
	for _, st := range stats {
		out.Trend = append(out.Trend, vo.PlatformTrendPointVO{
			Date:         st.StatDate,
			Views:        st.TotalViews,
			Diggs:        st.TotalDiggs,
			Comments:     st.TotalComments,
			Collects:     st.TotalCollects,
			ArticleCount: st.ArticleCount,
			NewViews:     st.TotalViews - prevViews,
			NewDiggs:     st.TotalDiggs - prevDiggs,
		})
		prevViews = st.TotalViews
		prevDiggs = st.TotalDiggs
	}
	return out, nil
}

func lenOfUnsynced(rows []domain.BlogArticle, synced map[int64]bool) int {
	n := 0
	for _, a := range rows {
		if !synced[a.Id] {
			n++
		}
	}
	return n
}

// recentSyncActivity 最近的同步动态（推送/导入）
func (s *Service) recentSyncActivity(ctx context.Context, platform string, limit int) []vo.PlatformSyncActivityVO {
	out := make([]vo.PlatformSyncActivityVO, 0, limit)
	var records []domain.BlogSyncRecord
	s.db.WithContext(ctx).Where("platform = ?", platform).Order("last_synced_at DESC").Limit(limit).Find(&records)
	articleIDs := make([]int64, 0, len(records))
	for _, r := range records {
		articleIDs = append(articleIDs, r.ArticleId)
	}
	titles := map[int64]string{}
	if len(articleIDs) > 0 {
		var rows []struct {
			Id    int64  `gorm:"column:id"`
			Title string `gorm:"column:title"`
		}
		s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Select("id, title").Where("id IN ?", articleIDs).Find(&rows)
		for _, r := range rows {
			titles[r.Id] = r.Title
		}
	}
	for _, r := range records {
		out = append(out, vo.PlatformSyncActivityVO{
			ArticleID:    r.ArticleId,
			Title:        titles[r.ArticleId],
			Status:       r.Status,
			URL:          r.PlatformURL,
			ErrorMsg:     r.ErrorMsg,
			LastSyncedAt: r.LastSyncedAt,
		})
	}
	return out
}

// ArticlePlatformMetrics 文章级平台数据（批量）
func (s *Service) ArticlePlatformMetrics(ctx context.Context, platform string, articleIDs []int64) ([]vo.ArticlePlatformMetricsVO, error) {
	if len(articleIDs) == 0 {
		return []vo.ArticlePlatformMetricsVO{}, nil
	}
	if _, err := s.getPlatformAdapter(platform); err != nil {
		return nil, err
	}
	// 文章列表页只读缓存，不触发平台请求（避免翻页就刷爆上游）
	rows := make([]domain.BlogPlatformArticle, 0)
	err := s.db.WithContext(ctx).Where("platform = ?", platform).Order("fetched_at DESC").First(&domain.BlogPlatformArticle{}).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		rows = nil
	} else if err == nil {
		s.db.WithContext(ctx).Where("platform = ? AND article_id IN ?", platform, articleIDs).Find(&rows)
	}

	byArticle := map[int64]domain.BlogPlatformArticle{}
	for _, r := range rows {
		if r.ArticleId > 0 {
			byArticle[r.ArticleId] = r
		}
	}
	// 同步记录（是否推过草稿）
	var records []domain.BlogSyncRecord
	s.db.WithContext(ctx).Where("platform = ? AND article_id IN ?", platform, articleIDs).Find(&records)
	recordMap := map[int64]domain.BlogSyncRecord{}
	for _, r := range records {
		recordMap[r.ArticleId] = r
	}

	out := make([]vo.ArticlePlatformMetricsVO, 0, len(articleIDs))
	for _, id := range articleIDs {
		item := vo.ArticlePlatformMetricsVO{ArticleID: id, Platform: platform}
		if rec, ok := recordMap[id]; ok {
			item.Status = rec.Status
			item.DraftID = rec.PlatformDraftId
			item.PostID = rec.PlatformPostId
			item.URL = rec.PlatformURL
			item.ErrorMsg = rec.ErrorMsg
			item.LastSyncedAt = rec.LastSyncedAt
		}
		if stat, ok := byArticle[id]; ok {
			item.Title = stat.Title
			item.URL = stat.URL
			item.Views = stat.Views
			item.Diggs = stat.Diggs
			item.Comments = stat.Comments
			item.Collects = stat.Collects
			if item.PostID == "" {
				// 导入或标题映射到的平台文章：回传 post id，发布时走覆盖而非新建
				item.PostID = stat.PlatformPostId
			}
			if item.Status == "" {
				item.Status = domain.SyncStatusPublished
			}
		}
		// 没有任何同步/平台数据时不下发（前端据此区分「未同步」，避免空对象被当成已同步）
		if item.Status == "" && item.PostID == "" && item.DraftID == "" && item.Views == 0 {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// BulkPushArticles 批量推送草稿（逐篇执行，单篇失败不影响其它）
func (s *Service) BulkPushArticles(ctx context.Context, platform string, articleIDs []int64, mode string) (*vo.BulkPushResultVO, error) {
	if _, err := s.getPlatformAdapter(platform); err != nil {
		return nil, err
	}
	result := &vo.BulkPushResultVO{Items: make([]vo.BulkPushItemVO, 0, len(articleIDs))}
	for _, id := range articleIDs {
		item := vo.BulkPushItemVO{ArticleID: id}
		out, err := s.PushArticleToPlatform(ctx, id, platform, mode, "", nil)
		if err != nil {
			item.Status = "failed"
			item.Reason = err.Error()
			result.Failed++
		} else {
			item.Status = "pushed"
			item.URL = out.Url
			result.Pushed++
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}
