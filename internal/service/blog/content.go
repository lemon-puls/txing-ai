package blog

import "regexp"

// 正文图片的签名策略与封面一致：
//   - 落库前把本桶 URL 的签名参数去掉（canonical），正文里保留稳定地址；
//   - 读取/渲染前再统一现签（presign），保证任意时刻返回的链接可用。
// 外链图片（不属于本桶域名）原样保留，不做任何改写。

// mdURLRe 匹配正文里的绝对 URL；排除空白、引号、括号与尖括号，覆盖
// Markdown `![](...)` 与 HTML `<img src="...">` 两种写法。
var mdURLRe = regexp.MustCompile(`https?://[^\s)"'<>\]]+`)

// canonicalContent 保存前调用：本桶图片 URL 去掉签名参数。
func (s *Service) canonicalContent(md string) string {
	if s.cos == nil || md == "" {
		return md
	}
	return mdURLRe.ReplaceAllStringFunc(md, s.cos.CanonicalURL)
}

// presignContent 读取前调用：本桶图片 URL 现签，外链保持原样。
func (s *Service) presignContent(md string) string {
	if s.cos == nil || md == "" {
		return md
	}
	return mdURLRe.ReplaceAllStringFunc(md, s.cos.PresignURL)
}
