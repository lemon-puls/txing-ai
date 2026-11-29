package blog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"txing-ai/internal/domain"
	hotspot "txing-ai/internal/tool/hotspot"
)

// ==================== 技术热点：搜索供应商 ====================
// 接口与结果结构定义在 internal/tool/hotspot（叶子包，工具闭包要注入，避免 import 环），
// 这里用别名引用并给出 deepseek / mock 两个实现。

// 类型别名：接口与结果结构（见 docs/hotspot_design.md 第 5 节）
type (
	HotspotSearchProvider = hotspot.HotspotSearchProvider
	HotspotSearchResult   = hotspot.SearchResult
	HotspotFetchResult    = hotspot.FetchResult
)

// 供应商错误
var (
	// ErrHotspotBalance 供应商余额不足（402），必须明确提示而不是笼统失败
	ErrHotspotBalance = errors.New("搜索供应商余额不足，请充值后重试")
	// ErrHotspotProviderKey 深度求通供应商未配置 Key
	ErrHotspotProviderKey = errors.New("搜索供应商 API Key 未配置，请先在设置中填写")
)

// deepseekHTTPTimeout 单请求超时
const deepseekHTTPTimeout = 30 * time.Second

// NewHotspotProvider 按设置构造供应商；key 为解密后的明文（mock 不需要）
func NewHotspotProvider(settings *BlogHotspotSettingsView, decryptedKey string) HotspotSearchProvider {
	switch settings.Provider {
	case domain.HotspotProviderMock:
		return mockProvider{}
	default:
		base := strings.TrimRight(strings.TrimSpace(settings.ProviderBaseURL), "/")
		if base == "" {
			base = "https://api.deepseek.com"
		}
		return &deepseekProvider{base: base, key: decryptedKey, client: &http.Client{Timeout: deepseekHTTPTimeout}}
	}
}

// ==================== DeepSeek 供应商 ====================
// POST {base}/v1/tools/search 与 {base}/v1/tools/fetch，Bearer 鉴权。
// 重试策略：408/429/5xx 可重试一次；其余 4xx 不重试；402 明确报余额不足。

type deepseekProvider struct {
	base   string
	key    string
	client *http.Client
}

func (p *deepseekProvider) Name() string { return domain.HotspotProviderDeepseek }

type deepseekSearchResp struct {
	Results []HotspotSearchResult `json:"results"`
}

func (p *deepseekProvider) Search(ctx context.Context, query string, count int) ([]HotspotSearchResult, error) {
	var out deepseekSearchResp
	body := map[string]any{
		"query":        query,
		"count":        count,
		"need_content": false, // 用 summary 字段，避免拉全文撑爆上下文
	}
	if err := p.do(ctx, "/v1/tools/search", body, &out); err != nil {
		return nil, err
	}
	return out.Results, nil
}

func (p *deepseekProvider) Fetch(ctx context.Context, url string) (*HotspotFetchResult, error) {
	var out HotspotFetchResult
	if err := p.do(ctx, "/v1/tools/fetch", map[string]any{"url": url}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// do 发送请求；408/429/5xx 重试一次，其余 4xx 直接失败，402 报余额不足
func (p *deepseekProvider) do(ctx context.Context, path string, payload any, out any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			// 重试前稍等，给限流/瞬断留恢复窗口
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(500 * time.Millisecond):
			}
		}
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, p.base+path, bytes.NewReader(raw))
		if reqErr != nil {
			return reqErr
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+p.key)

		resp, doErr := p.client.Do(req)
		if doErr != nil {
			lastErr = fmt.Errorf("搜索供应商请求失败: %w", doErr)
			continue // 网络错误视为可重试
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()

		if resp.StatusCode == http.StatusPaymentRequired {
			return ErrHotspotBalance
		}
		// 可重试：408/429/5xx（先于普通 4xx 判断，否则会被拦截）
		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("搜索供应商暂时不可用(%d): %s", resp.StatusCode, truncateErrBody(body))
			continue
		}
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			// 其余 4xx：参数/鉴权问题，重试无意义
			return fmt.Errorf("搜索供应商请求被拒绝(%d): %s", resp.StatusCode, truncateErrBody(body))
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("搜索供应商响应异常(%d): %s", resp.StatusCode, truncateErrBody(body))
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("搜索供应商响应解析失败: %w", err)
		}
		return nil
	}
	return lastErr
}

func truncateErrBody(body []byte) string {
	s := strings.TrimSpace(string(body))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// ==================== Mock 供应商 ====================
// 返回固定样例结果：不联网不计费，供演示与单测。每次查询返回同一组（URL 各不相同，
// 多次查询自然触发去重与多源计数）；fetch 返回固定 Markdown。

type mockProvider struct{}

func (mockProvider) Name() string { return domain.HotspotProviderMock }

// mockSearchResults 固定样例：3 条能过默认 heat=60 阈值，1 条低于阈值（验证过滤）。
// heat = rerank/3×40 + authority/4×15 + min(sources,3)/3×15 + ai_score/100×30，
// 单源时第三项为 5：A=40+15+5+30=90，B=33+11+5+25≈75，C=27+8+5+18≈57(被过滤)，D=32+15+5+24=76。
var mockSearchResults = []HotspotSearchResult{
	{
		Title: "新一代开源大模型发布：性能对标闭源旗舰", URL: "https://example.com/news/open-llm-release",
		Snippet: "该模型在多项基准上逼近闭源旗舰，权重全部开放。", Summary: "某实验室开源了新一代大语言模型，推理成本减半。",
		RerankScore: 3, Authority: 4, SiteName: "Example News", SiteIcon: "https://example.com/favicon.ico",
		Date: "2026-11-14T08:00:00+08:00",
	},
	{
		Title: "Rust 重写的高性能向量数据库开源", URL: "https://example.com/oss/rust-vector-db",
		Snippet: "单机百万 QPS，MIT 协议。", Summary: "面向 RAG 场景的向量数据库，性能对标商业产品。",
		RerankScore: 2.5, Authority: 3, SiteName: "Example OSS", SiteIcon: "https://example.com/favicon.ico",
		Date: "2026-11-14T09:30:00+08:00",
	},
	{
		Title: "某团队发布 CLI 效率工具合集", URL: "https://example.com/blog/cli-tools",
		Snippet: "一款小众终端工具的介绍文章。", Summary: "介绍了一组提升终端效率的小工具。",
		RerankScore: 2, Authority: 2, SiteName: "Example Blog", SiteIcon: "https://example.com/favicon.ico",
		Date: "2026-11-13T20:00:00+08:00",
	},
	{
		Title: "Kubernetes 1.34 发布：默认启用 Sidecar 容器", URL: "https://example.com/news/k8s-1-34",
		Snippet: "原生 Sidecar 正式 GA，Job 支持优雅终止。", Summary: "K8s 新版本把 Sidecar 容器转正，并改进调度器。",
		RerankScore: 2.4, Authority: 4, SiteName: "Example Cloud", SiteIcon: "https://example.com/favicon.ico",
		Date: "2026-11-14T10:00:00+08:00",
	},
}

const mockFetchMarkdown = `# 示例原文

这是一段 **Mock 抓取** 的固定 Markdown 内容，仅用于演示与测试，不含任何真实资讯。

- 要点一：接口返回 Markdown
- 要点二：内容由后端截断到输出预算内
`

func (mockProvider) Search(_ context.Context, _ string, _ int) ([]HotspotSearchResult, error) {
	out := make([]HotspotSearchResult, len(mockSearchResults))
	copy(out, mockSearchResults)
	return out, nil
}

func (mockProvider) Fetch(_ context.Context, _ string) (*HotspotFetchResult, error) {
	return &HotspotFetchResult{Title: "示例原文", Content: mockFetchMarkdown}, nil
}
