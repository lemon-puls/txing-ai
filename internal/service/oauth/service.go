package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/enum"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
)

// Service 第三方登录编排：令牌交换、身份匹配、绑定/建号
type Service struct {
	cfg    *global.GithubOAuthConfig
	client *GithubClient
	cipher *TokenCipher
}

// NewService 构造服务；未启用或配置不全时返回 ErrNotConfigured
func NewService(cfg *global.GithubOAuthConfig, encryptKey string) (*Service, error) {
	if cfg == nil || !cfg.Enabled || cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.RedirectURI == "" {
		return nil, ErrNotConfigured
	}
	cipher, err := NewTokenCipher(encryptKey)
	if err != nil {
		return nil, err
	}
	return &Service{cfg: cfg, client: NewGithubClient(cfg), cipher: cipher}, nil
}

// NewFromGlobal 从全局配置构造服务（配置热更新后下次请求自动生效）。
// 令牌加密密钥缺省回退 jwt_secret，避免新增必填项。
func NewFromGlobal() (*Service, error) {
	appCfg := global.LoadConfig()
	if appCfg == nil || appCfg.OAuthConfig == nil {
		return nil, ErrNotConfigured
	}
	key := appCfg.OAuthConfig.TokenEncryptKey
	if key == "" && appCfg.AuthConfig != nil {
		key = appCfg.AuthConfig.JwtSecret
	}
	return NewService(appCfg.OAuthConfig.Github, key)
}

// AuthorizeURL 授权页地址（含 state）
func (s *Service) AuthorizeURL(state string) string {
	return s.client.AuthorizeURL(state)
}

// Scope 返回本次授权申请的 scope
func (s *Service) Scope() string { return s.client.Cfg().Scope }

// CompleteResult 一次 OAuth 流程的落库结果
type CompleteResult struct {
	User    *domain.User
	Created bool // 新建账号
	Merged  bool // 按已验证邮箱合并到已有账号
	Bound   bool // 绑定到当前登录账号
}

// CompleteLogin 用授权码完成登录/绑定。
// mode=bind 时要求 currentUserID > 0，且流程在事务内完成。
func (s *Service) CompleteLogin(ctx context.Context, db *gorm.DB, code string, mode BindMode, currentUserID int64) (*CompleteResult, error) {
	if code == "" {
		return nil, errors.New("缺少授权码")
	}
	if mode == ModeBind && currentUserID <= 0 {
		return nil, ErrNotLoggedIn
	}

	token, err := s.client.ExchangeCode(ctx, code)
	if err != nil {
		log.Warn("oauth GitHub 令牌交换失败", zap.Error(err))
		return nil, fmt.Errorf("授权已失效，请重新发起登录")
	}
	user, err := s.client.FetchUser(ctx, token.AccessToken)
	if err != nil {
		log.Warn("oauth 获取 GitHub 用户失败", zap.Error(err))
		return nil, ErrGithubUnavailable
	}
	// 邮箱接口可能因 scope 不足而失败：降级为无邮箱，不影响登录本身
	emails, err := s.client.FetchEmails(ctx, token.AccessToken)
	if err != nil {
		log.Warn("oauth 获取 GitHub 邮箱失败，按无邮箱处理", zap.Error(err))
		emails = nil
	}
	verifiedEmail, _ := PickPrimaryEmail(emails)

	profile := bindingProfile{
		providerUID: fmt.Sprintf("%d", user.Id),
		login:       user.Login,
		email:       verifiedEmail,
		rawEmail:    user.Email,
		avURL:       user.AvatarURL,
	}
	encAccess, err := s.cipher.Encrypt(token.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("加密访问令牌失败: %w", err)
	}
	encRefresh, err := s.cipher.Encrypt(token.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("加密刷新令牌失败: %w", err)
	}
	var expireAt *time.Time
	if token.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
		expireAt = &t
	}
	rawJSON, _ := json.Marshal(user)

	result := &CompleteResult{}
	dbtxErr := db.Transaction(func(tx *gorm.DB) error {
		var binding domain.UserOAuthAccount
		existing := (*domain.UserOAuthAccount)(nil)
		err := tx.Where("provider = ? AND provider_uid = ?", domain.OAuthProviderGithub, profile.providerUID).First(&binding).Error
		switch {
		case err == nil:
			existing = &binding
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}

		var matched *domain.User
		if verifiedEmail != "" {
			var u domain.User
			e := tx.Where("email = ?", verifiedEmail).First(&u).Error
			switch {
			case e == nil:
				matched = &u
			case !errors.Is(e, gorm.ErrRecordNotFound):
				return e
			}
		}

		action, aerr := DecideBindAction(existing, mode, currentUserID, matched)
		if aerr != nil {
			return aerr
		}

		switch action {
		case ActionRejectAdminEmail:
			return ErrAdminEmailConflict

		case ActionLoginExisting:
			if existing.UserId != currentUserID && mode == ModeBind {
				return ErrBindingTaken
			}
			var u domain.User
			if err := tx.First(&u, existing.UserId).Error; err != nil {
				return err
			}
			if u.Status == enum.UserStatusForbidden {
				return ErrUserDisabled
			}
			if err := s.updateBinding(tx, existing, profile, encAccess, encRefresh, expireAt, token.Scope, rawJSON); err != nil {
				return err
			}
			result.User = &u
			if mode == ModeBind {
				result.Bound = true
			}

		case ActionBindCurrent:
			var u domain.User
			if err := tx.First(&u, currentUserID).Error; err != nil {
				return err
			}
			if u.Status == enum.UserStatusForbidden {
				return ErrUserDisabled
			}
			if existing != nil {
				return ErrBindingTaken
			}
			if hasProviderBinding(tx, currentUserID) {
				return ErrUserAlreadyBound
			}
			if err := tx.Create(s.newBindingRow(currentUserID, profile, encAccess, encRefresh, expireAt, token.Scope, rawJSON)).Error; err != nil {
				return err
			}
			result.User = &u
			result.Bound = true
			log.Info("oauth 账号绑定",
				zap.Int64("userId", u.Id), zap.String("provider", domain.OAuthProviderGithub),
				zap.String("providerUid", profile.providerUID), zap.String("login", profile.login))

		case ActionMergeEmail:
			if matched.Status == enum.UserStatusForbidden {
				return ErrUserDisabled
			}
			if hasProviderBinding(tx, matched.Id) {
				return ErrUserAlreadyBound
			}
			if err := tx.Create(s.newBindingRow(matched.Id, profile, encAccess, encRefresh, expireAt, token.Scope, rawJSON)).Error; err != nil {
				return err
			}
			result.User = matched
			result.Merged = true
			// 审计：邮箱合并会把既有账号的登录方式扩容，留痕便于事后追溯
			log.Info("oauth 账号自动合并",
				zap.Int64("userId", matched.Id), zap.String("provider", domain.OAuthProviderGithub),
				zap.String("providerUid", profile.providerUID), zap.String("verifiedEmail", verifiedEmail))

		case ActionCreateUser:
			username := GenerateUsername(user.Login, func(name string) bool {
				var n int64
				tx.Model(&domain.User{}).Where("username = ?", name).Count(&n)
				return n > 0
			})
			u := &domain.User{
				Username: username,
				Password: "", // 第三方账号无密码，需在个人设置中主动设置
				Email:    verifiedEmail,
				Avatar:   user.AvatarURL,
				Status:   enum.UserStatusNormal,
				Role:     enum.UserTypeNormal,
			}
			if err := tx.Create(u).Error; err != nil {
				return err
			}
			if err := tx.Create(s.newBindingRow(u.Id, profile, encAccess, encRefresh, expireAt, token.Scope, rawJSON)).Error; err != nil {
				return err
			}
			result.User = u
			result.Created = true
			log.Info("oauth 自动建号",
				zap.Int64("userId", u.Id), zap.String("username", username),
				zap.String("provider", domain.OAuthProviderGithub), zap.String("providerUid", profile.providerUID))
		}
		return nil
	})
	if dbtxErr != nil {
		return nil, dbtxErr
	}
	return result, nil
}

type bindingProfile struct {
	providerUID string
	login       string
	email       string
	rawEmail    string
	avURL       string
}

func (s *Service) newBindingRow(userID int64, p bindingProfile, access, refresh string, expireAt *time.Time, scope string, raw []byte) *domain.UserOAuthAccount {
	email := p.email
	if email == "" {
		email = p.rawEmail
	}
	return &domain.UserOAuthAccount{
		UserId:        userID,
		Provider:      domain.OAuthProviderGithub,
		ProviderUid:   p.providerUID,
		Login:         p.login,
		Email:         email,
		EmailVerified: p.email != "",
		Avatar:        p.avURL,
		AccessToken:   access,
		RefreshToken:  refresh,
		TokenExpireAt: expireAt,
		Scope:         scope,
		Raw:           string(raw),
	}
}

func (s *Service) updateBinding(tx *gorm.DB, binding *domain.UserOAuthAccount, p bindingProfile, access, refresh string, expireAt *time.Time, scope string, raw []byte) error {
	email := p.email
	if email == "" {
		email = p.rawEmail
	}
	return tx.Model(binding).Updates(map[string]any{
		"login":           p.login,
		"email":           email,
		"email_verified":  p.email != "",
		"avatar":          p.avURL,
		"access_token":    access,
		"refresh_token":   refresh,
		"token_expire_at": expireAt,
		"scope":           scope,
		"raw":             string(raw),
	}).Error
}

func hasProviderBinding(tx *gorm.DB, userID int64) bool {
	var n int64
	tx.Model(&domain.UserOAuthAccount{}).
		Where("user_id = ? AND provider = ?", userID, domain.OAuthProviderGithub).Count(&n)
	return n > 0
}

// ListBindings 当前用户已绑定的第三方账号
func ListBindings(db *gorm.DB, userID int64) ([]domain.UserOAuthAccount, error) {
	var rows []domain.UserOAuthAccount
	err := db.Where("user_id = ?", userID).Order("id ASC").Find(&rows).Error
	return rows, err
}

// Unbind 解绑前要求账号已有登录密码，避免第三方平台不可达时账号被锁死。
// 采用物理删除：软删会占用 (provider, provider_uid) / (user_id, provider) 唯一索引，
// 导致以后重新绑定同一个 GitHub 账号失败。
func Unbind(db *gorm.DB, userID int64, provider string) error {
	var user domain.User
	if err := db.First(&user, userID).Error; err != nil {
		return err
	}
	if user.Password == "" {
		return errors.New("请先设置登录密码再解绑第三方账号")
	}
	res := db.Unscoped().Where("user_id = ? AND provider = ?", userID, provider).Delete(&domain.UserOAuthAccount{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("未绑定该第三方账号")
	}
	log.Info("oauth 账号解绑", zap.Int64("userId", userID), zap.String("provider", provider))
	return nil
}
