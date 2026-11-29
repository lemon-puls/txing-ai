package blog

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"txing-ai/internal/domain"
)

// ==================== CSDN 平台适配器 ====================
// 端点与阿里云 API 网关签名形态来自开源实现 Articli（k8scat/Articli）验证：
//   - 基址 https://bizapi.csdn.net，凭据为登录 Cookie
//   - 请求需带 X-Ca-Key/X-Ca-Secret 网关签名（AppKey 为 CSDN Web 端公开常量）
//   - 发布与存草稿同一端点，status 字段区分（0=发布，2=草稿），重复保存传 id 即更新
//
// 未验证项（错误会透传并优雅降级）：文章列表 / 详情 / 图床上传的具体响应形态。

func init() {
	registerPlatformAdapter(&csdnAdapter{})
}

const (
	csdnBizAPI   = "https://bizapi.csdn.net"
	csdnBlogBase = "https://blog.csdn.net"
	// CSDN Web 端打包文件里的公开网关常量（社区多个实现一致）
	csdnResourceAppKey    = "203803574"
	csdnResourceAppSecret = "9znpamsyl2c7cdrr9sas0le9vbc3r6ba"
	csdnUserAppKey        = "203796071"
	csdnUserAppSecret     = "i5rbx2z2ivnxzidzpfc0z021imsp2nec"
	csdnUserAgent         = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
)

type csdnAdapter struct{}

func (j *csdnAdapter) Platform() string { return domain.SyncPlatformCSDN }

// RequiresTaxonomy CSDN 分类/标签是自由文本，由文章标签推导，不强制选择
func (j *csdnAdapter) RequiresTaxonomy() bool { return false }

// ---- HTTP 基础设施 ----

type csdnClient struct {
	cookie string
	http   *http.Client
}

func newCSDNClient(cookie string) *csdnClient {
	return &csdnClient{cookie: cookie, http: &http.Client{Timeout: syncHTTPTimeout}}
}

// signGateway 阿里云 API 网关签名（与 aliyun-api-gateway-sign-golang 行为一致）：
// StringToSign = METHOD\nAccept\nContent-MD5\nContent-Type\nDate\n + x-ca-* 头排序拼接 + path?sortedQuery
func csdnSignGateway(req *http.Request, key, secret string) {
	t := time.Now()
	ms := t.UnixNano() / 1e6
	req.Header.Set("X-Ca-Timestamp", strconv.FormatInt(ms, 10))
	req.Header.Set("X-Ca-Nonce", strconv.FormatInt(t.UnixNano(), 10))
	req.Header.Set("X-Ca-Key", key)

	var buf strings.Builder
	buf.WriteString(strings.ToUpper(req.Method))
	buf.WriteString("\n")
	buf.WriteString(req.Header.Get("Accept"))
	buf.WriteString("\n")
	buf.WriteString(req.Header.Get("Content-MD5"))
	buf.WriteString("\n")
	buf.WriteString(req.Header.Get("Content-Type"))
	buf.WriteString("\n")
	buf.WriteString(req.Header.Get("Date"))
	buf.WriteString("\n")

	// 只签 X-Ca- 前缀头，排序后逐行 key:value\n
	caKeys := make([]string, 0)
	for k := range req.Header {
		if strings.HasPrefix(k, "X-Ca-") {
			caKeys = append(caKeys, k)
		}
	}
	sort.Strings(caKeys)
	for _, k := range caKeys {
		buf.WriteString(k)
		buf.WriteString(":")
		buf.WriteString(req.Header.Get(k))
		buf.WriteString("\n")
	}
	// 规范化 path?query（query 按 key 排序、只取首个值）
	q := req.URL.Query()
	qk := make([]string, 0, len(q))
	for k := range q {
		qk = append(qk, k)
	}
	sort.Strings(qk)
	path := req.URL.Path
	if len(qk) > 0 {
		path += "?"
	}
	for i, k := range qk {
		path += k
		if v := q.Get(k); v != "" {
			path += "=" + v
		}
		if i != len(qk)-1 {
			path += "&"
		}
	}
	buf.WriteString(path)

	mac := hmacSHA256([]byte(secret), []byte(buf.String()))
	req.Header.Set("X-Ca-Signature", base64.StdEncoding.EncodeToString(mac))
	req.Header.Set("X-Ca-Signature-Headers", strings.Join(caKeys, ","))
}

// do 调用 bizapi 网关；CSDN 统一返回 {code(200=成功), message, data}
func (c *csdnClient) do(ctx context.Context, gatewayKey, gatewaySecret, method, path string, body any) (json.RawMessage, error) {
	rawURL := csdnBizAPI + path
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", c.cookie)
	req.Header.Set("User-Agent", csdnUserAgent)
	req.Header.Set("Accept", "*/*")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	csdnSignGateway(req, gatewayKey, gatewaySecret)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("CSDN 拒绝了请求（登录态失效或签名校验失败），请到「同步平台」更新 Cookie")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CSDN 接口 HTTP %d：%s", resp.StatusCode, truncateRunes(string(raw), 300))
	}
	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("CSDN 响应解析失败：%s", truncateRunes(string(raw), 200))
	}
	// code=200 为成功；其余透传 message
	if envelope.Code != 200 {
		msg := envelope.Message
		if msg == "" {
			msg = fmt.Sprintf("错误码 %d", envelope.Code)
		}
		return nil, errors.New("CSDN：" + msg)
	}
	return envelope.Data, nil
}

func (j *csdnAdapter) cookieValue(cred, key string) string {
	for _, part := range strings.Split(cred, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] == key {
			return kv[1]
		}
	}
	return ""
}

// ---- 凭据验证 ----

func (j *csdnAdapter) VerifyCredential(ctx context.Context, cred string) (*PlatformAccount, error) {
	client := newCSDNClient(cred)
	data, err := client.do(ctx, csdnUserAppKey, csdnUserAppSecret, http.MethodGet, "/community-personal/v1/get-personal-info", nil)
	if err != nil {
		return nil, err
	}
	var info struct {
		Basic struct {
			Nickname string `json:"nickname"`
			Username string `json:"username"`
		} `json:"basic"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("CSDN 账号信息解析失败：%s", truncateRunes(string(data), 200))
	}
	name := strings.TrimSpace(info.Basic.Nickname)
	if name == "" {
		name = strings.TrimSpace(info.Basic.Username)
	}
	if name == "" {
		name = strings.TrimSpace(info.Username)
	}
	if name == "" {
		return nil, errors.New("Cookie 无效或已过期（未取到 CSDN 昵称），请重新复制")
	}
	return &PlatformAccount{Name: name}, nil
}

// ---- 发布 / 存草稿 ----
// CSDN 的发布与存草稿同一端点：status=0 发布、status=2 草稿；带 id 即更新原文章（覆盖）。

func (j *csdnAdapter) Push(ctx context.Context, cred string, post *SyncPost, opts PushOptions) (*PushOutcome, error) {
	client := newCSDNClient(cred)

	pubStatus := "draft"
	status := 2 // 草稿
	if opts.Mode == SyncModePublish {
		pubStatus = "publish"
		status = 0
	}

	summary := post.Summary
	if len([]rune(summary)) > 256 {
		summary = string([]rune(summary)[:256])
	}
	coverImages := []string{}
	if post.CoverURL != "" {
		coverImages = []string{post.CoverURL}
	}

	// CSDN 保存接口要求 content（HTML）非空：用与 RSS 相同的 Markdown 渲染器
	contentHTML, _ := renderMarkdownHTML(post.Markdown)
	if strings.TrimSpace(contentHTML) == "" {
		contentHTML = "<p>" + post.Markdown + "</p>"
	}
	payload := map[string]any{
		"source":             "pc_mdeditor",
		"is_new":             1,
		"title":              post.Title,
		"markdowncontent":    post.Markdown,
		"content":            contentHTML,
		"Description":        summary,
		"tags":               strings.Join(post.TagNames, ","),
		"categories":         strings.Join(post.TagNames[:min(len(post.TagNames), 2)], ","),
		"cover_images":       coverImages,
		"cover_type":         map[bool]int{true: 1, false: 0}[post.CoverURL != ""],
		"pubStatus":          pubStatus,
		"status":             status,
		"read_type":          "public",
		"authorized_status":  false,
		"resource_url":       "https://blog.csdn.net",
		"type":               "original",
		"creation_statement": "",
		"level":              1,
	}
	if post.PlatformPostID == "" {
		payload["id"] = ""
	}
	if post.PlatformPostID != "" {
		payload["id"] = post.PlatformPostID
	}

	data, err := client.do(ctx, csdnResourceAppKey, csdnResourceAppSecret, http.MethodPost, "/blog-console-api/v3/mdeditor/saveArticle", payload)
	if err != nil {
		return nil, err
	}
	var saved struct {
		ID  int64  `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(data, &saved); err != nil || saved.ID == 0 {
		return nil, fmt.Errorf("CSDN 未返回文章 ID：%s", truncateRunes(string(data), 200))
	}
	articleID := strconv.FormatInt(saved.ID, 10)
	outcomeURL := saved.URL
	if outcomeURL == "" {
		outcomeURL = "https://blog.csdn.net/article/details/" + articleID
	}
	return &PushOutcome{DraftID: articleID, PostID: articleID, URL: outcomeURL}, nil
}

// ---- 图床转存 ----
// CSDN 图床（imgservice）未经验证；失败时编排层会降级保留原链接并给出警告。

func (j *csdnAdapter) UploadImage(ctx context.Context, cred string, data []byte, filename string) (string, error) {
	username := j.cookieValue(cred, "UserName")
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)
	part, _ := w.CreateFormFile("file", filename)
	part.Write(data)
	w.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://imgservice.csdn.net/direct/v1.0/image/upload/watermark?url=&username="+url.QueryEscape(username), buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", csdnUserAgent)
	req.Header.Set("Referer", "https://editor.csdn.net/")
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Cookie", cred)
	resp, err := (&http.Client{Timeout: syncHTTPTimeout}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var envelope struct {
		Status bool `json:"status"`
		Data   struct {
			ImgURL string `json:"img_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return "", fmt.Errorf("CSDN 图床响应解析失败：%s", truncateRunes(string(raw), 200))
	}
	if !envelope.Status || envelope.Data.ImgURL == "" {
		return "", errors.New("CSDN 图床未返回图片地址")
	}
	return envelope.Data.ImgURL, nil
}

// ---- 分类 / 标签 ----
// CSDN 的分类与标签是自由文本（保存时逗号分隔），无需字典接口。

func (j *csdnAdapter) Taxonomy(ctx context.Context, cred string) (*PlatformTaxonomy, error) {
	return nil, ErrSyncUnsupported
}

// ---- 反向导入：列出 / 读取账号文章 ----
// 列表端点未经 Articli 验证（其只覆盖保存）；响应形态有差异时错误会透传。

func (j *csdnAdapter) ListArticles(ctx context.Context, cred, cursor string, limit int) (*PlatformArticlePage, error) {
	// CSDN 管理 API 列表端点不存在（实测 404），改抓公开博客列表页：
	// https://blog.csdn.net/{username}/article/list/{page}（后端直连可用，浏览器端会被 WAF 拦）
	username, err := j.username(ctx, cred)
	if err != nil {
		return nil, err
	}
	page := 1
	if cursor != "" {
		if p, err := strconv.Atoi(cursor); err == nil && p > 0 {
			page = p
		}
	}
	rawURL := fmt.Sprintf("https://blog.csdn.net/%s/article/list/%d", username, page)
	data, name, err := httpGetBytes(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("CSDN 列表页抓取失败：%w", err)
	}
	_ = name
	page2, err := csdnParseListPage(string(data), limit)
	if err != nil {
		return nil, err
	}
	page2.Cursor = strconv.Itoa(page + 1)
	if !page2.HasMore {
		page2.Cursor = ""
	}
	return page2, nil
}

func (j *csdnAdapter) username(ctx context.Context, cred string) (string, error) {
	client := newCSDNClient(cred)
	data, err := client.do(ctx, csdnUserAppKey, csdnUserAppSecret, http.MethodGet, "/community-personal/v1/get-personal-info", nil)
	if err != nil {
		return "", err
	}
	var info struct {
		Basic struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"basic"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return "", err
	}
	if id := strings.TrimSpace(info.Basic.ID); id != "" {
		return id, nil
	}
	return "", errors.New("未取到 CSDN 用户名，请检查 Cookie")
}

// csdnParseListPage 解析博客列表页 HTML（data-articleid 块：标题/日期/阅读数）
func csdnParseListPage(html string, limit int) (*PlatformArticlePage, error) {
	type block struct {
		re    *regexp.Regexp
		index int
	}
	itemRe := regexp.MustCompile(`(?s)<div class="article-item-box[^"]*"\s*data-articleid="(\d+)"(.*?)</div>\s*</div>`)
	blocks := itemRe.FindAllStringSubmatch(html, -1)
	page := &PlatformArticlePage{Items: make([]PlatformArticle, 0, len(blocks))}
	for i, m := range blocks {
		if i >= limit {
			page.HasMore = true
			break
		}
		body := m[2]
		title := strings.TrimSpace(regexp.MustCompile(`target="_blank">\s*(?:<span[^>]*>[^<]*</span>\s*)?([^<]+)</a>`).FindStringSubmatch(body)[1])
		date := ""
		if dm := regexp.MustCompile(`class="date">([^<]+)<`).FindStringSubmatch(body); dm != nil {
			date = dm[1]
		}
		views := 0
		if vm := regexp.MustCompile(`class="read-num"[^>]*>(?:<img[^>]*>)?\s*(\d+)`).FindStringSubmatch(body); vm != nil {
			views, _ = strconv.Atoi(vm[1])
		}
		item := PlatformArticle{
			ID:    m[1],
			Title: title,
			URL:   "https://blog.csdn.net/article/details/" + m[1],
			Views: views,
		}
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", date, time.Local); err == nil {
			item.PublishedAt = &t
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

func httpGetBytes(ctx context.Context, rawURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", csdnUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := syncHTTPClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "", err
	}
	return data, "", nil
}

func (j *csdnAdapter) FetchArticle(ctx context.Context, cred, articleID string) (*PlatformArticleContent, error) {
	client := newCSDNClient(cred)
	// 编辑器读取接口（Clown95/CSDN-Blog-Export 验证的路径，经 bizapi 网关）
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		csdnBizAPI+"/blog-console-api/v1/editor/getArticle?id="+url.QueryEscape(articleID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", cred)
	req.Header.Set("User-Agent", csdnUserAgent)
	req.Header.Set("Accept", "*/*")
	csdnSignGateway(req, csdnResourceAppKey, csdnResourceAppSecret)
	resp, err := client.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Title           string   `json:"title"`
			Markdowncontent string   `json:"markdowncontent"`
			Content         string   `json:"content"`
			Description     string   `json:"description"`
			Tags            string   `json:"tags"`
			Categories      string   `json:"categories"`
			CoverImages     []string `json:"cover_images"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("CSDN 文章详情解析失败：%s", truncateRunes(string(raw), 200))
	}
	// 老文章用富文本编辑器：markdowncontent 为空、只有 content HTML
	md := strings.TrimSpace(envelope.Data.Markdowncontent)
	if md == "" {
		md = csdnHTMLToMarkdown(envelope.Data.Content)
	}
	if strings.TrimSpace(md) == "" {
		return nil, errors.New("该 CSDN 文章没有正文内容")
	}
	out := &PlatformArticleContent{
		Title:    strings.TrimSpace(envelope.Data.Title),
		Markdown: md,
		Summary:  strings.TrimSpace(envelope.Data.Description),
		URL:      "https://blog.csdn.net/article/details/" + articleID,
	}
	out.CoverURL = csdnFirstString(envelope.Data.CoverImages)
	return out, nil
}

// csdnFirstString 取切片的第一个非空字符串
func csdnFirstString(list []string) string {
	for _, s := range list {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
