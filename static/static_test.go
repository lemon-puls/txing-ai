package static

import (
	"strings"
	"testing"
	"time"
)

// buildMetaTags 服务端分享卡片的完整性：og 基础组 + twitter:card + canonical
func TestBuildMetaTags(t *testing.T) {
	now := time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)
	meta := buildMetaTags("标题 <T> - Txing AI", `描述 "引号"`, "https://example.com/blog/hello", "article", "https://cdn.example.com/a.jpg", &now)

	for _, want := range []string{
		"<title>标题 &lt;T&gt; - Txing AI</title>",
		`property="og:type" content="article"`,
		`property="og:site_name" content="Txing AI"`,
		`property="og:title" content="标题 &lt;T&gt; - Txing AI"`,
		`property="og:image" content="https://cdn.example.com/a.jpg"`,
		`name="twitter:card" content="summary_large_image"`,
		`name="twitter:image" content="https://cdn.example.com/a.jpg"`,
		`property="article:published_time" content="2026-11-14T10:00:00Z"`,
		`rel="canonical" href="https://example.com/blog/hello"`,
	} {
		if !strings.Contains(meta, want) {
			t.Fatalf("meta 缺少 %q\n实际：%s", want, meta)
		}
	}

	// 无图：不出现 og:image/twitter:image，twitter:card 退为 summary
	noImage := buildMetaTags("t", "d", "https://example.com/blog/x", "article", "", nil)
	if strings.Contains(noImage, "og:image") || strings.Contains(noImage, "twitter:image") {
		t.Fatalf("无图时不应出现 og:image/twitter:image：%s", noImage)
	}
	if !strings.Contains(noImage, `name="twitter:card" content="summary"`) {
		t.Fatalf("无图时 twitter:card 应为 summary：%s", noImage)
	}
}

// injectHeadMeta 替换 index.html 的 <title>…</title> 区间；无 title 时落在 </head> 前
func TestInjectHeadMeta(t *testing.T) {
	page := "<html><head><title>Txing AI</title><meta charset=\"UTF-8\"></head><body></body></html>"
	out := injectHeadMeta(page, "<title>文章标题</title>\n<meta property=\"og:title\" content=\"文章标题\">")
	if !strings.Contains(out, "<title>文章标题</title>") || strings.Contains(out, "<title>Txing AI</title>") {
		t.Fatalf("应替换原 title：%s", out)
	}
	if !strings.Contains(out, `<meta charset="UTF-8">`) {
		t.Fatalf("应保留 head 其余内容：%s", out)
	}

	fallback := injectHeadMeta("<html><head><meta charset=\"UTF-8\"></head></html>", "<title>x</title>")
	idx := strings.Index(fallback, "<title>x</title>")
	if idx < 0 || idx > strings.Index(fallback, "</head>") {
		t.Fatalf("无 title 时应注入在 </head> 前：%s", fallback)
	}
}

// truncatePlain 去掉 Markdown 记号并按 rune 截断
func TestTruncatePlain(t *testing.T) {
	long := strings.Repeat("字", 200)
	got := truncatePlain("# "+long, 50)
	if got[len(got)-3:] != "…" || len([]rune(got)) != 51 {
		t.Fatalf("应截断到 50 字 + 省略号，got %d runes", len([]rune(got)))
	}
	if strings.Contains(got, "#") {
		t.Fatalf("应去掉 Markdown 记号：%s", got)
	}
}
