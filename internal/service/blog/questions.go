package blog

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"txing-ai/internal/domain"
	"txing-ai/internal/vo"
)

// 读者提问聚合：把 blog_qa_logs 里语义相同（归一化后一致）的问题合并成一条，
// 供后台「读者高频提问 → 知识页草稿」使用。

const questionScanLimit = 1000

type questionBucket struct {
	display string
	answer  string
	count   int64
	last    time.Time
}

// normalizeQuestion 归一化问题文本：小写、压缩空白、去掉尾部标点。
func normalizeQuestion(text string) string {
	t := strings.ToLower(strings.TrimSpace(text))
	// 中文提问里空格有无不应影响聚合，统一去掉所有空白
	t = strings.Join(strings.Fields(t), "")
	t = strings.TrimRightFunc(t, func(r rune) bool {
		return strings.ContainsRune("?？!！。.,，;；:：", r) || r == ' '
	})
	return t
}

// cleanAnswer 把回答压成一行预览：去标题井号、加粗、换行与多余空格。
func cleanAnswer(md string) string {
	text := strings.NewReplacer("#", "", "*", "", "`", "", ">", "", "\n", " ").Replace(md)
	return strings.Join(strings.Fields(text), " ")
}

func truncateRunesBlog(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}

// ListQuestions 最近 N 天内的高频读者提问（按次数、再按时间倒序）。
func (s *Service) ListQuestions(ctx context.Context, days, limit int) ([]vo.BlogQuestionVO, error) {
	if days <= 0 || days > 365 {
		days = 90
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cutoff := time.Now().AddDate(0, 0, -days)

	var rows []domain.BlogQALog
	if err := s.db.WithContext(ctx).
		Select("question, answer_md, article_id, create_time").
		Where("status = ? AND create_time >= ? AND CHAR_LENGTH(question) >= 6", "completed", cutoff).
		Order("create_time DESC").
		Limit(questionScanLimit).
		Find(&rows).Error; err != nil {
		return nil, err
	}

	buckets := make(map[string]*questionBucket, len(rows))
	order := make([]string, 0, len(rows))
	for _, row := range rows {
		key := normalizeQuestion(row.Question)
		if key == "" {
			continue
		}
		bucket, ok := buckets[key]
		if !ok {
			bucket = &questionBucket{
				display: strings.TrimSpace(row.Question),
				answer:  row.AnswerMd,
				last:    row.CreateTime,
			}
			buckets[key] = bucket
			order = append(order, key)
		}
		bucket.count++
		if row.CreateTime.After(bucket.last) {
			bucket.last = row.CreateTime
			bucket.display = strings.TrimSpace(row.Question)
			bucket.answer = row.AnswerMd
		}
	}

	items := make([]vo.BlogQuestionVO, 0, len(buckets))
	for _, key := range order {
		bucket := buckets[key]
		items = append(items, vo.BlogQuestionVO{
			Question:     bucket.display,
			Count:        bucket.count,
			LastAskedAt:  bucket.last,
			SampleAnswer: truncateRunesBlog(cleanAnswer(bucket.answer), 200),
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].LastAskedAt.After(items[j].LastAskedAt)
	})
	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// QuestionDraft 根据一条读者提问生成知识页草稿的标题/摘要/正文。
func (s *Service) QuestionDraft(ctx context.Context, question string) (title, summary, content string, err error) {
	key := normalizeQuestion(question)
	if key == "" {
		return "", "", "", errors.New("问题不能为空")
	}

	var rows []domain.BlogQALog
	if err = s.db.WithContext(ctx).
		Select("question, answer_md, create_time").
		Where("status = ?", "completed").
		Order("create_time DESC").
		Limit(200).
		Find(&rows).Error; err != nil {
		return "", "", "", err
	}

	var rawQuestion, answer string
	for _, row := range rows {
		if normalizeQuestion(row.Question) == key {
			rawQuestion, answer = strings.TrimSpace(row.Question), row.AnswerMd
			break
		}
	}
	if answer == "" {
		return "", "", "", errors.New("没有找到该问题的回答记录")
	}

	title = draftTitle(rawQuestion)
	summary = truncateRunesBlog(cleanAnswer(answer), 140)
	content = "## 问题\n\n" + rawQuestion + "\n\n" +
		"## 已有回答（来自站内 AI，待核实与补充）\n\n" + strings.TrimSpace(answer) + "\n\n" +
		"## 待补充\n\n- 示例、截图或代码\n- 与相关文章、知识页互相引用\n"
	return title, summary, content, nil
}

// draftTitle 把问题变成知识页标题：去尾部语气词与标点，过长截断。
func draftTitle(question string) string {
	title := strings.TrimSpace(question)
	title = strings.TrimRight(title, "?？!！。.，,")
	for _, suffix := range []string{"吗", "呢", "吧"} {
		if strings.HasSuffix(title, suffix) {
			title = strings.TrimSuffix(title, suffix)
		}
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "读者提问"
	}
	return truncateRunesBlog(title, 80)
}
