package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"

	"github.com/golang-jwt/jwt/v4"
)

// Token 类型：access 用于业务鉴权，refresh 仅用于换取新令牌
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

type CustomClaims struct {
	UserID    int64  `json:"userId"`
	Role      int8   `json:"role"`
	TokenType string `json:"tokenType"`
	jwt.RegisteredClaims
}

var secret string

// access token 过期时间 默认 5 分钟
var accessTokenExpire = 5 * time.Minute

// refresh token 过期时间 默认 7 天
var refreshTokenExpire = 7 * 24 * time.Hour

func InitJwtSecret(authConfig *global.AuthConfig) {
	if authConfig == nil {
		panic("auth config is nil")
	}
	secret = authConfig.JwtSecret
	if authConfig.AccessTokenExpire > 0 {
		accessTokenExpire = authConfig.AccessTokenExpire * time.Second
	}
	if authConfig.RefreshTokenExpire > 0 {
		refreshTokenExpire = authConfig.RefreshTokenExpire * time.Second
	}
}

func generateToken(userId int64, role int8, tokenType string, expire time.Duration) (string, error) {
	if secret == "" {
		log.Error("jwt secret is empty")
		return "", errors.New("jwt secret is empty")
	}
	tokenID, err := newTokenID()
	if err != nil {
		return "", err
	}
	mySigningKey := []byte(secret)
	now := time.Now()
	// Create the claims
	claims := CustomClaims{
		UserID:    userId,
		Role:      role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,                             // 唯一 ID：支持登出/刷新后按 jti 拉黑
			ExpiresAt: jwt.NewNumericDate(now.Add(expire)), // 过期时间
			IssuedAt:  jwt.NewNumericDate(now),             // 签发时间
			NotBefore: jwt.NewNumericDate(now),             // 生效时间
			Issuer:    "txing-ai",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(mySigningKey)
	return tokenString, err
}

func newTokenID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func AccessToken(userId int64, role int8) (string, error) {
	return generateToken(userId, role, TokenTypeAccess, accessTokenExpire)
}

func RefreshToken(userId int64, role int8) (string, error) {
	return generateToken(userId, role, TokenTypeRefresh, refreshTokenExpire)
}

// GenerateTokenPair 生成 access token 和 refresh token
func GenerateTokenPair(userId int64, role int8) (accessToken string, refreshToken string, err error) {
	accessToken, err = AccessToken(userId, role)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = RefreshToken(userId, role)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func VerifyToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 仅允许 HS256，避免算法混淆
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, errors.New("解析 token 失败")
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		//fmt.Printf("%v %v", claims.UserID, claims.RegisteredClaims.Issuer)
		return claims, nil
	}
	return nil, errors.New("token 不合法")
}

// VerifyAccessToken 校验访问令牌：必须是通过 AccessToken 签发的 access 类型令牌
func VerifyAccessToken(tokenString string) (*CustomClaims, error) {
	claims, err := VerifyToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenTypeAccess {
		return nil, errors.New("token 类型不匹配")
	}
	return claims, nil
}

// VerifyRefreshToken 校验刷新令牌：必须是 refresh 类型令牌
func VerifyRefreshToken(tokenString string) (*CustomClaims, error) {
	claims, err := VerifyToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenTypeRefresh {
		return nil, errors.New("token 类型不匹配")
	}
	return claims, nil
}
