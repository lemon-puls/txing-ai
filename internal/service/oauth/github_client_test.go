package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"txing-ai/internal/global"
)

func testCfg(base string) *global.GithubOAuthConfig {
	return &global.GithubOAuthConfig{
		Enabled:      true,
		ClientID:     "cid",
		ClientSecret: "csecret",
		RedirectURI:  "http://localhost/cb",
		AuthorizeURL: base + "/login/oauth/authorize",
		TokenURL:     base + "/login/oauth/access_token",
		APIBase:      base,
		Timeout:      2 * time.Second,
	}
}

func TestNewGithubClientDefaults(t *testing.T) {
	c := NewGithubClient(&global.GithubOAuthConfig{Enabled: true})
	if c.cfg.AuthorizeURL != defaultAuthorizeURL ||
		c.cfg.TokenURL != defaultTokenURL ||
		c.cfg.APIBase != defaultAPIBase ||
		c.cfg.Scope != defaultScope ||
		c.cfg.Timeout != defaultTimeout {
		t.Fatalf("默认值未补齐: %+v", c.cfg)
	}
	// 传入 nil 时也应给出默认配置而不是 panic
	if c2 := NewGithubClient(nil); c2.cfg.Scope != defaultScope {
		t.Fatalf("nil 配置应使用默认 scope")
	}
	// APIBase 末尾斜杠应被裁剪
	c3 := NewGithubClient(&global.GithubOAuthConfig{APIBase: "https://api.example.com/"})
	if c3.cfg.APIBase != "https://api.example.com" {
		t.Fatalf("APIBase 未裁剪末尾斜杠: %q", c3.cfg.APIBase)
	}
}

func TestAuthorizeURL(t *testing.T) {
	c := NewGithubClient(&global.GithubOAuthConfig{
		ClientID:     "cid",
		RedirectURI:  "http://localhost:8083/api/auth/github/callback",
		Scope:        "read:user user:email",
		AuthorizeURL: defaultAuthorizeURL,
	})
	raw := c.AuthorizeURL("state-123")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("URL 解析失败: %v", err)
	}
	q := u.Query()
	if !strings.HasPrefix(raw, defaultAuthorizeURL+"?") {
		t.Fatalf("应基于默认授权端点: %s", raw)
	}
	if q.Get("client_id") != "cid" || q.Get("state") != "state-123" ||
		q.Get("redirect_uri") != "http://localhost:8083/api/auth/github/callback" ||
		q.Get("scope") != "read:user user:email" || q.Get("allow_signup") != "true" {
		t.Fatalf("授权参数不符: %s", raw)
	}

	// 自定义端点已带 query 时用 & 拼接
	c2 := NewGithubClient(&global.GithubOAuthConfig{AuthorizeURL: "https://example.com/auth?x=1", ClientID: "c"})
	if got := c2.AuthorizeURL("s"); !strings.HasPrefix(got, "https://example.com/auth?x=1&") {
		t.Fatalf("已有 query 时应使用 & 拼接: %s", got)
	}
}

func TestExchangeCodeSuccess(t *testing.T) {
	var gotForm url.Values
	var gotAccept, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("应为 POST，得到 %s", r.Method)
		}
		_ = r.ParseForm()
		gotForm = r.PostForm
		gotAccept = r.Header.Get("Accept")
		gotUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "gho_test", "token_type": "bearer",
			"scope": "user:email", "expires_in": 28800,
		})
	}))
	defer srv.Close()

	c := NewGithubClient(testCfg(srv.URL))
	tr, err := c.ExchangeCode(context.Background(), "the-code")
	if err != nil {
		t.Fatalf("交换失败: %v", err)
	}
	if tr.AccessToken != "gho_test" || tr.ExpiresIn != 28800 || tr.Scope != "user:email" {
		t.Fatalf("令牌响应解析不符: %+v", tr)
	}
	if gotForm.Get("client_id") != "cid" || gotForm.Get("client_secret") != "csecret" ||
		gotForm.Get("code") != "the-code" || gotForm.Get("redirect_uri") != "http://localhost/cb" {
		t.Fatalf("请求表单不符: %v", gotForm)
	}
	if gotAccept != "application/json" {
		t.Fatalf("Accept 头不符: %q", gotAccept)
	}
	if gotUA != "txing-ai" {
		t.Fatalf("User-Agent 不符: %q", gotUA)
	}
}

func TestExchangeCodeErrors(t *testing.T) {
	t.Run("GitHub 返回 error 字段", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "bad_verification_code", "error_description": "code 已失效",
			})
		}))
		defer srv.Close()
		_, err := NewGithubClient(testCfg(srv.URL)).ExchangeCode(context.Background(), "x")
		if err == nil || !strings.Contains(err.Error(), "code 已失效") {
			t.Fatalf("应透出 GitHub 错误描述，得到 %v", err)
		}
	})

	t.Run("HTTP 500 且无 access_token", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer srv.Close()
		_, err := NewGithubClient(testCfg(srv.URL)).ExchangeCode(context.Background(), "x")
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("应报 HTTP 状态，得到 %v", err)
		}
	})

	t.Run("响应不是 JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`not-json`))
		}))
		defer srv.Close()
		if _, err := NewGithubClient(testCfg(srv.URL)).ExchangeCode(context.Background(), "x"); err == nil {
			t.Fatalf("非 JSON 响应应报错")
		}
	})

	t.Run("超时", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(150 * time.Millisecond)
			_, _ = w.Write([]byte(`{"access_token":"x"}`))
		}))
		defer srv.Close()
		cfg := testCfg(srv.URL)
		cfg.Timeout = 20 * time.Millisecond
		if _, err := NewGithubClient(cfg).ExchangeCode(context.Background(), "x"); err == nil {
			t.Fatalf("超时应报错")
		}
	})
}

func TestFetchUserAndEmails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("Authorization 头不符: %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/user":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": 583231, "login": "octocat", "name": "The Octocat",
				"avatar_url": "https://avatars.githubusercontent.com/u/583231",
				"email":      nil,
			})
		case "/user/emails":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"email": "private@example.com", "primary": false, "verified": true},
				{"email": "octo@example.com", "primary": true, "verified": true},
				{"email": "pending@example.com", "primary": false, "verified": false},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewGithubClient(testCfg(srv.URL))
	u, err := c.FetchUser(context.Background(), "tok")
	if err != nil {
		t.Fatalf("FetchUser 失败: %v", err)
	}
	if u.Id != 583231 || u.Login != "octocat" || u.AvatarURL == "" {
		t.Fatalf("用户解析不符: %+v", u)
	}
	emails, err := c.FetchEmails(context.Background(), "tok")
	if err != nil {
		t.Fatalf("FetchEmails 失败: %v", err)
	}
	addr, ok := PickPrimaryEmail(emails)
	if !ok || addr != "octo@example.com" {
		t.Fatalf("主邮箱选择不符: %q %v", addr, ok)
	}
}

func TestFetchUserErrors(t *testing.T) {
	t.Run("缺少 id", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"login":"x"}`))
		}))
		defer srv.Close()
		if _, err := NewGithubClient(testCfg(srv.URL)).FetchUser(context.Background(), "t"); err == nil {
			t.Fatalf("缺少 id 应报错")
		}
	})

	t.Run("非 200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"Bad credentials"}`))
		}))
		defer srv.Close()
		if _, err := NewGithubClient(testCfg(srv.URL)).FetchUser(context.Background(), "t"); err == nil {
			t.Fatalf("401 应报错")
		}
	})

	t.Run("邮箱接口 403 时返回错误由调用方降级", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer srv.Close()
		if _, err := NewGithubClient(testCfg(srv.URL)).FetchEmails(context.Background(), "t"); err == nil {
			t.Fatalf("403 应报错")
		}
	})
}
