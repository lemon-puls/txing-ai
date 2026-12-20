package dto

import "txing-ai/internal/utils/page"

// RegisterReq 注册请求
// Register request
type RegisterReq struct {
	Username  string `json:"username" binding:"required,min=2,max=32" example:"johndoe"`     // 用户名 Username
	Password  string `json:"password" binding:"required,min=6,max=32" example:"password123"` // 密码 Password
	Email     string `json:"email" binding:"required,email" example:"john@example.com"`      // 邮箱 Email
	Captcha   string `json:"captcha" binding:"required,len=4" example:"1234"`                // 验证码 Captcha
	CaptchaId string `json:"captchaId" binding:"required" example:"abc123"`                  // 验证码ID Captcha ID
	Phone     string `json:"phone" example:"13800138000"`                                    // 手机号 Phone number
}

// LoginReq 登录请求
// Login request
type LoginReq struct {
	Username  string `json:"username" binding:"required" example:"johndoe"`     // 用户名 Username
	Password  string `json:"password" binding:"required" example:"password123"` // 密码 Password
	Captcha   string `json:"captcha" binding:"required,len=4" example:"1234"`   // 验证码 Captcha
	CaptchaId string `json:"captchaId" binding:"required" example:"abc123"`     // 验证码ID Captcha ID
}

// UpdateProfileReq 更新个人信息请求
// Update profile request
type UpdateProfileReq struct {
	Email  string `json:"email" binding:"omitempty,email" example:"john@example.com"` // 邮箱 Email
	Phone  string `json:"phone" example:"13800138000"`                                // 手机号 Phone number
	Gender int8   `json:"gender" example:"1"`                                         // 性别 Gender: 0-未知 1-男 2-女
	Age    int8   `json:"age" example:"18"`                                           // 年龄 Age
	Avatar string `json:"avatar" example:"https://example.com/avatar.jpg"`            // 头像 Avatar URL
}

// UpdatePasswordReq 修改密码请求
// Update password request
// old_password 不再强制要求：第三方登录创建的账号初始无密码，设置密码时无需旧密码
// (old_password is optional so OAuth-created accounts can set their first password)
type UpdatePasswordReq struct {
	OldPassword string `json:"old_password" example:"oldpass123"`                    // 原密码（账号无密码时可留空）Old password
	NewPassword string `json:"new_password" binding:"required" example:"newpass123"` // 新密码 New password
}

// OAuthExchangeReq 第三方登录换取令牌请求
type OAuthExchangeReq struct {
	Ticket string `json:"ticket" binding:"required"` // 回调发放的一次性凭据
}

// ForgotPasswordReq 发送重置密码验证码请求
// Forgot password request
type ForgotPasswordReq struct {
	Email     string `json:"email" binding:"required,email" example:"john@example.com"` // 邮箱 Email
	Captcha   string `json:"captcha" binding:"required,len=4" example:"1234"`           // 验证码 Captcha
	CaptchaId string `json:"captchaId" binding:"required" example:"abc123"`             // 验证码ID Captcha ID
}

// ResetPasswordReq 重置密码请求（邮箱 + 邮件验证码 + 新密码）
// Reset password request
type ResetPasswordReq struct {
	Email       string `json:"email" binding:"required,email" example:"john@example.com"`         // 邮箱 Email
	Code        string `json:"code" binding:"required,len=6" example:"123456"`                    // 邮件验证码 Email verification code
	NewPassword string `json:"new_password" binding:"required,min=6,max=32" example:"newpass123"` // 新密码 New password
}

// LogoutReq 退出登录请求（可选携带刷新令牌，用于一并失效）
// Logout request
type LogoutReq struct {
	RefreshToken string `json:"refreshToken,omitempty"` // 刷新令牌 Refresh token
}

// ListUserReq 获取用户列表请求
// List users request
type ListUserReq struct {
	page.PageRequest
	Username string `form:"username" example:"john"` // 用户名 Username
	Status   *int   `form:"status" example:"0"`      // 状态 Status: 0-正常 1-禁用
}
