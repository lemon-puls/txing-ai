package oauth

import (
	"errors"
	"strings"

	"txing-ai/internal/domain"
)

// 第三方登录过程中的可预期错误，控制器据此给出用户可读提示
var (
	ErrNotConfigured      = errors.New("GitHub 登录未启用")
	ErrAdminEmailConflict = errors.New("该邮箱已绑定管理员账号，请先用账号密码登录，再到个人设置中绑定 GitHub")
	ErrUserDisabled       = errors.New("账号已被禁用")
	ErrBindingTaken       = errors.New("该 GitHub 账号已绑定其他站点账号")
	ErrUserAlreadyBound   = errors.New("当前账号已绑定其他 GitHub 账号")
	ErrNotLoggedIn        = errors.New("请先登录")
	ErrGithubUnavailable  = errors.New("暂时无法连接 GitHub，请稍后重试，或继续使用账号密码登录")
)

// BindMode 本次 OAuth 流程的意图
type BindMode string

const (
	// ModeLogin 未登录发起：登录 / 自动建号 / 邮箱合并
	ModeLogin BindMode = "login"
	// ModeBind 已登录发起：绑定到当前账号
	ModeBind BindMode = "bind"
)

// BindAction 编排层下一步动作
type BindAction string

const (
	ActionLoginExisting    BindAction = "login_existing"
	ActionBindCurrent      BindAction = "bind_current"
	ActionMergeEmail       BindAction = "merge_email"
	ActionCreateUser       BindAction = "create_user"
	ActionRejectAdminEmail BindAction = "reject_admin_email"
)

// DecideBindAction 绑定策略（纯函数，便于单测）：
//  1. 平台账号已绑定过 → 直接登录该本站账号（绑定模式下若属于当前用户即幂等成功）
//  2. 绑定模式 → 挂到当前登录用户
//  3. 登录模式：已验证邮箱命中管理员账号 → 拒绝（防邮箱回收导致超管账号被认领）
//  4. 登录模式：已验证邮箱命中普通账号 → 自动合并
//  5. 其余 → 建新号
func DecideBindAction(existing *domain.UserOAuthAccount, mode BindMode, currentUserID int64, matchedByEmail *domain.User) (BindAction, error) {
	if existing != nil {
		return ActionLoginExisting, nil
	}
	if mode == ModeBind {
		if currentUserID <= 0 {
			return "", ErrNotLoggedIn
		}
		return ActionBindCurrent, nil
	}
	if matchedByEmail != nil {
		// 管理员账号不参与自动合并，必须登录后主动绑定
		if matchedByEmail.Role == 1 {
			return ActionRejectAdminEmail, nil
		}
		return ActionMergeEmail, nil
	}
	return ActionCreateUser, nil
}

// PickPrimaryEmail 选择用于身份匹配的邮箱：
// 优先 verified+primary，其次任意 verified；未验证邮箱一律不采信。
func PickPrimaryEmail(emails []GithubEmail) (string, bool) {
	var fallback string
	for _, e := range emails {
		addr := strings.TrimSpace(e.Email)
		if addr == "" || !e.Verified {
			continue
		}
		if e.Primary {
			return addr, true
		}
		if fallback == "" {
			fallback = addr
		}
	}
	if fallback != "" {
		return fallback, true
	}
	return "", false
}

const usernameMaxLen = 20

// GenerateUsername 由 GitHub login 生成本站用户名：gh_<login>，超长截断，
// 冲突时追加 _2/_3...（仍不超过 20 字符）。
func GenerateUsername(login string, exists func(string) bool) string {
	base := sanitizeLogin(login)
	if base == "" {
		base = "user"
	}
	base = "gh_" + base
	if len(base) > usernameMaxLen {
		base = base[:usernameMaxLen]
	}
	if exists == nil || !exists(base) {
		return base
	}
	for i := 2; i < 1000; i++ {
		suffix := "_" + itoa(i)
		cut := usernameMaxLen - len(suffix)
		if cut < 1 {
			cut = 1
		}
		candidate := base
		if len(candidate) > cut {
			candidate = candidate[:cut]
		}
		candidate += suffix
		if !exists(candidate) {
			return candidate
		}
	}
	return base
}

// sanitizeLogin 只保留字母数字、下划线、连字符；连字符替换为下划线
func sanitizeLogin(login string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(login) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r == '-':
			b.WriteRune('_')
		}
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
