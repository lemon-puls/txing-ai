package blog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/vo"
)

// AI 配图：文本模型出计划（示意图走 Mermaid，插画走生图模型）。

const (
	imageDailyLimit      = 20
	imageMaxIllustration = 6
)

var (
	ErrImageQuotaExceeded = errors.New("今日 AI 配图额度已用完")
	ErrImageArticleEmpty  = errors.New("文章不存在")
)

var imageHeadingRe = regexp.MustCompile(`^(#{1,3})\s+(.+?)\s*#*\s*$`)
var imageMarkdownRe = regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)

type mdSection struct {
	Heading        string
	Body           string
	HasImage       bool
	HasMermaid     bool
	FirstParagraph string
}

// parseMarkdownSections 按 1–3 级标题切分正文，忽略代码围栏内的假标题。
func parseMarkdownSections(content string) []mdSection {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	sections := make([]mdSection, 0)
	current := mdSection{Heading: ""}
	var body strings.Builder
	inFence := false
	fenceLang := ""

	flush := func() {
		current.Body = body.String()
		body.Reset()
		sections = append(sections, current)
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			if !inFence {
				inFence = true
				fenceLang = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
				if fenceLang == "mermaid" {
					current.HasMermaid = true
				}
				body.WriteString(line + "\n")
				continue
			}
			inFence = false
			body.WriteString(line + "\n")
			continue
		}
		if !inFence {
			if m := imageHeadingRe.FindStringSubmatch(line); m != nil {
				flush()
				current = mdSection{Heading: strings.TrimSpace(m[2])}
				continue
			}
			if imageMarkdownRe.MatchString(line) {
				current.HasImage = true
			}
		}
		body.WriteString(line + "\n")
	}
	flush()

	for i := range sections {
		sections[i].FirstParagraph = firstParagraph(sections[i].Body)
	}
	return sections
}

// firstParagraph 取小节正文第一段（跳过围栏代码、图片行与空行）。
func firstParagraph(body string) string {
	var paragraph []string
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence || imageMarkdownRe.MatchString(trimmed) {
			continue
		}
		if trimmed == "" {
			if len(paragraph) > 0 {
				break
			}
			continue
		}
		paragraph = append(paragraph, trimmed)
	}
	return truncateRunes(strings.Join(paragraph, " "), 300)
}

// PlanAIImages 生成配图计划。OnlySection 非空时只针对该小节出一条；
// Selection 非空时为选中的任意内容出一条（优先级更高）。
func (s *Service) PlanAIImages(ctx context.Context, req *dto.BlogImagePlanReq) (*vo.BlogAIPlanVO, error) {
	sections := parseMarkdownSections(req.ContentMd)
	style := normalizeImageStyle(req.Style)
	if selection := strings.TrimSpace(req.Selection); selection != "" {
		return s.planSelectionImage(ctx, req, sections, selection, style)
	}

	candidates := make([]mdSection, 0, len(sections))
	for _, section := range sections {
		if section.Heading == "" {
			continue
		}
		if req.OnlySection != "" {
			if section.Heading == req.OnlySection {
				candidates = append(candidates, section)
			}
			continue
		}
		// 已有图片/Mermaid 的小节默认跳过，避免同一处堆图
		if section.HasImage || section.HasMermaid {
			continue
		}
		candidates = append(candidates, section)
	}
	if len(candidates) == 0 {
		return &vo.BlogAIPlanVO{Items: []vo.BlogAIPlanItemVO{}, Skipped: skippedSections(sections), Style: style}, nil
	}

	var list strings.Builder
	for _, section := range candidates {
		list.WriteString("- 小节：")
		list.WriteString(section.Heading)
		list.WriteString("\n  首段：")
		list.WriteString(section.FirstParagraph)
		list.WriteString("\n")
	}

	system := `你是技术博客的配图编辑。请根据文章小节，决定哪些位置值得配图，并输出严格 JSON。
要求：
1. 只输出 JSON，不要代码围栏或解释；结构：{"items":[{"sectionHeading":"必须与给定小节名完全一致","kind":"illustration 或 diagram","intent":"一句画面意图","prompt":"给生图模型的中文提示词","mermaid":"kind=diagram 时的 Mermaid 源码，其余为空","alt":"图片替代文字","anchorQuote":"该小节正文里一段原文的前 40 字，图片插在它后面"}]}
2. 示意图（架构/流程/时序/对比）一律用 diagram + Mermaid（flowchart TD / sequenceDiagram / classDiagram），标签用中文，节点数不超过 12；
3. 概念/氛围类用 illustration，prompt 具体描述主体、构图、配色，风格：` + style + `；插画尽量不依赖图内文字；
4. illustration 最多 ` + fmt.Sprint(imageMaxIllustration) + ` 条；diagram 每个小节最多 1 条；
5. 禁止真实人物肖像、品牌 logo、政治/暴力/色情内容；
6. 没有合适位置时输出 {"items":[]}。`
	input := "文章标题：" + strings.TrimSpace(req.Title) + "\n\n候选小节：\n" + list.String()

	out, err := s.runLLM(ctx, system, input, 3000)
	if err != nil {
		return nil, err
	}
	items, parseErr := parsePlanJSON(out)
	if parseErr != nil {
		// JSON 非法时重试一次
		out, err = s.runLLM(ctx, system, input, 3000)
		if err != nil {
			return nil, err
		}
		items, parseErr = parsePlanJSON(out)
		if parseErr != nil {
			return nil, errors.New("配图计划解析失败，请重试")
		}
	}

	result := make([]vo.BlogAIPlanItemVO, 0, len(items))
	seen := make(map[string]bool)
	illustrations := 0
	for _, item := range items {
		section := findSection(candidates, item.SectionHeading)
		if section == nil || seen[section.Heading] {
			continue
		}
		kind := strings.TrimSpace(item.Kind)
		if kind != "diagram" && kind != "illustration" {
			continue
		}
		if kind == "illustration" {
			if illustrations >= imageMaxIllustration || strings.TrimSpace(item.Prompt) == "" {
				continue
			}
			illustrations++
		} else if strings.TrimSpace(item.Mermaid) == "" {
			continue
		}
		seen[section.Heading] = true
		anchor, fallback := resolveAnchor(*section, item.AnchorQuote)
		alt := strings.TrimSpace(item.Alt)
		if alt == "" {
			alt = truncateRunes(strings.TrimSpace(item.Intent), 120)
		}
		result = append(result, vo.BlogAIPlanItemVO{
			SectionHeading: section.Heading,
			Kind:           kind,
			Intent:         truncateRunes(strings.TrimSpace(item.Intent), 300),
			Prompt:         truncateRunes(strings.TrimSpace(item.Prompt), 4000),
			Mermaid:        strings.TrimSpace(item.Mermaid),
			Alt:            truncateRunes(alt, 300),
			AnchorQuote:    anchor,
			AnchorFallback: fallback,
		})
	}
	return &vo.BlogAIPlanVO{Items: result, Skipped: skippedSections(sections), Style: style}, nil
}

// selectionAnchorQuote 取选区末尾段落的前 80 字作为锚点。
// 锚点必须落在「选区结尾所在段落」内，前端据此把图插到该段落之后。
func selectionAnchorQuote(selection string) string {
	trimmed := strings.TrimSpace(selection)
	if trimmed == "" {
		return ""
	}
	paragraph := trimmed
	if idx := strings.LastIndex(trimmed, "\n\n"); idx >= 0 {
		if tail := strings.TrimSpace(trimmed[idx+2:]); tail != "" {
			paragraph = tail
		}
	}
	return truncateRunes(strings.TrimSpace(paragraph), 80)
}

// findSectionBySelection 用锚点找回选区所在小节（含无标题引言）
func findSectionBySelection(sections []mdSection, selection, anchor string) *mdSection {
	for i := range sections {
		if anchor != "" && strings.Contains(sections[i].Body, anchor) {
			return &sections[i]
		}
	}
	for i := range sections {
		if selection != "" && strings.Contains(sections[i].Body, selection) {
			return &sections[i]
		}
	}
	return nil
}

// planSelectionImage 为编辑器里选中的任意内容生成 1 条配图计划
func (s *Service) planSelectionImage(ctx context.Context, req *dto.BlogImagePlanReq, sections []mdSection, selection, style string) (*vo.BlogAIPlanVO, error) {
	anchor := selectionAnchorQuote(selection)
	content := strings.ReplaceAll(req.ContentMd, "\r\n", "\n")
	if anchor == "" || !strings.Contains(content, anchor) {
		return nil, errors.New("选中内容已变化，请重新选择后再试")
	}

	heading := ""
	contextBody := content
	if section := findSectionBySelection(sections, selection, anchor); section != nil {
		heading = section.Heading
		contextBody = section.Body
	}

	system := `你是技术博客的配图编辑。用户选中了文章中的一段内容，请只为这段内容配 1 张图，输出严格 JSON。
要求：
1. 只输出 JSON，不要代码围栏或解释；结构：{"items":[{"kind":"illustration 或 diagram","intent":"一句画面意图","prompt":"给生图模型的中文提示词","mermaid":"kind=diagram 时的 Mermaid 源码，其余为空","alt":"图片替代文字"}]}，items 必须恰好 1 条；
2. 选中内容涉及流程/架构/关系/对比/时序时用 diagram + Mermaid（flowchart TD / sequenceDiagram / classDiagram），标签用中文，节点数不超过 12；
3. 概念/氛围/隐喻类用 illustration，prompt 具体描述主体、构图、配色，风格：` + style + `；插画尽量不依赖图内文字；
4. 禁止真实人物肖像、品牌 logo、政治/暴力/色情内容。`

	var input strings.Builder
	input.WriteString("文章标题：" + strings.TrimSpace(req.Title) + "\n")
	if heading != "" {
		input.WriteString("所在小节：" + heading + "\n")
	}
	input.WriteString("小节上下文（截断）：" + truncateRunes(strings.TrimSpace(contextBody), 1200) + "\n")
	input.WriteString("选中内容：\n" + truncateRunes(selection, 1500))

	pickValid := func(items []planJSONItem) *planJSONItem {
		for i := range items {
			kind := strings.TrimSpace(items[i].Kind)
			if kind == "illustration" && strings.TrimSpace(items[i].Prompt) != "" {
				return &items[i]
			}
			if kind == "diagram" && strings.TrimSpace(items[i].Mermaid) != "" {
				return &items[i]
			}
		}
		return nil
	}

	var item *planJSONItem
	for attempt := 0; attempt < 2; attempt++ {
		out, err := s.runLLM(ctx, system, input.String(), 2000)
		if err != nil {
			return nil, err
		}
		items, parseErr := parsePlanJSON(out)
		if parseErr != nil {
			continue
		}
		if item = pickValid(items); item != nil {
			break
		}
	}
	if item == nil {
		return nil, errors.New("没有为选中内容生成配图，请重试")
	}

	kind := strings.TrimSpace(item.Kind)
	alt := strings.TrimSpace(item.Alt)
	if alt == "" {
		alt = truncateRunes(strings.TrimSpace(item.Intent), 120)
	}
	planned := vo.BlogAIPlanItemVO{
		SectionHeading: heading,
		Scope:          "selection",
		Kind:           kind,
		Intent:         truncateRunes(strings.TrimSpace(item.Intent), 300),
		Prompt:         truncateRunes(strings.TrimSpace(item.Prompt), 4000),
		Mermaid:        strings.TrimSpace(item.Mermaid),
		Alt:            truncateRunes(alt, 300),
		AnchorQuote:    anchor,
	}
	return &vo.BlogAIPlanVO{Items: []vo.BlogAIPlanItemVO{planned}, Skipped: []string{}, Style: style}, nil
}

type planJSONItem struct {
	SectionHeading string `json:"sectionHeading"`
	Kind           string `json:"kind"`
	Intent         string `json:"intent"`
	Prompt         string `json:"prompt"`
	Mermaid        string `json:"mermaid"`
	Alt            string `json:"alt"`
	AnchorQuote    string `json:"anchorQuote"`
}

func parsePlanJSON(raw string) ([]planJSONItem, error) {
	text := strings.TrimSpace(raw)
	if strings.HasPrefix(text, "```") {
		if idx := strings.Index(text, "\n"); idx >= 0 {
			text = text[idx+1:]
		}
		text = strings.TrimSuffix(strings.TrimSpace(text), "```")
	}
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, errors.New("no json")
	}
	var payload struct {
		Items []planJSONItem `json:"items"`
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &payload); err != nil {
		return nil, err
	}
	return payload.Items, nil
}

func findSection(sections []mdSection, heading string) *mdSection {
	heading = strings.TrimSpace(heading)
	for i := range sections {
		if sections[i].Heading == heading {
			return &sections[i]
		}
	}
	return nil
}

// resolveAnchor 用引文定位段落；定位不到回退首段并标记
func resolveAnchor(section mdSection, quote string) (string, bool) {
	quote = strings.TrimSpace(quote)
	if quote != "" && strings.Contains(section.Body, quote) {
		return truncateRunes(quote, 80), false
	}
	if section.FirstParagraph != "" {
		return truncateRunes(section.FirstParagraph, 80), true
	}
	return "", true
}

func skippedSections(sections []mdSection) []string {
	skipped := make([]string, 0)
	for _, section := range sections {
		if section.Heading != "" && (section.HasImage || section.HasMermaid) {
			skipped = append(skipped, section.Heading)
		}
	}
	return skipped
}

func normalizeImageStyle(style string) string {
	style = strings.TrimSpace(style)
	if style == "" {
		return "科技扁平插画，蓝灰主色，简洁留白"
	}
	if utf8.RuneCountInString(style) > 120 {
		return string([]rune(style)[:120])
	}
	return style
}

// GenerateAIImage 生成一张配图或一张示意图并落库
func (s *Service) GenerateAIImage(ctx context.Context, userID int64, isAdmin bool, req *dto.BlogImageGenerateReq) (*vo.BlogAIImageVO, error) {
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, req.ArticleId).Error; err != nil {
		return nil, ErrImageArticleEmpty
	}

	if req.Kind == "diagram" {
		source := strings.TrimSpace(req.MermaidSource)
		if source == "" {
			return nil, errors.New("示意图缺少 Mermaid 源码")
		}
		record := domain.BlogAIImage{
			ArticleId:     req.ArticleId,
			SectionAnchor: truncateRunes(req.SectionAnchor, 255),
			Kind:          "diagram",
			Intent:        truncateRunes(req.Intent, 500),
			MermaidSource: source,
			Alt:           truncateRunes(req.Alt, 500),
			Status:        "completed",
			CreatedBy:     userID,
		}
		if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
			return nil, err
		}
		return &vo.BlogAIImageVO{
			Id: record.Id, ArticleId: record.ArticleId, Kind: "diagram",
			MermaidSource: source, Alt: record.Alt, SectionAnchor: record.SectionAnchor,
			Intent: record.Intent, CreatedAt: record.CreateTime,
		}, nil
	}

	if req.Kind != "illustration" {
		return nil, errors.New("不支持的配图类型")
	}
	if s.cos == nil {
		return nil, errors.New("对象存储未配置，无法保存配图")
	}
	if !isAdmin {
		used, err := s.imageUsedToday(ctx, userID)
		if err != nil {
			return nil, err
		}
		if used >= imageDailyLimit {
			return nil, ErrImageQuotaExceeded
		}
	}
	provider, err := s.resolveImageProvider(ctx)
	if err != nil {
		return nil, err
	}
	size := imageSizeLandscape
	if req.Size == imageSizeSquare {
		size = imageSizeSquare
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, errors.New("缺少提示词")
	}
	if style := normalizeImageStyle(req.Style); style != "" {
		prompt = prompt + "。风格：" + style
	}

	var data []byte
	var contentType, ext string
	for attempt := 0; attempt < 2; attempt++ {
		data, contentType, ext, err = s.GenerateImage(ctx, provider, prompt, size)
		if err == nil && len(data) > 0 {
			break
		}
	}
	if err != nil || len(data) == 0 {
		return nil, fmt.Errorf("生图失败：%v", err)
	}

	key := fmt.Sprintf("blog/ai/%d/%d-%06d.%s", req.ArticleId, time.Now().UnixMilli(), rand.Intn(1000000), ext)
	if err := s.cos.PutObject(ctx, key, data, contentType); err != nil {
		return nil, err
	}
	url, err := s.cos.GenerateDownloadPresignedURL(key)
	if err != nil {
		return nil, err
	}

	record := domain.BlogAIImage{
		ArticleId:     req.ArticleId,
		SectionAnchor: truncateRunes(req.SectionAnchor, 255),
		Kind:          "illustration",
		Intent:        truncateRunes(req.Intent, 500),
		Prompt:        prompt,
		Alt:           truncateRunes(req.Alt, 500),
		Model:         provider.Model,
		ChannelId:     provider.ChannelID,
		Size:          size,
		CosKey:        key,
		Status:        "completed",
		CreatedBy:     userID,
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return nil, err
	}
	return &vo.BlogAIImageVO{
		Id: record.Id, ArticleId: record.ArticleId, Kind: "illustration",
		Url: url, Alt: record.Alt, SectionAnchor: record.SectionAnchor,
		Intent: record.Intent, Prompt: prompt, Model: provider.Model, Size: size,
		CreatedAt: record.CreateTime,
	}, nil
}

func (s *Service) imageUsedToday(ctx context.Context, userID int64) (int64, error) {
	start := time.Now().Truncate(24 * time.Hour)
	var used int64
	err := s.db.WithContext(ctx).Model(&domain.BlogAIImage{}).
		Where("created_by = ? AND kind = ? AND status = ? AND create_time >= ?", userID, "illustration", "completed", start).
		Count(&used).Error
	return used, err
}

// ImageQuota 返回今日生图额度与生图模型是否可用
func (s *Service) ImageQuota(ctx context.Context, userID int64, isAdmin bool) (*vo.BlogAIQuotaVO, error) {
	_, configuredErr := s.resolveImageProvider(ctx)
	result := &vo.BlogAIQuotaVO{Limit: imageDailyLimit, Configured: configuredErr == nil}
	if isAdmin {
		result.Unlimited = true
		return result, nil
	}
	used, err := s.imageUsedToday(ctx, userID)
	if err != nil {
		return nil, err
	}
	result.Used = used
	return result, nil
}

// RegenerateAIImage 按记录原参数重新生成
func (s *Service) RegenerateAIImage(ctx context.Context, userID int64, isAdmin bool, id int64) (*vo.BlogAIImageVO, error) {
	var record domain.BlogAIImage
	if err := s.db.WithContext(ctx).First(&record, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return s.GenerateAIImage(ctx, userID, isAdmin, &dto.BlogImageGenerateReq{
		ArticleId:     record.ArticleId,
		Kind:          record.Kind,
		SectionAnchor: record.SectionAnchor,
		Intent:        record.Intent,
		Prompt:        record.Prompt,
		MermaidSource: record.MermaidSource,
		Alt:           record.Alt,
		Size:          record.Size,
	})
}

// ListAIImages 文章生成记录
func (s *Service) ListAIImages(ctx context.Context, articleID int64, limit int) ([]vo.BlogAIImageVO, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var records []domain.BlogAIImage
	if err := s.db.WithContext(ctx).
		Where("article_id = ?", articleID).
		Order("id DESC").Limit(limit).
		Find(&records).Error; err != nil {
		return nil, err
	}
	out := make([]vo.BlogAIImageVO, 0, len(records))
	for _, record := range records {
		item := vo.BlogAIImageVO{
			Id: record.Id, ArticleId: record.ArticleId, Kind: record.Kind,
			MermaidSource: record.MermaidSource, Alt: record.Alt,
			SectionAnchor: record.SectionAnchor, Intent: record.Intent,
			Prompt: record.Prompt, Model: record.Model, Size: record.Size,
			CreatedAt: record.CreateTime,
		}
		if record.CosKey != "" && s.cos != nil {
			if url, err := s.cos.GenerateDownloadPresignedURL(record.CosKey); err == nil {
				item.Url = url
			}
		}
		out = append(out, item)
	}
	return out, nil
}
