package domain

import (
	"testing"

	"txing-ai/internal/global"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newDryRunDB 构造不落库的 gorm（DryRun + 懒连接），用于验证模型写入前的内存状态
func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := "txing:txing@tcp(127.0.0.1:1)/txing?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: dsn, SkipInitializeWithVersion: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatalf("打开 DryRun DB 失败: %v", err)
	}
	return db
}

// 生图消息落库前清空现签 URL，只保留 COS Key
func TestSaveImageResponseDropsURLKeepsKey(t *testing.T) {
	db := newDryRunDB(t)
	c := &Conversation{BaseModel: BaseModel{Id: 5}, UserID: 1}

	c.SaveImageResponse(db, []global.GeneratedImage{{
		Key:    "chat/images/1/5/a.png",
		URL:    "https://signed.example/a.png?q-sign",
		Prompt: "赛博朋克城市夜景",
		Ratio:  "16:9",
		Size:   "1536x864",
		Model:  "doubao-seedream",
	}})

	if len(c.FormattedMessage) != 1 {
		t.Fatalf("expected 1 message, got %d", len(c.FormattedMessage))
	}
	msg := c.FormattedMessage[0]
	if msg.Role != global.Assistant {
		t.Fatalf("unexpected role %q", msg.Role)
	}
	if msg.Content != "" {
		t.Fatalf("image message content should be empty, got %q", msg.Content)
	}
	if len(msg.GeneratedImages) != 1 {
		t.Fatalf("expected 1 generated image, got %d", len(msg.GeneratedImages))
	}
	img := msg.GeneratedImages[0]
	if img.URL != "" {
		t.Fatalf("URL should be cleared before persisting, got %q", img.URL)
	}
	if img.Key != "chat/images/1/5/a.png" || img.Ratio != "16:9" || img.Size != "1536x864" {
		t.Fatalf("unexpected persisted image: %+v", img)
	}
}

// 空结果不产生空 assistant 消息
func TestSaveImageResponseSkipsEmpty(t *testing.T) {
	db := newDryRunDB(t)
	c := &Conversation{}
	c.SaveImageResponse(db, nil)
	if len(c.FormattedMessage) != 0 {
		t.Fatalf("expected no message, got %d", len(c.FormattedMessage))
	}
}
