package utils

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// 令牌撤销相关的 Redis key 前缀
const (
	// tokenRevokedKeyPrefix 单令牌黑名单：auth:revoked:jti:<jti>
	tokenRevokedKeyPrefix = "auth:revoked:jti:"
	// userRevokedBeforeKeyPrefix 用户级失效时间戳：auth:user:revoked-before:<uid>
	// 在该时间之前签发的所有令牌一律视为失效（改密/重置密码/登出全部设备时使用）
	userRevokedBeforeKeyPrefix = "auth:user:revoked-before:"
)

// RevokeToken 将单个令牌拉黑，TTL 为令牌剩余有效期；已过期令牌无需拉黑
func RevokeToken(ctx context.Context, rdb *redis.Client, claims *CustomClaims) error {
	if rdb == nil || claims == nil {
		return errors.New("redis 或 claims 为空")
	}
	if claims.ID == "" {
		return errors.New("token 缺少 jti")
	}
	if claims.ExpiresAt == nil {
		return errors.New("token 缺少过期时间")
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return nil
	}
	return rdb.Set(ctx, tokenRevokedKeyPrefix+claims.ID, "1", ttl).Err()
}

// IsTokenRevoked 判断指定 jti 是否已被拉黑
func IsTokenRevoked(ctx context.Context, rdb *redis.Client, tokenID string) (bool, error) {
	if rdb == nil || tokenID == "" {
		return false, nil
	}
	n, err := rdb.Exists(ctx, tokenRevokedKeyPrefix+tokenID).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RevokeUserTokensUntil 使用户在 until 之前签发的全部令牌失效
func RevokeUserTokensUntil(ctx context.Context, rdb *redis.Client, userID int64, until time.Time) error {
	if rdb == nil || userID <= 0 {
		return errors.New("参数不合法")
	}
	return rdb.Set(ctx, fmt.Sprintf("%s%d", userRevokedBeforeKeyPrefix, userID), until.Unix(), 0).Err()
}

// IsUserTokenRevoked 判断用户是否已在该令牌签发后做过全局失效操作
func IsUserTokenRevoked(ctx context.Context, rdb *redis.Client, userID int64, issuedAt time.Time) (bool, error) {
	if rdb == nil || userID <= 0 {
		return false, nil
	}
	val, err := rdb.Get(ctx, fmt.Sprintf("%s%d", userRevokedBeforeKeyPrefix, userID)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	revokedBefore, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return false, err
	}
	// 秒级精度：签发时间早于失效时刻的令牌无效；同一秒内新签发的令牌仍可用
	return issuedAt.Unix() < revokedBefore, nil
}

// IsClaimsRevoked 综合判断令牌是否已失效（单令牌黑名单 + 用户级失效时间）
func IsClaimsRevoked(ctx context.Context, rdb *redis.Client, claims *CustomClaims) (bool, error) {
	if claims == nil {
		return true, nil
	}
	revoked, err := IsTokenRevoked(ctx, rdb, claims.ID)
	if err != nil || revoked {
		return revoked, err
	}
	if claims.IssuedAt == nil {
		return false, nil
	}
	return IsUserTokenRevoked(ctx, rdb, claims.UserID, claims.IssuedAt.Time)
}
