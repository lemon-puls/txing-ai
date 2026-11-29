package wiki

import (
	"context"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 集成测试：知识库检索必须按关键词过滤，不能返回库内任意页面（需要真实 MySQL，默认跳过）。
// 运行方式与博客检索测试相同，见 internal/tool/blog/search_integration_test.go。
func TestSearchPagesIntegration(t *testing.T) {
	dsn := os.Getenv("BLOG_DB_DSN")
	if dsn == "" {
		t.Skip("BLOG_DB_DSN not set; skipping wiki search integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	var kbID int64
	if err := db.Table("wiki_pages").Where("status = ?", "published").
		Select("kb_id").Order("id ASC").Limit(1).Scan(&kbID).Error; err != nil || kbID == 0 {
		t.Skip("no published wiki pages; skipping")
	}

	deps := &QAToolDeps{DB: db, KBID: kbID}

	// 不相关关键词：改造前会返回库内任意 8 页（RAG → Docker 页面），现在应为 0
	res, err := deps.searchPages(context.Background(), &searchPagesParams{Keyword: "RAG"})
	if err != nil {
		t.Fatalf("RAG: %v", err)
	}
	for _, line := range res.Pages {
		if !strings.Contains(strings.ToUpper(line), "RAG") {
			t.Errorf("RAG: unrelated page leaked: %s", line)
		}
	}

	// 相关关键词：首条命中必须包含关键词
	res, err = deps.searchPages(context.Background(), &searchPagesParams{Keyword: "Docker"})
	if err != nil {
		t.Fatalf("Docker: %v", err)
	}
	if len(res.Pages) == 0 {
		t.Fatalf("Docker: expected at least one page")
	}
	if !strings.Contains(strings.ToLower(res.Pages[0]), "docker") {
		t.Errorf("Docker: first hit does not contain keyword: %s", res.Pages[0])
	}
}
