package blog

import (
	"context"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/utils"
)

func newTestCOSClient(t *testing.T) *utils.COSClient {
	t.Helper()
	client, err := utils.NewCOSClient(&global.CosConfig{
		AccessKey:  "AKIDunit-test",
		SecretKey:  "secret-unit-test",
		Region:     "ap-guangzhou",
		Bucket:     "unit-test-1250000000",
		BaseURL:    "https://static.ai.txing.vip",
		CDNURL:     "https://static.ai.txing.vip",
		SignExpire: 0,
	})
	if err != nil {
		t.Fatalf("new cos client: %v", err)
	}
	return client
}

func TestContentImageCanonicalAndPresign(t *testing.T) {
	s := &Service{cos: newTestCOSClient(t)}

	signed := "![封面](https://static.ai.txing.vip/media/a.jpg?q-sign-algorithm=sha1&q-sign-time=1;2)"
	canonical := s.canonicalContent(signed)
	if strings.Contains(canonical, "q-sign") {
		t.Fatalf("canonical still has signature: %s", canonical)
	}
	if canonical != "![封面](https://static.ai.txing.vip/media/a.jpg)" {
		t.Fatalf("unexpected canonical: %s", canonical)
	}

	presigned := s.presignContent(canonical)
	if !strings.Contains(presigned, "q-sign") {
		t.Fatalf("presigned missing signature: %s", presigned)
	}
	if !strings.Contains(presigned, "static.ai.txing.vip/media/a.jpg") {
		t.Fatalf("presigned lost object path: %s", presigned)
	}

	// 外链图片不做任何改写
	external := "![x](https://example.com/a.png?x=1)"
	if got := s.canonicalContent(external); got != external {
		t.Fatalf("external canonical changed: %s", got)
	}
	if got := s.presignContent(external); got != external {
		t.Fatalf("external presign changed: %s", got)
	}

	// 未配置 COS 时原样返回
	plain := &Service{}
	if got := plain.canonicalContent(signed); got != signed {
		t.Fatalf("nil cos canonical changed: %s", got)
	}
}

// 集成测试：保存时落库为稳定地址、读取时现签（需要真实 MySQL，默认跳过）。
func TestContentImagePersistIntegration(t *testing.T) {
	dsn := os.Getenv("BLOG_DB_DSN")
	if dsn == "" {
		t.Skip("BLOG_DB_DSN not set; skipping content image integration test")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()

	s := NewService(tx, newTestCOSClient(t))
	req := &dto.BlogSaveReq{
		Title:      "临时正文图片测试",
		ContentMD:  "## 图\n\n![示意图](https://static.ai.txing.vip/media/t.jpg?q-sign=1&q-sign-time=1;2)",
		Visibility: "public",
	}
	created, err := s.Create(context.Background(), 1, req)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	var raw domain.BlogArticle
	if err := tx.Where("id = ?", created.Id).First(&raw).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if strings.Contains(raw.ContentMD, "q-sign") {
		t.Fatalf("stored content still signed: %s", raw.ContentMD)
	}

	detail := s.toDetailVO(raw, false)
	if !strings.Contains(detail.ContentMD, "q-sign") {
		t.Fatalf("detail content not presigned: %s", detail.ContentMD)
	}
}
