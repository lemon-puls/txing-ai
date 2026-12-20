package user

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/samber/lo"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/enum"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	userservice "txing-ai/internal/service/user"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/captcha"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/vo"
)

// getRDB 从 gin 上下文获取 Redis 客户端（BuiltinMiddleWare 已全局注入）
func getRDB(ctx *gin.Context) *redis.Client {
	if rdb, ok := utils.GetFromContextWithOK[*redis.Client](ctx, "redis"); ok {
		return rdb
	}
	return nil
}

// Register 用户注册
// @Summary 用户注册
// @Description 新用户注册
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.RegisterReq true "注册信息"
// @Success 200 {object} utils.Response{data=vo.UserVO}
// @Router /api/user/register [post]
func userRegister(ctx *gin.Context) {
	var req dto.RegisterReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	// 验证验证码
	if !captcha.Verify(req.CaptchaId, req.Captcha) {
		utils.ErrorWithMsg(ctx, "验证码错误", nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)

	// 检查用户名是否已存在
	var count int64
	if err := db.Model(&domain.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		utils.ErrorWithMsg(ctx, "系统错误", err)
		return
	}
	if count > 0 {
		utils.ErrorWithMsg(ctx, "用户名已存在", nil)
		return
	}

	// 检查邮箱是否已存在
	if err := db.Model(&domain.User{}).Where("email = ?", req.Email).Count(&count).Error; err != nil {
		utils.ErrorWithMsg(ctx, "系统错误", err)
		return
	}
	if count > 0 {
		utils.ErrorWithMsg(ctx, "邮箱已存在", nil)
		return
	}

	// 创建用户
	user := &domain.User{
		Username: req.Username,
		Password: utils.EncryptPasswd(req.Password),
		Email:    req.Email,
		Phone:    req.Phone,
		Status:   0, // 正常状态
		Role:     0, // 普通用户
	}

	if err := db.Create(user).Error; err != nil {
		utils.ErrorWithMsg(ctx, "注册失败", err)
		return
	}

	utils.OkWithData(ctx, vo.ToUserVO(*user))
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录并返回token
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.LoginReq true "登录信息"
// @Success 200 {object} utils.Response{data=vo.LoginVO}
// @Router /api/user/login [post]
func Login(ctx *gin.Context) {
	var req dto.LoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	// 验证验证码
	if !captcha.Verify(req.CaptchaId, req.Captcha) {
		utils.ErrorWithMsg(ctx, "验证码错误", nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)

	var user domain.User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		utils.ErrorWithMsg(ctx, "用户不存在", err)
		return
	}

	// 验证密码：第三方登录创建的账号没有密码，明确引导而非报"密码错误"
	// OAuth-created accounts have no password; guide the user instead of a bare mismatch
	if user.Password == "" {
		utils.ErrorWithMsg(ctx, "该账号未设置登录密码，请使用第三方登录，或登录后在个人设置中设置密码", nil)
		return
	}
	if !utils.VerifyPasswd(req.Password, user.Password) {
		utils.ErrorWithMsg(ctx, "密码错误", nil)
		return
	}

	// 检查用户状态
	if user.Status == enum.UserStatusForbidden {
		utils.ErrorWithMsg(ctx, "账号已被禁用", nil)
		return
	}

	// 生成 token
	accessToken, refreshToken, err := utils.GenerateTokenPair(user.Id, user.Role)
	if err != nil {
		utils.ErrorWithMsg(ctx, "生成 token 失败", err)
		return
	}

	// 头像预签名
	url, _ := cosClient.GenerateDownloadPresignedURL(user.Avatar)
	user.Avatar = url

	utils.OkWithData(ctx, vo.ToLoginVO(user, accessToken, refreshToken))
}

// UpdateProfile 更新个人信息
// @Summary 更新个人信息
// @Description 更新当前登录用户的个人信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.UpdateProfileReq true "个人信息"
// @Success 200 {object} utils.Response{data=vo.UserVO}
// @Router /api/user/profile [put]
func UpdateProfile(ctx *gin.Context) {
	var req dto.UpdateProfileReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	// 获取当前用户信息
	userId := utils.GetUIDFromContext(ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)

	var user domain.User
	if err := db.First(&user, userId).Error; err != nil {
		utils.ErrorWithMsg(ctx, "用户不存在", err)
		return
	}

	// 只更新有值的字段
	updates := make(map[string]interface{})

	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Gender > 0 {
		updates["gender"] = req.Gender
	}
	if req.Age > 0 {
		updates["age"] = req.Age
	}
	if req.Avatar != "" {
		updates["avatar"] = cosClient.ConvertObjectPath(req.Avatar)
	}

	// 使用 Updates 方法只更新有变化的字段
	if err := db.Model(&user).Updates(updates).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新失败", err)
		return
	}

	// 重新查询最新的用户信息
	if err := db.First(&user, userId).Error; err != nil {
		utils.ErrorWithMsg(ctx, "获取更新后的用户信息失败", err)
		return
	}

	utils.OkWithData(ctx, vo.ToUserVO(user))
}

// UpdatePassword 修改密码
// @Summary 修改密码
// @Description 修改当前登录用户的密码
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.UpdatePasswordReq true "密码信息"
// @Success 200 {object} utils.Response
// @Router /api/user/password [put]
func UpdatePassword(ctx *gin.Context) {
	var req dto.UpdatePasswordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	// 获取当前用户信息
	userId := utils.GetUIDFromContext(ctx)

	var user domain.User
	if err := db.First(&user, userId).Error; err != nil {
		utils.ErrorWithMsg(ctx, "用户不存在", err)
		return
	}

	// 验证旧密码（账号尚无密码时跳过：第三方登录账号首次设置密码）
	if user.Password != "" && !utils.VerifyPasswd(req.OldPassword, user.Password) {
		utils.ErrorWithMsg(ctx, "原密码错误", nil)
		return
	}

	// 更新密码
	user.Password = utils.EncryptPasswd(req.NewPassword)
	if err := db.Save(&user).Error; err != nil {
		utils.ErrorWithMsg(ctx, "修改密码失败", err)
		return
	}

	// 改密后使旧令牌全部失效（其他设备的会话被踢下线），并为当前会话重新签发令牌对
	rdb := getRDB(ctx)
	if rdb != nil {
		if err := userservice.RevokeAllUserTokens(ctx, rdb, user.Id); err != nil {
			log.Error("revoke user tokens after password change failed", zap.Error(err))
		}
	}
	accessToken, refreshToken, err := utils.GenerateTokenPair(user.Id, user.Role)
	if err != nil {
		log.Error("generate token pair after password change failed", zap.Error(err))
		utils.OkWithMsg(ctx, "修改密码成功，请重新登录")
		return
	}
	utils.OkWithData(ctx, vo.TokenPair{AccessToken: accessToken, RefreshToken: refreshToken})
}

// ForgotPassword 发送重置密码验证码
// @Summary 发送重置密码验证码
// @Description 向注册邮箱发送 6 位重置密码验证码（10 分钟有效），需通过图形验证码校验
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.ForgotPasswordReq true "邮箱与图形验证码"
// @Success 200 {object} utils.Response
// @Router /api/user/forgot-password [post]
func ForgotPassword(ctx *gin.Context) {
	var req dto.ForgotPasswordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	// 图形验证码校验，防止被用于批量刷邮件
	if !captcha.Verify(req.CaptchaId, req.Captcha) {
		utils.ErrorWithMsg(ctx, "验证码错误", nil)
		return
	}

	emailCfg := global.LoadConfig().EmailConfig
	if !emailCfg.IsConfigured() {
		utils.ErrorWithMsg(ctx, "邮件服务未配置，请联系管理员", nil)
		return
	}

	rdb := getRDB(ctx)
	if rdb == nil {
		utils.ErrorWithMsg(ctx, userservice.ErrResetStoreUnavailable.Error(), nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)

	// 防邮箱枚举：邮箱未注册时返回同样文案，但不生成验证码也不发信
	var user domain.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Info("forgot password requested for unknown email", zap.String("email", req.Email))
			utils.OkWithMsg(ctx, "如果该邮箱已注册，验证码已发送，请查收邮件")
			return
		}
		utils.ErrorWithMsg(ctx, "发送失败，请稍后重试", err)
		return
	}

	code, err := userservice.IssuePasswordResetCode(ctx, rdb, req.Email)
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}

	body := fmt.Sprintf("【Txing AI】您正在重置账号 %s 的登录密码，验证码为：%s，%d 分钟内有效。如非本人操作，请忽略本邮件。",
		user.Username, code, int(userservice.PasswordResetCodeTTL.Minutes()))
	if err := utils.SendMail(emailCfg, req.Email, "Txing AI 密码重置验证码", body); err != nil {
		log.Error("send password reset email failed", zap.Error(err))
		// 发送失败时清理验证码并释放冷却，允许立即重试
		_ = userservice.DeletePasswordResetCode(ctx, rdb, req.Email)
		utils.ErrorWithMsg(ctx, "验证码发送失败，请稍后重试", err)
		return
	}

	utils.OkWithMsg(ctx, "如果该邮箱已注册，验证码已发送，请查收邮件")
}

// ResetPassword 重置密码
// @Summary 重置密码
// @Description 通过邮箱验证码重置密码，成功后使该用户所有已签发令牌失效
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.ResetPasswordReq true "重置密码信息"
// @Success 200 {object} utils.Response
// @Router /api/user/reset-password [post]
func ResetPassword(ctx *gin.Context) {
	var req dto.ResetPasswordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	rdb := getRDB(ctx)
	if rdb == nil {
		utils.ErrorWithMsg(ctx, userservice.ErrResetStoreUnavailable.Error(), nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)

	var user domain.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorWithMsg(ctx, "验证码无效", nil)
			return
		}
		utils.ErrorWithMsg(ctx, "重置密码失败", err)
		return
	}

	if err := userservice.ConsumePasswordResetCode(ctx, rdb, req.Email, req.Code); err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}

	user.Password = utils.EncryptPasswd(req.NewPassword)
	if err := db.Save(&user).Error; err != nil {
		utils.ErrorWithMsg(ctx, "重置密码失败", err)
		return
	}

	// 重置密码后使用户之前签发的所有令牌失效
	if err := userservice.RevokeAllUserTokens(ctx, rdb, user.Id); err != nil {
		log.Error("revoke user tokens after password reset failed", zap.Error(err))
	}

	utils.OkWithMsg(ctx, "密码重置成功，请使用新密码登录")
}

// Logout 退出登录
// @Summary 退出登录
// @Description 拉黑当前访问令牌；如请求体携带 refreshToken 则一并拉黑，使其无法再换取新令牌
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param data body dto.LogoutReq false "可选：携带刷新令牌一并失效"
// @Success 200 {object} utils.Response
// @Router /api/user/logout [post]
func Logout(ctx *gin.Context) {
	rdb := getRDB(ctx)

	// 当前访问令牌（AuthMiddleware 已写入上下文，兜底从请求头重新解析）
	var accessClaims *utils.CustomClaims
	if v, ok := ctx.Get("tokenClaims"); ok {
		if c, ok := v.(*utils.CustomClaims); ok {
			accessClaims = c
		}
	}
	if accessClaims == nil {
		if token := ctx.Request.Header.Get("Authorization"); strings.HasPrefix(token, "Bearer ") {
			if c, err := utils.VerifyAccessToken(strings.TrimPrefix(token, "Bearer ")); err == nil {
				accessClaims = c
			}
		}
	}

	if rdb != nil && accessClaims != nil {
		if err := utils.RevokeToken(ctx, rdb, accessClaims); err != nil {
			log.Error("revoke access token on logout failed", zap.Error(err))
		}
	}

	// 可选：一并拉黑请求体携带的刷新令牌（必须属于当前登录用户）
	var req dto.LogoutReq
	if err := ctx.ShouldBindJSON(&req); err == nil && strings.TrimSpace(req.RefreshToken) != "" && rdb != nil {
		if rc, err := utils.VerifyRefreshToken(req.RefreshToken); err == nil &&
			(accessClaims == nil || rc.UserID == accessClaims.UserID) {
			if err := utils.RevokeToken(ctx, rdb, rc); err != nil {
				log.Error("revoke refresh token on logout failed", zap.Error(err))
			}
		}
	}

	utils.OkWithMsg(ctx, "退出成功")
}

// List 获取用户列表(管理员接口)
// @Summary 获取用户列表
// @Description 获取用户列表，支持分页
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param page query int true "页码" minimum(1)
// @Param limit query int true "每页数量" minimum(1)
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式(asc/desc)"
// @Param username query string false "用户名"
// @Param status query int false "状态(0:启用, 1:禁用)"
// @Success 200 {object} utils.Response
// @Router /api/admin/user/list [get]
func List(ctx *gin.Context) {
	var req dto.ListUserReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)

	// 构建查询条件
	query := db.Model(&domain.User{})
	if req.Username != "" {
		query = query.Where("username LIKE ?", "%"+req.Username+"%")
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	var users []domain.User

	// 获取分页数据
	pageVo, err := page.Paginate[domain.User](query, req.PageRequest, &users)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取用户列表失败", err)
		return
	}

	// 转换为 VO
	userVOs := vo.ToUserVOs(users)

	// 使用 lo 包遍历进行头像URL预签名
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	userVOs = lo.Map(userVOs, func(user vo.UserVO, _ int) vo.UserVO {
		if user.Avatar != "" {
			user.Avatar, _ = cosClient.GenerateDownloadPresignedURL(user.Avatar)
		}
		return user
	})

	convert := page.Convert(pageVo, userVOs)

	utils.OkWithData(ctx, convert)
}

// ToggleUserStatus 切换用户状态(管理员接口)
// @Summary 切换用户状态
// @Description 启用或禁用指定用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/user/status/{id} [put]
func ToggleUserStatus(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)

	var user domain.User
	if err := db.First(&user, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "用户不存在", err)
		return
	}

	// 不能修改超级管理员状态
	if user.Role == 1 {
		utils.ErrorWithMsg(ctx, "不能修改超级管理员状态", nil)
		return
	}

	// 切换状态: 0 -> 1 或 1 -> 0
	user.Status = 1 - user.Status
	if err := db.Save(&user).Error; err != nil {
		utils.ErrorWithMsg(ctx, "修改用户状态失败", err)
		return
	}

	statusMsg := "启用"
	if user.Status == 1 {
		statusMsg = "禁用"
	}
	utils.OkWithMsg(ctx, fmt.Sprintf("用户%s成功", statusMsg))
}

// RefreshToken : 刷新访问令牌
// @Summary 刷新访问令牌
// @Description 使用刷新令牌获取新的访问令牌
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer 刷新令牌"
// @Success 200 {object} utils.Response{data=vo.TokenPair} "成功响应"
// @Router /api/user/refresh [post]
func RefreshToken(ctx *gin.Context) {
	// 从请求头获取刷新令牌
	token := ctx.Request.Header.Get("Authorization")
	if token == "" {
		utils.ErrorWithCode(ctx, global.CodeNotLogin, nil)
		return
	}

	parts := strings.SplitN(token, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		utils.ErrorWithCode(ctx, global.CodeNotLogin, nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	rdb := getRDB(ctx)

	// 调用业务层处理刷新token
	tokens, err := userservice.RefreshToken(parts[1], db, rdb)
	if err != nil {
		utils.ErrorWithCode(ctx, global.CodeNotLogin, err)
		return
	}
	utils.OkWithData(ctx, tokens)
}

// GetCurrentUser 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=vo.UserVO}
// @Router /api/user/info [get]
func GetCurrentUser(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	// 获取当前用户ID
	userId := utils.GetUIDFromContext(ctx)

	var user domain.User
	if err := db.First(&user, userId).Error; err != nil {
		utils.ErrorWithMsg(ctx, "获取用户信息失败", err)
		return
	}

	// 转换头像路径 为预签名URL 有效时间 10 分钟
	user.Avatar, _ = cosClient.GenerateDownloadPresignedURL(user.Avatar)

	utils.OkWithData(ctx, vo.ToUserVO(user))
}
