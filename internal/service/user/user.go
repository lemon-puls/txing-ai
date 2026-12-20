package userservice

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/enum"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/vo"

	"gorm.io/gorm"
)

func ListUser(queryDto dto.ListUserReq, db *gorm.DB) *page.PageVo[domain.User] {

	var users []domain.User

	query := db

	if queryDto.Username != "" {
		query = query.Where("user_name like ?", "%"+queryDto.Username+"%")
	}

	if queryDto.Status != nil {
		query = query.Where("status = ?", queryDto.Status)
	}

	paginate, err := page.Paginate[domain.User](query, queryDto.PageRequest, &users)
	if err != nil {
		panic(err)
	}

	return paginate
}

// RefreshToken 使用刷新令牌换取新的令牌对。
// 校验 refresh 类型、是否已拉黑/用户级失效、用户状态；成功后轮换旧 refresh（旧令牌立即失效）。
func RefreshToken(refreshToken string, db *gorm.DB, rdb *redis.Client) (*vo.TokenPair, error) {
	// 验证刷新令牌（仅接受 refresh 类型）
	claims, err := utils.VerifyRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("刷新令牌无效或已过期，请重新登录")
	}

	// 令牌是否已失效（登出拉黑 / 改密后全局失效）
	if rdb != nil {
		revoked, rerr := utils.IsClaimsRevoked(context.Background(), rdb, claims)
		if rerr != nil {
			log.Error("check refresh token revocation failed", zap.Error(rerr))
			return nil, errors.New("校验登录状态失败，请稍后重试")
		}
		if revoked {
			return nil, errors.New("登录已失效，请重新登录")
		}
	} else {
		return nil, errors.New("登录服务异常，请稍后重试")
	}

	// 获取用户信息
	var user domain.User
	if err := db.First(&user, claims.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	if user.Status == enum.UserStatusForbidden {
		return nil, errors.New("账号已被禁用")
	}

	accessToken, newRefreshToken, err := utils.GenerateTokenPair(user.Id, user.Role)
	if err != nil {
		log.Error("generate token pair error", zap.Error(err))
		return nil, err
	}

	// 轮换：旧 refresh 立即失效，避免泄露后被重复使用
	if err := utils.RevokeToken(context.Background(), rdb, claims); err != nil {
		log.Warn("revoke old refresh token failed", zap.Error(err))
	}

	return &vo.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// GetUserByUserId 根据用户ID获取用户信息
func GetUserByUserId(userId int64, db *gorm.DB) *domain.User {
	var user domain.User
	result := db.Where("id = ?", userId).First(&user)
	if result.Error != nil {
		log.Error("get user by id error", zap.Error(result.Error))
		panic(result.Error)
	}
	return &user
}
