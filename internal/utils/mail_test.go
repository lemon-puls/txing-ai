package utils

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"txing-ai/internal/global"
)

func TestSendMailNotConfigured(t *testing.T) {
	if err := SendMail(nil, "a@example.com", "s", "b"); !errors.Is(err, ErrMailNotConfigured) {
		t.Fatalf("SendMail(nil) err = %v, want ErrMailNotConfigured", err)
	}
	if err := SendMail(&global.EmailConfig{Enabled: false, Host: "smtp.example.com", Port: 465}, "a@example.com", "s", "b"); !errors.Is(err, ErrMailNotConfigured) {
		t.Fatalf("SendMail(disabled) err = %v, want ErrMailNotConfigured", err)
	}
}

func TestBuildMailMessage(t *testing.T) {
	body := "【Txing AI】您的验证码是：123456"
	msg := buildMailMessage("Txing AI", "no-reply@example.com", "user@example.com", "密码重置验证码", body)

	if !strings.Contains(msg, "To: user@example.com\r\n") {
		t.Fatalf("message missing To header:\n%s", msg)
	}
	if !strings.Contains(msg, "From: ") || !strings.Contains(msg, "<no-reply@example.com>") {
		t.Fatalf("message missing From header:\n%s", msg)
	}
	if !strings.HasPrefix(msg, "From: ") {
		t.Fatalf("From must be the first header")
	}
	// 主题应以 RFC 2047 UTF-8 编码，不能直接出现中文原文
	if strings.Contains(msg, "Subject: 密码重置验证码") {
		t.Fatalf("subject should be encoded")
	}
	parts := strings.SplitN(msg, "\r\n\r\n", 2)
	if len(parts) != 2 {
		t.Fatalf("message should contain header/body separator")
	}
	// base64 正文可解码回原文
	encodedBody := strings.ReplaceAll(strings.TrimSpace(parts[1]), "\r\n", "")
	decoded, err := base64.StdEncoding.DecodeString(encodedBody)
	if err != nil {
		t.Fatalf("decode body failed: %v", err)
	}
	if string(decoded) != body {
		t.Fatalf("decoded body = %q, want %q", string(decoded), body)
	}
	// 每行不超过 76 字符
	for _, line := range strings.Split(parts[1], "\r\n") {
		if len(line) > 76 {
			t.Fatalf("base64 line too long: %d", len(line))
		}
	}
}
