package wiki

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/mozillazg/go-pinyin"

	"txing-ai/internal/domain"
)

// CreateManualDraft 手工创建知识页草稿（如「读者提问 → 知识页」），
// 与 ingest 产出走同一张草稿表，后续在知识库后台审核发布。
func (s *Service) CreateManualDraft(ctx context.Context, title, summary, content, pageType string) (*domain.WikiPage, error) {
	if s.kbID <= 0 {
		return nil, errors.New("知识库未指定")
	}
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" {
		return nil, errors.New("草稿标题不能为空")
	}
	if content == "" {
		return nil, errors.New("草稿内容不能为空")
	}
	title = truncateRunes(title, 200)
	summary = truncateRunes(strings.TrimSpace(summary), 300)

	base := slugifyWikiTitle(title)
	slug := base
	for i := 2; i <= 50; i++ {
		var count int64
		if err := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND slug = ?", s.kbID, slug).Count(&count).Error; err != nil {
			return nil, err
		}
		if count == 0 {
			break
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}

	page := &domain.WikiPage{
		KBID:     s.kbID,
		Slug:     slug,
		Title:    title,
		PageType: normalizePageType(pageType),
		Summary:  summary,
		Content:  content,
		Status:   domain.WikiPageStatusDraft,
		Version:  1,
	}
	if err := s.db.WithContext(ctx).Create(page).Error; err != nil {
		return nil, err
	}
	return page, nil
}

func truncateRunes(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}

// slugifyWikiTitle 生成 URL 友好 slug：汉字转拼音，其余字母数字保留，空格转连字符。
func slugifyWikiTitle(title string) string {
	args := pinyin.NewArgs()
	var b strings.Builder
	for _, r := range title {
		switch {
		case unicode.Is(unicode.Han, r):
			py := pinyin.Pinyin(string(r), args)
			if len(py) > 0 && len(py[0]) > 0 {
				b.WriteString(strings.ToLower(py[0][0]))
			}
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteByte('-')
		}
	}
	slug := strings.Trim(b.String(), "-")
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	slug = truncateRunes(slug, 80)
	if slug == "" {
		slug = fmt.Sprintf("qa-%d", time.Now().Unix())
	}
	return slug
}
