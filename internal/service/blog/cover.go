package blog

import (
	"strings"

	"txing-ai/internal/utils"
)

// 封面存储策略：数据库只存「COS 对象 key」或「站内静态路径」，读取时再换可访问 URL。
//
// 历史问题：编辑器把带签名的下载 URL 直接写进 cover_url，sign_expire 只有 1 小时，
// 过期后封面 403（表现为破图）。现在保存时统一提取 key，读取时现签，
// 与 about-me 模块的做法一致。

// coverKey 把前端提交的封面值归一化成「对象 key 或站内路径」：
//   - ""                        → ""（未设置）
//   - "/covers/x.svg"           → 原样（仓库内静态资源）
//   - "https://cdn/.../a.jpg?s" → 提取 key（兼容历史签名 URL / 裸 URL）
//   - "media/a.jpg"             → 原样（已是 key）
func coverKey(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "/") {
		return raw
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return utils.COSKeyFromURL(raw)
	}
	return raw
}

// resolveCoverURL 读取时把封面值换成可直接访问的 URL：
// 站内静态路径原样返回；COS key 现签（有效期由 sign_expire 控制）。
// 未配置 COS 或签名失败时退回存库值，避免把裸 key 抛给前端。
func (s *Service) resolveCoverURL(raw string) string {
	key := s.coverKeyValue(raw)
	if key == "" {
		return raw
	}
	if strings.HasPrefix(key, "/") || strings.HasPrefix(key, "http://") || strings.HasPrefix(key, "https://") {
		// 站内静态路径与外链封面都直接返回（外链不参与现签）
		return key
	}
	if s.cos == nil {
		return raw
	}
	if url, err := s.cos.GenerateDownloadPresignedURL(key); err == nil && url != "" {
		return url
	}
	return raw
}

// CoverDisplayURL 服务端场景（og 分享卡片等）复用的封面解析入口。
// Cover display URL for server-side consumers such as OG cards.
func (s *Service) CoverDisplayURL(raw string) string {
	return s.resolveCoverURL(raw)
}

// coverKeyValue 服务层归一化：只有「本桶 URL」才提取对象 key；
// 外链封面（如掘金 CDN、导入文章）原样保留，否则会被误签成指向本桶的坏链。
func (s *Service) coverKeyValue(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		if s == nil || s.cos == nil || !s.cos.OwnsURL(raw) {
			return raw
		}
	}
	return coverKey(raw)
}
