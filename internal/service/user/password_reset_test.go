package userservice

import (
	"regexp"
	"testing"
)

func TestGenerateResetCode(t *testing.T) {
	re := regexp.MustCompile(`^\d{6}$`)
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code, err := generateResetCode()
		if err != nil {
			t.Fatalf("generateResetCode failed: %v", err)
		}
		if !re.MatchString(code) {
			t.Fatalf("code %q is not a 6-digit string", code)
		}
		seen[code] = true
	}
	// 100 次随机生成不应全部相同
	if len(seen) < 2 {
		t.Fatal("generated codes are not random")
	}
}

func TestPasswordResetKeysNormalized(t *testing.T) {
	if passwordResetCodeKey(" User@Example.com ") != passwordResetCodeKey("user@example.com") {
		t.Fatal("email keys should be case-insensitive and trimmed")
	}
}
