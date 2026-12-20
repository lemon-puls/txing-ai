package userservice

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"txing-ai/internal/utils"
)

const (
	// PasswordResetCodeTTL 重置密码验证码有效期
	PasswordResetCodeTTL = 10 * time.Minute
	// PasswordResetCooldown 同一邮箱两次发送验证码的最小间隔
	PasswordResetCooldown = 60 * time.Second
	// PasswordResetMaxAttempts 单次验证码允许的最大错误次数
	PasswordResetMaxAttempts = 5
)

var (
	// ErrResetCodeTooFrequent 验证码请求过于频繁
	ErrResetCodeTooFrequent = errors.New("验证码发送过于频繁，请稍后再试")
	// ErrResetCodeMissing 验证码不存在或已过期
	ErrResetCodeMissing = errors.New("验证码已过期或不存在，请重新获取")
	// ErrResetCodeIncorrect 验证码错误
	ErrResetCodeIncorrect = errors.New("验证码错误")
	// ErrResetCodeTooManyAttempts 验证码错误次数过多
	ErrResetCodeTooManyAttempts = errors.New("验证码错误次数过多，请重新获取")
	// ErrResetStoreUnavailable Redis 不可用
	ErrResetStoreUnavailable = errors.New("验证码服务暂不可用，请稍后重试")
)

func passwordResetCodeKey(email string) string {
	return "auth:password-reset:code:" + strings.ToLower(strings.TrimSpace(email))
}

func passwordResetAttemptsKey(email string) string {
	return "auth:password-reset:attempts:" + strings.ToLower(strings.TrimSpace(email))
}

func passwordResetCooldownKey(email string) string {
	return "auth:password-reset:cooldown:" + strings.ToLower(strings.TrimSpace(email))
}

// generateResetCode 生成 6 位数字验证码（密码学随机）
func generateResetCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// IssuePasswordResetCode 生成并保存重置密码验证码（带发送冷却）。
// 返回生成的验证码，由调用方通过邮件发送。
func IssuePasswordResetCode(ctx context.Context, rdb *redis.Client, email string) (string, error) {
	if rdb == nil {
		return "", ErrResetStoreUnavailable
	}
	email = strings.ToLower(strings.TrimSpace(email))
	ok, err := rdb.SetNX(ctx, passwordResetCooldownKey(email), "1", PasswordResetCooldown).Result()
	if err != nil {
		return "", ErrResetStoreUnavailable
	}
	if !ok {
		return "", ErrResetCodeTooFrequent
	}
	code, err := generateResetCode()
	if err != nil {
		_ = rdb.Del(ctx, passwordResetCooldownKey(email)).Err()
		return "", err
	}
	pipe := rdb.TxPipeline()
	pipe.Set(ctx, passwordResetCodeKey(email), code, PasswordResetCodeTTL)
	pipe.Del(ctx, passwordResetAttemptsKey(email))
	if _, err := pipe.Exec(ctx); err != nil {
		return "", ErrResetStoreUnavailable
	}
	return code, nil
}

// DeletePasswordResetCode 删除已生成但未成功发出的验证码（同时释放发送冷却，允许立即重试）
func DeletePasswordResetCode(ctx context.Context, rdb *redis.Client, email string) error {
	if rdb == nil {
		return ErrResetStoreUnavailable
	}
	email = strings.ToLower(strings.TrimSpace(email))
	pipe := rdb.TxPipeline()
	pipe.Del(ctx, passwordResetCodeKey(email))
	pipe.Del(ctx, passwordResetAttemptsKey(email))
	pipe.Del(ctx, passwordResetCooldownKey(email))
	_, err := pipe.Exec(ctx)
	return err
}

// ConsumePasswordResetCode 校验并消费重置密码验证码；错误次数超限后自动作废
func ConsumePasswordResetCode(ctx context.Context, rdb *redis.Client, email, code string) error {
	if rdb == nil {
		return ErrResetStoreUnavailable
	}
	email = strings.ToLower(strings.TrimSpace(email))
	stored, err := rdb.Get(ctx, passwordResetCodeKey(email)).Result()
	if errors.Is(err, redis.Nil) {
		return ErrResetCodeMissing
	}
	if err != nil {
		return ErrResetStoreUnavailable
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(strings.TrimSpace(code))) != 1 {
		attempts, aerr := rdb.Incr(ctx, passwordResetAttemptsKey(email)).Result()
		if aerr == nil {
			_ = rdb.Expire(ctx, passwordResetAttemptsKey(email), PasswordResetCodeTTL).Err()
		}
		if aerr == nil && attempts >= PasswordResetMaxAttempts {
			_ = rdb.Del(ctx, passwordResetCodeKey(email)).Err()
			return ErrResetCodeTooManyAttempts
		}
		return ErrResetCodeIncorrect
	}
	pipe := rdb.TxPipeline()
	pipe.Del(ctx, passwordResetCodeKey(email))
	pipe.Del(ctx, passwordResetAttemptsKey(email))
	if _, err := pipe.Exec(ctx); err != nil {
		return ErrResetStoreUnavailable
	}
	return nil
}

// RevokeAllUserTokens 使指定用户在某一时刻之前签发的全部令牌失效
func RevokeAllUserTokens(ctx context.Context, rdb *redis.Client, userID int64) error {
	return utils.RevokeUserTokensUntil(ctx, rdb, userID, time.Now())
}
