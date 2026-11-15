package blog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"txing-ai/internal/domain"
)

// ==================== GitHub Trending 直连采集 ====================
// 官方没有 Trending API，直接抓 HTML 页面（无需鉴权）。
// 为什么需要：DeepSeek 搜索对 GitHub Trending 的覆盖不稳定，可能漏掉当日榜单；
// 这里把榜单作为「可信项目源」注入采集候选，热度按榜单排名/今日 star 给分。

const (
	githubTrendingURL   = "https://github.com/trending?since=daily"
	githubTrendingLimit = 10
	githubTrendingUA    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)

var githubTrendingClient = &http.Client{Timeout: 15 * time.Second}

// GitHubTrendingRepo 榜单条目
type GitHubTrendingRepo struct {
	Owner       string
	Name        string
	URL         string
	Description string
	Language    string
	Stars       int        // 总 star（近似，页面缩写已展开）
	StarsToday  int        // 今日新增 star
	CreatedAt   *time.Time // 仓库创建时间（GitHub API 补齐）
}

// FetchGitHubTrending 抓取当日 Trending 仓库（最多 10 条）；失败重试一次
func FetchGitHubTrending(ctx context.Context) ([]GitHubTrendingRepo, error) {
	repos, err := fetchGitHubTrendingOnce(ctx)
	if err == nil {
		return repos, nil
	}
	select {
	case <-ctx.Done():
		return nil, err
	case <-time.After(time.Second):
	}
	return fetchGitHubTrendingOnce(ctx)
}

func fetchGitHubTrendingOnce(ctx context.Context) ([]GitHubTrendingRepo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubTrendingURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", githubTrendingUA)
	req.Header.Set("Accept", "text/html")
	resp, err := githubTrendingClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github trending 返回 %d", resp.StatusCode)
	}
	repos, err := ParseGitHubTrendingHTML(resp.Body)
	if err != nil {
		return nil, err
	}
	enrichGitHubRepoMeta(ctx, repos)
	return repos, nil
}

// enrichGitHubRepoMeta 用 GitHub API 补齐仓库创建时间等元信息（未鉴权 60 次/小时，10 条/天足够）。
// 失败静默：卡片只隐藏缺失字段，不影响榜单本身。
func enrichGitHubRepoMeta(ctx context.Context, repos []GitHubTrendingRepo) {
	const workers = 5
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i := range repos {
		wg.Add(1)
		go func(r *GitHubTrendingRepo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(reqCtx, http.MethodGet,
				"https://api.github.com/repos/"+r.Owner+"/"+r.Name, nil)
			if err != nil {
				return
			}
			req.Header.Set("User-Agent", githubTrendingUA)
			req.Header.Set("Accept", "application/vnd.github+json")
			resp, err := githubTrendingClient.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				return
			}
			var meta struct {
				CreatedAt *time.Time `json:"created_at"`
				Stars     int        `json:"stargazers_count"`
				Language  string     `json:"language"`
			}
			if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&meta); err != nil {
				return
			}
			if meta.CreatedAt != nil {
				r.CreatedAt = meta.CreatedAt
			}
			if meta.Stars > 0 {
				r.Stars = meta.Stars
			}
			if meta.Language != "" {
				r.Language = meta.Language
			}
		}(&repos[i])
	}
	wg.Wait()
}

// ParseGitHubTrendingHTML 解析 Trending 页面（article.Box-row）
func ParseGitHubTrendingHTML(r io.Reader) ([]GitHubTrendingRepo, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}
	repos := make([]GitHubTrendingRepo, 0, githubTrendingLimit)
	doc.Find("article.Box-row").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		if len(repos) >= githubTrendingLimit {
			return false
		}
		href, ok := s.Find("h2 a").Attr("href")
		if !ok {
			return true
		}
		path := strings.Trim(strings.TrimSpace(href), "/")
		parts := strings.Split(path, "/")
		if len(parts) != 2 {
			return true
		}
		desc := strings.TrimSpace(s.Find("p.col-9").First().Text())
		lang := strings.TrimSpace(s.Find(`span[itemprop="programmingLanguage"]`).First().Text())
		stars := parseCompactNumber(strings.TrimSpace(s.Find(`a[href$="/stargazers"]`).First().Text()))
		starsToday := parseStarsToday(s.Find(`span.d-inline-block.float-sm-right`).First().Text())
		repos = append(repos, GitHubTrendingRepo{
			Owner: parts[0], Name: parts[1], URL: "https://github.com/" + path,
			Description: desc, Language: lang, Stars: stars, StarsToday: starsToday,
		})
		return true
	})
	return repos, nil
}

// BuildGitHubTrendingCandidates 转成采集候选：可信来源，rerank=3 / authority=4 / 多源计 2
func BuildGitHubTrendingCandidates(repos []GitHubTrendingRepo, now time.Time) []hotspotCandidate {
	out := make([]hotspotCandidate, 0, len(repos))
	for i, repo := range repos {
		norm, err := NormalizeHotspotURL(repo.URL)
		if err != nil {
			continue
		}
		// 标题只保留 owner/repo，描述放 SummaryHint（由写作阶段扩写为中文介绍）
		title := repo.Owner + "/" + repo.Name
		hint := "GitHub Trending 今日第 " + strconv.Itoa(i+1) + " 名"
		if repo.StarsToday > 0 {
			hint += fmt.Sprintf("，今日 +%d stars", repo.StarsToday)
		}
		if repo.Stars > 0 {
			hint += fmt.Sprintf("，总计 %d stars", repo.Stars)
		}
		if repo.Language != "" {
			hint += "，语言 " + repo.Language
		}
		if repo.CreatedAt != nil {
			hint += "，创建于 " + repo.CreatedAt.Format("2006-01")
		}
		if repo.Description != "" {
			hint += "。" + repo.Description
		}
		published := now
		out = append(out, hotspotCandidate{
			URL: norm, UrlHash: HotspotURLHash(norm),
			Title: title, SiteName: "GitHub",
			SiteIcon:    "https://github.githubassets.com/favicons/favicon.svg",
			PublishedAt: &published,
			// 先占位 other：项目元信息 LLM 会按技术领域归类
			Domain: "other", Kind: domain.HotspotKindProject,
			AiScore:     70 + min(25, repo.StarsToday/40), // 今日热度映射到 70–95
			SummaryHint: hint,
			Sources:     2,
			RerankScore: 3, Authority: 4,
			Stars: repo.Stars, StarsToday: repo.StarsToday,
			RepoCreatedAt: repo.CreatedAt, Language: repo.Language,
		})
	}
	return out
}

// MergeGitHubTrending 合并直连榜单与 LLM 候选（按 URL 去重，可信来源优先）
func MergeGitHubTrending(cands, trending []hotspotCandidate) []hotspotCandidate {
	if len(trending) == 0 {
		return cands
	}
	index := make(map[string]int, len(cands))
	for i, c := range cands {
		index[c.UrlHash] = i
	}
	for _, t := range trending {
		if i, ok := index[t.UrlHash]; ok {
			c := &cands[i]
			if c.RerankScore < t.RerankScore {
				c.RerankScore = t.RerankScore
			}
			if c.Authority < t.Authority {
				c.Authority = t.Authority
			}
			if c.AiScore < t.AiScore {
				c.AiScore = t.AiScore
			}
			if c.SummaryHint == "" {
				c.SummaryHint = t.SummaryHint
			}
			// 榜单标题更干净（owner/repo）；已有候选若带长描述则替换
			if t.Title != "" && len([]rune(t.Title)) < len([]rune(c.Title)) {
				c.Title = t.Title
			}
			if c.Sources < 2 {
				c.Sources = 2
			}
			if c.Kind != domain.HotspotKindProject {
				c.Kind = domain.HotspotKindProject
			}
			continue
		}
		cands = append(cands, t)
		index[t.UrlHash] = len(cands) - 1
	}
	return cands
}

var reCompactNumber = regexp.MustCompile(`[0-9][0-9,.\s]*[kKmM]?`)

// parseCompactNumber 解析 "11,511" / "1.2k" / "3.4k" 为整数
func parseCompactNumber(text string) int {
	s := strings.TrimSpace(strings.ReplaceAll(text, ",", ""))
	m := reCompactNumber.FindString(s)
	if m == "" {
		return 0
	}
	mult := 1
	switch {
	case strings.HasSuffix(strings.ToLower(m), "k"):
		mult = 1000
		m = m[:len(m)-1]
	case strings.HasSuffix(strings.ToLower(m), "m"):
		mult = 1000000
		m = m[:len(m)-1]
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(m), 64)
	if err != nil {
		return 0
	}
	return int(f * float64(mult))
}

// parseStarsToday 从 "1,220 stars today" 提取今日 star
func parseStarsToday(text string) int {
	text = strings.ReplaceAll(text, "\n", " ")
	return parseCompactNumber(text)
}
