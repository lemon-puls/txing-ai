package imagegen

import (
	"context"
	"strings"
	"testing"
)

func TestSizeForRatio(t *testing.T) {
	cases := map[string]string{
		"1:1":    "1024x1024",
		"4:3":    "1152x864",
		"3:4":    "864x1152",
		"16:9":   "1536x864",
		"9:16":   "864x1536",
		"":       "1024x1024", // 非法/空比例回退 1:1
		"2.35:1": "1024x1024",
	}
	for ratio, want := range cases {
		if got := SizeForRatio(ratio); got != want {
			t.Errorf("SizeForRatio(%q) = %q, want %q", ratio, got, want)
		}
	}
}

func TestNormalizeRatio(t *testing.T) {
	if got := NormalizeRatio(" 16:9 "); got != Ratio16x9 {
		t.Fatalf("expected 16:9, got %q", got)
	}
	if got := NormalizeRatio("nope"); got != Ratio1x1 {
		t.Fatalf("expected fallback 1:1, got %q", got)
	}
}

func TestMockImageSVGUsesRequestedSize(t *testing.T) {
	data, contentType, ext, err := MockImageSVG("赛博朋克城市夜景", SizeForRatio(Ratio16x9))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if contentType != "image/svg+xml" || ext != "svg" {
		t.Fatalf("unexpected meta: %s/%s", contentType, ext)
	}
	svg := string(data)
	if !strings.Contains(svg, `width="1536" height="864"`) {
		t.Errorf("expected 1536x864 viewport, got: %s", svg[:min(len(svg), 120)])
	}
	if !strings.Contains(svg, "赛博朋克城市夜景") {
		t.Errorf("prompt text missing from mock svg")
	}
}

func TestGenerateWithRetryUsingMock(t *testing.T) {
	p := &Provider{ChannelType: ChannelTypeMock, Model: "mock"}
	data, contentType, _, err := GenerateWithRetry(context.Background(), p, "cat", SizeForRatio(Ratio3x4), 2)
	if err != nil || len(data) == 0 {
		t.Fatalf("expected mock image, err=%v len=%d", err, len(data))
	}
	if contentType != "image/svg+xml" {
		t.Fatalf("unexpected content type %q", contentType)
	}
}

func TestDetectImageMeta(t *testing.T) {
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	if ct, ext := DetectImageMeta(png); ct != "image/png" || ext != "png" {
		t.Fatalf("expected png, got %s/%s", ct, ext)
	}
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F'}
	if ct, ext := DetectImageMeta(jpeg); ct != "image/jpeg" || ext != "jpg" {
		t.Fatalf("expected jpeg, got %s/%s", ct, ext)
	}
	if ct, ext := DetectImageMeta([]byte("not an image")); ct != "image/png" || ext != "png" {
		t.Fatalf("expected fallback png, got %s/%s", ct, ext)
	}
}
