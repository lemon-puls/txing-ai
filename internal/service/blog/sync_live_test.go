package blog

// 掘金真实接口探针：JUEJIN_ENC=<加密凭据> go test -run TestJuejinUploadLive
// 排查图片上传接口的真实响应形态；不带环境变量时跳过。
import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestJuejinUploadLive(t *testing.T) {
	enc := os.Getenv("JUEJIN_ENC")
	if enc == "" {
		t.Skip("JUEJIN_ENC 未设置，跳过真实接口探针")
	}
	if _, statErr := os.Stat("runtime/config.yaml"); statErr != nil {
		if _, err2 := os.Stat("../../../runtime/config.yaml"); err2 == nil {
			if chErr := os.Chdir("../../../"); chErr != nil {
				t.Fatal(chErr)
			}
		}
	}
	cred, credErr := decryptSyncCredential(enc)
	if credErr != nil {
		t.Fatalf("解密失败: %v", credErr)
	}
	client := newJuejinClient(juejinAPIBase, cred)

	// 1x1 PNG
	png := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00,
		0x0D, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x62, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
	}

	// veImageX 全流程
	ad := &juejinAdapter{}
	out, upErr := ad.UploadImage(context.Background(), cred, png, "test.png")
	if upErr != nil {
		t.Logf("UploadImage(veImageX) => ERR %v", upErr)
	} else {
		t.Logf("UploadImage(veImageX) => %s", out)
	}

	// 基线：user/get 确认 Cookie 有效性
	if data, err := client.do(context.Background(), "GET", "/user_api/v1/user/get", "aid=2608&spider=0", nil); err != nil {
		t.Logf("baseline user/get => ERR %v", err)
	} else {
		s := string(data)
		if len(s) > 100 {
			s = s[:100]
		}
		t.Logf("baseline user/get => %s", strings.ReplaceAll(s, "\n", ""))
	}
}
