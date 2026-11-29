package blog

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/vo"
)

// 系列内排序：编辑器用「列出系列文章 + 拖拽」替代直接输入序号。

// SeriesArticles 列出系列内全部文章（含草稿），按现有顺序返回。
func (s *Service) SeriesArticles(ctx context.Context, seriesID int64) ([]vo.BlogSeriesArticleVO, error) {
	if seriesID <= 0 {
		return nil, errors.New("系列不存在")
	}
	var series domain.BlogSeries
	if err := s.db.WithContext(ctx).First(&series, seriesID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Select("id, title, slug, status, series_order").
		Where("series_id = ?", seriesID).
		Order("CASE WHEN series_order <= 0 THEN 1 ELSE 0 END, series_order ASC, published_at ASC, id ASC").
		Find(&articles).Error; err != nil {
		return nil, err
	}
	items := make([]vo.BlogSeriesArticleVO, 0, len(articles))
	for _, a := range articles {
		items = append(items, vo.BlogSeriesArticleVO{
			Id: a.Id, Title: a.Title, Slug: a.Slug, Status: a.Status, SeriesOrder: a.SeriesOrder,
		})
	}
	return items, nil
}

// ReorderSeriesArticles 按给定顺序重排系列内文章（必须恰好覆盖系列内全部文章）。
func (s *Service) ReorderSeriesArticles(ctx context.Context, seriesID int64, ids []int64) error {
	if seriesID <= 0 {
		return errors.New("系列不存在")
	}
	var existing []int64
	if err := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
		Where("series_id = ?", seriesID).
		Pluck("id", &existing).Error; err != nil {
		return err
	}
	if len(existing) != len(ids) {
		return fmt.Errorf("排序列表与系列内文章数量不一致（%d/%d），请刷新后重试", len(ids), len(existing))
	}
	want := make(map[int64]bool, len(existing))
	for _, id := range existing {
		want[id] = true
	}
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if !want[id] || seen[id] {
			return errors.New("排序列表包含非法文章，请刷新后重试")
		}
		seen[id] = true
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for index, id := range ids {
			if err := tx.Model(&domain.BlogArticle{}).
				Where("id = ? AND series_id = ?", id, seriesID).
				UpdateColumn("series_order", index+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
