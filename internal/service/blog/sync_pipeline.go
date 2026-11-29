package blog

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
	"txing-ai/internal/vo"
)

// ==================== 多平台同步：通用编排 ====================
// 与平台无关的流程：凭据加解密 → 双链展开 → 图片/封面转存 → 调适配器推送 → 同步记录落库。
// 平台差异全部收在 PlatformAdapter 实现里，本文件不出现任何平台名。

// ---- 凭据加解密：AES-GCM，密钥由服务端 jwt_secret 派生 ----
// Cookie 是会话级敏感凭据：落库只存密文，接口永不回传原文。

func syncCredentialKey() []byte {
	secret := ""
	// 单测环境下配置未初始化会 panic，兜底为默认密钥（生产必然读到 jwt_secret）
	func() {
		defer func() { _ = recover() }()
		secret = global.LoadConfig().JwtSecret
	}()
	if secret == "" {
		secret = "txing-blog-sync"
	}
	key := sha256.Sum256([]byte(secret + "|blog-sync-credential"))
	return key[:]
}

func encryptSyncCredential(plain string) (string, error) {
	block, err := aes.NewCipher(syncCredentialKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptSyncCredential(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(syncCredentialKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("凭据密文损坏，请重新配置")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", errors.New("凭据解密失败（服务端密钥可能已变更），请重新配置")
	}
	return string(plain), nil
}

// ---- 双链展开：[[wiki:slug|文字]] / [[post:slug|文字]] / [[slug|文字]] → 指向站内的 Markdown 链接 ----
// 第三方平台的读者点开链接回到我们站点，是导流而非站内跳转。

var syncBlogLinkPattern = regexp.MustCompile(`\[\[(?:([a-z]+):)?([0-9a-z][0-9a-z-]*)(?:\|([^\]]*))?\]\]`)

func expandBlogLinksForSync(markdown, siteURL string) string {
	site := strings.TrimRight(strings.TrimSpace(siteURL), "/")
	if site == "" {
		site = "https://juejin.cn" // site_url 未配置时的兜底占位，避免产生相对链接
	}
	return syncBlogLinkPattern.ReplaceAllStringFunc(markdown, func(m string) string {
		groups := syncBlogLinkPattern.FindStringSubmatch(m)
		kind := groups[1]
		slug := groups[2]
		text := strings.TrimSpace(groups[3])
		var path string
		switch kind {
		case "post":
			path = "/blog/" + slug
			if text == "" {
				text = slug
			}
		case "wiki":
			path = "/wiki/" + slug
			if text == "" {
				text = slug
			}
		default:
			// [[slug]]：裸双链在站内语义不定，推送时退化为纯文本，避免错误跳转
			return text
		}
		return fmt.Sprintf("[%s](%s%s)", text, site, path)
	})
}

// ---- 图片转存：下载正文/封面图片 → 适配器图床 → 重写 Markdown ----

// 同步下载限流：单张 ≤5MB、整篇 ≤12 张，防止异常文章把推送拖死
const (
	syncImageMaxBytes = 5 << 20
	syncImageMaxCount = 12
	syncHTTPTimeout   = 30 * time.Second
)

var syncImageRe = regexp.MustCompile(`(!\[[^\]]*\]\()(https?://[^\s)]+)(\))`)

var syncHTTPClient = &http.Client{Timeout: syncHTTPTimeout}

func downloadImage(ctx context.Context, url string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := syncHTTPClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, syncImageMaxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > syncImageMaxBytes {
		return nil, "", errors.New("图片超过 5MB")
	}
	name := imagePathFromURL(url)
	if name == "" {
		name = "image"
	}
	return data, name, nil
}

func imagePathFromURL(url string) string {
	idx := strings.LastIndex(url, "/")
	name := url
	if idx >= 0 {
		name = url[idx+1:]
	}
	// 去掉签名参数，保留可读文件名
	if q := strings.Index(name, "?"); q >= 0 {
		name = name[:q]
	}
	return name
}

// transferMarkdownImages 把 md 里全部本站图片转存到平台图床并重写；
// 单张失败不阻塞推送：保留原链接并记录警告（原链接可能过期，作者可在平台侧手动补图）。
func (s *Service) transferMarkdownImages(ctx context.Context, adapter PlatformAdapter, cred, md string) (string, []string) {
	urls := map[string]string{} // 原始 URL → 平台 URL
	var warnings []string
	count := 0
	out := syncImageRe.ReplaceAllStringFunc(md, func(m string) string {
		groups := syncImageRe.FindStringSubmatch(m)
		rawURL := groups[2]
		if mapped, ok := urls[rawURL]; ok {
			return groups[1] + mapped + groups[3]
		}
		if count >= syncImageMaxCount {
			warnings = append(warnings, fmt.Sprintf("图片超过 %d 张上限，保留原链接：%s", syncImageMaxCount, imagePathFromURL(rawURL)))
			return m
		}
		count++
		data, name, err := downloadImage(ctx, rawURL)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("图片下载失败，保留原链接：%s（%v）", imagePathFromURL(rawURL), err))
			return m
		}
		remote, err := adapter.UploadImage(ctx, cred, data, name)
		if err != nil || remote == "" {
			reason := ""
			if err != nil {
				reason = "（" + err.Error() + "）"
			}
			warnings = append(warnings, fmt.Sprintf("图片转存平台图床失败，保留原链接：%s%s", imagePathFromURL(rawURL), reason))
			return m
		}
		urls[rawURL] = remote
		return groups[1] + remote + groups[3]
	})
	return out, warnings
}

// transferCover 封面转存；失败返回空串 + 警告（平台无封面不影响文章）
func (s *Service) transferCover(ctx context.Context, adapter PlatformAdapter, cred, coverURL string) (string, []string) {
	if strings.TrimSpace(coverURL) == "" {
		return "", nil
	}
	signed := s.resolveCoverURL(coverURL)
	if signed == "" || (!strings.HasPrefix(signed, "http://") && !strings.HasPrefix(signed, "https://")) {
		return "", nil // 站内静态路径等非 http 封面，交由平台自行处理
	}
	data, name, err := downloadImage(ctx, signed)
	if err != nil {
		return "", []string{fmt.Sprintf("封面下载失败，本次推送不带封面（%v）", err)}
	}
	remote, err := adapter.UploadImage(ctx, cred, data, name)
	if err != nil || remote == "" {
		return "", []string{"封面转存平台图床失败，本次推送不带封面"}
	}
	return remote, nil
}

// ---- 推送编排 ----

// PushArticleToPlatform 把文章推送到指定平台（草稿/发布），并落同步记录。
// 幂等：记录里已有平台草稿 ID 时走「更新同一篇」，重复推送不产生重复文章。
func (s *Service) PushArticleToPlatform(
	ctx context.Context,
	articleID int64,
	platform, mode, categoryID string,
	tagIDs []string,
) (*vo.SyncPushVO, error) {
	adapter, err := s.getPlatformAdapter(platform)
	if err != nil {
		return nil, err
	}
	if mode == "" {
		mode = SyncModeDraft
	}
	if mode != SyncModeDraft && mode != SyncModePublish {
		return nil, errors.New("不支持的推送模式：" + mode)
	}
	cred, err := s.loadSyncCredential(ctx, platform)
	if err != nil {
		return nil, err
	}
	// 发布前置校验：只有平台要求分类/标签时才校验（掘金要求；CSDN 用自由文本标签）
	requireTaxonomy := true
	if requirer, ok := adapter.(PlatformTaxonomyRequirer); ok {
		requireTaxonomy = requirer.RequiresTaxonomy()
	}
	if mode == SyncModePublish && requireTaxonomy && (strings.TrimSpace(categoryID) == "" || len(tagIDs) == 0) {
		if rec, rerr := s.findSyncRecord(ctx, articleID, platform); rerr == nil && rec.PlatformPostId != "" {
			if resolver, ok := adapter.(PlatformDraftResolver); ok {
				if meta, merr := resolver.ResolveArticleMeta(ctx, cred, rec.PlatformPostId); merr == nil {
					if categoryID == "" {
						categoryID = meta.CategoryID
					}
					if len(tagIDs) == 0 {
						tagIDs = meta.TagIDs
					}
				}
			}
		}
		if strings.TrimSpace(categoryID) == "" {
			return nil, errors.New("首次发布需要选择平台分类")
		}
		if len(tagIDs) == 0 {
			return nil, errors.New("首次发布至少需要选择一个平台标签")
		}
	}

	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, articleID).Error; err != nil {
		return nil, errors.New("文章不存在")
	}
	if strings.TrimSpace(article.ContentMD) == "" {
		return nil, errors.New("正文为空，无法推送")
	}

	// 同步记录（可能已存在：重复推送更新同一平台草稿）
	var record domain.BlogSyncRecord
	err = s.db.WithContext(ctx).Where("article_id = ? AND platform = ?", articleID, platform).First(&record).Error
	isNew := errors.Is(err, gorm.ErrRecordNotFound)
	if err != nil && !isNew {
		return nil, err
	}
	// 导入/映射到的平台文章：记录里没有 post id 时从平台缓存补齐，
	// 发布时走「更新原草稿再发布」，避免在平台产生重复文章
	if record.PlatformPostId == "" {
		var mapped domain.BlogPlatformArticle
		if err := s.db.WithContext(ctx).
			Where("platform = ? AND article_id = ?", platform, articleID).
			First(&mapped).Error; err == nil && mapped.PlatformPostId != "" {
			record.PlatformPostId = mapped.PlatformPostId
		}
	}

	now := time.Now()
	markFailure := func(msg string) (*vo.SyncPushVO, error) {
		record.ArticleId = articleID
		record.Platform = platform
		record.Status = domain.SyncStatusFailed
		record.ErrorMsg = truncateRunes(msg, 1000)
		record.LastSyncedAt = &now
		if err := s.db.WithContext(ctx).Save(&record).Error; err != nil {
			return nil, err
		}
		return nil, errors.New(msg)
	}

	siteURL := ""
	if cfg := blogConfig(); cfg != nil {
		siteURL = cfg.SiteURL
	}

	// 1) 双链展开为站内链接（导流回站点）
	markdown := expandBlogLinksForSync(article.ContentMD, siteURL)
	// 2) 本站图片换成临时可下载链接（presign），再逐张转存平台图床
	markdown = s.presignContent(markdown)
	markdown, warnings := s.transferMarkdownImages(ctx, adapter, cred, markdown)
	// 3) 封面转存
	coverURL, coverWarnings := s.transferCover(ctx, adapter, cred, article.CoverURL)
	warnings = append(warnings, coverWarnings...)

	summary := strings.TrimSpace(article.Summary)
	if summary == "" {
		summary = plainSummary(article.ContentMD, 100)
	}

	post := &SyncPost{
		TagNames:        s.articleTagNames(ctx, articleID),
		Title:           truncateRunes(strings.TrimSpace(article.Title), 100),
		Markdown:        markdown,
		CoverURL:        coverURL,
		Summary:         summary,
		CategoryID:      categoryID,
		TagIDs:          tagIDs,
		PlatformDraftID: record.PlatformDraftId,
		PlatformPostID:  record.PlatformPostId,
	}
	outcome, err := adapter.Push(ctx, cred, post, PushOptions{Mode: mode})
	if err != nil {
		// 失败也要落记录：保留本次已创建的草稿 ID，避免下次重复新建
		if outcome != nil && outcome.DraftID != "" {
			record.PlatformDraftId = outcome.DraftID
		}
		voErr, pushErr := markFailure(err.Error())
		return voErr, pushErr
	}

	record.ArticleId = articleID
	record.Platform = platform
	record.PlatformDraftId = outcome.DraftID
	record.PlatformPostId = outcome.PostID
	record.PlatformURL = outcome.URL
	record.ErrorMsg = ""
	record.LastSyncedAt = &now
	if mode == SyncModePublish {
		record.Status = domain.SyncStatusPublished
	} else {
		record.Status = domain.SyncStatusDraft
	}
	if err := s.db.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, err
	}
	return &vo.SyncPushVO{
		Status:   record.Status,
		DraftId:  outcome.DraftID,
		PostId:   outcome.PostID,
		Url:      outcome.URL,
		Warnings: warnings,
	}, nil
}

// plainSummary 从 Markdown 提取纯文本摘要（去标记符号、压平空白）
func plainSummary(markdown string, limit int) string {
	replacer := strings.NewReplacer("#", "", "*", "", "`", "", ">", "", "[", "", "]", "", "(", "", ")", "", "!", "")
	text := strings.Join(strings.Fields(replacer.Replace(markdown)), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}

// findSyncRecord 取文章在某平台的同步记录（可能不存在）
func (s *Service) findSyncRecord(ctx context.Context, articleID int64, platform string) (*domain.BlogSyncRecord, error) {
	var record domain.BlogSyncRecord
	err := s.db.WithContext(ctx).Where("article_id = ? AND platform = ?", articleID, platform).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// articleTagNames 取文章标签名（供用自由文本标签的平台，如 CSDN）
func (s *Service) articleTagNames(ctx context.Context, articleID int64) []string {
	var names []string
	s.db.WithContext(ctx).
		Table("blog_article_tags at").
		Select("t.name").
		Joins("JOIN blog_tags t ON t.id = at.tag_id").
		Where("at.article_id = ?", articleID).
		Limit(5).
		Scan(&names)
	return names
}
