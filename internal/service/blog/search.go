package blog

import (
	"regexp"
	"strings"

	"txing-ai/internal/utils/searchtext"
)

// 搜索：MySQL ngram FULLTEXT 的布尔短语召回 + 命中字段优先级 + 正文片段。
// 说明：ngram 解析器把文本切成 2 字符的二元组（ngram_token_size 默认 2），
// NATURAL LANGUAGE MODE 下各 token 是「或」关系，短英文词（如 SSE → SS/SE）
// 会命中 process、usage 一类无关正文；BOOLEAN MODE 的短语（"SSE"）要求二元组
// 相邻，等价于整词匹配，能在索引层就排掉误召回。

// snippetRadius 命中位置前后各保留的字符数。
const snippetRadius = 40

var (
	mdImageRe   = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	mdLinkRe    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdHeadingRe = regexp.MustCompile(`(?m)^[ \t]{0,3}#{1,6}[ \t]*`)
	mdQuoteRe   = regexp.MustCompile(`(?m)^[ \t]{0,3}>[ \t]?`)
	spacesRe    = regexp.MustCompile(`\s+`)
)

// matchField 返回关键词命中优先级最高的字段：title / summary / content。
func matchField(title, summary, content string, terms []string) string {
	if searchtext.ContainsAnyFold(title, terms) {
		return "title"
	}
	if searchtext.ContainsAnyFold(summary, terms) {
		return "summary"
	}
	if searchtext.ContainsAnyFold(content, terms) {
		return "content"
	}
	return ""
}

// buildContentSnippet 从正文中截取首个命中位置前后各 radius 个字符，
// 剥掉常见 Markdown 标记并压缩空白，返回可直接渲染的单行片段。
func buildContentSnippet(content string, terms []string, radius int) string {
	if content == "" || len(terms) == 0 {
		return ""
	}
	if radius <= 0 {
		radius = snippetRadius
	}
	runes := []rune(content)
	lowerRunes := []rune(strings.ToLower(content))

	idx, matchLen := -1, 0
	for _, t := range terms {
		if t == "" {
			continue
		}
		tr := []rune(strings.ToLower(t))
		if p := indexRunes(lowerRunes, tr); p >= 0 && (idx < 0 || p < idx) {
			idx, matchLen = p, len(tr)
		}
	}
	if idx < 0 {
		return ""
	}

	start := idx - radius
	if start < 0 {
		start = 0
	}
	end := idx + matchLen + radius
	if end > len(runes) {
		end = len(runes)
	}

	snippet := cleanSnippet(string(runes[start:end]))
	if snippet == "" {
		return ""
	}
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(runes) {
		snippet += "…"
	}
	return snippet
}

func indexRunes(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		matched := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				matched = false
				break
			}
		}
		if matched {
			return i
		}
	}
	return -1
}

// cleanSnippet 去掉 Markdown 结构标记，保留可读文本。
func cleanSnippet(text string) string {
	text = mdImageRe.ReplaceAllString(text, "")
	text = mdLinkRe.ReplaceAllString(text, "$1")
	text = mdHeadingRe.ReplaceAllString(text, "")
	text = mdQuoteRe.ReplaceAllString(text, "")
	text = strings.NewReplacer(
		"```", " ", "**", "", "__", "", "~~", "", "`", "",
	).Replace(text)
	text = spacesRe.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}
