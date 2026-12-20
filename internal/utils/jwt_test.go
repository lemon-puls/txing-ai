package utils

import (
	"testing"
	"txing-ai/internal/global"
)

func TestTokenPairTypeAndID(t *testing.T) {
	InitJwtSecret(&global.AuthConfig{
		JwtSecret:          "unit-test-secret",
		AccessTokenExpire:  600,
		RefreshTokenExpire: 604800,
	})

	access, refresh, err := GenerateTokenPair(42, 1)
	if err != nil {
		t.Fatalf("GenerateTokenPair failed: %v", err)
	}

	accessClaims, err := VerifyAccessToken(access)
	if err != nil {
		t.Fatalf("VerifyAccessToken(access) failed: %v", err)
	}
	if accessClaims.UserID != 42 || accessClaims.Role != 1 {
		t.Fatalf("unexpected access claims: %+v", accessClaims)
	}
	if accessClaims.ID == "" {
		t.Fatal("access token should carry jti")
	}
	if accessClaims.TokenType != TokenTypeAccess {
		t.Fatalf("access token type = %q, want %q", accessClaims.TokenType, TokenTypeAccess)
	}

	refreshClaims, err := VerifyRefreshToken(refresh)
	if err != nil {
		t.Fatalf("VerifyRefreshToken(refresh) failed: %v", err)
	}
	if refreshClaims.ID == "" || refreshClaims.ID == accessClaims.ID {
		t.Fatal("refresh token should have its own unique jti")
	}
	if refreshClaims.TokenType != TokenTypeRefresh {
		t.Fatalf("refresh token type = %q, want %q", refreshClaims.TokenType, TokenTypeRefresh)
	}

	// 类型隔离：access 不能当 refresh 用，refresh 也不能当 access 用
	if _, err := VerifyRefreshToken(access); err == nil {
		t.Fatal("access token must not pass VerifyRefreshToken")
	}
	if _, err := VerifyAccessToken(refresh); err == nil {
		t.Fatal("refresh token must not pass VerifyAccessToken")
	}
}
