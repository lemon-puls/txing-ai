// Package searchtext 提供 ngram FULLTEXT 检索的通用关键词处理。
//
// 背景：MySQL InnoDB 的 ngram 解析器把文本切成 ngram_token_size（默认 2）
// 个字符的 token。NATURAL LANGUAGE MODE 下各 token 是「或」关系，短英文词
// （SSE → SS/SE）会命中 process 一类无关正文；BOOLEAN MODE 的短语要求 token
// 相邻，等价于整词匹配，能排除误召回。
package searchtext

import (
	"strings"
	"unicode/utf8"
)

// MinTermRunes ngram 能建立索引的最小词长。
const MinTermRunes = 2

// Terms 按空白拆词、去重（保留原始大小写，供片段与高亮使用）。
func Terms(query string) []string {
	fields := strings.Fields(query)
	if len(fields) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(fields))
	terms := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		key := strings.ToLower(f)
		if seen[key] {
			continue
		}
		seen[key] = true
		terms = append(terms, f)
	}
	return terms
}

// Indexable 判断所有词是否都能被 ngram 索引命中（长度 ≥ 2 字符）。
func Indexable(terms []string) bool {
	if len(terms) == 0 {
		return false
	}
	for _, t := range terms {
		if utf8.RuneCountInString(strings.ReplaceAll(t, `"`, "")) < MinTermRunes {
			return false
		}
	}
	return true
}

// BooleanAnd 生成 AND 语义的 BOOLEAN MODE 表达式：`+"词1" +"词2"`。
// 任一词短于 ngram 最小长度时返回空串（调用方应改用 LIKE）。
func BooleanAnd(terms []string) string {
	return booleanExpr(terms, true)
}

// BooleanOr 生成 OR 语义的 BOOLEAN MODE 表达式：`"词1" "词2"`。
// 用于 AND 过于严格（多词查询）时的放宽召回。
func BooleanOr(terms []string) string {
	return booleanExpr(terms, false)
}

func booleanExpr(terms []string, and bool) string {
	if !Indexable(terms) {
		return ""
	}
	parts := make([]string, 0, len(terms))
	for _, t := range terms {
		cleaned := strings.TrimSpace(strings.ReplaceAll(t, `"`, ""))
		if cleaned == "" {
			continue
		}
		prefix := ""
		if and {
			prefix = "+"
		}
		parts = append(parts, prefix+`"`+cleaned+`"`)
	}
	return strings.Join(parts, " ")
}

// ContainsAnyFold 判断文本是否包含任一词（大小写不敏感）。
func ContainsAnyFold(text string, terms []string) bool {
	if text == "" || len(terms) == 0 {
		return false
	}
	lower := strings.ToLower(text)
	for _, t := range terms {
		if t == "" {
			continue
		}
		if strings.Contains(lower, strings.ToLower(t)) {
			return true
		}
	}
	return false
}

// LikePatterns 生成每个词的 LIKE 子串模式（已转义 % _ \）。
func LikePatterns(terms []string) []string {
	patterns := make([]string, 0, len(terms))
	for _, t := range terms {
		if t == "" {
			continue
		}
		patterns = append(patterns, "%"+EscapeLike(t)+"%")
	}
	return patterns
}

// EscapeLike 转义 LIKE 通配符。
func EscapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}
