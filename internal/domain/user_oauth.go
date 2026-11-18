package domain

import "time"

// 第三方 OAuth 平台标识。新增平台（google/gitee 等）只需加常量 + 一个适配器，
// user_oauth_accounts 表结构无需变更。
// OAuth provider keys. Adding a provider (google/gitee/...) needs only a constant
// and an adapter; the user_oauth_accounts schema stays unchanged.
const (
	OAuthProviderGithub = "github"
)

// UserOAuthAccount 第三方账号绑定关系
// 一个本站用户可以绑定多个平台（每个平台一条），一个平台账号也只能绑定一个本站用户。
// Binding between a local user and a third-party OAuth account.
type UserOAuthAccount struct {
	BaseModel
	// 本站用户 ID
	UserId int64 `gorm:"column:user_id;not null;index;uniqueIndex:uk_user_provider,priority:1;comment:本站用户ID" json:"userId"`
	// 平台标识：github / google / gitee ...
	Provider string `gorm:"column:provider;type:varchar(32);not null;uniqueIndex:uk_provider_uid,priority:1;uniqueIndex:uk_user_provider,priority:2;comment:平台标识" json:"provider"`
	// 平台稳定用户 ID（GitHub 为数字 id，不能用可变的 login）
	ProviderUid string `gorm:"column:provider_uid;type:varchar(64);not null;uniqueIndex:uk_provider_uid,priority:2;comment:平台稳定用户ID" json:"providerUid"`
	// 平台用户名，仅展示
	Login string `gorm:"column:login;type:varchar(128);comment:平台用户名" json:"login"`
	// 平台邮箱
	Email string `gorm:"column:email;type:varchar(255);comment:平台邮箱" json:"email"`
	// 平台邮箱是否已验证（只有已验证邮箱才允许用于本地账号合并）
	EmailVerified bool `gorm:"column:email_verified;comment:平台邮箱是否已验证" json:"emailVerified"`
	// 平台头像（外链，可直接使用）
	Avatar string `gorm:"column:avatar;type:varchar(512);comment:平台头像" json:"avatar"`
	// 访问令牌（AES-GCM 密文，按平台适配器规范加密）
	AccessToken string `gorm:"column:access_token;type:varchar(2048);comment:访问令牌密文" json:"-"`
	// 刷新令牌（AES-GCM 密文）
	RefreshToken string `gorm:"column:refresh_token;type:varchar(2048);comment:刷新令牌密文" json:"-"`
	// 访问令牌过期时间
	TokenExpireAt *time.Time `gorm:"column:token_expire_at;comment:访问令牌过期时间" json:"-"`
	// 已授权的 scope，空格分隔
	Scope string `gorm:"column:scope;type:varchar(255);comment:已授权scope" json:"-"`
	// 平台原始用户信息（JSON），存放平台特有字段
	Raw string `gorm:"column:raw;type:text;comment:平台原始用户信息" json:"-"`
}

// TableName 显式指定表名：GORM 默认会把 OAuth 拆成 o_auth，
// 生成 user_o_auth_account 这样不可读的表名
func (UserOAuthAccount) TableName() string {
	return "user_oauth_accounts"
}
