package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	wikisvc "txing-ai/internal/service/wiki"
)

const (
	WikiStatsToolName       = "wiki_stats"
	WikiListSourcesToolName = "wiki_list_sources"
	WikiListPagesToolName   = "wiki_list_pages"
	WikiGetPageToolName     = "wiki_get_page"
	WikiOfflinePageToolName = "wiki_offline_page"
	OpsOverviewToolName     = "ops_overview"
)

type wikiStatsReq struct {
	KBKey string `json:"kbKey,omitempty"`
}

type wikiStatsResult struct {
	KnowledgeBases []wikiKBStats `json:"knowledgeBases"`
	TotalSources   int64         `json:"totalSources"`
	TotalPages     int64         `json:"totalPages"`
	PublishedPages int64         `json:"publishedPages"`
	DraftPages     int64         `json:"draftPages"`
	FailedSources  int64         `json:"failedSources"`
}

type wikiKBStats struct {
	KBKey        string           `json:"kbKey"`
	Name         string           `json:"name"`
	Visibility   string           `json:"visibility"`
	SourcesTotal int64            `json:"sourcesTotal"`
	SourcesBy    map[string]int64 `json:"sourcesByStatus"`
	PagesTotal   int64            `json:"pagesTotal"`
	PagesBy      map[string]int64 `json:"pagesByStatus"`
}

func (d OpsToolDeps) agentWikiStats(ctx context.Context, req *wikiStatsReq) (wikiStatsResult, error) {
	if d.DB == nil {
		return wikiStatsResult{}, fmt.Errorf("数据库未初始化")
	}
	var kbs []domain.WikiKB
	q := d.DB.WithContext(ctx).Order("id ASC")
	if strings.TrimSpace(req.KBKey) != "" {
		q = q.Where("kb_key = ?", strings.TrimSpace(req.KBKey))
	}
	if err := q.Find(&kbs).Error; err != nil {
		return wikiStatsResult{}, err
	}
	res := wikiStatsResult{KnowledgeBases: make([]wikiKBStats, 0, len(kbs))}
	for i := range kbs {
		kb := &kbs[i]
		item := wikiKBStats{KBKey: kb.Key, Name: kb.Name, Visibility: kb.Visibility, SourcesBy: map[string]int64{}, PagesBy: map[string]int64{}}
		var srcRows []struct {
			Status string
			Cnt    int64
		}
		if err := d.DB.WithContext(ctx).Model(&domain.WikiSource{}).Select("status, COUNT(*) cnt").Where("kb_id = ?", kb.Id).Group("status").Scan(&srcRows).Error; err != nil {
			return wikiStatsResult{}, err
		}
		for _, r := range srcRows {
			item.SourcesBy[r.Status] = r.Cnt
			item.SourcesTotal += r.Cnt
			res.TotalSources += r.Cnt
			if r.Status == domain.WikiSourceStatusFailed {
				res.FailedSources += r.Cnt
			}
		}
		var pageRows []struct {
			Status string
			Cnt    int64
		}
		if err := d.DB.WithContext(ctx).Model(&domain.WikiPage{}).Select("status, COUNT(*) cnt").Where("kb_id = ?", kb.Id).Group("status").Scan(&pageRows).Error; err != nil {
			return wikiStatsResult{}, err
		}
		for _, r := range pageRows {
			item.PagesBy[r.Status] = r.Cnt
			item.PagesTotal += r.Cnt
			res.TotalPages += r.Cnt
			if r.Status == domain.WikiPageStatusPublished {
				res.PublishedPages += r.Cnt
			}
			if r.Status == domain.WikiPageStatusDraft {
				res.DraftPages += r.Cnt
			}
		}
		res.KnowledgeBases = append(res.KnowledgeBases, item)
	}
	return res, nil
}

type wikiListSourcesReq struct {
	KBKey    string `json:"kbKey,omitempty"` // 缺省 blog
	Status   string `json:"status,omitempty"`
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"pageSize,omitempty"`
}

type wikiSourceItem struct {
	Id          int64      `json:"id"`
	KBID        int64      `json:"kbId"`
	Title       string     `json:"title"`
	SourceType  string     `json:"sourceType"`
	SourceRefId int64      `json:"sourceRefId"`
	Status      string     `json:"status"`
	ErrorMsg    string     `json:"errorMsg,omitempty"`
	IngestedAt  *time.Time `json:"ingestedAt,omitempty"`
	UpdateTime  time.Time  `json:"updateTime"`
}

type wikiListSourcesResult struct {
	Total   int64            `json:"total"`
	Sources []wikiSourceItem `json:"sources"`
}

func (d OpsToolDeps) agentWikiListSources(ctx context.Context, req *wikiListSourcesReq) (wikiListSourcesResult, error) {
	kbKey := strings.TrimSpace(req.KBKey)
	if kbKey == "" {
		kbKey = wikisvc.BlogKBKey()
	}
	kbID, err := wikisvc.ResolveKBID(ctx, d.DB, kbKey)
	if err != nil {
		return wikiListSourcesResult{}, fmt.Errorf("知识库不存在：%s", kbKey)
	}
	page, pageSize := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	q := d.DB.WithContext(ctx).Model(&domain.WikiSource{}).Where("kb_id = ?", kbID)
	if st := strings.TrimSpace(req.Status); st != "" {
		q = q.Where("status = ?", st)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return wikiListSourcesResult{}, err
	}
	var rows []domain.WikiSource
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return wikiListSourcesResult{}, err
	}
	items := make([]wikiSourceItem, 0, len(rows))
	for i := range rows {
		s := &rows[i]
		items = append(items, wikiSourceItem{
			Id: s.Id, KBID: s.KBID, Title: s.Title, SourceType: s.SourceType,
			SourceRefId: s.SourceRefId, Status: s.Status, ErrorMsg: s.ErrorMsg,
			IngestedAt: s.IngestedAt, UpdateTime: s.UpdateTime,
		})
	}
	return wikiListSourcesResult{Total: total, Sources: items}, nil
}

type wikiListPagesReq struct {
	KBKey    string `json:"kbKey,omitempty"`  // 缺省 blog
	Status   string `json:"status,omitempty"` // 缺省 published
	Keyword  string `json:"keyword,omitempty"`
	PageType string `json:"pageType,omitempty"`
	Page     int    `json:"page,omitempty"`
	PageSize int    `json:"pageSize,omitempty"`
}

type wikiPageItem struct {
	Id         int64                  `json:"id"`
	KBID       int64                  `json:"kbId"`
	Slug       string                 `json:"slug"`
	Title      string                 `json:"title"`
	PageType   string                 `json:"pageType"`
	Status     string                 `json:"status"`
	Summary    string                 `json:"summary,omitempty"`
	Version    int                    `json:"version"`
	SourceRefs []domain.WikiSourceRef `json:"sourceRefs,omitempty"`
	UpdateTime time.Time              `json:"updateTime"`
}

type wikiListPagesResult struct {
	Total int64          `json:"total"`
	Pages []wikiPageItem `json:"pages"`
}

func (d OpsToolDeps) agentWikiListPages(ctx context.Context, req *wikiListPagesReq) (wikiListPagesResult, error) {
	kbKey := strings.TrimSpace(req.KBKey)
	if kbKey == "" {
		kbKey = wikisvc.BlogKBKey()
	}
	kbID, err := wikisvc.ResolveKBID(ctx, d.DB, kbKey)
	if err != nil {
		return wikiListPagesResult{}, fmt.Errorf("知识库不存在：%s", kbKey)
	}
	page, pageSize := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	q := d.DB.WithContext(ctx).Model(&domain.WikiPage{}).Where("kb_id = ?", kbID)
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = domain.WikiPageStatusPublished
	}
	if status != "all" {
		q = q.Where("status = ?", status)
	}
	if pt := strings.TrimSpace(req.PageType); pt != "" {
		q = q.Where("page_type = ?", pt)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeBlogLike(kw) + "%"
		q = q.Where("(title LIKE ? OR slug LIKE ? OR summary LIKE ?)", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return wikiListPagesResult{}, err
	}
	var rows []domain.WikiPage
	// 列表不读取大字段 content，控制上下文体积
	if err := q.Select("id, kb_id, slug, title, page_type, status, summary, version, source_refs, update_time").
		Order("update_time DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return wikiListPagesResult{}, err
	}
	items := make([]wikiPageItem, 0, len(rows))
	for i := range rows {
		p := &rows[i]
		items = append(items, wikiPageItem{
			Id: p.Id, KBID: p.KBID, Slug: p.Slug, Title: p.Title, PageType: p.PageType,
			Status: p.Status, Summary: p.Summary, Version: p.Version,
			SourceRefs: p.SourceRefs, UpdateTime: p.UpdateTime,
		})
	}
	return wikiListPagesResult{Total: total, Pages: items}, nil
}

type wikiGetPageReq struct {
	KBKey string `json:"kbKey,omitempty"`
	Id    int64  `json:"id,omitempty"`
	Slug  string `json:"slug,omitempty"`
}

func (d OpsToolDeps) agentWikiGetPage(ctx context.Context, req *wikiGetPageReq) (domain.WikiPage, error) {
	if req.Id <= 0 && strings.TrimSpace(req.Slug) == "" {
		return domain.WikiPage{}, fmt.Errorf("请提供页面 id 或 slug")
	}
	kbKey := strings.TrimSpace(req.KBKey)
	if kbKey == "" {
		kbKey = wikisvc.BlogKBKey()
	}
	kbID, err := wikisvc.ResolveKBID(ctx, d.DB, kbKey)
	if err != nil {
		return domain.WikiPage{}, fmt.Errorf("知识库不存在：%s", kbKey)
	}
	q := d.DB.WithContext(ctx).Where("kb_id = ?", kbID)
	if req.Id > 0 {
		q = q.Where("id = ?", req.Id)
	} else {
		q = q.Where("slug = ?", strings.TrimSpace(req.Slug)).Order("status DESC, id DESC")
	}
	var page domain.WikiPage
	if err := q.First(&page).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.WikiPage{}, fmt.Errorf("知识页不存在")
		}
		return domain.WikiPage{}, err
	}
	return page, nil
}

type wikiOfflinePageReq struct {
	KBKey string `json:"kbKey,omitempty"`
	Id    int64  `json:"id,omitempty"`
	Slug  string `json:"slug,omitempty"`
}

func (d OpsToolDeps) agentWikiOfflinePage(ctx context.Context, req *wikiOfflinePageReq) (AgentToolResult, error) {
	page, err := d.agentWikiGetPage(ctx, &wikiGetPageReq{KBKey: req.KBKey, Id: req.Id, Slug: req.Slug})
	if err != nil {
		return AgentToolResult{Status: "error", Message: err.Error()}, nil
	}
	if page.Status != domain.WikiPageStatusPublished {
		return AgentToolResult{Status: "error", Message: fmt.Sprintf("知识页「%s」当前状态为 %s，只能下线已发布页面", page.Title, page.Status)}, nil
	}
	kbKey := strings.TrimSpace(req.KBKey)
	if kbKey == "" {
		kbKey = wikisvc.BlogKBKey()
	}
	args := map[string]interface{}{"kbKey": kbKey, "id": page.Id}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("下线知识页：%s", page.Title),
		Description:         "下线后公开知识库与问答将不再使用该页面。",
		ConfirmTextRequired: "确认下线",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将下线知识页「%s」（slug: %s, id: %d）", page.Title, page.Slug, page.Id)),
		},
		ConfirmLabel: "确认下线",
	}
	return d.newConfirmationInteraction(ctx, WikiOfflinePageToolName, domain.OpsRiskLevelHigh, args, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  WikiOfflinePageToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[wikiOfflinePageReq](args)
			if err != nil {
				return "", err
			}
			kbKey := strings.TrimSpace(req.KBKey)
			if kbKey == "" {
				kbKey = wikisvc.BlogKBKey()
			}
			kbID, err := wikisvc.ResolveKBID(ctx, deps.DB, kbKey)
			if err != nil {
				return "", err
			}
			wikiSvc, err := wikisvc.NewService(deps.DB, deps.COS)
			if err != nil {
				return "", err
			}
			if err := wikiSvc.WithKB(kbID).OfflinePage(ctx, req.Id); err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 知识页 #%d 已下线。", req.Id), nil
		},
	})
}

type opsOverviewResult struct {
	BlogArticlesByStatus map[string]int64 `json:"blogArticlesByStatus"`
	BlogArticlesTotal    int64            `json:"blogArticlesTotal"`
	WikiSourcesByStatus  map[string]int64 `json:"wikiSourcesByStatus"`
	WikiPagesByStatus    map[string]int64 `json:"wikiPagesByStatus"`
	Websites             int64            `json:"websites"`
	Models               int64            `json:"models"`
	Channels             int64            `json:"channels"`
	Presets              int64            `json:"presets"`
	Users                int64            `json:"users"`
}

func (d OpsToolDeps) agentOpsOverview(ctx context.Context) (opsOverviewResult, error) {
	groupCount := func(model interface{}, field string) (map[string]int64, int64, error) {
		var rows []struct {
			Key string
			Cnt int64
		}
		if err := d.DB.WithContext(ctx).Model(model).Select(field + " as `key`, COUNT(*) cnt").Group(field).Scan(&rows).Error; err != nil {
			return nil, 0, err
		}
		m := map[string]int64{}
		var total int64
		for _, r := range rows {
			m[r.Key] = r.Cnt
			total += r.Cnt
		}
		return m, total, nil
	}
	res := opsOverviewResult{}
	var err error
	if res.BlogArticlesByStatus, res.BlogArticlesTotal, err = groupCount(&domain.BlogArticle{}, "status"); err != nil {
		return res, err
	}
	if res.WikiSourcesByStatus, _, err = groupCount(&domain.WikiSource{}, "status"); err != nil {
		return res, err
	}
	if res.WikiPagesByStatus, _, err = groupCount(&domain.WikiPage{}, "status"); err != nil {
		return res, err
	}
	_ = d.DB.WithContext(ctx).Model(&domain.Website{}).Count(&res.Websites).Error
	_ = d.DB.WithContext(ctx).Model(&domain.Model{}).Count(&res.Models).Error
	_ = d.DB.WithContext(ctx).Model(&domain.Channel{}).Count(&res.Channels).Error
	_ = d.DB.WithContext(ctx).Model(&domain.Preset{}).Count(&res.Presets).Error
	_ = d.DB.WithContext(ctx).Model(&domain.User{}).Count(&res.Users).Error
	return res, nil
}

func wikiAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	stats := must(toolutils.InferTool(
		WikiStatsToolName,
		"查询知识库统计（只读）：各知识库来源状态分布、页面状态分布、总来源数、失败来源数、已发布/草稿页面数。用于健康巡检。",
		deps.agentWikiStats))
	listSources := must(toolutils.InferTool(
		WikiListSourcesToolName,
		"列出知识库来源（只读）：kbKey 缺省 blog；可按 status(pending/ingesting/ingested/failed) 筛选，分页 page/pageSize<=100。返回 sourceId、标题、来源类型/引用ID、状态、错误信息。",
		deps.agentWikiListSources))
	listPages := must(toolutils.InferTool(
		WikiListPagesToolName,
		"列出知识库页面（只读，不返回正文）：kbKey 缺省 blog；status 缺省 published，可传 draft/archived/all；支持 keyword/pageType/分页。返回 id/slug/标题/类型/状态/摘要/来源引用。",
		deps.agentWikiListPages))
	getPage := must(toolutils.InferTool(
		WikiGetPageToolName,
		"获取知识页全文（只读）：kbKey 缺省 blog；按 id 或 slug 查询。",
		deps.agentWikiGetPage))
	offline := must(toolutils.InferTool(
		WikiOfflinePageToolName,
		"下线已发布知识页（高风险写操作，生成需输入确认文本的统一确认卡片）：传入 kbKey(缺省 blog)+id 或 slug；仅在用户明确要求下线知识页时使用。",
		deps.agentWikiOfflinePage))
	overview := must(toolutils.InferTool(
		OpsOverviewToolName,
		"查询运营总览统计（只读）：博客文章/知识库来源/知识页状态分布，以及网站/模型/渠道/助手/用户总数。适合回答整体运营状态问题。",
		func(ctx context.Context, _ *struct{}) (opsOverviewResult, error) {
			return deps.agentOpsOverview(ctx)
		}))
	return []tool.BaseTool{stats, listSources, listPages, getPage, offline, overview}
}
