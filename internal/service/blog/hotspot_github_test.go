package blog

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"txing-ai/internal/domain"
)

const githubTrendingFixture = `
<div>
<article class="Box-row">
  <h2 class="h3 lh-condensed"><a href="/backnotprop/plannotator">backnotprop / plannotator</a></h2>
  <p class="col-9 color-fg-muted my-1 pr-4">The workspace to stay in the loop with agents.</p>
  <span itemprop="programmingLanguage">TypeScript</span>
  <a href="/backnotprop/plannotator/stargazers">11,511</a>
  <span class="d-inline-block float-sm-right">860 stars today</span>
</article>
<article class="Box-row">
  <h2 class="h3 lh-condensed"><a href="/ChromeDevTools/chrome-devtools-mcp">ChromeDevTools / chrome-devtools-mcp</a></h2>
  <p class="col-9 color-fg-muted my-1 pr-4">Chrome DevTools for coding agents.</p>
  <span itemprop="programmingLanguage">TypeScript</span>
  <a href="/ChromeDevTools/chrome-devtools-mcp/stargazers">56,568</a>
  <span class="d-inline-block float-sm-right">718 stars today</span>
</article>
</div>`

func TestParseGitHubTrendingHTML(t *testing.T) {
	repos, err := ParseGitHubTrendingHTML(strings.NewReader(githubTrendingFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("应解析 2 条，实际 %d", len(repos))
	}
	r := repos[0]
	if r.Owner != "backnotprop" || r.Name != "plannotator" || r.URL != "https://github.com/backnotprop/plannotator" {
		t.Fatalf("仓库解析不符：%+v", r)
	}
	if r.Stars != 11511 || r.StarsToday != 860 || r.Language != "TypeScript" {
		t.Fatalf("指标解析不符：%+v", r)
	}
}

func TestBuildAndMergeGitHubTrending(t *testing.T) {
	repos, err := ParseGitHubTrendingHTML(strings.NewReader(githubTrendingFixture))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 15, 8, 0, 0, 0, time.Local)
	gh := BuildGitHubTrendingCandidates(repos, now)
	if len(gh) != 2 {
		t.Fatalf("应生成 2 条候选，实际 %d", len(gh))
	}
	// opensource 不再是领域：榜单候选先占位 other，元信息 LLM 再归类
	if gh[0].Kind != domain.HotspotKindProject || gh[0].Domain != "other" || gh[0].RerankScore != 3 {
		t.Fatalf("候选字段不符：%+v", gh[0])
	}
	if heat := ComputeHeat(gh[0].RerankScore, gh[0].Authority, gh[0].Sources, gh[0].AiScore); heat < 60 {
		t.Fatalf("榜单候选热度应过阈值，实际 %d", heat)
	}

	// 与已有 LLM 候选合并：同 URL 去重并提升可信信号
	existing := hotspotCandidate{
		URL: gh[0].URL, UrlHash: gh[0].UrlHash, Title: "LLM 版本标题",
		Domain: "opensource", Kind: domain.HotspotKindNews, Sources: 1,
	}
	merged := MergeGitHubTrending([]hotspotCandidate{existing}, gh)
	if len(merged) != 2 {
		t.Fatalf("合并后应为 2 条，实际 %d", len(merged))
	}
	var hit *hotspotCandidate
	for i := range merged {
		if merged[i].UrlHash == gh[0].UrlHash {
			hit = &merged[i]
		}
	}
	if hit == nil || hit.Kind != domain.HotspotKindProject || hit.RerankScore != 3 || hit.Sources < 2 {
		t.Fatalf("同 URL 合并结果不符：%+v", hit)
	}
}

// TestFetchGitHubTrendingLive 真实抓取 GitHub Trending（需显式开启，避免 CI 依赖外网）
func TestFetchGitHubTrendingLive(t *testing.T) {
	if os.Getenv("GITHUB_TRENDING_LIVE") == "" {
		t.Skip("set GITHUB_TRENDING_LIVE=1 to run")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	repos, err := FetchGitHubTrending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) == 0 {
		t.Fatal("未解析到仓库")
	}
	for i, r := range repos {
		if i >= 5 {
			break
		}
		t.Logf("%s/%s stars=%d today=%d lang=%s desc=%s", r.Owner, r.Name, r.Stars, r.StarsToday, r.Language, truncateRunes(r.Description, 50))
	}
	cands := BuildGitHubTrendingCandidates(repos, time.Now())
	if len(cands) != len(repos) {
		t.Fatalf("候选数量不符：%d vs %d", len(cands), len(repos))
	}
}
