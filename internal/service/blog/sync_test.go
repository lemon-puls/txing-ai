package blog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---- 双链展开 ----

func TestExpandBlogLinksForSync(t *testing.T) {
	md := "见 [[wiki:docker|Docker 笔记]] 与 [[post:sse-demo]]，以及 [[bare-slug]] 与普通 [链接](https://a.com)。"
	got := expandBlogLinksForSync(md, "https://example.com/")
	want1 := "[Docker 笔记](https://example.com/wiki/docker)"
	want2 := "[sse-demo](https://example.com/blog/sse-demo)"
	if !strings.Contains(got, want1) || !strings.Contains(got, want2) {
		t.Fatalf("展开结果不符：\n%s", got)
	}
	// 裸双链退化为纯文本
	if strings.Contains(got, "[[bare-slug]]") || strings.Contains(got, "bare-slug](") {
		t.Fatalf("裸双链应退化为纯文本：\n%s", got)
	}
	if !strings.Contains(got, "https://a.com") {
		t.Fatalf("普通链接不应被改写：\n%s", got)
	}
}

// ---- 图片转存：下载 → 上传 → 重写；失败降级保留原链 ----

type fakeAdapter struct {
	uploadErr  error
	returnURL  string
	uploadData [][]byte
}

func (f *fakeAdapter) Platform() string { return "fake" }
func (f *fakeAdapter) VerifyCredential(ctx context.Context, cred string) (*PlatformAccount, error) {
	return &PlatformAccount{Name: "tester"}, nil
}
func (f *fakeAdapter) Push(ctx context.Context, cred string, post *SyncPost, opts PushOptions) (*PushOutcome, error) {
	return &PushOutcome{DraftID: "d1"}, nil
}
func (f *fakeAdapter) Taxonomy(ctx context.Context, cred string) (*PlatformTaxonomy, error) {
	return nil, ErrSyncUnsupported
}
func (f *fakeAdapter) UploadImage(ctx context.Context, cred string, data []byte, filename string) (string, error) {
	if f.uploadErr != nil {
		return "", f.uploadErr
	}
	f.uploadData = append(f.uploadData, data)
	return f.returnURL, nil
}

func TestTransferMarkdownImages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("fake-image-bytes"))
	}))
	defer srv.Close()

	md := "![a](" + srv.URL + "/img/a.png?q-sign=x) 与 ![b](" + srv.URL + "/img/b.png)"
	ad := &fakeAdapter{returnURL: "https://platform/img/ok.png"}
	out, warnings := (&Service{}).transferMarkdownImages(context.Background(), ad, "cred", md)
	if len(warnings) != 0 {
		t.Fatalf("不应有警告：%v", warnings)
	}
	if strings.Count(out, "https://platform/img/ok.png") != 2 {
		t.Fatalf("两张图都应重写为平台地址：\n%s", out)
	}
	if len(ad.uploadData) != 2 {
		t.Fatalf("应上传 2 次，实际 %d", len(ad.uploadData))
	}

	// 上传失败：保留原链接 + 警告
	ad2 := &fakeAdapter{uploadErr: errors.New("boom")}
	out2, warnings2 := (&Service{}).transferMarkdownImages(context.Background(), ad2, "cred", md)
	if !strings.Contains(out2, srv.URL+"/img/a.png") {
		t.Fatalf("失败时应保留原链接：\n%s", out2)
	}
	if len(warnings2) != 2 {
		t.Fatalf("应记录 2 条警告：%v", warnings2)
	}
}

// ---- 凭据加解密 ----

func TestSyncCredentialCrypto(t *testing.T) {
	plain := "sessionid=abc123; uuid_tt=dd=xx==; n_user..."
	enc, err := encryptSyncCredential(plain)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(enc, "sessionid") {
		t.Fatalf("密文不应包含原文片段：%s", enc)
	}
	got, err := decryptSyncCredential(enc)
	if err != nil || got != plain {
		t.Fatalf("往返失败：%v %q", err, got)
	}
}

// ---- 掘金适配器：草稿创建 payload 与响应解析（httptest 模拟掘金） ----

func TestJuejinPushCreateDraft(t *testing.T) {
	var gotPath, gotBody map[string]any
	var gotCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = map[string]any{"path": r.URL.Path}
		gotCookie = r.Header.Get("Cookie")
		body := map[string]any{}
		json.NewDecoder(r.Body).Decode(&body)
		gotBody = body
		w.Write([]byte(`{"err_code":0,"err_msg":"success","data":{"id":"draft-99"}}`))
	}))
	defer srv.Close()

	ad := &juejinAdapter{apiBase: srv.URL}
	out, err := ad.Push(context.Background(), "sessionid=zz", &SyncPost{
		Title:    "标题",
		Markdown: "正文",
		Summary:  "摘要",
	}, PushOptions{Mode: SyncModeDraft})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath["path"] != "/content_api/v1/article_draft/create" {
		t.Fatalf("端点不符：%v", gotPath)
	}
	if gotCookie != "sessionid=zz" {
		t.Fatalf("Cookie 透传失败：%q", gotCookie)
	}
	if gotBody["mark_content"] != "正文" || gotBody["edit_type"] != float64(10) {
		t.Fatalf("payload 不符：%v", gotBody)
	}
	if out.DraftID != "draft-99" {
		t.Fatalf("草稿 ID 解析失败：%v", out)
	}
	// 草稿模式 URL 指向掘金编辑器草稿
	if !strings.Contains(out.URL, "draft-99") {
		t.Fatalf("草稿链接不符：%s", out.URL)
	}
}

func TestJuejinPushUpdateExistingDraft(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/content_api/v1/article_draft/update" {
			w.Write([]byte(`{"err_code":0,"data":{}}`))
			return
		}
		w.Write([]byte(`{"err_code":1,"err_msg":"不应走到创建"}`))
	}))
	defer srv.Close()

	ad := &juejinAdapter{apiBase: srv.URL}
	out, err := ad.Push(context.Background(), "c", &SyncPost{
		Title: "t", Markdown: "m",
		PlatformDraftID: "draft-1",
	}, PushOptions{Mode: SyncModeDraft})
	if err != nil {
		t.Fatal(err)
	}
	if out.DraftID != "draft-1" {
		t.Fatalf("重复推送应更新原草稿：%v", out)
	}
}

func TestJuejinVerifyCredential(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"err_code":0,"data":{"user_name":"Txing"}}`))
	}))
	defer srv.Close()
	ad := &juejinAdapter{apiBase: srv.URL}
	acc, err := ad.VerifyCredential(context.Background(), "c")
	if err != nil || acc.Name != "Txing" {
		t.Fatalf("验证失败：%v %+v", err, acc)
	}

	// err_code 非 0：透传掘金错误信息
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"err_code":403,"err_msg":"未登录"}`))
	}))
	defer srv2.Close()
	ad2 := &juejinAdapter{apiBase: srv2.URL}
	if _, err := ad2.VerifyCredential(context.Background(), "bad"); err == nil || !strings.Contains(err.Error(), "未登录") {
		t.Fatalf("应透传掘金错误：%v", err)
	}
}

// 掘金 gen_token 返回嵌套 token 且字段为 AccessKeyId（小写 d）——历史踩坑回归
func TestJuejinGenTokenShape(t *testing.T) {
	raw := `{"token":{"AccessKeyId":"AK1","SecretAccessKey":"SK1","SessionToken":"STS1"}}`
	var wrap struct {
		Token struct {
			AccessKeyId     string `json:"AccessKeyId"`
			SecretAccessKey string `json:"SecretAccessKey"`
			SessionToken    string `json:"SessionToken"`
		} `json:"token"`
	}
	if err := json.Unmarshal([]byte(raw), &wrap); err != nil {
		t.Fatal(err)
	}
	if wrap.Token.AccessKeyId != "AK1" || wrap.Token.SessionToken != "STS1" {
		t.Fatalf("gen_token 解析失败：%+v", wrap)
	}
}
