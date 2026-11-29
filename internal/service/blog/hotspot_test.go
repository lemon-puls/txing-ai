package blog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging"
)

// ==================== 纯函数：URL 规范化 / 哈希 / 热度 ====================

func TestNormalizeHotspotURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://Example.com/A/", "https://example.com/A"},
		{"https://example.com/a?utm_source=x&utm_medium=y&id=1", "https://example.com/a?id=1"},
		{"https://example.com/a#section", "https://example.com/a"},
		{"https://example.com/a/", "https://example.com/a"},
		{"http://EXAMPLE.com:443/x?UTM_CAMPAIGN=z", "http://example.com:443/x"},
		{"https://example.com/", "https://example.com"},
		{"https://example.com", "https://example.com"},
	}
	for _, c := range cases {
		got, err := NormalizeHotspotURL(c.in)
		if err != nil {
			t.Fatalf("Normalize(%q) err: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"", "not-a-url", "ftp://example.com/x", "/relative/path"} {
		if _, err := NormalizeHotspotURL(bad); err == nil {
			t.Errorf("Normalize(%q) 应报错", bad)
		}
	}
}

func TestHotspotURLHash(t *testing.T) {
	a, _ := NormalizeHotspotURL("https://example.com/a/?utm_source=x")
	b, _ := NormalizeHotspotURL("HTTPS://EXAMPLE.COM/a")
	if HotspotURLHash(a) != HotspotURLHash(b) {
		t.Fatalf("规范化后哈希应一致：%s vs %s", a, b)
	}
	if HotspotURLHash(a) == HotspotURLHash("https://example.com/b") {
		t.Fatal("不同 URL 哈希不应相同")
	}
	if len(HotspotURLHash(a)) != 40 {
		t.Fatalf("SHA1 hex 应为 40 字符：%s", HotspotURLHash(a))
	}
}

func TestComputeHeat(t *testing.T) {
	cases := []struct {
		rerank            float64
		authority, source int
		ai                int
		want              int
	}{
		{3, 4, 3, 100, 100}, // 满分：40+15+15+30
		{0, 0, 1, 0, 5},     // 全零：仅单源保底 5
		{3, 4, 1, 100, 90},  // 单源：40+15+5+30
		{2.5, 3, 2, 85, 80}, // 33.3+11.25+10+25.5 → 80
		{-1, -1, 0, -5, 5},  // 越界夹紧：rerank/authority 归零，单源 5
		{9, 9, 9, 999, 100}, // 上限夹紧：40+15+15+30
	}
	for _, c := range cases {
		if got := ComputeHeat(c.rerank, c.authority, c.source, c.ai); got != c.want {
			t.Errorf("ComputeHeat(%v,%d,%d,%d) = %d, want %d",
				c.rerank, c.authority, c.source, c.ai, got, c.want)
		}
	}
}

// ==================== 纯函数：去重 / 热度 / 配额过滤 ====================

func TestDedupeHotspotCandidates(t *testing.T) {
	cands := []hotspotCandidate{
		{URL: "https://example.com/a?utm_source=1", Title: "A", Kind: domain.HotspotKindNews,
			RerankScore: 3, Authority: 4, AiScore: 100},
		// 与 A 同一 URL（大小写+尾斜杠差异），多源计数应合并
		{URL: "https://EXAMPLE.com/a/", Title: "A(重复)", Kind: domain.HotspotKindNews,
			RerankScore: 2, Authority: 1, AiScore: 50, Sources: 2},
		{URL: "https://example.com/b", Title: "B", Kind: domain.HotspotKindProject,
			RerankScore: 2, Authority: 3, AiScore: 70, Sources: 2},
		{URL: "https://example.com/low", Title: "低热度", Kind: domain.HotspotKindNews,
			RerankScore: 0, Authority: 0, AiScore: 10},
		{URL: "not-a-url", Title: "坏 URL"},
	}
	got := DedupeHotspotCandidates(cands, 60, 10)
	if len(got) != 2 {
		t.Fatalf("应保留 2 条（去重+过滤），实际 %d：%+v", len(got), got)
	}
	if got[0].URL != "https://example.com/a" {
		t.Fatalf("热度最高应为 A，实际 %s", got[0].URL)
	}
	if got[0].Sources != 2 || got[0].Title != "A" {
		t.Fatalf("A 应合并多源计数且保留首个标题：%+v", got[0])
	}
	if got[0].Heat != 95 { // 40+15+10+30
		t.Fatalf("A 的热度应为 95，实际 %d", got[0].Heat)
	}
	// URL 规范化后的哈希应一致
	if got[0].UrlHash != HotspotURLHash("https://example.com/a") {
		t.Fatalf("UrlHash 应基于规范化 URL：%s", got[0].UrlHash)
	}

	// 总量配额：maxItems=1 只留热度最高的
	if got := DedupeHotspotCandidates(cands, 60, 1); len(got) != 1 || got[0].URL != "https://example.com/a" {
		t.Fatalf("配额截断失败：%+v", got)
	}
}

func TestBuildHotspotQuery(t *testing.T) {
	got := buildHotspotQuery("AI 新闻 after:{date} lang:zh", []string{"csdn.net", " jianshu.com "}, "2026-11-14")
	want := "AI 新闻 after:2026-11-14 lang:zh -site:csdn.net -site:jianshu.com"
	if got != want {
		t.Fatalf("buildHotspotQuery = %q, want %q", got, want)
	}
}

// ==================== 设置校验 ====================

func TestApplyHotspotSettings(t *testing.T) {
	row := &domain.BlogHotspotSettings{Id: 1, ScheduleTime: "08:00", Timezone: "Asia/Shanghai", Provider: domain.HotspotProviderMock}

	// 非法时间
	err := applyHotspotSettings(row, &dto.HotspotSettingsReq{ScheduleTime: "8点"})
	if !errors.Is(err, ErrHotspotScheduleInvalid) {
		t.Fatalf("应报时间格式错误：%v", err)
	}
	// 合法时间（支持 8:00 / 08:00）
	if err := applyHotspotSettings(row, &dto.HotspotSettingsReq{ScheduleTime: "8:05"}); err != nil {
		t.Fatalf("8:05 应合法：%v", err)
	}
	if row.ScheduleTime != "8:05" {
		t.Fatalf("时间未更新：%s", row.ScheduleTime)
	}
	// 非法时区
	if err := applyHotspotSettings(row, &dto.HotspotSettingsReq{Timezone: "Not/AZone"}); !errors.Is(err, ErrHotspotTimezoneInvalid) {
		t.Fatalf("应报时区错误：%v", err)
	}
	// 启用领域缺名称
	err = applyHotspotSettings(row, &dto.HotspotSettingsReq{Domains: []dto.HotspotDomainReq{{Key: "ai", Enabled: true}}})
	if !errors.Is(err, ErrHotspotDomainInvalid) {
		t.Fatalf("应报领域配置错误：%v", err)
	}
	// 正常保存领域 + 排除站点 + 数值
	err = applyHotspotSettings(row, &dto.HotspotSettingsReq{
		Enabled: true, MaxItems: 20, MinHeat: 55, RetainDays: 30,
		MaxSearchCalls: 10, MaxFetchCalls: 12, MaxModelTokens: 50000,
		Domains:      []dto.HotspotDomainReq{{Key: "ai", Name: "AI", Enabled: true, Queries: []string{"AI after:{date}"}}},
		ExcludeSites: []string{"csdn.net", "", "juejin.cn"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !row.Enabled || row.MaxItems != 20 || row.MinHeat != 55 || row.RetainDays != 30 ||
		row.MaxSearchCalls != 10 || row.MaxFetchCalls != 12 || row.MaxModelTokens != 50000 {
		t.Fatalf("字段未应用：%+v", row)
	}
	if domains := parseHotspotDomains(row.Domains); len(domains) != 1 || domains[0].Key != "ai" || len(domains[0].Queries) != 1 {
		t.Fatalf("领域 JSON 不符：%s", row.Domains)
	}
	if sites := parseHotspotExcludeSites(row.ExcludeSites); len(sites) != 2 {
		t.Fatalf("排除站点应过滤空串：%s", row.ExcludeSites)
	}

	// Key：非空才加密更新，空串保持不变
	if err := applyHotspotSettings(row, &dto.HotspotSettingsReq{ProviderKey: "sk-secret"}); err != nil {
		t.Fatal(err)
	}
	if row.ProviderKeyEnc == "" || strings.Contains(row.ProviderKeyEnc, "sk-secret") {
		t.Fatalf("Key 应加密落库：%s", row.ProviderKeyEnc)
	}
	decrypted, derr := decryptSyncCredential(row.ProviderKeyEnc)
	if derr != nil || decrypted != "sk-secret" {
		t.Fatalf("密文应可解密还原：%v %q", derr, decrypted)
	}
	saved := row.ProviderKeyEnc
	if err := applyHotspotSettings(row, &dto.HotspotSettingsReq{}); err != nil {
		t.Fatal(err)
	}
	if row.ProviderKeyEnc != saved {
		t.Fatal("providerKey 为空时不应更新密钥")
	}

	// 切换 deepseek 但从未配置 Key → 拦截
	bare := &domain.BlogHotspotSettings{Provider: domain.HotspotProviderMock}
	err = applyHotspotSettings(bare, &dto.HotspotSettingsReq{Provider: "deepseek"})
	if !errors.Is(err, ErrHotspotProviderKey) {
		t.Fatalf("deepseek 缺 Key 应拦截：%v", err)
	}
}

// ==================== Provider ====================

func TestMockProvider(t *testing.T) {
	p := mockProvider{}
	results, err := p.Search(context.Background(), "query", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 3 || len(results) > 4 {
		t.Fatalf("mock 应返回 3-4 条固定结果，实际 %d", len(results))
	}
	seen := map[string]bool{}
	// LLM 会给 ai_score：按 100/85/60/80 顺序假设，验证至少 3 条能过默认阈值
	aiScores := []int{100, 85, 60, 80}
	pass := 0
	for i, r := range results {
		norm, nerr := NormalizeHotspotURL(r.URL)
		if nerr != nil {
			t.Fatalf("mock URL 不合法：%q", r.URL)
		}
		if seen[norm] {
			t.Fatalf("mock URL 应可去重（重复）：%s", norm)
		}
		seen[norm] = true
		if r.RerankScore <= 0 || r.SiteName == "" || r.Date == "" {
			t.Fatalf("mock 结果缺 rerank/site_name/date：%+v", r)
		}
		if i < len(aiScores) && ComputeHeat(r.RerankScore, r.Authority, 1, aiScores[i]) >= 60 {
			pass++
		}
	}
	if pass < 3 {
		t.Fatalf("mock 应至少 3 条过默认热度阈值，实际 %d", pass)
	}
	fetch, err := p.Fetch(context.Background(), "https://example.com/x")
	if err != nil || fetch.Title == "" || !strings.Contains(fetch.Content, "Markdown") {
		t.Fatalf("mock fetch 应返回固定 Markdown：%+v %v", fetch, err)
	}
	if p.Name() != "mock" {
		t.Fatalf("Name = %q", p.Name())
	}
}

// deepseekProvider：408/429/5xx 重试一次；其余 4xx 不重试；402 报余额不足
func TestDeepseekProviderRetryPolicy(t *testing.T) {
	newSrv := func(statuses []int, record *[]string) *httptest.Server {
		idx := 0
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer sk-test" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if record != nil {
				*record = append(*record, r.URL.Path)
			}
			status := statuses[minInt(idx, len(statuses)-1)]
			idx++
			w.WriteHeader(status)
			w.Write([]byte(`{"results":[]}`))
		}))
	}

	// 500 → 重试一次后成功
	var paths []string
	srv := newSrv([]int{500, 200}, &paths)
	defer srv.Close()
	p := &deepseekProvider{base: srv.URL, key: "sk-test", client: srv.Client()}
	results, err := p.Search(context.Background(), "q", 5)
	if err != nil || len(results) != 0 {
		t.Fatalf("500 重试后应成功：%v", err)
	}
	if len(paths) != 2 || paths[0] != "/v1/tools/search" {
		t.Fatalf("应重试一次且路径正确：%v", paths)
	}

	// 400 → 不重试
	paths = nil
	srv2 := newSrv([]int{400, 200}, &paths)
	defer srv2.Close()
	p2 := &deepseekProvider{base: srv2.URL, key: "sk-test", client: srv2.Client()}
	if _, err := p2.Search(context.Background(), "q", 5); err == nil || len(paths) != 1 {
		t.Fatalf("400 不应重试：%v paths=%v", err, paths)
	}

	// 402 → 明确余额错误
	paths = nil
	srv3 := newSrv([]int{402}, &paths)
	defer srv3.Close()
	p3 := &deepseekProvider{base: srv3.URL, key: "sk-test", client: srv3.Client()}
	_, err = p3.Fetch(context.Background(), "https://a.com/x")
	if !errors.Is(err, ErrHotspotBalance) || len(paths) != 1 {
		t.Fatalf("402 应返回余额错误且不重试：%v paths=%v", err, paths)
	}

	// 429 → 重试一次
	paths = nil
	srv4 := newSrv([]int{429, 429}, &paths)
	defer srv4.Close()
	p4 := &deepseekProvider{base: srv4.URL, key: "sk-test", client: srv4.Client()}
	_, err = p4.Search(context.Background(), "q", 5)
	if err == nil || len(paths) != 2 {
		t.Fatalf("429 应重试一次：%v paths=%v", err, paths)
	}
}

func minInt(a, b int) int {
	if a <= b {
		return a
	}
	return b
}

// ==================== 日报拼装 ====================

func TestBuildHotspotHTMLAndMarkdown(t *testing.T) {
	newItem := func(id int64, title, summary, kind string, heat int) domain.BlogHotspotItem {
		return domain.BlogHotspotItem{
			BaseModel: domain.BaseModel{Id: id},
			Anchor:    fmt.Sprintf("hotspot-%d", id),
			Title:     title, Summary: summary, Kind: kind, Heat: heat,
			Url: "https://example.com/x", SiteName: "Example <News>",
		}
	}
	news := []domain.BlogHotspotItem{newItem(42, "新闻标题", `<script>alert("x")</script> & 需转义`, domain.HotspotKindNews, 90)}
	projects := []domain.BlogHotspotItem{newItem(43, "项目标题", "正常介绍", domain.HotspotKindProject, 76)}
	recurring := []HotspotRecurringEntry{{Title: "旧热点", Line: "再次热门", URL: "https://old.com/a"}}

	htmlOut := BuildHotspotHTML("2026-11-15", "AI 与大模型、开源项目", news, projects, recurring)
	// 锚点存在且与条目 ID 对应
	if !strings.Contains(htmlOut, `<a id="hotspot-42"></a>`) || !strings.Contains(htmlOut, `<a id="hotspot-43"></a>`) {
		t.Fatalf("锚点缺失：\n%s", htmlOut)
	}
	// intro 必须转义
	if strings.Contains(htmlOut, "<script>") {
		t.Fatalf("intro 未转义：\n%s", htmlOut)
	}
	if !strings.Contains(htmlOut, "&lt;script&gt;") || !strings.Contains(htmlOut, "&amp;") {
		t.Fatalf("转义结果不符：\n%s", htmlOut)
	}
	// 站点名转义
	if strings.Contains(htmlOut, "Example <News>") {
		t.Fatal("站点名未转义")
	}
	// 三个 H2 节齐全 + meta 行
	for _, want := range []string{"<h2>技术新闻</h2>", "<h2>热点开源项目</h2>", "<h2>持续关注</h2>", "AI 助手自动收集生成", "共 2 条热点"} {
		if !strings.Contains(htmlOut, want) {
			t.Fatalf("缺少 %q：\n%s", want, htmlOut)
		}
	}
	// 原文链接带安全属性
	if !strings.Contains(htmlOut, `rel="noopener nofollow"`) {
		t.Fatalf("原文链接缺少 rel 属性：\n%s", htmlOut)
	}

	md := BuildHotspotMarkdown("2026-11-15", "AI", news, projects, recurring)
	// 详情页渲染 Markdown 快照，锚点必须同时写进 Markdown
	if !strings.Contains(md, `<a id="hotspot-42"></a>`) || !strings.Contains(md, `<a id="hotspot-43"></a>`) {
		t.Fatalf("Markdown 缺少锚点：\n%s", md)
	}
	for _, want := range []string{"# 2026-11-15 技术热点日报", "## 技术新闻", "## 热点开源项目", "## 持续关注", "旧热点"} {
		if !strings.Contains(md, want) {
			t.Fatalf("Markdown 缺少 %q：\n%s", want, md)
		}
	}

	// 空项目节应整节省略；无持续关注时不出现该节
	emptyProjects := BuildHotspotHTML("2026-11-15", "", news, nil, nil)
	if strings.Contains(emptyProjects, "热点开源项目") || strings.Contains(emptyProjects, "持续关注") {
		t.Fatalf("空节应省略：\n%s", emptyProjects)
	}
}

// ==================== 全链路（DryRun DB + 注入假实现） ====================

type capturedWrite struct {
	Op    string // create / update
	Table string
	Dest  any
}

// newDryRunDB 构造不落库的 gorm（DryRun + 懒连接），并挂捕获回调记录写入与查询 SQL，
// 使全链路测试无需真实 MySQL 即可跑通（含断言写入行与分发过滤条件）。
// SkipDefaultTransaction 必须开：gorm 默认给每次写包一层事务，事务 Begin 会真实拨号挂死。
// hotspotTestSettings 测试用设置：provider 固定 mock，其余用默认值
func hotspotTestSettings() *domain.BlogHotspotSettings {
	return &domain.BlogHotspotSettings{
		Id: 1, ScheduleTime: "08:00", Timezone: "Asia/Shanghai",
		MaxItems: hotspotDefaultMaxItems, MinHeat: hotspotDefaultMinHeat,
		RetainDays: hotspotDefaultRetainDays, Domains: defaultHotspotDomainsJSON(), ExcludeSites: "[]",
		MaxSearchCalls: hotspotDefaultMaxSearchCalls, MaxFetchCalls: hotspotDefaultMaxFetchCalls,
		MaxModelTokens: hotspotDefaultMaxModelTokens,
		Provider:       domain.HotspotProviderMock, ProviderBaseURL: "https://api.deepseek.com",
	}
}

func newDryRunDB(t *testing.T) (*gorm.DB, *[]capturedWrite, *[]string) {
	t.Helper()
	dsn := "txing:txing@tcp(127.0.0.1:1)/txing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: dsn, SkipInitializeWithVersion: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatalf("打开 DryRun DB 失败: %v", err)
	}
	writes := &[]capturedWrite{}
	sqls := &[]string{}
	if err := db.Callback().Create().After("gorm:create").Register("test:cap_create", func(tx *gorm.DB) {
		*writes = append(*writes, capturedWrite{Op: "create", Table: tx.Statement.Table, Dest: tx.Statement.Dest})
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Update().After("gorm:update").Register("test:cap_update", func(tx *gorm.DB) {
		*writes = append(*writes, capturedWrite{Op: "update", Table: tx.Statement.Table, Dest: tx.Statement.Dest})
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Query().After("gorm:query").Register("test:cap_sql", func(tx *gorm.DB) {
		if sql := tx.Statement.SQL.String(); sql != "" {
			*sqls = append(*sqls, sql)
		}
	}); err != nil {
		t.Fatal(err)
	}
	return db, writes, sqls
}

func writesToTable(writes []capturedWrite, op, table string) []capturedWrite {
	out := make([]capturedWrite, 0, 2)
	for _, w := range writes {
		if w.Table == table && (op == "" || w.Op == op) {
			out = append(out, w)
		}
	}
	return out
}

func TestRunHotspotCollectionFullChain(t *testing.T) {
	db, writes, _ := newDryRunDB(t)
	s := NewService(db)
	s.hotspotSettingsOverride = hotspotTestSettings()
	s.hotspotTrendingFn = func(context.Context) ([]GitHubTrendingRepo, error) { return nil, nil }
	s.hotspotProjectMetaFn = func(context.Context, *domain.BlogHotspotSettings, []hotspotCandidate) (*HotspotWriteResult, error) {
		return &HotspotWriteResult{CnNames: map[string]string{}, Tags: map[string][]string{}, Examples: map[string][]string{}}, nil
	}
	const runDate = "2026-11-15"

	// 假采集：2 条入选（1 新闻 + 1 项目，含重复 URL 合并多源）、1 条低热度被过滤、1 条坏 URL
	s.hotspotCollectFn = func(ctx context.Context, req *HotspotCollectRequest) (*HotspotCollectOutcome, error) {
		if req.Settings == nil || req.Provider == nil {
			t.Error("采集请求应携带设置与供应商")
		}
		return &HotspotCollectOutcome{
			Candidates: []hotspotCandidate{
				{URL: "https://Example.com/news/a/?utm_source=x#top", Title: "新闻A", Kind: domain.HotspotKindNews,
					Domain: "ai", AiScore: 100, RerankScore: 3, Authority: 4, Snippet: "原始摘要A"},
				// 与上一条规范化后相同 → 合并多源
				{URL: "https://example.com/news/a", Title: "新闻A重复", Kind: domain.HotspotKindNews, Sources: 2},
				{URL: "https://example.com/oss/b/", Title: "项目B", Kind: domain.HotspotKindProject,
					Domain: "opensource", AiScore: 80, RerankScore: 2.4, Authority: 4},
				{URL: "https://example.com/news/low", Title: "低热度", Kind: domain.HotspotKindNews, AiScore: 10},
				{URL: "bad-url", Title: "坏URL"},
			},
			SearchCalls: 3, FetchCalls: 2, Tokens: 1000,
		}, nil
	}
	// 假写作：intro 含需转义字符
	s.hotspotWriteFn = func(ctx context.Context, req *HotspotWriteRequest) (*HotspotWriteResult, error) {
		if len(req.News) != 1 || len(req.Projects) != 1 {
			t.Errorf("写作输入应为 1 新闻 + 1 项目，实际 %d/%d", len(req.News), len(req.Projects))
		}
		return &HotspotWriteResult{
			Intros: map[string]string{
				"https://example.com/news/a": `<b>重点</b> & "报道"`,
				"https://example.com/oss/b":  "项目 B 的介绍",
			},
			RecurringLines: map[string]string{},
			Tokens:         500,
		}, nil
	}
	var published *HotspotPublishRequest
	s.hotspotPublishFn = func(ctx context.Context, req *HotspotPublishRequest) (int64, error) {
		published = req
		return 77, nil
	}

	out, err := s.RunHotspotCollection(context.Background(), runDate, domain.HotspotTriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	if out == nil {
		t.Fatal("应返回运行记录")
	}

	// run 统计
	if out.Status != domain.HotspotRunSuccess {
		t.Fatalf("状态应为 success，实际 %s（err=%s）", out.Status, out.Error)
	}
	if out.SearchCalls != 3 || out.FetchCalls != 2 {
		t.Fatalf("工具计数不符：search=%d fetch=%d", out.SearchCalls, out.FetchCalls)
	}
	if out.EstCostFen != 2 { // (3+2)/2
		t.Fatalf("est_cost_fen 应为 2，实际 %d", out.EstCostFen)
	}
	if out.EstCostYuan != "0.02" {
		t.Fatalf("estCostYuan = %q", out.EstCostYuan)
	}
	if out.ItemCount != 2 {
		t.Fatalf("item_count 应为 2，实际 %d", out.ItemCount)
	}
	if out.ModelTokens != 1500 {
		t.Fatalf("token 应为采集+写作之和，实际 %d", out.ModelTokens)
	}

	// 日报文章：假发布收到的 payload
	if published == nil {
		t.Fatal("发布函数未被调用")
	}
	if published.Title != runDate+" 技术热点日报" || published.Slug != "hotspot-"+runDate {
		t.Fatalf("标题/slug 不符：%q %q", published.Title, published.Slug)
	}
	anchorRe := regexp.MustCompile(`<a id="hotspot-\d+"></a>`)
	if n := len(anchorRe.FindAllString(published.HTML, -1)); n != 2 {
		t.Fatalf("HTML 应含 2 个锚点，实际 %d：\n%s", n, published.HTML)
	}
	if strings.Contains(published.HTML, "<b>重点</b>") {
		t.Fatal("intro 未做 html 转义")
	}
	if !strings.Contains(published.HTML, "&lt;b&gt;重点&lt;/b&gt;") {
		t.Fatalf("转义结果不符：\n%s", published.HTML)
	}
	if !strings.Contains(published.MD, "新闻A") {
		t.Fatalf("Markdown 镜像缺正文：\n%s", published.MD)
	}
	if n := len(anchorRe.FindAllString(published.MD, -1)); n != 2 {
		t.Fatalf("Markdown 应含 2 个锚点，实际 %d：\n%s", n, published.MD)
	}

	// 条目落库：2 行新条目（低热度/坏 URL 被过滤），哈希与转义后的 intro 落库
	itemCreates := writesToTable(*writes, "create", "blog_hotspot_items")
	if len(itemCreates) != 2 {
		t.Fatalf("应插入 2 条条目，实际 %d", len(itemCreates))
	}
	for _, w := range itemCreates {
		row := w.Dest.(*domain.BlogHotspotItem)
		if row.UrlHash == "" || row.Title == "" {
			t.Fatalf("条目缺 url_hash/title：%+v", row)
		}
		if row.Summary == "" {
			t.Fatalf("条目应带回填介绍：%+v", row)
		}
		if row.Status != domain.HotspotItemActive {
			t.Fatalf("新条目应为 active：%+v", row)
		}
	}
	// 锚点回写（Updates map）
	sawAnchor := false
	for _, w := range *writes {
		if m, ok := w.Dest.(map[string]any); ok {
			if _, has := m["anchor"]; has {
				sawAnchor = true
			}
		}
	}
	if !sawAnchor {
		t.Fatal("应有 anchor 回写")
	}

	// 运行记录终态落库（Save 捕获的 run 行）
	sawRun := false
	for _, w := range *writes {
		if row, ok := w.Dest.(*domain.BlogHotspotRun); ok && row.Status == domain.HotspotRunSuccess {
			sawRun = true
			if row.ArticleId != 77 || row.SearchCalls != 3 || row.EstCostFen != 2 {
				t.Fatalf("run 行统计不符：%+v", row)
			}
		}
	}
	if !sawRun {
		t.Fatal("应保存 success 终态的 run 行")
	}
	// 发布被替换为假实现：不应出现 blog_articles 写入
	if len(writesToTable(*writes, "", "blog_articles")) != 0 {
		t.Fatal("注入假发布后不应写 blog_articles")
	}
}

func TestRunHotspotCollectionReentrancy(t *testing.T) {
	db, _, _ := newDryRunDB(t)
	s := NewService(db)
	hotspotRunning.Store(true) // 模拟已有任务在运行
	t.Cleanup(func() { hotspotRunning.Store(false) })
	if _, err := s.RunHotspotCollection(context.Background(), "2026-11-15", "manual"); !errors.Is(err, ErrHotspotRunning) {
		t.Fatalf("应返回重入错误：%v", err)
	}
}

// 并发触发只允许一个进入（atomic CAS）
func TestRunHotspotCollectionConcurrentClaim(t *testing.T) {
	db, _, _ := newDryRunDB(t)
	s := NewService(db)
	s.hotspotSettingsOverride = hotspotTestSettings()
	s.hotspotTrendingFn = func(context.Context) ([]GitHubTrendingRepo, error) { return nil, nil }
	s.hotspotProjectMetaFn = func(context.Context, *domain.BlogHotspotSettings, []hotspotCandidate) (*HotspotWriteResult, error) {
		return &HotspotWriteResult{CnNames: map[string]string{}, Tags: map[string][]string{}, Examples: map[string][]string{}}, nil
	}
	var entered atomic.Int32
	release := make(chan struct{})
	s.hotspotCollectFn = func(ctx context.Context, req *HotspotCollectRequest) (*HotspotCollectOutcome, error) {
		entered.Add(1)
		<-release // 阻塞执行，制造并发窗口
		return &HotspotCollectOutcome{SearchCalls: 1, FetchCalls: 0, Tokens: 10}, nil
	}
	s.hotspotWriteFn = func(ctx context.Context, req *HotspotWriteRequest) (*HotspotWriteResult, error) {
		return &HotspotWriteResult{Intros: map[string]string{}, RecurringLines: map[string]string{}}, nil
	}
	s.hotspotPublishFn = func(ctx context.Context, req *HotspotPublishRequest) (int64, error) {
		return 1, nil
	}
	done := make(chan error, 2)
	go func() { _, err := s.RunHotspotCollection(context.Background(), "2026-11-15", "manual"); done <- err }()
	go func() { _, err := s.RunHotspotCollection(context.Background(), "2026-11-15", "manual"); done <- err }()
	// 先到的必然是 CAS 失败方的重入错误；放行后执行方才能完成
	errRejected := <-done
	if !errors.Is(errRejected, ErrHotspotRunning) {
		t.Fatalf("并发第二次触发应被拒：%v", errRejected)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("首个采集应正常完成：%v", err)
	}
	if entered.Load() != 1 {
		t.Fatalf("应只有一个采集进入执行，实际 %d", entered.Load())
	}
}

// ==================== 调度辅助 ====================

func TestParseHotspotScheduleAndDue(t *testing.T) {
	if hh, mm, ok := parseHotspotSchedule("08:05"); !ok || hh != 8 || mm != 5 {
		t.Fatalf("08:05 解析失败：%d %d %v", hh, mm, ok)
	}
	if _, _, ok := parseHotspotSchedule("25:00"); ok {
		t.Fatal("25:00 应非法")
	}
	now := time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC)
	if !hotspotPassedSchedule(now, "08:00") {
		t.Fatal("8:00 整点应已到计划时间")
	}
	if hotspotPassedSchedule(now.Add(-time.Minute), "08:00") {
		t.Fatal("7:59 不应触发")
	}
	run := &domain.BlogHotspotRun{RetryCount: 1, StartedAt: now.Add(-20 * time.Minute)}
	if !hotspotRetryDue(run, now) {
		t.Fatal("距上次尝试 20 分钟应可重试")
	}
	run.FinishedAt = &now
	if hotspotRetryDue(run, now.Add(-5*time.Minute)) {
		t.Fatal("结束后 5 分钟不应重试")
	}
}

// ==================== 分发边界：SQL 层验证（DryRun 捕获查询） ====================

// TestDispatchExcludesAIArticles 验证各公开分发查询的 SQL 均带 ai_generated 过滤。
// DryRun 模式只生成 SQL 不执行（懒连接），足以验证过滤条件存在；
// 数据级断言（真实排除行为）由 BLOG_DB_DSN 集成测试覆盖。
func TestDispatchExcludesAIArticles(t *testing.T) {
	cases := []struct {
		name string
		run  func(s *Service) error
	}{
		{"ListPublic", func(s *Service) error {
			_, err := s.ListPublic(context.Background(), &dto.BlogListReq{})
			return err
		}},
		{"ListPublicKeyword", func(s *Service) error {
			_, err := s.ListPublic(context.Background(), &dto.BlogListReq{Keyword: "go"})
			return err
		}},
		{"Recommendations", func(s *Service) error {
			_, err := s.Recommendations(context.Background(), &dto.BlogRecommendReq{})
			return err
		}},
		// ListTags/ListSeries/ListArchive 走 Table(...).Scan 聚合，gorm DryRun 不支持（ErrDryRunModeUnsupported），
		// 其 ai_generated 过滤由 TestHotspotFullChainIntegration 用真实 MySQL 验证。
		{"RSS", func(s *Service) error {
			_, err := s.RSS(context.Background(), "https://example.com")
			return err
		}},
		{"Sitemap", func(s *Service) error {
			_, err := s.Sitemap(context.Background(), "https://example.com")
			return err
		}},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			db, _, sqls := newDryRunDB(t)
			s := NewService(db)
			if err := c.run(s); err != nil {
				t.Fatalf("执行失败: %v", err)
			}
			joined := strings.Join(*sqls, "\n")
			if !strings.Contains(joined, "ai_generated") {
				t.Fatalf("%s 的 SQL 缺少 ai_generated 过滤：\n%s", c.name, joined)
			}
		})
	}
}

// ==================== 集成测试（需要真实 MySQL，默认跳过） ====================
// 运行：
//
//	BLOG_DB_DSN='user:pass@tcp(127.0.0.1:3306)/txing_ai?charset=utf8mb4&parseTime=True&loc=Local' \
//	  go test ./internal/service/blog -run TestHotspotFullChainIntegration -v
//
// 覆盖：mock provider 全链路（假 collect/write + 真实发布落库）、条目/锚点/持续关注、
// 同日重跑复用文章、公开列表/RSS 不出现 ai_generated 文章。测试结束清理数据。

func TestHotspotFullChainIntegration(t *testing.T) {
	dsn := os.Getenv("BLOG_DB_DSN")
	if dsn == "" {
		t.Skip("BLOG_DB_DSN not set; skipping hotspot integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&domain.BlogHotspotSettings{}, &domain.BlogHotspotRun{},
		&domain.BlogHotspotItem{}, &domain.BlogArticle{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	s := NewService(db)
	s.hotspotSettingsOverride = hotspotTestSettings()
	s.hotspotTrendingFn = func(context.Context) ([]GitHubTrendingRepo, error) { return nil, nil }
	s.hotspotProjectMetaFn = func(context.Context, *domain.BlogHotspotSettings, []hotspotCandidate) (*HotspotWriteResult, error) {
		return &HotspotWriteResult{CnNames: map[string]string{}, Tags: map[string][]string{}, Examples: map[string][]string{}}, nil
	}
	ctx := context.Background()
	runDate := time.Now().Format("2006-01-02")
	slug := hotspotArticleSlug(runDate)

	// 预置一条往期条目（持续关注路径）
	recurringURL := "https://example.com/oss/rust-vector-db"
	recurringHash := HotspotURLHash(mustNormalize(t, recurringURL))
	old := domain.BlogHotspotItem{
		UrlHash: recurringHash, Url: recurringURL, Title: "旧条目",
		Kind: domain.HotspotKindProject, Heat: 70, Status: domain.HotspotItemActive,
		FirstSeenAt: time.Now().AddDate(0, 0, -3), LastSeenAt: time.Now().AddDate(0, 0, -3),
	}
	// 软删除行仍占 url_hash 唯一索引：测试清理必须 Unscoped
	if err := db.Unscoped().Where("url_hash = ?", recurringHash).Delete(&domain.BlogHotspotItem{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&old).Error; err != nil {
		t.Fatal(err)
	}
	defer func() { // 清理（含对照文章/标签/系列，全部硬删，避免唯一索引残留）
		var ids []int64
		db.Unscoped().Model(&domain.BlogArticle{}).
			Where("slug IN ?", []string{slug, "hotspot-it-control"}).Pluck("id", &ids)
		if len(ids) > 0 {
			db.Unscoped().Where("article_id IN ?", ids).Delete(&domain.BlogArticleTag{})
			db.Unscoped().Where("article_id IN ?", ids).Delete(&domain.BlogArticleVersion{})
		}
		db.Unscoped().Where("slug IN ?", []string{slug, "hotspot-it-control"}).Delete(&domain.BlogArticle{})
		db.Unscoped().Where("slug IN ?", []string{"hotspot-it-tag"}).Delete(&domain.BlogTag{})
		db.Unscoped().Where("slug IN ?", []string{"hotspot-it-series"}).Delete(&domain.BlogSeries{})
		db.Unscoped().Where("url_hash IN ?", []string{recurringHash, HotspotURLHash(mustNormalize(t, "https://example.com/news/open-llm-release"))}).
			Delete(&domain.BlogHotspotItem{})
		db.Unscoped().Where("run_date = ?", runDate).Delete(&domain.BlogHotspotRun{})
	}()

	// mock provider + 假 collect（避免真实 LLM）/假 write，但用真实发布落库
	s.hotspotCollectFn = func(ctx context.Context, req *HotspotCollectRequest) (*HotspotCollectOutcome, error) {
		return &HotspotCollectOutcome{
			Candidates: []hotspotCandidate{
				{URL: "https://example.com/news/open-llm-release", Title: "开源大模型发布", Kind: domain.HotspotKindNews,
					Domain: "ai", AiScore: 100, RerankScore: 3, Authority: 4, Snippet: "权重全开放"},
				// 与往期条目同 URL（带 utm 差异）→ 应归入持续关注而非新建。
				// 注意：往期条目同样要过热度阈值，测试需给出完整信号
				{URL: recurringURL + "?utm_source=t", Title: "旧条目", Kind: domain.HotspotKindProject,
					Sources: 2, RerankScore: 3, Authority: 4, AiScore: 100},
			},
			SearchCalls: 1, FetchCalls: 1, Tokens: 100,
		}, nil
	}
	s.hotspotWriteFn = func(ctx context.Context, req *HotspotWriteRequest) (*HotspotWriteResult, error) {
		if len(req.Recurring) != 1 {
			t.Errorf("持续关注应含 1 条，实际 %d", len(req.Recurring))
		}
		return &HotspotWriteResult{
			Intros:         map[string]string{"https://example.com/news/open-llm-release": "这是一段足够长的一句话介绍，用于验证落库内容与转义链路。"},
			RecurringLines: map[string]string{recurringURL: "再次热门"},
			Tokens:         50,
		}, nil
	}

	out, err := s.RunHotspotCollection(ctx, runDate, domain.HotspotTriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != domain.HotspotRunSuccess {
		t.Fatalf("状态应为 success：%s %s", out.Status, out.Error)
	}

	// 文章断言
	var article domain.BlogArticle
	if err := db.Where("slug = ?", slug).First(&article).Error; err != nil {
		t.Fatalf("日报文章未创建: %v", err)
	}
	if article.Status != domain.BlogStatusPublished || !article.AiGenerated || article.SourceType != domain.BlogSourceHotspotDaily {
		t.Fatalf("文章标记不符：%+v", article)
	}
	if !strings.Contains(article.ContentHTML, `<a id="hotspot-`) {
		t.Fatalf("content_html 应含锚点：\n%s", article.ContentHTML[:minInt(len(article.ContentHTML), 400)])
	}
	if !strings.Contains(article.ContentHTML, "持续关注") {
		t.Fatal("content_html 应含持续关注节")
	}

	// 条目断言：新条目 1 条 + 往期条目更新
	var freshCount, recurringCount int64
	newHash := HotspotURLHash(mustNormalize(t, "https://example.com/news/open-llm-release"))
	db.Model(&domain.BlogHotspotItem{}).Where("url_hash = ?", newHash).Count(&freshCount)
	db.Model(&domain.BlogHotspotItem{}).Where("url_hash = ?", recurringHash).Count(&recurringCount)
	if freshCount != 1 || recurringCount != 1 {
		t.Fatalf("条目数不符：fresh=%d recurring=%d", freshCount, recurringCount)
	}
	var freshRow domain.BlogHotspotItem
	db.Where("url_hash = ?", newHash).First(&freshRow)
	if freshRow.Anchor == "" || freshRow.ArticleId != article.Id || freshRow.Summary == "" {
		t.Fatalf("新条目回填不符：%+v", freshRow)
	}
	if !strings.Contains(article.ContentHTML, `id="`+freshRow.Anchor+`"`) {
		t.Fatal("文章锚点应与条目 anchor 对应")
	}
	var recurringRow domain.BlogHotspotItem
	db.Where("url_hash = ?", recurringHash).First(&recurringRow)
	if !recurringRow.LastSeenAt.After(time.Now().Add(-time.Minute)) {
		t.Fatalf("往期条目 last_seen_at 应被更新：%+v", recurringRow)
	}

	// 公开列表 / RSS 不出现 AI 日报
	pub, err := s.ListPublic(ctx, &dto.BlogListReq{})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range pub.Records {
		if it.Slug == slug {
			t.Fatal("公开列表不应包含 AI 日报")
		}
	}
	rss, err := s.RSS(ctx, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rss, slug) {
		t.Fatal("RSS 不应包含 AI 日报")
	}

	// 同日重跑：复用同一文章（不新建），published_at 保持首次
	firstPublishedAt := *article.PublishedAt
	time.Sleep(10 * time.Millisecond)
	out2, err := s.RunHotspotCollection(ctx, runDate, domain.HotspotTriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	if out2.ArticleId != article.Id {
		t.Fatalf("同日重跑应复用文章：%d vs %d", out2.ArticleId, article.Id)
	}
	var again domain.BlogArticle
	db.Where("slug = ?", slug).First(&again)
	if !again.PublishedAt.Equal(firstPublishedAt) {
		t.Fatalf("published_at 应保持首次：%v vs %v", again.PublishedAt, firstPublishedAt)
	}

	// 标签 / 系列 / 归档聚合也必须排除 AI 日报：
	// 建一个对照普通文章，与 AI 日报挂同一 tag/series，计数应为 1（只算普通文章）
	tagSlug := "hotspot-it-tag"
	seriesSlug := "hotspot-it-series"
	tag := domain.BlogTag{Slug: tagSlug, Name: "热点集成测试"}
	series := domain.BlogSeries{Slug: seriesSlug, Title: "热点集成测试系列"}
	db.Where("slug IN ?", []string{tagSlug, seriesSlug}).Delete(&domain.BlogTag{})
	db.Where("slug = ?", seriesSlug).Delete(&domain.BlogSeries{})
	if err := db.Create(&tag).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&series).Error; err != nil {
		t.Fatal(err)
	}
	control := domain.BlogArticle{
		Slug: "hotspot-it-control", Title: "对照文章", Status: domain.BlogStatusPublished,
		Visibility: domain.BlogVisibilityPublic, SeriesId: series.Id,
	}
	nowT := time.Now()
	control.PublishedAt = &nowT
	db.Where("slug = ?", control.Slug).Unscoped().Delete(&domain.BlogArticle{})
	if err := db.Create(&control).Error; err != nil {
		t.Fatal(err)
	}
	for _, art := range []domain.BlogArticle{article, control} {
		db.Create(&domain.BlogArticleTag{ArticleId: art.Id, TagId: tag.Id})
	}
	db.Model(&domain.BlogArticle{}).Where("id = ?", article.Id).Update("series_id", series.Id)

	tags, err := s.ListTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, tg := range tags {
		if tg.Slug == tagSlug && tg.ArticleCount != 1 {
			t.Fatalf("标签计数应排除 AI 日报（期望 1），实际 %d", tg.ArticleCount)
		}
	}
	seriesList, err := s.ListSeries(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, se := range seriesList {
		if se.Slug == seriesSlug && se.ArticleCount != 1 {
			t.Fatalf("系列计数应排除 AI 日报（期望 1），实际 %d", se.ArticleCount)
		}
	}
	// 归档：把两篇都拨到 2099-01，只应统计普通文章
	future := time.Date(2099, 1, 15, 0, 0, 0, 0, time.Local)
	futureControl := time.Date(2099, 1, 10, 0, 0, 0, 0, time.Local)
	db.Model(&domain.BlogArticle{}).Where("id IN ?", []int64{article.Id, control.Id}).
		Update("published_at", future) // 先统一，再给对照文章一个不同日
	db.Model(&domain.BlogArticle{}).Where("id = ?", control.Id).Update("published_at", futureControl)
	archives, err := s.ListArchive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found2099 := false
	for _, a := range archives {
		if a.Year == 2099 && a.Month == 1 {
			found2099 = true
			if a.Count != 1 {
				t.Fatalf("归档计数应排除 AI 日报（期望 1），实际 %d", a.Count)
			}
		}
	}
	if !found2099 {
		t.Fatal("归档应包含 2099-01 的对照文章")
	}
	// 清理聚合测试数据
	db.Where("article_id IN ?", []int64{article.Id, control.Id}).Delete(&domain.BlogArticleTag{})
	db.Where("id = ?", control.Id).Delete(&domain.BlogArticle{})
	db.Where("id IN ?", []int64{tag.Id, series.Id}).Delete(&domain.BlogTag{})
	db.Where("id = ?", series.Id).Delete(&domain.BlogSeries{})
}

func mustNormalize(t *testing.T, raw string) string {
	t.Helper()
	norm, err := NormalizeHotspotURL(raw)
	if err != nil {
		t.Fatalf("normalize %q: %v", raw, err)
	}
	return norm
}

func TestEnsureHotspotKindCoverage(t *testing.T) {
	all := []hotspotCandidate{
		{Title: "新闻", Kind: domain.HotspotKindNews, Heat: 70, RerankScore: 2},
		{Title: "项目A", Kind: domain.HotspotKindProject, Heat: 40, RerankScore: 1.5},
		{Title: "项目B(无检索信号)", Kind: domain.HotspotKindProject, Heat: 90, RerankScore: 0},
	}
	selected := []hotspotCandidate{all[0]}
	got := ensureHotspotKindCoverage(selected, all, 15)
	if len(got) != 2 {
		t.Fatalf("应补入 1 条项目候选，实际 %d", len(got))
	}
	if got[1].Title != "项目A" {
		t.Fatalf("应补入有检索信号的项目，实际 %q", got[1].Title)
	}
	// 已达上限时不补
	if got := ensureHotspotKindCoverage(selected, all, 1); len(got) != 1 {
		t.Fatalf("达到条数上限时不应补入，实际 %d", len(got))
	}
}

func TestSalvageHotspotCandidates(t *testing.T) {
	// 模拟被 token 上限截断的输出
	raw := "[{\"url\":\"https://example.com/a\",\"title\":\"A\",\"kind\":\"news\"}," +
		"{\"url\":\"https://example.com/b\",\"title\":\"B\",\"kind\":\"project\"}," +
		"{\"url\":\"https://example.com/c\",\"tit"
	got := parseHotspotCandidates(raw)
	if len(got) != 2 {
		t.Fatalf("应从截断输出中抢救 2 条，实际 %d", len(got))
	}
	if got[0].URL != "https://example.com/a" || got[1].Title != "B" {
		t.Fatalf("抢救结果不符：%+v", got)
	}
}

func TestHotspotProjectMetadataRendering(t *testing.T) {
	created := time.Date(2025, 3, 18, 0, 0, 0, 0, time.UTC)
	item := domain.BlogHotspotItem{
		BaseModel: domain.BaseModel{Id: 7},
		Anchor:    "hotspot-7", Title: "acme/rocket", CnName: "火箭工具箱",
		Kind: domain.HotspotKindProject, Summary: "项目介绍",
		Tags:     `["AI Agent","开发工具"]`,
		Examples: `["把需求拆成任务清单","自动生成周报"]`,
		Stars:    12000, StarsToday: 860, RepoCreatedAt: &created, Language: "Go",
		Heat: 92,
	}
	htmlOut := BuildHotspotHTML("2026-11-15", "开源项目", nil, []domain.BlogHotspotItem{item}, nil)
	for _, want := range []string{
		"火箭工具箱 · acme/rocket", "12.0k stars", "今日 +860", "创建于 2025-03", "Go",
		"分类：AI Agent、开发工具", "能做什么（具体场景）：", "把需求拆成任务清单",
	} {
		if !strings.Contains(htmlOut, want) {
			t.Fatalf("HTML 缺少 %q：\n%s", want, htmlOut)
		}
	}
	md := BuildHotspotMarkdown("2026-11-15", "开源项目", nil, []domain.BlogHotspotItem{item}, nil)
	if !strings.Contains(md, "### 火箭工具箱 · acme/rocket") || !strings.Contains(md, "- 自动生成周报") {
		t.Fatalf("Markdown 缺少项目中文名或示例：\n%s", md)
	}
}

func TestNormalizeHotspotTagsAndExamples(t *testing.T) {
	tags := normalizeHotspotTags([]string{" AI Agent ", "AI Agent", "开发工具,效率", "文档", "第四个"})
	if len(tags) != 3 || tags[0] != "AI Agent" || tags[1] != "开发工具、效率" {
		t.Fatalf("标签清洗不符：%#v", tags)
	}
	ex := normalizeHotspotExamples([]string{" 自动生成周报 ", "", "自动生成周报", "第二个", "第三个", "第四个", "第五个"})
	if len(ex) != 5 || ex[0] != "自动生成周报" {
		t.Fatalf("示例清洗不符：%#v", ex)
	}
}

// 回归：写作阶段失败走降级路径后，合并项目元信息不得 panic（此前往 nil map 写入）
func TestRunHotspotDegradedWriteWithProjectMeta(t *testing.T) {
	// 降级路径会 log.Warn：测试环境初始化一个最小日志器
	logging.InitLogger(&global.LogConfig{Level: "error", FileName: "stdout"}, "test")
	hotspotRunning.Store(false)
	t.Cleanup(func() { hotspotRunning.Store(false) })
	db, _, _ := newDryRunDB(t)
	s := NewService(db)
	s.hotspotSettingsOverride = hotspotTestSettings()
	s.hotspotTrendingFn = func(context.Context) ([]GitHubTrendingRepo, error) { return nil, nil }
	s.hotspotCollectFn = func(ctx context.Context, req *HotspotCollectRequest) (*HotspotCollectOutcome, error) {
		return &HotspotCollectOutcome{
			Candidates: []hotspotCandidate{
				{URL: "https://github.com/a/b", Title: "a/b", Kind: domain.HotspotKindProject,
					Domain: "other", AiScore: 80, RerankScore: 2, Authority: 3, Sources: 1},
			},
			SearchCalls: 1, Tokens: 10,
		}, nil
	}
	// 主写作失败（如模型余额不足）→ 走降级路径
	s.hotspotWriteFn = func(ctx context.Context, req *HotspotWriteRequest) (*HotspotWriteResult, error) {
		return nil, errors.New("LLM 调用失败: 402")
	}
	// 项目元信息照常返回（模拟先写作失败、后元信息成功）
	s.hotspotProjectMetaFn = func(ctx context.Context, settings *domain.BlogHotspotSettings, projects []hotspotCandidate) (*HotspotWriteResult, error) {
		res := &HotspotWriteResult{CnNames: map[string]string{}, Tags: map[string][]string{}, Examples: map[string][]string{}, Domains: map[string]string{}}
		for _, c := range projects {
			res.CnNames[c.URL] = "测试项目"
			res.Tags[c.URL] = []string{"开发工具"}
			res.Examples[c.URL] = []string{"示例一"}
			res.Domains[c.URL] = "fullstack"
		}
		return res, nil
	}
	s.hotspotPublishFn = func(ctx context.Context, req *HotspotPublishRequest) (int64, error) { return 1, nil }

	out, err := s.RunHotspotCollection(context.Background(), "2026-11-16", domain.HotspotTriggerManual)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != domain.HotspotRunPartial {
		t.Fatalf("降级路径状态应为 partial，实际 %s（err=%s）", out.Status, out.Error)
	}
	if !strings.Contains(out.Error, "写作阶段失败") {
		t.Fatalf("错误里应保留写作失败原因：%s", out.Error)
	}
}

func TestHotspotProjectMetaWithDomains(t *testing.T) {
	db, _, _ := newDryRunDB(t)
	s := NewService(db)
	hotspotRunning.Store(false)
	t.Cleanup(func() { hotspotRunning.Store(false) })
	out := ""
	s.hotspotProjectMetaFn = nil // 用默认实现
	// 直接测试 parse 层：带 domain 的输出
	res := &HotspotWriteResult{
		CnNames: map[string]string{}, Tags: map[string][]string{}, Examples: map[string][]string{},
		Domains: map[string]string{},
	}
	var payload struct {
		Items []hotspotProjectMetaItem `json:"items"`
	}
	raw := `{"items":[{"url":"https://github.com/a/b","domain":"fullstack","cn_name":"测试项目","tags":["开发工具"],"examples":["示例"]}]}`
	if err := json.Unmarshal([]byte(hotspotExtractJSON(raw)), &payload); err != nil {
		t.Fatal(err)
	}
	for _, item := range payload.Items {
		norm, nerr := NormalizeHotspotURL(item.URL)
		if nerr != nil {
			continue
		}
		if dm := normalizeHotspotDomain(item.Domain); dm != "" {
			res.Domains[norm] = dm
		}
	}
	if res.Domains["https://github.com/a/b"] != "fullstack" {
		t.Fatalf("领域回填不符：%v", res.Domains)
	}
	if normalizeHotspotDomain("opensource") != "other" || normalizeHotspotDomain("") != "" {
		t.Fatal("领域归一不符")
	}
	_ = db
	_ = out
}
