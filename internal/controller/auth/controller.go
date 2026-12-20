package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/enum"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	oauthsvc "txing-ai/internal/service/oauth"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"

	"go.uber.org/zap"
)

const (
	statePrefix  = "oauth:state:"
	ticketPrefix = "oauth:ticket:"
	stateTTL     = 10 * time.Minute
	ticketTTL    = 2 * time.Minute
)

// oauthState 授权过程中随 state 带出的上下文（存 Redis，一次性）
type oauthState struct {
	Mode     oauthsvc.BindMode `json:"mode"`
	UserID   int64             `json:"userId"`
	Redirect string            `json:"redirect"`
}

// oauthTicket 回调成功后换取本地 JWT 的一次性凭据
type oauthTicket struct {
	UserID   int64  `json:"userId"`
	Redirect string `json:"redirect"`
	Mode     string `json:"mode"`
}

// Providers 公开的第三方登录可用性
// @Summary 第三方登录可用性
// @Description 返回各第三方登录是否可用，前端据此决定是否展示入口
// @Tags 第三方登录
// @Produce json
// @Success 200 {object} utils.Response{data=map[string]bool}
// @Router /api/auth/providers [get]
func Providers(c *gin.Context) {
	_, err := oauthsvc.NewFromGlobal()
	utils.OkWithData(c, gin.H{"github": err == nil})
}

// GithubLogin 发起 GitHub 登录（未登录场景）
// @Summary 发起 GitHub 登录
// @Description 生成 state 并 302 跳转 GitHub 授权页
// @Tags 第三方登录
// @Produce html
// @Param redirect query string false "登录成功后跳回的前端路径"
// @Success 302 {string} string "重定向到 GitHub 授权页（或在配置错误时重定向回前端）"
// @Router /api/auth/github/login [get]
func GithubLogin(c *gin.Context) {
	svc, err := oauthsvc.NewFromGlobal()
	if err != nil {
		redirectOAuthError(c, "not_configured", err.Error())
		return
	}
	state, err := saveState(c, oauthState{
		Mode:     oauthsvc.ModeLogin,
		Redirect: safeRedirectPath(c.Query("redirect")),
	})
	if err != nil {
		redirectOAuthError(c, "state_error", "登录流程初始化失败，请重试")
		return
	}
	c.Redirect(http.StatusFound, svc.AuthorizeURL(state))
}

// GithubBindStart 已登录用户发起绑定：返回 GitHub 授权地址（带一次性 state）
// @Summary 发起 GitHub 绑定
// @Description 已登录用户绑定 GitHub；前端拿到 url 后整页跳转（整页跳转带不了 Authorization 头，故先换 url）
// @Tags 第三方登录
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=map[string]string}
// @Router /api/auth/github/bind [post]
func GithubBindStart(c *gin.Context) {
	svc, err := oauthsvc.NewFromGlobal()
	if err != nil {
		utils.ErrorWithMsg(c, err.Error(), nil)
		return
	}
	userID := utils.GetUIDFromContext(c)
	if userID <= 0 {
		utils.ErrorWithMsg(c, oauthsvc.ErrNotLoggedIn.Error(), nil)
		return
	}
	state, err := saveState(c, oauthState{
		Mode:     oauthsvc.ModeBind,
		UserID:   userID,
		Redirect: "/profile",
	})
	if err != nil {
		utils.ErrorWithMsg(c, "绑定流程初始化失败，请重试", err)
		return
	}
	utils.OkWithData(c, gin.H{"url": svc.AuthorizeURL(state)})
}

// GithubCallback GitHub 授权回调
// @Summary GitHub 授权回调
// @Description 校验 state、交换令牌、完成登录/绑定/建号，然后带一次性 ticket 跳回前端
// @Tags 第三方登录
// @Produce html
// @Param code query string false "GitHub 授权码"
// @Param state query string false "OAuth state"
// @Param error query string false "GitHub 返回的错误码"
// @Success 302 {string} string "携带一次性 ticket 重定向回前端"
// @Router /api/auth/github/callback [get]
func GithubCallback(c *gin.Context) {
	// 用户在 GitHub 侧取消授权等情况
	if e := c.Query("error"); e != "" {
		desc := c.Query("error_description")
		if desc == "" {
			desc = "已取消 GitHub 授权"
		}
		redirectOAuthError(c, e, desc)
		return
	}

	code := c.Query("code")
	payload, ok := loadState(c, c.Query("state"))
	if !ok || code == "" {
		redirectOAuthError(c, "state_invalid", "登录状态已过期，请重新发起")
		return
	}

	svc, err := oauthsvc.NewFromGlobal()
	if err != nil {
		redirectOAuthError(c, "not_configured", err.Error())
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)
	res, err := svc.CompleteLogin(c.Request.Context(), db, code, payload.Mode, payload.UserID)
	if err != nil {
		log.Warn("oauth 流程失败", zap.Error(err), zap.String("mode", string(payload.Mode)))
		redirectOAuthError(c, errorCode(err), err.Error())
		return
	}

	ticket, err := saveTicket(c, oauthTicket{UserID: res.User.Id, Redirect: payload.Redirect, Mode: string(payload.Mode)})
	if err != nil {
		redirectOAuthError(c, "state_error", "登录凭据生成失败，请重试")
		return
	}
	c.Redirect(http.StatusFound, frontendURL("/auth/callback?ticket="+url.QueryEscape(ticket)))
}

// Exchange 用一次性 ticket 换取本地 JWT
// @Summary 换取登录令牌
// @Description 回调完成后前端用 ticket 换取 access/refresh token
// @Tags 第三方登录
// @Accept json
// @Produce json
// @Param data body dto.OAuthExchangeReq true "ticket"
// @Success 200 {object} utils.Response{data=vo.OAuthLoginVO}
// @Router /api/auth/exchange [post]
func Exchange(c *gin.Context) {
	var req dto.OAuthExchangeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(c, err)
		return
	}
	payload, ok := loadTicket(c, req.Ticket)
	if !ok {
		utils.ErrorWithMsg(c, "登录凭据已失效，请重新登录", nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](c)

	var user domain.User
	if err := db.First(&user, payload.UserID).Error; err != nil {
		utils.ErrorWithMsg(c, "用户不存在", err)
		return
	}
	if user.Status == enum.UserStatusForbidden {
		utils.ErrorWithMsg(c, oauthsvc.ErrUserDisabled.Error(), nil)
		return
	}

	accessToken, refreshToken, err := utils.GenerateTokenPair(user.Id, user.Role)
	if err != nil {
		utils.ErrorWithMsg(c, "生成 token 失败", err)
		return
	}
	if user.Avatar != "" {
		if u, err := cosClient.GenerateDownloadPresignedURL(user.Avatar); err == nil {
			user.Avatar = u
		}
	}
	utils.OkWithData(c, vo.OAuthLoginVO{
		LoginVO:  vo.ToLoginVO(user, accessToken, refreshToken),
		Redirect: safeRedirectPath(payload.Redirect),
		Mode:     payload.Mode,
	})
}

// ListBindings 当前用户的第三方账号绑定
// @Summary 第三方账号绑定列表
// @Description 返回当前用户已绑定的第三方平台账号
// @Tags 第三方登录
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /api/auth/bindings [get]
func ListBindings(c *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](c)
	userID := utils.GetUIDFromContext(c)
	rows, err := oauthsvc.ListBindings(db, userID)
	if err != nil {
		utils.ErrorWithMsg(c, "获取绑定信息失败", err)
		return
	}
	type bindingVO struct {
		Provider  string    `json:"provider"`
		Login     string    `json:"login"`
		Email     string    `json:"email"`
		Avatar    string    `json:"avatar"`
		BoundTime time.Time `json:"boundTime"`
	}
	items := make([]bindingVO, 0, len(rows))
	for _, r := range rows {
		items = append(items, bindingVO{
			Provider: r.Provider, Login: r.Login, Email: r.Email,
			Avatar: r.Avatar, BoundTime: r.CreateTime,
		})
	}
	utils.OkWithData(c, gin.H{"bindings": items})
}

// Unbind 解绑第三方账号（要求已有登录密码）
// @Summary 解绑第三方账号
// @Description 解绑前必须已有登录密码，避免账号被锁死
// @Tags 第三方登录
// @Security BearerAuth
// @Param provider path string true "平台标识"
// @Success 200 {object} utils.Response
// @Router /api/auth/bindings/{provider} [delete]
func Unbind(c *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](c)
	userID := utils.GetUIDFromContext(c)
	if err := oauthsvc.Unbind(db, userID, c.Param("provider")); err != nil {
		utils.ErrorWithMsg(c, err.Error(), err)
		return
	}
	utils.OkWithMsg(c, "解绑成功")
}

// ---------------- Redis state / ticket ----------------

func saveState(c *gin.Context, s oauthState) (string, error) {
	nonce, err := randomHex(16)
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(s)
	rdb := utils.GetRDBFromContext[*redis.Client](c)
	if err := rdb.Set(c.Request.Context(), statePrefix+nonce, body, stateTTL).Err(); err != nil {
		return "", err
	}
	return nonce, nil
}

func loadState(c *gin.Context, nonce string) (oauthState, bool) {
	if nonce == "" {
		return oauthState{}, false
	}
	rdb := utils.GetRDBFromContext[*redis.Client](c)
	val, err := rdb.Get(c.Request.Context(), statePrefix+nonce).Result()
	if err != nil {
		return oauthState{}, false
	}
	// 一次性：校验后立即删除，防重放
	rdb.Del(c.Request.Context(), statePrefix+nonce)
	var s oauthState
	if err := json.Unmarshal([]byte(val), &s); err != nil {
		return oauthState{}, false
	}
	return s, true
}

func saveTicket(c *gin.Context, t oauthTicket) (string, error) {
	ticket, err := randomHex(32)
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(t)
	rdb := utils.GetRDBFromContext[*redis.Client](c)
	if err := rdb.Set(c.Request.Context(), ticketPrefix+ticket, body, ticketTTL).Err(); err != nil {
		return "", err
	}
	return ticket, nil
}

func loadTicket(c *gin.Context, ticket string) (oauthTicket, bool) {
	if ticket == "" {
		return oauthTicket{}, false
	}
	rdb := utils.GetRDBFromContext[*redis.Client](c)
	val, err := rdb.Get(c.Request.Context(), ticketPrefix+ticket).Result()
	if err != nil {
		return oauthTicket{}, false
	}
	rdb.Del(c.Request.Context(), ticketPrefix+ticket)
	var t oauthTicket
	if err := json.Unmarshal([]byte(val), &t); err != nil {
		return oauthTicket{}, false
	}
	return t, true
}

// ---------------- helpers ----------------

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// safeRedirectPath 只允许站内相对路径，防止开放重定向
func safeRedirectPath(p string) string {
	if p == "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return "/"
	}
	return p
}

func frontendURL(path string) string {
	base := ""
	if cfg := global.LoadConfig(); cfg != nil && cfg.OAuthConfig != nil {
		base = strings.TrimRight(cfg.OAuthConfig.FrontendBaseURL, "/")
	}
	return base + path
}

func redirectOAuthError(c *gin.Context, code, message string) {
	q := url.Values{}
	q.Set("error", code)
	if message != "" {
		q.Set("message", message)
	}
	c.Redirect(http.StatusFound, frontendURL("/auth/callback?"+q.Encode()))
}

func errorCode(err error) string {
	switch {
	case errors.Is(err, oauthsvc.ErrAdminEmailConflict):
		return "admin_email_conflict"
	case errors.Is(err, oauthsvc.ErrUserDisabled):
		return "user_disabled"
	case errors.Is(err, oauthsvc.ErrBindingTaken):
		return "binding_taken"
	case errors.Is(err, oauthsvc.ErrUserAlreadyBound):
		return "user_already_bound"
	case errors.Is(err, oauthsvc.ErrNotLoggedIn):
		return "not_logged_in"
	case errors.Is(err, oauthsvc.ErrGithubUnavailable):
		return "github_unavailable"
	default:
		return "oauth_failed"
	}
}
