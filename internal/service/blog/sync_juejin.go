package blog

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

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

// RequiresTaxonomy 掘金发布必须带分类与标签
func (j *juejinAdapter) RequiresTaxonomy() bool { return true }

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
	// 写接口需要 CSRF token（掘金 Web 端由 secsdk 自动附加）；这里手动获取并缓存
	csrfToken  string
	csrfExpire time.Time
}

func newJuejinClient(base, cookie string) *juejinClient {
	return &juejinClient{cookie: strings.TrimSpace(cookie), base: base, http: &http.Client{Timeout: syncHTTPTimeout}}
}

// juejinEnvelope 掘金统一响应外壳：分页游标与 has_more 在 data 之外
type juejinEnvelope struct {
	ErrCode int             `json:"err_code"`
	ErrMsg  string          `json:"err_msg"`
	Data    json.RawMessage `json:"data"`
	Cursor  string          `json:"cursor"`
	HasMore bool            `json:"has_more"`
}

// do 发起掘金 API 请求并返回 data
func (c *juejinClient) do(ctx context.Context, method, path string, query string, body any) (json.RawMessage, error) {
	env, err := c.doFull(ctx, method, path, query, body)
	if err != nil {
		return nil, err
	}
	return env.Data, nil
}

// doFull 返回完整外壳（分页接口需要 cursor / has_more）
func (c *juejinClient) doFull(ctx context.Context, method, path string, query string, body any) (*juejinEnvelope, error) {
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
	// 写请求（POST/PUT/DELETE）必须带 CSRF token，否则掘金返回 err_msg="参数错误"
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodDelete {
		if token, err := c.ensureCSRFToken(ctx); err == nil && token != "" {
			req.Header.Set("x-secsdk-csrf-token", token)
		}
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
	var envelope juejinEnvelope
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
	return &envelope, nil
}

// ensureCSRFToken 获取并缓存 CSRF token：
// HEAD /user_api/v1/sys/token 带 x-secsdk-csrf-request: 1，
// 响应头 x-ware-csrf-token 形如 "0,<token>,<ageMs>,<msg>"。
func (c *juejinClient) ensureCSRFToken(ctx context.Context) (string, error) {
	if c.csrfToken != "" && time.Now().Before(c.csrfExpire) {
		return c.csrfToken, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, c.base+"/user_api/v1/sys/token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", juejinUserAgent)
	req.Header.Set("Referer", juejinWebBase+"/")
	req.Header.Set("Origin", juejinWebBase)
	req.Header.Set("x-secsdk-csrf-request", "1")
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw := resp.Header.Get("x-ware-csrf-token")
	parts := strings.Split(raw, ",")
	if len(parts) < 2 || strings.TrimSpace(parts[0]) != "0" || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New("获取掘金 CSRF token 失败")
	}
	c.csrfToken = strings.TrimSpace(parts[1])
	age := time.Hour
	if len(parts) > 2 {
		if ms, err := strconv.Atoi(strings.TrimSpace(parts[2])); err == nil && ms > 0 {
			age = time.Duration(ms) * time.Millisecond
		}
	}
	c.csrfExpire = time.Now().Add(age / 2) // 提前一半时间刷新
	return c.csrfToken, nil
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

// ---- 图片转存（掘金图床 = 火山引擎 veImageX，service k3u1fbpfcp） ----
// 流程（逆向自掘金编辑器，社区开源实现已验证）：
//   1. GET /imagex/gen_token（Cookie）拿 STS 临时凭证
//   2. ApplyImageUpload（AWS4-HMAC-SHA256 签名）拿 StoreUri/UploadHost/SessionKey
//   3. PUT 图片字节到 UploadHost/StoreUri（带 Auth 与 CRC32）
//   4. CommitImageUpload 提交
//   5. GET /imagex/get_img_url 换最终 CDN 地址

func (j *juejinAdapter) UploadImage(ctx context.Context, cred string, data []byte, filename string) (string, error) {
	client := newJuejinClient(j.base(), cred)
	tokenData, err := client.do(ctx, http.MethodGet, "/imagex/gen_token", "client=web", nil)
	if err != nil {
		return "", fmt.Errorf("获取掘金图床凭证失败：%w", err)
	}
	var wrap struct {
		Token struct {
			AccessKeyId     string `json:"AccessKeyId"`
			SecretAccessKey string `json:"SecretAccessKey"`
			SessionToken    string `json:"SessionToken"`
		} `json:"token"`
	}
	if err := json.Unmarshal(tokenData, &wrap); err != nil || wrap.Token.AccessKeyId == "" {
		return "", errors.New("掘金图床凭证解析失败")
	}

	ix := &juejinImageX{accessKey: wrap.Token.AccessKeyId, secretKey: wrap.Token.SecretAccessKey, sessionToken: wrap.Token.SessionToken}
	applyRaw, err := ix.applyImageUpload(ctx)
	if err != nil {
		return "", fmt.Errorf("掘金图床申请上传失败：%w", err)
	}
	var apply struct {
		Result struct {
			UploadAddress struct {
				StoreInfos []struct {
					StoreUri string `json:"StoreUri"`
					Auth     string `json:"Auth"`
				} `json:"StoreInfos"`
				UploadHosts []string `json:"UploadHosts"`
				SessionKey  string   `json:"SessionKey"`
			} `json:"UploadAddress"`
		} `json:"Result"`
	}
	if err := json.Unmarshal([]byte(applyRaw), &apply); err != nil || len(apply.Result.UploadAddress.StoreInfos) == 0 || len(apply.Result.UploadAddress.UploadHosts) == 0 {
		return "", fmt.Errorf("掘金图床上传地址解析失败：%s", truncateRunes(applyRaw, 200))
	}
	store := apply.Result.UploadAddress.StoreInfos[0]
	uploadURL := fmt.Sprintf("https://%s/%s", apply.Result.UploadAddress.UploadHosts[0], store.StoreUri)
	if err := ix.uploadBytes(ctx, uploadURL, store.Auth, data); err != nil {
		return "", fmt.Errorf("掘金图床上传失败：%w", err)
	}
	if _, err := ix.commitImageUpload(ctx, apply.Result.UploadAddress.SessionKey); err != nil {
		return "", fmt.Errorf("掘金图床提交失败：%w", err)
	}

	urlData, err := client.do(ctx, http.MethodGet, "/imagex/get_img_url", "uri="+store.StoreUri, nil)
	if err != nil {
		return "", fmt.Errorf("获取图片 CDN 地址失败：%w", err)
	}
	var urlWrap struct {
		MainURL string `json:"main_url"`
	}
	if err := json.Unmarshal(urlData, &urlWrap); err != nil || urlWrap.MainURL == "" {
		return "", fmt.Errorf("图片 CDN 地址解析失败：%s", truncateRunes(string(urlData), 200))
	}
	return strings.TrimRight(urlWrap.MainURL, "?"), nil
}

// ---- veImageX AWS SigV4 签名与上传（stdlib 实现，形态与社区验证版本一致） ----

type juejinImageX struct {
	accessKey    string
	secretKey    string
	sessionToken string
}

const (
	juejinImagexService = "imagex"
	juejinImagexSvcID   = "k3u1fbpfcp"
	juejinImagexRegion  = "cn-north-1"
	juejinImagexVersion = "2018-08-01"
	juejinImagexHost    = "imagex.bytedanceapi.com"
)

func (x *juejinImageX) signKeys(t time.Time) []byte {
	h := hmacSHA256([]byte("AWS4"+x.secretKey), []byte(t.Format("20060102")))
	h = hmacSHA256(h, []byte(juejinImagexRegion))
	h = hmacSHA256(h, []byte(juejinImagexService))
	return hmacSHA256(h, []byte("aws4_request"))
}

// sign 按参考实现对全部头做 AWS4-HMAC-SHA256 签名（host/x-amz-date/x-amz-security-token）
func (x *juejinImageX) sign(req *http.Request, t time.Time) error {
	req.Header.Set("x-amz-date", t.Format("20060102T150405Z"))
	req.Header.Set("x-amz-security-token", x.sessionToken)
	req.Header.Set("host", req.Host)

	// canonical query（key/value 排序）
	var queryPairs []string
	for k, vs := range req.URL.Query() {
		k = url.QueryEscape(k)
		for _, v := range vs {
			if v == "" {
				queryPairs = append(queryPairs, k)
			} else {
				queryPairs = append(queryPairs, k+"="+url.QueryEscape(v))
			}
		}
	}
	sort.Strings(queryPairs)

	// canonical headers（排序后逐行 key:value）
	headers := make([]string, 0, len(req.Header))
	signedList := make([]string, 0, len(req.Header))
	for k, vs := range req.Header {
		sort.Strings(vs)
		headers = append(headers, strings.ToLower(k)+":"+strings.Join(vs, ","))
		signedList = append(signedList, strings.ToLower(k))
	}
	sort.Strings(headers)
	sort.Strings(signedList)

	// canonical URI：去掉 query 后 Clean（与参考实现一致）
	uri := req.URL.EscapedPath()

	bodyHash := sha256.Sum256(reqBodyBytes(req))
	canonical := strings.Join([]string{
		req.Method,
		uri,
		strings.Join(queryPairs, "&"),
		strings.Join(headers, "\n") + "\n",
		strings.Join(signedList, ";"),
		fmt.Sprintf("%x", bodyHash),
	}, "\n")

	scope := t.Format("20060102") + "/" + juejinImagexRegion + "/" + juejinImagexService + "/aws4_request"
	hash := sha256.Sum256([]byte(canonical))
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		t.Format("20060102T150405Z"),
		scope,
		fmt.Sprintf("%x", hash),
	}, "\n")

	k := hmacSHA256([]byte("AWS4"+x.secretKey), []byte(t.Format("20060102")))
	k = hmacSHA256(k, []byte(juejinImagexRegion))
	k = hmacSHA256(k, []byte(juejinImagexService))
	k = hmacSHA256(k, []byte("aws4_request"))
	sig := fmt.Sprintf("%x", hmacSHA256(k, []byte(stringToSign)))

	req.Header.Set("authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		x.accessKey, scope, strings.Join(signedList, ";"), sig,
	))
	return nil
}

func reqBodyBytes(req *http.Request) []byte {
	if req.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		return nil
	}
	req.Body = io.NopCloser(bytes.NewReader(raw))
	return raw
}

func hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func (x *juejinImageX) imagexCall(ctx context.Context, action, sessionKey string) (string, error) {
	rawurl := fmt.Sprintf("https://%s/?Action=%s&Version=%s&ServiceId=%s", juejinImagexHost, action, juejinImagexVersion, juejinImagexSvcID)
	if sessionKey != "" {
		rawurl += "&SessionKey=" + sessionKey
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return "", err
	}
	if err := x.sign(req, time.Now().UTC()); err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d：%s", resp.StatusCode, truncateRunes(string(raw), 200))
	}
	var meta struct {
		Error struct {
			Message string `json:"Message"`
		} `json:"ResponseMetadata"`
	}
	if err := json.Unmarshal(raw, &meta); err == nil && meta.Error.Message != "" {
		return "", errors.New(meta.Error.Message)
	}
	return string(raw), nil
}

func (x *juejinImageX) applyImageUpload(ctx context.Context) (string, error) {
	return x.imagexCall(ctx, "ApplyImageUpload", "")
}

func (x *juejinImageX) commitImageUpload(ctx context.Context, sessionKey string) (string, error) {
	return x.imagexCall(ctx, "CommitImageUpload", sessionKey)
}

// uploadBytes PUT 图片字节（Auth 直授权 + CRC32 校验头）
func (x *juejinImageX) uploadBytes(ctx context.Context, url, auth string, data []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("authorization", auth)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("content-crc32", fmt.Sprintf("%x", crc32.ChecksumIEEE(data)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
	if err != nil {
		return err
	}
	var result struct {
		Success *int `json:"success"`
	}
	if err := json.Unmarshal(raw, &result); err == nil && result.Success != nil && *result.Success != 0 {
		return fmt.Errorf("响应 success=%d：%s", *result.Success, truncateRunes(string(raw), 120))
	}
	return nil
}

// ---- 草稿 / 发布 ----// ---- 草稿 / 发布 ----

func (j *juejinAdapter) Push(ctx context.Context, cred string, post *SyncPost, opts PushOptions) (*PushOutcome, error) {
	// 发布前置校验放在最前：缺分类/标签时不建草稿、不发请求
	if opts.Mode == SyncModePublish {
		if strings.TrimSpace(post.CategoryID) == "" {
			return nil, errors.New("直接发布需要选择掘金分类")
		}
		if len(post.TagIDs) == 0 {
			return nil, errors.New("直接发布至少需要选择一个掘金标签")
		}
	}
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

	// 已发布但缺草稿 ID（例如导入的文章）：向平台查它关联的草稿，
	// 后续更新该草稿再发布 = 覆盖同一篇文章（article_id 不变）
	draftID := post.PlatformDraftID
	if draftID == "" && post.PlatformPostID != "" {
		if resolved, err := j.articleDraftID(ctx, client, post.PlatformPostID); err == nil {
			draftID = resolved
		}
	}

	if draftID == "" {
		data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article_draft/create", "", article)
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

	outcome := &PushOutcome{DraftID: draftID, PostID: post.PlatformPostID, URL: juejinDraftURL + draftID}
	if opts.Mode != SyncModePublish {
		return outcome, nil
	}
	if post.CategoryID == "" {
		return outcome, errors.New("直接发布需要选择掘金分类")
	}
	if len(post.TagIDs) == 0 {
		return outcome, errors.New("直接发布至少需要选择一个掘金标签")
	}

	// 发布（实测 schema）：encrypted_word_count 必须是 maskCount 公式，不能与 origin 相同，
	// 否则服务端返回「参数错误」。公式来自编辑器：mask = (real ^ 538942) + 538942。
	realCount := juejinRealWordCount(post.Markdown)
	publishPayload := map[string]any{
		"draft_id":              draftID,
		"sync_to_org":           false,
		"column_ids":            []string{},
		"theme_ids":             []string{},
		"category_id":           post.CategoryID,
		"tag_ids":               post.TagIDs,
		"brief_content":         post.Summary,
		"cover_image":           post.CoverURL,
		"origin_word_count":     realCount,
		"encrypted_word_count":  juejinMaskWordCount(realCount),
	}
	data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article/publish", "", publishPayload)
	if err != nil {
		return outcome, fmt.Errorf("草稿已更新，但发布失败：%w", err)
	}
	// 发布响应形态不稳定：可能是 {article_id}、{id}、纯字符串 id 或数字
	var published struct {
		ArticleID string `json:"article_id"`
		ID        string `json:"id"`
	}
	postID := ""
	if json.Unmarshal(data, &published) == nil {
		postID = published.ArticleID
		if postID == "" {
			postID = published.ID
		}
	}
	if postID == "" {
		var strID string
		if json.Unmarshal(data, &strID) == nil {
			postID = strID
		}
	}
	if postID == "" {
		var numID json.Number
		if json.Unmarshal(data, &numID) == nil {
			postID = numID.String()
		}
	}
	// 已发布文章重发时平台会返回同一 article_id（覆盖更新，阅读/互动数据保留）
	if postID == "" {
		postID = post.PlatformPostID
	}
	if postID == "" {
		// 首次发布：掘金对 API 直接创建的草稿不会真正发布（草稿 article_id 仍为 0）。
		// 此时提示作者去掘金编辑器完成首次发布；已发布文章的重发不受影响。
		if linkedID, derr := j.draftArticleID(ctx, client, draftID); derr == nil && (linkedID == "" || linkedID == "0") {
			return outcome, errors.New("掘金未接受本次发布（常见原因：正文或摘要过短）。可补充内容后重试，或点「去掘金发布」在平台完成首次发布")
		}
		return outcome, errors.New("掘金未返回文章 ID，请到掘金创作中心确认")
	}
	return &PushOutcome{DraftID: draftID, PostID: postID, URL: juejinPostURL + postID}, nil
}

// ResolveArticleDraftID 可选能力接口实现（用于覆盖更新已发布文章）
func (j *juejinAdapter) ResolveArticleDraftID(ctx context.Context, cred, articleID string) (string, error) {
	return j.articleDraftID(ctx, newJuejinClient(j.base(), cred), articleID)
}

// draftArticleID 查询草稿关联的已发布文章 ID（0 表示尚未发布）
func (j *juejinAdapter) draftArticleID(ctx context.Context, client *juejinClient, draftID string) (string, error) {
	data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article_draft/detail", "", map[string]any{"draft_id": draftID})
	if err != nil {
		return "", err
	}
	var wrap struct {
		ArticleDraft struct {
			ArticleID string `json:"article_id"`
		} `json:"article_draft"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return "", err
	}
	return wrap.ArticleDraft.ArticleID, nil
}

// ResolveArticleMeta 返回已发布文章的草稿 ID 与分类/标签（重发时复用）
func (j *juejinAdapter) ResolveArticleMeta(ctx context.Context, cred, articleID string) (*PlatformArticleMeta, error) {
	data, err := newJuejinClient(j.base(), cred).do(ctx, http.MethodPost, "/content_api/v1/article/detail", "", map[string]any{
		"article_id":  articleID,
		"client_type": 2608,
	})
	if err != nil {
		return nil, err
	}
	var detail struct {
		ArticleInfo struct {
			DraftID    string        `json:"draft_id"`
			CategoryID string        `json:"category_id"`
			TagIDs     []json.Number `json:"tag_ids"` // 平台返回数字 ID，转成字符串
		} `json:"article_info"`
	}
	if err := json.Unmarshal(data, &detail); err != nil {
		return nil, err
	}
	tags := make([]string, 0, len(detail.ArticleInfo.TagIDs))
	for _, n := range detail.ArticleInfo.TagIDs {
		if s := n.String(); s != "" && s != "0" {
			tags = append(tags, s)
		}
	}
	return &PlatformArticleMeta{
		DraftID:    detail.ArticleInfo.DraftID,
		CategoryID: detail.ArticleInfo.CategoryID,
		TagIDs:     tags,
	}, nil
}

// articleDraftID 查询已发布文章关联的草稿 ID（用于覆盖更新）
func (j *juejinAdapter) articleDraftID(ctx context.Context, client *juejinClient, articleID string) (string, error) {
	data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article/detail", "", map[string]any{
		"article_id":  articleID,
		"client_type": 2608,
	})
	if err != nil {
		return "", err
	}
	var detail struct {
		ArticleInfo struct {
			DraftID string `json:"draft_id"`
		} `json:"article_info"`
	}
	if err := json.Unmarshal(data, &detail); err != nil {
		return "", err
	}
	return detail.ArticleInfo.DraftID, nil
}

// ---- 分类 / 标签字典（直接发布模式的下拉数据） ----

func (j *juejinAdapter) Taxonomy(ctx context.Context, cred string) (*PlatformTaxonomy, error) {
	client := newJuejinClient(j.base(), cred)
	out := &PlatformTaxonomy{Categories: []PlatformCategory{}, Tags: []PlatformTag{}}

	// 分类：GET query_category_briefs（数组直接在 data 里）
	if data, err := client.do(ctx, http.MethodGet, "/tag_api/v1/query_category_briefs", "aid=2608", nil); err == nil {
		var cats []struct {
			ID   string `json:"category_id"`
			Name string `json:"category_name"`
		}
		if json.Unmarshal(data, &cats) == nil {
			for _, c := range cats {
				if c.ID != "" {
					out.Categories = append(out.Categories, PlatformCategory{ID: c.ID, Name: c.Name})
				}
			}
		}
	}
	// 标签：POST query_tag_list，空 key_word 返回默认热度列表（名字嵌套在 tag.tag_name）
	out.Tags = j.searchTags(ctx, client, "")
	return out, nil
}

// SearchTags 标签搜索（掘金发布最多选 2 个标签）
func (j *juejinAdapter) SearchTags(ctx context.Context, cred, keyword string) ([]PlatformTag, error) {
	return j.searchTags(ctx, newJuejinClient(j.base(), cred), keyword), nil
}

func (j *juejinAdapter) searchTags(ctx context.Context, client *juejinClient, keyword string) []PlatformTag {
	// sort_type=1 才有掘金面板同款「热门/推荐」列表（0 是字母序冷门列表，2 是 AI 专题）
	data, err := client.do(ctx, http.MethodPost, "/tag_api/v1/query_tag_list", "aid=2608", map[string]any{
		"cursor":    "0",
		"key_word":  keyword,
		"limit":     10,
		"sort_type": 1,
	})
	if err != nil {
		return []PlatformTag{}
	}
	var rows []struct {
		TagID string `json:"tag_id"`
		Tag   struct {
			TagID   string `json:"tag_id"`
			TagName string `json:"tag_name"`
		} `json:"tag"`
	}
	if json.Unmarshal(data, &rows) != nil {
		return []PlatformTag{}
	}
	out := make([]PlatformTag, 0, len(rows))
	for _, r := range rows {
		id := r.TagID
		if id == "" {
			id = r.Tag.TagID
		}
		if id == "" || r.Tag.TagName == "" {
			continue
		}
		out = append(out, PlatformTag{ID: id, Name: r.Tag.TagName})
	}
	return out
}

// ---- 反向导入：列出 / 读取账号文章 ----
// 端点：content_api/v1/article/query_list（按 user_id 分页）与 content_api/v1/article/detail

func (j *juejinAdapter) userID(ctx context.Context, client *juejinClient) (string, error) {
	data, err := client.do(ctx, http.MethodGet, "/user_api/v1/user/get", "aid=2608&spider=0", nil)
	if err != nil {
		return "", err
	}
	var user struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(data, &user); err != nil || user.UserID == "" {
		return "", errors.New("未取到掘金用户 ID，请检查 Cookie")
	}
	return user.UserID, nil
}

func (j *juejinAdapter) ListArticles(ctx context.Context, cred, cursor string, limit int) (*PlatformArticlePage, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if cursor == "" {
		cursor = "0"
	}
	client := newJuejinClient(j.base(), cred)
	userID, err := j.userID(ctx, client)
	if err != nil {
		return nil, err
	}
	env, err := client.doFull(ctx, http.MethodPost, "/content_api/v1/article/query_list", "", map[string]any{
		"user_id":   userID,
		"cursor":    cursor,
		"limit":     limit,
		"sort_type": 2, // 最新优先
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ArticleID   string `json:"article_id"`
		ArticleInfo struct {
			ArticleID    string `json:"article_id"`
			Title        string `json:"title"`
			BriefContent string `json:"brief_content"`
			CoverImage   string `json:"cover_image"`
			Ctime        string `json:"ctime"`
			ViewCount    int    `json:"view_count"`
			DiggCount    int    `json:"digg_count"`
			CommentCount int    `json:"comment_count"`
			CollectCount int    `json:"collect_count"`
		} `json:"article_info"`
	}
	if err := json.Unmarshal(env.Data, &rows); err != nil {
		return nil, fmt.Errorf("掘金文章列表解析失败：%s", truncateRunes(string(env.Data), 200))
	}
	page := &PlatformArticlePage{Items: make([]PlatformArticle, 0, len(rows)), Cursor: env.Cursor, HasMore: env.HasMore}
	for _, r := range rows {
		id := r.ArticleInfo.ArticleID
		if id == "" {
			id = r.ArticleID
		}
		item := PlatformArticle{
			ID:       id,
			Title:    strings.TrimSpace(r.ArticleInfo.Title),
			Summary:  strings.TrimSpace(r.ArticleInfo.BriefContent),
			CoverURL: r.ArticleInfo.CoverImage,
			Views:    r.ArticleInfo.ViewCount,
			Diggs:    r.ArticleInfo.DiggCount,
			Comments: r.ArticleInfo.CommentCount,
			Collects: r.ArticleInfo.CollectCount,
			URL:      juejinPostURL + id,
		}
		if ts, err := strconv.ParseInt(r.ArticleInfo.Ctime, 10, 64); err == nil && ts > 0 {
			t := time.Unix(ts, 0)
			item.PublishedAt = &t
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

func (j *juejinAdapter) FetchArticle(ctx context.Context, cred, articleID string) (*PlatformArticleContent, error) {
	client := newJuejinClient(j.base(), cred)
	// client_type 必传：缺失时掘金返回 err_msg="参数错误"、data=null（实测）
	data, err := client.do(ctx, http.MethodPost, "/content_api/v1/article/detail", "", map[string]any{
		"article_id":  articleID,
		"client_type": 2608,
	})
	if err != nil {
		return nil, err
	}
	var detail struct {
		ArticleInfo struct {
			ArticleID    string `json:"article_id"`
			Title        string `json:"title"`
			MarkContent  string `json:"mark_content"`
			BriefContent string `json:"brief_content"`
			CoverImage   string `json:"cover_image"`
			Ctime        string `json:"ctime"`
		} `json:"article_info"`
	}
	if err := json.Unmarshal(data, &detail); err != nil {
		return nil, fmt.Errorf("掘金文章详情解析失败：%s", truncateRunes(string(data), 200))
	}
	md := stripJuejinFrontmatter(detail.ArticleInfo.MarkContent)
	if strings.TrimSpace(md) == "" {
		return nil, errors.New("该掘金文章没有 Markdown 正文（可能不是 Markdown 编辑器创建）")
	}
	out := &PlatformArticleContent{
		Title:    strings.TrimSpace(detail.ArticleInfo.Title),
		Markdown: md,
		Summary:  strings.TrimSpace(detail.ArticleInfo.BriefContent),
		CoverURL: detail.ArticleInfo.CoverImage,
		URL:      juejinPostURL + articleID,
	}
	if ts, err := strconv.ParseInt(detail.ArticleInfo.Ctime, 10, 64); err == nil && ts > 0 {
		t := time.Unix(ts, 0)
		out.PublishedAt = &t
	}
	return out, nil
}

// stripJuejinFrontmatter 掘金正文可能带 --- 包裹的主题/高亮配置，导入时去掉
func stripJuejinFrontmatter(md string) string {
	s := strings.TrimSpace(md)
	if !strings.HasPrefix(s, "---") {
		return md
	}
	if idx := strings.Index(s[3:], "\n---"); idx >= 0 {
		return strings.TrimSpace(s[3+idx+4:])
	}
	return md
}

// juejinMaskWordCount 掘金发布接口的 encrypted_word_count 算法（编辑器源码）：
// mask = (real XOR 538942) + 538942
func juejinMaskWordCount(real int) int {
	const salt = 538942
	return (real ^ salt) + salt
}

// juejinRealWordCount 正文字数（去空白后的字符数），与编辑器 real-count 口径近似
func juejinRealWordCount(markdown string) int {
	text := strings.Join(strings.Fields(markdown), "")
	return len([]rune(text))
}
