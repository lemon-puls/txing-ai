package blog

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// 自定义主题的「可读性保底」：文章渲染器用一组 CSS 变量控制正文、代码块与行内码的颜色。
// AI 生成深色主题时常常只改 :scope 的背景与文字，忘了代码块仍沿用浅色变量，
// 或者给 pre/code 直接写死背景导致语法高亮 token 看不清。这里在返回前统一兜底。

var scopeBlockRe = regexp.MustCompile(`(?is):scope\s*\{([^}]*)\}`)
var bgDeclRe = regexp.MustCompile(`(?i)background(?:-color)?\s*:\s*([^;]+)`)
var hexColorRe = regexp.MustCompile(`^#([0-9a-f]{3,8})$`)
var rgbColorRe = regexp.MustCompile(`^rgba?\(\s*([0-9.]+)\s*,\s*([0-9.]+)\s*,\s*([0-9.]+)`)

// themeIsDark 判断生成的主题是否深色（读 :scope 的 background 亮度）
func themeIsDark(css string) bool {
	block := scopeBlockRe.FindStringSubmatch(css)
	if len(block) < 2 {
		return false
	}
	decl := bgDeclRe.FindStringSubmatch(block[1])
	if len(decl) < 2 {
		return false
	}
	r, g, b, ok := parseColor(strings.TrimSpace(decl[1]))
	if !ok {
		return false
	}
	lum := 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	return lum < 0.35
}

func linear(c float64) float64 {
	v := c / 255
	if v <= 0.03928 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func parseColor(raw string) (float64, float64, float64, bool) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if m := hexColorRe.FindStringSubmatch(raw); len(m) == 2 {
		hex := m[1]
		switch len(hex) {
		case 3:
			r, _ := strconv.ParseInt(strings.Repeat(string(hex[0]), 2), 16, 32)
			g, _ := strconv.ParseInt(strings.Repeat(string(hex[1]), 2), 16, 32)
			b, _ := strconv.ParseInt(strings.Repeat(string(hex[2]), 2), 16, 32)
			return float64(r), float64(g), float64(b), true
		case 6, 8:
			r, err1 := strconv.ParseInt(hex[0:2], 16, 32)
			g, err2 := strconv.ParseInt(hex[2:4], 16, 32)
			b, err3 := strconv.ParseInt(hex[4:6], 16, 32)
			return float64(r), float64(g), float64(b), err1 == nil && err2 == nil && err3 == nil
		}
	}
	if m := rgbColorRe.FindStringSubmatch(raw); len(m) >= 4 {
		r, _ := strconv.ParseFloat(m[1], 64)
		g, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		return r, g, b, true
	}
	return 0, 0, 0, false
}

// ensureCodeReadability 深色主题追加一段代码块/行内码安全配色：
// 变量缺省时补齐，并覆盖 highlight.js 的浅色 token（否则深色底上看不清代码）。
func ensureCodeReadability(css string) string {
	if !themeIsDark(css) {
		return css
	}
	var b strings.Builder
	b.WriteString("\n\n/* 深色主题代码块安全配色（系统自动追加） */\n")
	if !strings.Contains(css, "--blog-code-bg") || !strings.Contains(css, "--blog-code-text") {
		b.WriteString(":scope {\n")
		b.WriteString("  --blog-code-bg: #0f141b;\n")
		b.WriteString("  --blog-code-text: #d7dee8;\n")
		b.WriteString("  --blog-inline-code-bg: rgba(255, 255, 255, 0.08);\n")
		b.WriteString("  --blog-inline-code-text: #9ecbff;\n")
		b.WriteString("  --blog-quote-bg: rgba(255, 255, 255, 0.05);\n")
		b.WriteString("  --blog-border: rgba(255, 255, 255, 0.14);\n")
		b.WriteString("}\n")
	}
	b.WriteString(`:scope .blog-code-block { border-color: rgba(255, 255, 255, 0.12); }
:scope .hljs { color: #d7dee8; }
:scope .hljs-keyword,
:scope .hljs-selector-tag,
:scope .hljs-doctag,
:scope .hljs-meta .hljs-keyword { color: #ff7b72; }
:scope .hljs-title,
:scope .hljs-title.function_,
:scope .hljs-section { color: #d2a8ff; }
:scope .hljs-string,
:scope .hljs-attr,
:scope .hljs-template-tag { color: #a5d6ff; }
:scope .hljs-number,
:scope .hljs-literal,
:scope .hljs-symbol,
:scope .hljs-bullet { color: #79c0ff; }
:scope .hljs-comment,
:scope .hljs-quote { color: #8b949e; font-style: italic; }
:scope .hljs-variable,
:scope .hljs-params,
:scope .hljs-template-variable { color: #ffa657; }
:scope .hljs-built_in,
:scope .hljs-type { color: #ffa657; }
:scope .hljs-name,
:scope .hljs-selector-id,
:scope .hljs-selector-class { color: #7ee787; }
`)
	return css + b.String()
}
