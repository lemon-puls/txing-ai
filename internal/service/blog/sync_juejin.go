package blog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"txing-ai/internal/domain"
)

// ==================== 掘金平台适配器 ====================
// 纯 HTTP API + 会话 Cookie（掘金无官方开放 API，此为社区通行方案）。
// 端点与参数来源：androidZzT/juejin-mcp、k8scat/Articli 等开源实现已验证的形态；
// 接口变更会在推送时报错并透传掘金 err_msg，便于定位。

func init() {
	registerPlatformAdapter(&juejinAdapter{})
}

const (
	juejinAPIBase    = "https://api.juejin.cn"
	juejinWebBase    = "https://juejin.cn"
	juejinDraftURL   = "https://juejin.cn/editor/drafts/"
	juejinPostURL    = "https://juejin.cn/post/"
	juejinUserAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
	// editType 10 = Markdown 编辑器
	juejinEditTypeMD = 10
)

type juejinAdapter struct {
	// apiBase 可注入覆盖（单测用 httptest），空则用线上地址
	apiBase string
}

func (j *juejinAdapter) Platform() string { return domain.SyncPlatformJuejin }

func (j *juejinAdapter) base() string {
	if j.apiBase != "" {
		return j.apiBase
	}
	return juejinAPIBase
}

// ---- HTTP 基础设施 ----

type juejinClient struct {
	cookie string
	base   string
	http   *http.Client
}

func newJuejinClient(base, cookie string) *juejinClient {
	return &juejinClient{cookie: strings.TrimSpace(cookie), base: base, http: &http.Client{Timeout: syncHTTPTimeout}}
}

// do 发起掘金 API 请求；掘金统一返回 {err_code, err_msg, data}
func (c *juejinClient) do(ctx context.Context, method, path string, query string, body any) (json.RawMessage, error) {
	url := c.base + path
	if query != "" {
		url += "?" + query
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", juejinUserAgent)
	req.Header.Set("Referer", juejinWebBase+"/")
	req.Header.Set("Origin", juejinWebBase)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("掘金拒绝了请求（登录态失效或被风控），请到「同步平台」更新 Cookie")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("掘金接口 HTTP %d", resp.StatusCode)
	}
	var envelope struct {
		ErrCode int             `json:"err_code"`
		ErrMsg  string          `json:"err_msg"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("掘金响应解析失败：%s", truncateRunes(string(raw), 200))
	}
	if envelope.ErrCode != 0 {
		msg := envelope.ErrMsg
		if msg == "" {
			msg = fmt.Sprintf("掘金错误码 %d", envelope.ErrCode)
		}
		return nil, errors.New("掘金：" + msg)
	}
	return envelope.Data, nil
}

// ---- 凭据验证 ----

func (j *juejinAdapter) VerifyCredential(ctx context.Context, cred string) (*PlatformAccount, error) {
	client := newJuejinClient(j.base(), cred)
	data, err := client.do(ctx, http.MethodGet, "/user_api/v1/user/get", "aid=2608&spider=0", nil)
	if err != nil {
		return nil, err
	}
	var user struct {
		UserName string `json:"user_name"`
	}
	if err := json.Unmarshal(data, &user); err != nil || strings.TrimSpace(user.UserName) == "" {
		// data 可能是嵌套结构，宽松解析一次
		var wrapped struct {
			Data struct {
				UserName string `json:"user_name"`
			} `json:"user_data"`
		}
		if err := json.Unmarshal(data, &wrapped); err != nil || strings.TrimSpace(wrapped.Data.UserName) == "" {
			return nil, errors.New("Cookie 无效或已过期（未取到掘金昵称），请重新复制")
		}
		user.UserName = wrapped.Data.UserName
	}
	return &PlatformAccount{Name: user.UserName}, nil
}

// ---- 图片转存（掘金图床） ----

func (j *juejinAdapter) UploadImage(ctx context.Context, cred string, data []byte, filename string) (string, error) {
	client := newJuejinClient(j.base(), cred)
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, j.base()+"/image_api/v1/upload?scene=aeImagePC", buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", juejinUserAgent)
	req.Header.Set("Referer", juejinWebBase+"/")
	req.Header.Set("Origin", juejinWebBase)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if client.cookie != "" {
		req.Header.Set("Cookie", client.cookie)
	}
	resp, err := client.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("掘金图床 HTTP %d", resp.StatusCode)
	}
	var envelope struct {
		ErrCode int `json:"err_code"`
		ErrMsg  string `json:"err_msg"`
		Data    struct {
			URL  string `json:"url"`
			UUID string `json:"uuid"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", fmt.Errorf("掘金图床响应解析失败：%s", truncateRunes(string(raw), 200))
	}
	if envelope.ErrCode != 0 {
		msg := envelope.ErrMsg
		if msg == "" {
			msg = fmt.Sprintf("错误码 %d", envelope.ErrCode)
		}
		return "", errors.New("掘金图床：" + msg)
	}
	// 不同时期响应里有 url 或仅 uuid；url 优先，uuid 退化为站内图片链接
	if envelope.Data.URL != "" {
		return envelope.Data.URL, nil
	}
	if envelope.Data.UUID != "" {
		return juejinWebBase + "/image/user/" + envelope.Data.UUID, nil
	}
	return "", errors.New("掘金图床未返回图片地址")
}

// ---- 草稿 / 发布 ----

func (j *juejinAdapter) Push(ctx context.Context, cred string, post *SyncPost, opts PushOptions) (*PushOutcome, error) {
	client := newJuejinClient(j.base(), cred)
	article := map[string]any{
		"title":         post.Title,
		"mark_content":  post.Markdown,
		"cover_image":   post.CoverURL,
		"tag_ids":       post.TagIDs,
		"brief_content": post.Summary,
		"edit_type":     juejinEditTypeMD,
		"html_content":  "deprecated",
	}
	if post.CategoryID != "" {
		article["category_id"] = post.CategoryID
	}

	draftID := post.PlatformDraftID
	if draftID == "" {
		payload := map[string]any{}
		for k, v := range article {
			payload[k] = v
		}
		data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article_draft/create", "", payload)
		if err != nil {
			return nil, err
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(data, &created); err != nil || created.ID == "" {
			return nil, errors.New("掘金未返回草稿 ID，请稍后重试")
		}
		draftID = created.ID
	} else {
		// 幂等重推：更新同一篇草稿
		payload := map[string]any{"id": draftID}
		for k, v := range article {
			payload[k] = v
		}
		if _, err := client.do(ctx, http.MethodPost, "/content_api/v1/article_draft/update", "", payload); err != nil {
			return nil, err
		}
	}

	outcome := &PushOutcome{DraftID: draftID, URL: juejinDraftURL + draftID}
	if opts.Mode != SyncModePublish {
		return outcome, nil
	}
	// 发布：从草稿发布（分类/标签需在 payload 里给齐，掘金侧强校验）
	publishPayload := map[string]any{
		"draft_id":   draftID,
		"column_ids": []string{},
		"category_id": post.CategoryID,
		"tag_ids":    post.TagIDs,
		"brief_content": post.Summary,
		"cover_image": post.CoverURL,
	}
	if _, err := client.do(ctx, http.MethodPost, "/content_api/v1/article/publish", "", publishPayload); err != nil {
		return outcome, fmt.Errorf("草稿已更新，但发布失败：%w", err)
	}
	// 发布后掘金不直接回文章 id，链接以草稿跳转；作者在掘金确认后可得正式链接
	return &PushOutcome{DraftID: draftID, PostID: "", URL: juejinWebBase}, nil
}

// ---- 分类 / 标签字典（直接发布模式的下拉数据） ----

func (j *juejinAdapter) Taxonomy(ctx context.Context, cred string) (*PlatformTaxonomy, error) {
	client := newJuejinClient(j.base(), cred)
	out := &PlatformTaxonomy{Categories: []PlatformCategory{}, Tags: []PlatformTag{}}

	if data, err := client.do(ctx, http.MethodGet, "/content_api/v1/categories/query", "aid=2608", nil); err == nil {
		var cats []struct {
			ID           string `json:"category_id"`
			CategoryName string `json:"category_name"`
		}
		if json.Unmarshal(data, &cats) == nil {
			for _, c := range cats {
				out.Categories = append(out.Categories, PlatformCategory{ID: c.ID, Name: c.CategoryName})
			}
		}
	}
	if data, err := client.do(ctx, http.MethodGet, "/content_api/v1/tags/query/with_cursor", "aid=2608&cursor=0&limit=100", nil); err == nil {
		var tags struct {
			Tags []struct {
				ID      string `json:"tag_id"`
				TagName string `json:"tag_name"`
			} `json:"tags"`
		}
		if json.Unmarshal(data, &tags) == nil {
			for _, tg := range tags.Tags {
				out.Tags = append(out.Tags, PlatformTag{ID: tg.ID, Name: tg.TagName})
			}
		}
	}
	return out, nil
}
