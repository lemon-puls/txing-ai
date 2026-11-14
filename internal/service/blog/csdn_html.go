package blog

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// ==================== CSDN HTML → Markdown 轻量转换 ====================
// 仅覆盖 CSDN 富文本编辑器的常见输出（标题/段落/代码块/图片/链接/列表/引用/表格的简单形态）。
// 老文章导入时 markdowncontent 为空、只有 content HTML，用本转换兜底；
// 未覆盖的标签按纯文本输出，导入后作者可在编辑器中调整。

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	reComment     = regexp.MustCompile(`<!--.*?-->`)
	rePreBlock    = regexp.MustCompile(`(?is)<pre[^>]*>(.*?)</pre>`)
	reHeading     = regexp.MustCompile(`(?is)<h([1-6])[^>]*>(.*?)</h[1-6]>`)
	reParagraph   = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	reBlockquote  = regexp.MustCompile(`(?is)<blockquote[^>]*>(.*?)</blockquote>`)
	reImage       = regexp.MustCompile(`(?is)<img[^>]*src="([^"]+)"[^>]*>`)
	reLink        = regexp.MustCompile(`(?is)<a[^>]*href="([^"]*)"[^>]*>(.*?)</a>`)
	reStrong      = regexp.MustCompile(`(?is)<(strong|b)[^>]*>(.*?)</(strong|b)>`)
	reEm          = regexp.MustCompile(`(?is)<(em|i)[^>]*>(.*?)</(em|i)>`)
	reCodeInline  = regexp.MustCompile(`(?is)<code[^>]*>(.*?)</code>`)
	reBreak       = regexp.MustCompile(`(?is)<br\s*/?>`)
	reHR          = regexp.MustCompile(`(?is)<hr\s*/?>`)
	reULItem      = regexp.MustCompile(`(?is)<li[^>]*>(.*?)</li>`)
	reUL          = regexp.MustCompile(`(?is)<ul[^>]*>(.*?)</ul>`)
	reOLOpen      = regexp.MustCompile(`(?is)<ol[^>]*>(.*?)</ol>`)
	reTags        = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
)

// stripTags 去掉全部标签并反转义实体
func stripTags(s string) string {
	s = reTags.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

// convertInline 行内元素：图片/链接/加粗/斜体/行内代码/br
func convertInline(s string) string {
	s = reImage.ReplaceAllString(s, "![$1]($2)")
	// img 无 alt 时占位
	if reImage.MatchString(s) {
		s = reImage.ReplaceAllStringFunc(s, func(m string) string { return m })
	}
	s = reLink.ReplaceAllStringFunc(s, func(m string) string {
		g := reLink.FindStringSubmatch(m)
		text := stripTags(g[2])
		if text == "" {
			text = g[1]
		}
		return "[" + text + "](" + g[1] + ")"
	})
	s = reStrong.ReplaceAllString(s, "**$2**")
	s = reEm.ReplaceAllString(s, "*$2*")
	s = reCodeInline.ReplaceAllString(s, "`"+html.UnescapeString("$1")+"`")
	s = reBreak.ReplaceAllString(s, "\n")
	return s
}

// csdnHTMLToMarkdown 富文本 HTML → Markdown（块级逐段转换）
func csdnHTMLToMarkdown(htmlText string) string {
	if strings.TrimSpace(htmlText) == "" {
		return ""
	}
	s := reScriptStyle.ReplaceAllString(htmlText, "")
	s = reComment.ReplaceAllString(s, "")

	// 代码块优先（占位避免内部标签被误转换）
	preReplacements := []string{}
	s = rePreBlock.ReplaceAllStringFunc(s, func(m string) string {
		g := rePreBlock.FindStringSubmatch(m)
		inner := g[1]
		lang := ""
		if lm := regexp.MustCompile(`(?is)class="[^"]*language-([a-z0-9]+)`).FindStringSubmatch(inner); lm != nil {
			lang = lm[1]
		}
		code := html.UnescapeString(reTags.ReplaceAllString(inner, ""))
		placeholder := fmt.Sprintf("\n@@CODEBLOCK%d@@\n", len(preReplacements))
		preReplacements = append(preReplacements, "```"+lang+"\n"+strings.Trim(code, "\n")+"\n```\n")
		return placeholder
	})

	convertBlock := func(inner string) string {
		out := convertInline(inner)
		return strings.Trim(out, " \t\n")
	}

	// 引用块：内部段落标签先去壳，避免后续段落转换把引用拆开
	s = reBlockquote.ReplaceAllStringFunc(s, func(m string) string {
		g := reBlockquote.FindStringSubmatch(m)
		inner := reParagraph.ReplaceAllString(g[1], "$1")
		text := stripTags(convertInline(inner))
		lines := strings.Split(text, "\n")
		for i := range lines {
			if strings.TrimSpace(lines[i]) != "" {
				lines[i] = "> " + strings.TrimSpace(lines[i])
			}
		}
		return "\n" + strings.Join(lines, "\n") + "\n"
	})

	// 无序列表
	s = reUL.ReplaceAllStringFunc(s, func(m string) string {
		items := reULItem.FindAllStringSubmatch(m[1:len(m)-0], -1)
		var lines []string
		for _, it := range items {
			lines = append(lines, "- "+convertBlock(it[1]))
		}
		return "\n" + strings.Join(lines, "\n") + "\n"
	})

	// 有序列表（简单编号）
	s = reOLOpen.ReplaceAllStringFunc(s, func(m string) string {
		items := reULItem.FindAllStringSubmatch(m[1:], -1)
		var lines []string
		for i, it := range items {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, convertBlock(it[1])))
		}
		return "\n" + strings.Join(lines, "\n") + "\n"
	})

	// 分隔线
	s = reHR.ReplaceAllString(s, "\n---\n")

	// 标题
	s = reHeading.ReplaceAllStringFunc(s, func(m string) string {
		g := reHeading.FindStringSubmatch(m)
		level, _ := strconv.Atoi(g[1])
		return "\n" + strings.Repeat("#", level) + " " + convertBlock(g[2]) + "\n"
	})

	// 段落
	s = reParagraph.ReplaceAllStringFunc(s, func(m string) string {
		return "\n" + convertBlock(m) + "\n"
	})

	// 剩余裸标签剥掉
	s = stripTags(s)

	// 还原代码块
	for i, code := range preReplacements {
		s = strings.Replace(s, fmt.Sprintf("@@CODEBLOCK%d@@", i), "\n"+code+"\n", 1)
	}

	// 压缩多余空行
	var clean []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, " ")
		clean = append(clean, line)
	}
	out := strings.Join(clean, "\n")
	for strings.Contains(out, "\n\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n\n", "\n\n\n")
	}
	return strings.TrimSpace(out)
}
