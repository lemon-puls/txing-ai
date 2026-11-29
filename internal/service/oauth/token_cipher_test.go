package oauth

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestTokenCipherRoundTrip(t *testing.T) {
	c, err := NewTokenCipher("unit-test-key")
	if err != nil {
		t.Fatalf("创建 cipher 失败: %v", err)
	}
	for _, plain := range []string{"gho_abcdef123456", "含中文的令牌", strings.Repeat("x", 4096)} {
		enc, err := c.Encrypt(plain)
		if err != nil {
			t.Fatalf("加密失败: %v", err)
		}
		if enc == plain {
			t.Fatalf("密文不应等于明文")
		}
		got, err := c.Decrypt(enc)
		if err != nil {
			t.Fatalf("解密失败: %v", err)
		}
		if got != plain {
			t.Fatalf("解密结果不符: want %q got %q", plain, got)
		}
		// 同一明文两次加密应产生不同密文（随机 nonce）
		enc2, _ := c.Encrypt(plain)
		if enc2 == enc {
			t.Fatalf("随机 nonce 失效：两次密文相同")
		}
	}
}

func TestTokenCipherEmptyInput(t *testing.T) {
	c, _ := NewTokenCipher("k")
	enc, err := c.Encrypt("")
	if err != nil || enc != "" {
		t.Fatalf("空明文应返回空密文: %q %v", enc, err)
	}
	plain, err := c.Decrypt("")
	if err != nil || plain != "" {
		t.Fatalf("空密文应返回空明文: %q %v", plain, err)
	}
}

func TestTokenCipherTamperAndWrongKey(t *testing.T) {
	c, _ := NewTokenCipher("key-a")
	enc, _ := c.Encrypt("secret-token")

	other, _ := NewTokenCipher("key-b")
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatalf("错误密钥应解密失败")
	}

	raw, _ := base64.RawStdEncoding.DecodeString(enc)
	raw[len(raw)-1] ^= 0xff
	tampered := base64.RawStdEncoding.EncodeToString(raw)
	if _, err := c.Decrypt(tampered); err == nil {
		t.Fatalf("篡改密文应解密失败")
	}

	if _, err := c.Decrypt("not-base64!!!"); err == nil {
		t.Fatalf("非法 base64 应报错")
	}
	short := base64.RawStdEncoding.EncodeToString([]byte{1, 2, 3})
	if _, err := c.Decrypt(short); err == nil {
		t.Fatalf("长度不足的密文应报错")
	}
}

func TestNewTokenCipherEmptyKey(t *testing.T) {
	if _, err := NewTokenCipher(""); err == nil {
		t.Fatalf("空密钥应报错")
	}
}
