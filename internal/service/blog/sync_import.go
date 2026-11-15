package blog

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/vo"
)

// ==================== 反向导入编排（平台无关） ====================
// 平台 → 本站：列出账号文章、按选择/全量导入、已存在则跳过。
// 去重依据 blog_import_records(platform, platform_post_id)，与推送记录相互独立。

// 全量同步上限：避免误触一次拉上千篇；分页上限 20 页 × 20 条
const (
	importPageSize = 20
	importMaxPages = 20
)

// ListPlatformArticles 列出平台账号文章，并标注哪些已导入
func (s *Service) ListPlatformArticles(ctx context.Context, platform, cursor string, limit int) (*vo.SyncArticlePageVO, error) {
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
	page, err := importer.ListArticles(ctx, cred, cursor, limit)
	if err != nil {
		return nil, err
	}

	// 已导入标记：一次查询本页涉及的文章 ID
	ids := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	imported := map[string]int64{}
	if len(ids) > 0 {
		var records []domain.BlogImportRecord
		if err := s.db.WithContext(ctx).Where("platform = ? AND platform_post_id IN ?", platform, ids).
			Find(&records).Error; err == nil {
			for _, r := range records {
				imported[r.PlatformPostId] = r.ArticleId
			}
		}
	}

	out := &vo.SyncArticlePageVO{
		Cursor:  page.Cursor,
		HasMore: page.HasMore,
		Items:   make([]vo.SyncArticleItemVO, 0, len(page.Items)),
	}
	for _, item := range page.Items {
		articleID := imported[item.ID]
		// 记录存在但文章已被删除：视为未导入，允许重新拉取
		if articleID > 0 {
			var count int64
			s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Where("id = ?", articleID).Count(&count)
			if count == 0 {
				articleID = 0
			}
		}
		out.Items = append(out.Items, vo.SyncArticleItemVO{
			ID:          item.ID,
			Title:       item.Title,
			Summary:     item.Summary,
			URL:         item.URL,
			CoverURL:    item.CoverURL,
			PublishedAt: item.PublishedAt,
			Views:       item.Views,
			Imported:    articleID > 0,
			ArticleID:   articleID,
		})
	}
	return out, nil
}

// ImportPlatformArticles 导入文章：articleIDs 为空且 all=true 时全量（已存在跳过）
func (s *Service) ImportPlatformArticles(
	ctx context.Context,
	authorID int64,
	platform string,
	articleIDs []string,
	all bool,
) (*vo.SyncImportResultVO, error) {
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

	// 全量模式先在平台侧枚举（最多 importMaxPages 页）
	targets := make([]string, 0, len(articleIDs))
	if all {
		cursor := ""
		for page := 0; page < importMaxPages; page++ {
			list, err := importer.ListArticles(ctx, cred, cursor, importPageSize)
			if err != nil {
				return nil, err
			}
			for _, item := range list.Items {
				targets = append(targets, item.ID)
			}
			if !list.HasMore || list.Cursor == "" {
				break
			}
			cursor = list.Cursor
		}
	} else {
		for _, id := range articleIDs {
			if strings.TrimSpace(id) != "" {
				targets = append(targets, strings.TrimSpace(id))
			}
		}
	}
	if len(targets) == 0 {
		return &vo.SyncImportResultVO{Items: []vo.SyncImportItemVO{}}, nil
	}

	result := &vo.SyncImportResultVO{Items: make([]vo.SyncImportItemVO, 0, len(targets))}
	for _, platformID := range targets {
		item := vo.SyncImportItemVO{ID: platformID}

		// 去重：已有记录且文章仍存在 → 跳过
		var record domain.BlogImportRecord
		err := s.db.WithContext(ctx).Where("platform = ? AND platform_post_id = ?", platform, platformID).First(&record).Error
		if err == nil && record.ArticleId > 0 {
			var count int64
			s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
				Where("id = ?", record.ArticleId).Count(&count)
			if count > 0 {
				item.Status = "skipped"
				item.ArticleID = record.ArticleId
				item.Title = record.Title
				item.Reason = "已存在"
				result.Skipped++
				result.Items = append(result.Items, item)
				continue
			}
			// 文章已删除：清掉旧记录，重新导入
			s.db.WithContext(ctx).Delete(&domain.BlogImportRecord{}, record.Id)
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			item.Status = "failed"
			item.Reason = err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}

		content, err := importer.FetchArticle(ctx, cred, platformID)
		if err != nil {
			item.Status = "failed"
			item.Reason = err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}
		item.Title = content.Title

		// 跨平台去重：同一篇文章可能同时发布在 CSDN/掘金，标题（忽略空白）相同视为同一篇，
		// 只保留第一次导入的站内文章，其余平台只登记映射，避免重复内容
		if existingID := s.findArticleByTitle(ctx, content.Title); existingID > 0 {
			record = domain.BlogImportRecord{
				Platform:       platform,
				PlatformPostId: platformID,
				PlatformURL:    content.URL,
				ArticleId:      existingID,
				Title:          content.Title,
			}
			if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
				item.Status = "failed"
				item.Reason = "保存导入记录失败：" + err.Error()
				result.Failed++
				result.Items = append(result.Items, item)
				continue
			}
			item.Status = "skipped"
			item.ArticleID = existingID
			item.Reason = "同标题文章已存在（跨平台去重）"
			result.Skipped++
			result.Items = append(result.Items, item)
			continue
		}

		// 平台图床可能失效/防盗链：导入时把正文图片与封面转存到本站 COS，
		// 并把引用改成本站稳定地址（读取时现签）。失败保留原链接并给出警告。
		markdown, imgWarnings := s.transferImportMarkdown(ctx, platform, content.Markdown)
		coverURL, coverWarnings := s.transferImportCover(ctx, platform, content.CoverURL)
		item.Warnings = append(imgWarnings, coverWarnings...)

		// 同标题文章此前被软删除：恢复该文章并覆盖内容，
		// 既满足「删掉再导」的预期，也避免 slug 唯一索引冲突
		if deletedID := s.findSoftDeletedByTitle(ctx, content.Title); deletedID > 0 {
			if rerr := s.db.WithContext(ctx).Unscoped().Model(&domain.BlogArticle{}).
				Where("id = ?", deletedID).Update("delete_time", nil).Error; rerr == nil {
				if _, uerr := s.Update(ctx, deletedID, &dto.BlogSaveReq{
					Title:      content.Title,
					Summary:    truncateRunes(content.Summary, 500),
					ContentMD:  markdown,
					CoverURL:   coverURL,
					Visibility: domain.BlogVisibilityPublic,
				}); uerr == nil {
					// 导入语义是草稿：恢复后重置状态与发布时间
					s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Where("id = ?", deletedID).
						Updates(map[string]any{"status": domain.BlogStatusDraft, "published_at": nil})
					record = domain.BlogImportRecord{
						Platform:       platform,
						PlatformPostId: platformID,
						PlatformURL:    content.URL,
						ArticleId:      deletedID,
						Title:          content.Title,
					}
					if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
						item.Status = "failed"
						item.Reason = "保存导入记录失败：" + err.Error()
						result.Failed++
						result.Items = append(result.Items, item)
						continue
					}
					item.Status = "imported"
					item.ArticleID = deletedID
					item.Reason = "已恢复此前删除的同标题文章并导入最新内容"
					result.Imported++
					result.Items = append(result.Items, item)
					continue
				}
			}
		}

		created, err := s.Create(ctx, authorID, &dto.BlogSaveReq{
			Title:      content.Title,
			Summary:    truncateRunes(content.Summary, 500),
			ContentMD:  markdown,
			CoverURL:   coverURL,
			Visibility: domain.BlogVisibilityPublic,
		})
		if err != nil {
			item.Status = "failed"
			item.Reason = err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}
		record = domain.BlogImportRecord{
			Platform:       platform,
			PlatformPostId: platformID,
			PlatformURL:    content.URL,
			ArticleId:      created.Id,
			Title:          content.Title,
		}
		if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
			// 文章已建但记录失败：回滚删除文章，避免下次重复导入
			s.db.WithContext(ctx).Delete(&domain.BlogArticle{}, created.Id)
			item.Status = "failed"
			item.Reason = "保存导入记录失败：" + err.Error()
			result.Failed++
			result.Items = append(result.Items, item)
			continue
		}
		item.Status = "imported"
		item.ArticleID = created.Id
		result.Imported++
		result.Items = append(result.Items, item)
	}
	return result, nil
}

// findArticleByTitle 按标题查找站内文章（忽略所有空白字符）：
// 跨平台去重用，返回 0 表示没有同标题文章
func (s *Service) findArticleByTitle(ctx context.Context, title string) int64 {
	normalized := strings.Join(strings.Fields(title), "")
	if normalized == "" {
		return 0
	}
	var row domain.BlogArticle
	err := s.db.WithContext(ctx).
		Select("id").
		Where("REPLACE(TRIM(title), ' ', '') = ?", normalized).
		Order("id ASC").
		First(&row).Error
	if err != nil {
		return 0
	}
	return row.Id
}

// findSoftDeletedByTitle 查找同标题的软删除文章（导入时恢复复用）
func (s *Service) findSoftDeletedByTitle(ctx context.Context, title string) int64 {
	normalized := strings.Join(strings.Fields(title), "")
	if normalized == "" {
		return 0
	}
	var row domain.BlogArticle
	err := s.db.WithContext(ctx).Unscoped().
		Select("id").
		Where("delete_time IS NOT NULL").
		Where("REPLACE(TRIM(title), ' ', '') = ?", normalized).
		Order("id DESC").
		First(&row).Error
	if err != nil {
		return 0
	}
	return row.Id
}
