package blog

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
)

// TestCSDNImageUploadLive 使用本地库中已连接的 CSDN 凭据真实验证图床转存链路。
// 默认跳过；需显式设置 RUN_CSDN_LIVE_VERIFY=1 才会访问 CSDN 图床接口。
// 会向 CSDN 图床真实上传一张 120x80 测试 PNG（不含任何敏感信息）。
func TestCSDNImageUploadLive(t *testing.T) {
	if os.Getenv("RUN_CSDN_LIVE_VERIFY") != "1" {
		t.Skip("set RUN_CSDN_LIVE_VERIFY=1 to verify CSDN image host with the connected account")
	}

	// 切到仓库根目录以加载 runtime/config.yaml
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir repo root: %v", err)
	}
	cfg := global.LoadConfig()
	if cfg == nil || cfg.MysqlConfig == nil {
		t.Fatal("load config failed")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MysqlConfig.Username, cfg.MysqlConfig.Password, cfg.MysqlConfig.Host, cfg.MysqlConfig.Port, cfg.MysqlConfig.Database)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("connect mysql: %v", err)
	}

	var acc domain.BlogSyncAccount
	if err := db.Where("platform = ?", domain.SyncPlatformCSDN).First(&acc).Error; err != nil {
		t.Fatalf("load csdn account: %v", err)
	}
	if !acc.Enabled || acc.Credential == "" {
		t.Fatalf("csdn account not enabled or credential empty: enabled=%v", acc.Enabled)
	}
	cred, err := decryptSyncCredential(acc.Credential)
	if err != nil {
		t.Fatalf("decrypt credential: %v", err)
	}

	// 仅输出 Cookie 字段名，不打印值
	names := make([]string, 0)
	for _, part := range strings.Split(cred, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] != "" {
			names = append(names, kv[0])
		}
	}
	t.Logf("cookie fields (%d): %s", len(names), strings.Join(names, ","))
	if !strings.Contains(cred, "UserName=") {
		t.Logf("WARNING: cookie has no UserName field; CSDN imgservice username param will be empty")
	}

	adapter, ok := platformAdapters[domain.SyncPlatformCSDN]
	if !ok {
		t.Fatal("csdn adapter not registered")
	}

	// 生成一张小 PNG
	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 2), G: uint8(y * 3), B: 200, A: 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// 1) 直接验证适配器图床上传
	remoteURL, err := adapter.UploadImage(ctx, cred, pngBuf.Bytes(), "txing-verify.png")
	if err != nil {
		t.Fatalf("UploadImage failed: %v", err)
	}
	t.Logf("UploadImage OK: %s", remoteURL)
	if !strings.HasPrefix(remoteURL, "http") {
		t.Fatalf("unexpected remote url: %s", remoteURL)
	}
	verifyAccessible := func(u string) {
		resp, err := http.Get(u)
		if err != nil {
			t.Fatalf("GET uploaded image failed: %v", err)
		}
		defer resp.Body.Close()
		ct := resp.Header.Get("Content-Type")
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		t.Logf("GET uploaded image: status=%d content-type=%s", resp.StatusCode, ct)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("uploaded image not accessible: %d", resp.StatusCode)
		}
	}
	verifyAccessible(remoteURL)

	// 2) 验证编排层 transferMarkdownImages：本地图片 → 下载 → CSDN 图床 → 重写 Markdown
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBuf.Bytes())
	}))
	defer srv.Close()
	imgURL := srv.URL + "/txing-verify-src.png"
	md := fmt.Sprintf("# 图床验证\n\n![verify](%s)\n\n![verify-dup](%s)\n", imgURL, imgURL)

	svc := &Service{db: db}
	out, warnings := svc.transferMarkdownImages(ctx, adapter, cred, md)
	t.Logf("transferMarkdownImages warnings: %v", warnings)
	t.Logf("rewritten markdown:\n%s", out)
	for _, w := range warnings {
		if strings.Contains(w, "转存") {
			t.Fatalf("image transfer failed with warning: %s", w)
		}
	}
	if strings.Contains(out, imgURL) {
		t.Fatal("markdown still contains original image URL; rewrite failed")
	}
	if strings.Count(out, remoteURL) != 2 {
		// 新上传的 URL 可能与第 1 步不同，但重复 URL 应被缓存复用同一个结果；至少应不含原 URL
		t.Logf("note: rewritten markdown size=%d (expected duplicate URL reused)", len(out))
	}
	// 提取重写后的图片 URL 并确认可访问
	var rewrittenURL string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "![verify](") {
			rewrittenURL = strings.TrimSuffix(strings.TrimPrefix(line, "![verify]("), ")")
		}
	}
	if rewrittenURL == "" {
		t.Fatal("failed to parse rewritten image URL")
	}
	if rewrittenURL == imgURL {
		t.Fatal("rewritten URL equals source URL")
	}
	verifyAccessible(rewrittenURL)
}
