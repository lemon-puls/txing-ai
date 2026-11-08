package blog

import (
	"context"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试：验证 AI 站内检索工具的召回与排序（需要真实 MySQL，默认跳过）。
// 运行：
//
//	BLOG_DB_DSN='user:pass@tcp(127.0.0.1:3306)/txing_ai?charset=utf8mb4&parseTime=True&loc=Local' \
//	  go test ./internal/tool/blog -run TestSearchArticlesIntegration -v
func TestSearchArticlesIntegration(t *testing.T) {
	dsn := os.Getenv("BLOG_DB_DSN")
	if dsn == "" {
		t.Skip("BLOG_DB_DSN not set; skipping blog search integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	deps := &QAToolDeps{DB: db}

	cases := []struct {
		query    string
		wantSlug string
		maxItems int
	}{
		// 短英文词不能靠 ngram 的「或」语义命中无关正文
		{"SSE", "sse-streaming-chat-api", 1},
		// ngram 停用词导致 FULLTEXT 零命中，应回退 LIKE
		{"RAG", "rag-retrieval-quality", 1},
		// 中文标题命中排在正文命中之前
		{"检索", "", 8},
	}

	for _, c := range cases {
		res, err := deps.searchArticles(context.Background(), &searchParams{Query: c.query})
		if err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if c.maxItems > 0 && len(res.Items) > c.maxItems {
			t.Errorf("%s: got %d items, want <= %d", c.query, len(res.Items), c.maxItems)
		}
		if c.wantSlug != "" {
			if len(res.Items) == 0 {
				t.Errorf("%s: no items, want first slug %q", c.query, c.wantSlug)
				continue
			}
			if res.Items[0].Slug != c.wantSlug {
				t.Errorf("%s: first slug = %q, want %q", c.query, res.Items[0].Slug, c.wantSlug)
			}
		}
		for _, item := range res.Items {
			if c.query == "SSE" && strings.Contains(item.Title, "RabbitMQ") {
				t.Errorf("SSE: unrelated article leaked into results: %q", item.Title)
			}
		}
	}
}
