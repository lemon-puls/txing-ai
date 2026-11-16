package wiki

import (
	"context"
	"errors"
	"sort"
	"strings"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
)

// 知识图谱只读视图（管理后台可视化用）
// 数据源：已发布页为节点，wiki_links 出链为边（[[slug|文字]] 互链在 confirm/update 时落库）

// GraphNode 图谱节点（已发布页；dangling 为悬空目标——被链接但尚无对应已发布页的 slug）
type GraphNode struct {
	Id       int64  `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	PageType string `json:"pageType"`
	Summary  string `json:"summary"`
	Degree   int    `json:"degree"`
	Dangling bool   `json:"dangling"`
}

// GraphEdge 图谱边（同一对页面的多条链接去重为一条，anchorText 用 / 拼接）
type GraphEdge struct {
	Source     string `json:"source"`
	Target     string `json:"target"`
	AnchorText string `json:"anchorText"`
}

// GraphData 图谱整体数据（节点 + 边；概览统计由前端按节点/边派生）
type GraphData struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

// RelatedPage 相关知识页（详情页底部推荐：出链 + 反链合并去重）
type RelatedPage struct {
	Id        int64  `json:"id"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	PageType  string `json:"pageType"`
	Summary   string `json:"summary"`
	Direction string `json:"direction"` // out=本文引用它 back=它引用本文 both=互链
}

// relatedPageRow SQL 扫描行（direction 由查询常量带出）
type relatedPageRow struct {
	Id        int64
	Slug      string
	Title     string
	PageType  string
	Summary   string
	Direction string
}

// ListRelatedPublished 查询某已发布页的相关页（出链目标 + 反链来源，均已发布）。
// 排序：互链 > 本文引用 > 被引用，同级按标题；目标不存在或无链接时返回空切片（不是错误）。
func (s *Service) ListRelatedPublished(ctx context.Context, slug string, limit int) ([]RelatedPage, error) {
	if limit <= 0 {
		limit = 6
	}
	// 当前页必须是已发布页；不存在时无相关可言
	var cur domain.WikiPage
	err := s.scoped(ctx).
		Select("id", "slug").
		Where("slug = ? AND status = ?", slug, domain.WikiPageStatusPublished).
		First(&cur).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []RelatedPage{}, nil
		}
		return nil, err
	}

	// 注意 wiki_links 不起别名：GORM 按模型表名注入软删除条件（同 ListGraph）
	rows := make([]relatedPageRow, 0, limit*2)
	// 出链：cur → target（target 限定已发布，避免暴露草稿/悬空目标）
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiLink{}).
		Select("p.id, p.slug, p.title, p.page_type, p.summary, 'out' AS direction").
		Joins("JOIN wiki_pages p ON wiki_links.to_slug = p.slug AND p.kb_id = wiki_links.kb_id AND p.status = ? AND p.delete_time IS NULL", domain.WikiPageStatusPublished).
		Where("wiki_links.kb_id = ? AND wiki_links.from_page_id = ?", s.kbID, cur.Id).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	// 反链：source（已发布）→ cur
	back := make([]relatedPageRow, 0, limit)
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiLink{}).
		Select("p.id, p.slug, p.title, p.page_type, p.summary, 'back' AS direction").
		Joins("JOIN wiki_pages p ON wiki_links.from_page_id = p.id AND p.status = ? AND p.delete_time IS NULL", domain.WikiPageStatusPublished).
		Where("wiki_links.kb_id = ? AND wiki_links.to_slug = ?", s.kbID, slug).
		Scan(&back).Error; err != nil {
		return nil, err
	}
	rows = append(rows, back...)

	// 合并去重：同 slug 方向合并（out+back → both）
	bySlug := make(map[string]*RelatedPage, len(rows))
	order := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Slug == slug {
			continue // 自链不成“相关”
		}
		existing, ok := bySlug[r.Slug]
		if !ok {
			bySlug[r.Slug] = &RelatedPage{
				Id: r.Id, Slug: r.Slug, Title: r.Title,
				PageType: r.PageType, Summary: r.Summary, Direction: r.Direction,
			}
			order = append(order, r.Slug)
			continue
		}
		if existing.Direction != r.Direction {
			existing.Direction = "both"
		}
	}
	dirRank := map[string]int{"both": 0, "out": 1, "back": 2}
	out := make([]RelatedPage, 0, len(order))
	for _, slugKey := range order {
		out = append(out, *bySlug[slugKey])
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := dirRank[out[i].Direction], dirRank[out[j].Direction]
		if ri != rj {
			return ri < rj
		}
		return out[i].Title < out[j].Title
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ListPublicGraph 公开知识图谱：复用 ListGraph 并过滤悬空节点/边。
// 悬空节点是“待补链”的运营提示，对读者是负面信号（点了没有），公开版不返回；
// 度数在过滤后按保留边重算。KB 隔离由调用方 newPublicService 保证（仅公开库）。
func (s *Service) ListPublicGraph(ctx context.Context) (*GraphData, error) {
	data, err := s.ListGraph(ctx)
	if err != nil {
		return nil, err
	}
	live := make(map[string]bool, len(data.Nodes))
	nodes := make([]GraphNode, 0, len(data.Nodes))
	for _, n := range data.Nodes {
		if n.Dangling {
			continue
		}
		live[n.Slug] = true
		n.Degree = 0
		nodes = append(nodes, n)
	}
	idxBySlug := make(map[string]int, len(nodes))
	for i := range nodes {
		idxBySlug[nodes[i].Slug] = i
	}
	edges := make([]GraphEdge, 0, len(data.Edges))
	for _, e := range data.Edges {
		if !live[e.Source] || !live[e.Target] {
			continue
		}
		edges = append(edges, e)
		nodes[idxBySlug[e.Source]].Degree++
		nodes[idxBySlug[e.Target]].Degree++
	}
	// 度数重算后保持「度大的在前」语义（与 ListGraph 一致的次级排序）
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].Degree != nodes[j].Degree {
			return nodes[i].Degree > nodes[j].Degree
		}
		return nodes[i].Slug < nodes[j].Slug
	})
	return &GraphData{Nodes: nodes, Edges: edges}, nil
}

// ListGraph 构建已发布页的知识图谱：节点按度排序，边按 (source,target) 去重
func (s *Service) ListGraph(ctx context.Context) (*GraphData, error) {
	// 已发布页 → 节点（slug 在已发布集合内唯一，confirm 按 slug 合并保证）
	var pages []domain.WikiPage
	if err := s.scoped(ctx).
		Select("id", "slug", "title", "page_type", "summary").
		Where("status = ?", domain.WikiPageStatusPublished).
		Find(&pages).Error; err != nil {
		return nil, err
	}

	nodeBySlug := make(map[string]*GraphNode, len(pages))
	for i := range pages {
		p := &pages[i]
		nodeBySlug[p.Slug] = &GraphNode{
			Id:       p.Id,
			Slug:     p.Slug,
			Title:    p.Title,
			PageType: p.PageType,
			Summary:  p.Summary,
		}
	}

	// 出链 → 边（只统计已发布页发出的链接）
	// 注意不可给 wiki_links 起别名：GORM 会按模型表名注入软删除条件 wiki_links.delete_time IS NULL；
	// 源页 slug 随 JOIN 直接带出（JOIN 条件已限定源页为已发布，无需 page_id→slug 映射）
	var links []struct {
		FromSlug   string
		ToSlug     string
		AnchorText string
	}
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiLink{}).
		Select("p.slug AS from_slug", "wiki_links.to_slug", "wiki_links.anchor_text").
		Joins("JOIN wiki_pages p ON wiki_links.from_page_id = p.id AND p.status = ? AND p.kb_id = ?", domain.WikiPageStatusPublished, s.kbID).
		Where("wiki_links.kb_id = ?", s.kbID).
		Scan(&links).Error; err != nil {
		return nil, err
	}

	edgeByPair := make(map[[2]string]*GraphEdge, len(links))
	addEdge := func(srcSlug, dstSlug, anchor string) {
		key := [2]string{srcSlug, dstSlug}
		e, ok := edgeByPair[key]
		if !ok {
			e = &GraphEdge{Source: srcSlug, Target: dstSlug}
			edgeByPair[key] = e
		}
		if anchor != "" && !strings.Contains(e.AnchorText, anchor) {
			e.AnchorText = strings.TrimSpace(e.AnchorText + " / " + anchor)
		}
	}

	for _, l := range links {
		if l.ToSlug == l.FromSlug {
			continue // 自链不成边
		}
		// 悬空目标补一个节点（提示待补充或待修正的链接，前端渲染为灰色空心）；
		// 只以 Dangling 布尔标记，不改写 PageType——该字段语义仍属于真实页面
		if _, ok := nodeBySlug[l.ToSlug]; !ok {
			nodeBySlug[l.ToSlug] = &GraphNode{Slug: l.ToSlug, Title: l.ToSlug, Dangling: true}
		}
		addEdge(l.FromSlug, l.ToSlug, l.AnchorText)
	}

	// 汇总输出：度数 + 排序（度大的在前）
	edges := make([]GraphEdge, 0, len(edgeByPair))
	for _, e := range edgeByPair {
		edges = append(edges, *e)
		nodeBySlug[e.Source].Degree++
		nodeBySlug[e.Target].Degree++
	}
	nodes := make([]GraphNode, 0, len(nodeBySlug))
	for _, n := range nodeBySlug {
		nodes = append(nodes, *n)
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Degree != nodes[j].Degree {
			return nodes[i].Degree > nodes[j].Degree
		}
		return nodes[i].Slug < nodes[j].Slug
	})

	return &GraphData{Nodes: nodes, Edges: edges}, nil
}
