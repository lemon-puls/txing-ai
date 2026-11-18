package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"txing-ai/internal/global"
)

const (
	defaultAuthorizeURL = "https://github.com/login/oauth/authorize"
	defaultTokenURL     = "https://github.com/login/oauth/access_token"
	defaultAPIBase      = "https://api.github.com"
	defaultScope        = "read:user user:email"
	defaultTimeout      = 10 * time.Second
	githubAPIVersion    = "2022-11-28"
)

// GithubUser GitHub 用户信息（/user）
type GithubUser struct {
	Id        int64  `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

// GithubEmail GitHub 邮箱条目（/user/emails）
type GithubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// TokenResponse 令牌交换结果
type TokenResponse struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type"`
	Scope            string `json:"scope"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int64  `json:"expires_in"`
	RefreshExpiresIn int64  `json:"refresh_token_expires_in"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// GithubClient GitHub OAuth / REST 客户端。
// 端点可在配置中覆盖，便于用本地假服务做端到端测试。
// Endpoints are configurable so the whole flow can be tested against a local stub.
type GithubClient struct {
	cfg  *global.GithubOAuthConfig
	http *http.Client
}

// NewGithubClient 根据配置创建客户端并补齐默认端点
func NewGithubClient(cfg *global.GithubOAuthConfig) *GithubClient {
	return NewGithubClientWithHTTP(cfg, nil)
}

// NewGithubClientWithHTTP 允许注入 http.Client（测试用）；为 nil 时按配置超时新建
func NewGithubClientWithHTTP(cfg *global.GithubOAuthConfig, client *http.Client) *GithubClient {
	c := &global.GithubOAuthConfig{}
	if cfg != nil {
		*c = *cfg
	}
	if c.AuthorizeURL == "" {
		c.AuthorizeURL = defaultAuthorizeURL
	}
	if c.TokenURL == "" {
		c.TokenURL = defaultTokenURL
	}
	if c.APIBase == "" {
		c.APIBase = defaultAPIBase
	}
	if c.Scope == "" {
		c.Scope = defaultScope
	}
	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
	c.APIBase = strings.TrimRight(c.APIBase, "/")
	if client == nil {
		client = &http.Client{Timeout: c.Timeout}
	}
	return &GithubClient{cfg: c, http: client}
}

// Cfg 返回补齐默认值后的配置副本
func (c *GithubClient) Cfg() *global.GithubOAuthConfig { return c.cfg }

// AuthorizeURL 生成跳转 GitHub 授权页的完整地址
func (c *GithubClient) AuthorizeURL(state string) string {
	q := url.Values{}
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURI)
	q.Set("scope", c.cfg.Scope)
	q.Set("state", state)
	q.Set("allow_signup", "true")
	sep := "?"
	if strings.Contains(c.cfg.AuthorizeURL, "?") {
		sep = "&"
	}
	return c.cfg.AuthorizeURL + sep + q.Encode()
}

// ExchangeCode 用授权码换取访问令牌（服务器到服务器）
func (c *GithubClient) ExchangeCode(ctx context.Context, code string) (*TokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", c.cfg.RedirectURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "txing-ai")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var tr TokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("解析 GitHub 令牌响应失败: %w", err)
	}
	if tr.Error != "" {
		msg := tr.ErrorDescription
		if msg == "" {
			msg = tr.Error
		}
		return nil, fmt.Errorf("GitHub 授权失败: %s", msg)
	}
	if resp.StatusCode != http.StatusOK || tr.AccessToken == "" {
		return nil, fmt.Errorf("GitHub 令牌交换失败: HTTP %d", resp.StatusCode)
	}
	return &tr, nil
}

// FetchUser 读取当前令牌对应的用户
func (c *GithubClient) FetchUser(ctx context.Context, accessToken string) (*GithubUser, error) {
	var u GithubUser
	if err := c.getJSON(ctx, c.cfg.APIBase+"/user", accessToken, &u); err != nil {
		return nil, err
	}
	if u.Id == 0 {
		return nil, fmt.Errorf("GitHub 用户信息缺少 id")
	}
	return &u, nil
}

// FetchEmails 读取用户邮箱列表（含 verified/primary 标记）
func (c *GithubClient) FetchEmails(ctx context.Context, accessToken string) ([]GithubEmail, error) {
	var emails []GithubEmail
	if err := c.getJSON(ctx, c.cfg.APIBase+"/user/emails", accessToken, &emails); err != nil {
		return nil, err
	}
	return emails, nil
}

func (c *GithubClient) getJSON(ctx context.Context, url, accessToken string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	req.Header.Set("User-Agent", "txing-ai")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub API %s 返回 HTTP %d", url, resp.StatusCode)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("解析 GitHub API 响应失败: %w", err)
	}
	return nil
}
