package blog

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"mime"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// ==================== 导入时把平台图片转存到本站 COS ====================
// 平台图床（juejin byteimg / csdn csdnimg）可能随时失效或防盗链；
// 导入时下载图片 → 上传到本桶 → 把正文与封面里的引用改成本站稳定地址
//（存储不带签名，读取时由 presignContent 现签）。

var (
	// Markdown 图片：![alt](url "title")
	importMarkdownImgRe = regexp.MustCompile(`(!\[[^\]]*\]\()(https?://[^)\s]+)(\))`)
	// HTML 图片：<img src="url">
	importHTMLImgRe = regexp.MustCompile(`(<img[^>]*\ssrc=")(https?://[^"]+)(")`)
)

// transferImportMarkdown 迁移正文图片；返回新正文与警告（失败保留原链接）
func (s *Service) transferImportMarkdown(ctx context.Context, platform, markdown string) (string, []string) {
	if s.cos == nil || strings.TrimSpace(markdown) == "" {
		return markdown, nil
	}
	cache := map[string]string{}
	var warnings []string
	replace := func(rawURL string) string {
		if mapped, ok := cache[rawURL]; ok {
			return mapped
		}
		// 已是本站图片：统一成稳定地址（去掉签名参数）
		if s.cos.OwnsURL(rawURL) {
			mapped := s.cos.CanonicalURL(rawURL)
			cache[rawURL] = mapped
			return mapped
		}
		local, err := s.uploadRemoteImage(ctx, platform, rawURL)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("图片转存失败，保留原链接：%s（%v）", shortURL(rawURL), err))
			cache[rawURL] = rawURL
			return rawURL
		}
		cache[rawURL] = local
		return local
	}

	// 代码围栏内不处理，避免改写示例代码里的图片语法
	var out strings.Builder
	for i, chunk := range splitFenced(markdown) {
		if i%2 == 1 { // 奇数段是 ``` 围栏内容
			out.WriteString(chunk)
			continue
		}
		chunk = importMarkdownImgRe.ReplaceAllStringFunc(chunk, func(m string) string {
			g := importMarkdownImgRe.FindStringSubmatch(m)
			return g[1] + replace(g[2]) + g[3]
		})
		chunk = importHTMLImgRe.ReplaceAllStringFunc(chunk, func(m string) string {
			g := importHTMLImgRe.FindStringSubmatch(m)
			return g[1] + replace(g[2]) + g[3]
		})
		out.WriteString(chunk)
	}
	return out.String(), dedupeStrings(warnings, 8)
}

// transferImportCover 迁移封面；失败返回原值 + 警告
func (s *Service) transferImportCover(ctx context.Context, platform, coverURL string) (string, []string) {
	coverURL = strings.TrimSpace(coverURL)
	if s.cos == nil || coverURL == "" {
		return coverURL, nil
	}
	if s.cos.OwnsURL(coverURL) {
		return s.cos.CanonicalURL(coverURL), nil
	}
	local, err := s.uploadRemoteImage(ctx, platform, coverURL)
	if err != nil {
		return coverURL, []string{fmt.Sprintf("封面转存失败，保留原链接（%v）", err)}
	}
	return local, nil
}

// uploadRemoteImage 下载平台图片并上传到本桶，返回稳定地址
func (s *Service) uploadRemoteImage(ctx context.Context, platform, rawURL string) (string, error) {
	if s.cos == nil {
		return "", fmt.Errorf("未配置对象存储")
	}
	data, name, err := downloadImage(ctx, rawURL)
	if err != nil {
		return "", err
	}
	ext := imageExt(name, rawURL, data)
	sum := sha1.Sum(data)
	key := fmt.Sprintf("blog/import/%s/%s%s", platform, hex.EncodeToString(sum[:]), ext)
	if err := s.cos.PutObject(ctx, key, data, mime.TypeByExtension(ext)); err != nil {
		return "", err
	}
	canonical := s.cos.CanonicalObjectURL(key)
	if canonical == "" {
		return "", fmt.Errorf("生成图片地址失败")
	}
	return canonical, nil
}

// splitFenced 按 ``` 围栏切分文本：偶数段为普通文本，奇数段为代码块
func splitFenced(md string) []string {
	parts := strings.Split(md, "```")
	return parts
}

func imageExt(name, rawURL string, data []byte) string {
	if ext := strings.ToLower(path.Ext(name)); ext != "" && len(ext) <= 6 {
		return ext
	}
	if u, err := url.Parse(rawURL); err == nil {
		if ext := strings.ToLower(path.Ext(u.Path)); ext != "" && len(ext) <= 6 {
			return ext
		}
	}
	// 按文件头嗅探常见格式
	if len(data) > 4 {
		switch {
		case data[0] == 0xFF && data[1] == 0xD8:
			return ".jpg"
		case string(data[:4]) == "\x89PNG":
			return ".png"
		case string(data[:4]) == "GIF8":
			return ".gif"
		case string(data[:4]) == "RIFF":
			return ".webp"
		}
	}
	return ".jpg"
}

func shortURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return truncateRunes(raw, 40)
	}
	base := path.Base(u.Path)
	if base == "" || base == "/" {
		base = u.Host
	}
	return truncateRunes(base, 40)
}

func dedupeStrings(items []string, limit int) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if seen[it] {
			continue
		}
		seen[it] = true
		out = append(out, it)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}
