package oauth

import (
	"errors"
	"strings"
	"testing"

	"txing-ai/internal/domain"
)

func TestDecideBindAction(t *testing.T) {
	existing := &domain.UserOAuthAccount{UserId: 7, Provider: domain.OAuthProviderGithub}
	normal := &domain.User{Username: "alice", Role: 0}
	admin := &domain.User{Username: "root", Role: 1}

	cases := []struct {
		name     string
		existing *domain.UserOAuthAccount
		mode     BindMode
		current  int64
		matched  *domain.User
		want     BindAction
		wantErr  error
	}{
		{"已绑定直接登录", existing, ModeLogin, 0, normal, ActionLoginExisting, nil},
		{"已绑定在绑定模式也走登录分支", existing, ModeBind, 7, normal, ActionLoginExisting, nil},
		{"绑定模式挂当前用户", nil, ModeBind, 7, normal, ActionBindCurrent, nil},
		{"绑定模式未登录报错", nil, ModeBind, 0, nil, "", ErrNotLoggedIn},
		{"登录模式邮箱命中普通账号自动合并", nil, ModeLogin, 0, normal, ActionMergeEmail, nil},
		{"登录模式邮箱命中管理员拒绝合并", nil, ModeLogin, 0, admin, ActionRejectAdminEmail, nil},
		{"登录模式无命中建新号", nil, ModeLogin, 0, nil, ActionCreateUser, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecideBindAction(tc.existing, tc.mode, tc.current, tc.matched)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("错误不符：want %v, got %v", tc.wantErr, err)
			}
			if err == nil && got != tc.want {
				t.Fatalf("动作不符：want %s, got %s", tc.want, got)
			}
		})
	}
}

func TestPickPrimaryEmail(t *testing.T) {
	cases := []struct {
		name   string
		emails []GithubEmail
		want   string
		ok     bool
	}{
		{"优先 primary+verified", []GithubEmail{
			{Email: "secondary@example.com", Verified: true},
			{Email: "main@example.com", Primary: true, Verified: true},
		}, "main@example.com", true},
		{"跳过未验证的 primary", []GithubEmail{
			{Email: "bad@example.com", Primary: true, Verified: false},
			{Email: "good@example.com", Verified: true},
		}, "good@example.com", true},
		{"全部未验证", []GithubEmail{
			{Email: "bad@example.com", Primary: true, Verified: false},
		}, "", false},
		{"空列表", nil, "", false},
		{"空字符串项被忽略", []GithubEmail{
			{Email: "  ", Verified: true},
			{Email: "ok@example.com", Verified: true},
		}, "ok@example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := PickPrimaryEmail(tc.emails)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("want (%q,%v), got (%q,%v)", tc.want, tc.ok, got, ok)
			}
		})
	}
}

func TestGenerateUsername(t *testing.T) {
	none := func(string) bool { return false }

	if got := GenerateUsername("octocat", none); got != "gh_octocat" {
		t.Fatalf("基础规则不符: %q", got)
	}
	if got := GenerateUsername("octo-cat", none); got != "gh_octo_cat" {
		t.Fatalf("连字符应替换为下划线: %q", got)
	}
	if got := GenerateUsername("a b!@#$%^&*()", none); got != "gh_ab" {
		t.Fatalf("非法字符应被过滤: %q", got)
	}
	if got := GenerateUsername("", none); got != "gh_user" {
		t.Fatalf("空 login 应回退 gh_user: %q", got)
	}
	if got := GenerateUsername("!!!", none); got != "gh_user" {
		t.Fatalf("全非法字符应回退 gh_user: %q", got)
	}

	long := strings.Repeat("a", 60)
	got := GenerateUsername(long, none)
	if len(got) != usernameMaxLen {
		t.Fatalf("超长应截断到 %d，得到 %d (%q)", usernameMaxLen, len(got), got)
	}
	if !strings.HasPrefix(got, "gh_") {
		t.Fatalf("截断后应保留前缀: %q", got)
	}

	// 冲突时追加 _2，且总长度不超过上限
	exists := map[string]bool{"gh_octocat": true}
	got = GenerateUsername("octocat", func(n string) bool { return exists[n] })
	if got != "gh_octocat_2" {
		t.Fatalf("冲突应追加 _2，得到 %q", got)
	}

	// 连续冲突：_2 也占用时退到 _3
	exists["gh_octocat_2"] = true
	got = GenerateUsername("octocat", func(n string) bool { return exists[n] })
	if got != "gh_octocat_3" {
		t.Fatalf("连续冲突应追加 _3，得到 %q", got)
	}

	// 超长 + 冲突：截断后仍要 ≤ 20
	got = GenerateUsername(long, func(n string) bool { return len(n) > 0 })
	if len(got) > usernameMaxLen {
		t.Fatalf("冲突避让后的用户名超长: %q", got)
	}
	if got == "" {
		t.Fatalf("冲突避让不应返回空")
	}

	// exists 为 nil 时按不冲突处理
	if got := GenerateUsername("octocat", nil); got != "gh_octocat" {
		t.Fatalf("nil exists 应返回基础名: %q", got)
	}
}

func TestCompleteLoginArgumentGuards(t *testing.T) {
	s := &Service{}
	if _, err := s.CompleteLogin(nil, nil, "", ModeLogin, 0); err == nil {
		t.Fatalf("缺少 code 应报错")
	}
	if _, err := s.CompleteLogin(nil, nil, "code", ModeBind, 0); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("绑定模式未登录应返回 ErrNotLoggedIn，得到 %v", err)
	}
}
