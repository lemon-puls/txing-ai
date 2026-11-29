// Package imagegen 提供生图能力（provider 解析 / 渠道调用 / 比例尺寸映射）。
//
// 共享给博客 AI 配图与对话生图：优先使用后台标记为 capability=image 的模型，
// 渠道类型决定使用哪个适配器。目前支持：
//   - mock-image：本地生成占位 SVG（开发/未接真实模型时验证链路）
//   - image-openai：OpenAI 兼容的 /images/generations（火山方舟 Seedream、gpt-image-1 等）
package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"txing-ai/internal/domain"

	"gorm.io/gorm"
)

// 生图渠道类型
const (
	ChannelTypeMock   = "mock-image"
	ChannelTypeOpenAI = "image-openai"
)

// 支持的生图比例
const (
	Ratio1x1  = "1:1"
	Ratio4x3  = "4:3"
	Ratio3x4  = "3:4"
	Ratio16x9 = "16:9"
	Ratio9x16 = "9:16"
)

// 比例 → 服务端尺寸映射（非法比例回退 1:1）
var sizeByRatio = map[string]string{
	Ratio1x1:  "1024x1024",
	Ratio4x3:  "1152x864",
	Ratio3x4:  "864x1152",
	Ratio16x9: "1536x864",
	Ratio9x16: "864x1536",
}

// ErrModelNotConfigured 没有可用的生图模型/渠道
var ErrModelNotConfigured = errors.New("未配置可用的生图模型，请先在后台添加 capability=image 的模型并绑定渠道")

// Provider 选中的生图模型与渠道信息
type Provider struct {
	ChannelID   int64
	Channel     string
	ChannelType string
	Model       string
	Endpoint    string
	Secret      string
}

// NormalizeRatio 归一化生图比例；非法值回退 1:1
func NormalizeRatio(ratio string) string {
	ratio = strings.TrimSpace(ratio)
	if _, ok := sizeByRatio[ratio]; ok {
		return ratio
	}
	return Ratio1x1
}

// SizeForRatio 返回比例对应的服务端尺寸；非法比例按 1:1 处理
func SizeForRatio(ratio string) string {
	return sizeByRatio[NormalizeRatio(ratio)]
}

// ResolveProvider 选择可用的生图模型与渠道（模型默认优先，渠道优先级高者优先）
func ResolveProvider(ctx context.Context, db *gorm.DB) (*Provider, error) {
	return resolveProvider(ctx, db, "")
}

// ResolveProviderForModel 为指定模型名解析生图渠道；
// 模型必须存在且 capability=image，否则返回 ErrModelNotConfigured
func ResolveProviderForModel(ctx context.Context, db *gorm.DB, modelName string) (*Provider, error) {
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return nil, ErrModelNotConfigured
	}
	return resolveProvider(ctx, db, modelName)
}

func resolveProvider(ctx context.Context, db *gorm.DB, modelName string) (*Provider, error) {
	query := db.WithContext(ctx).Where("capability = ?", "image")
	if modelName != "" {
		query = query.Where("name = ?", modelName)
	}
	var models []domain.Model
	if err := query.Order("`default` DESC, id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, ErrModelNotConfigured
	}
	var channels []domain.Channel
	if err := db.WithContext(ctx).
		Where("status = ?", true).
		Order("priority DESC, id ASC").
		Find(&channels).Error; err != nil {
		return nil, err
	}
	for _, m := range models {
		for _, ch := range channels {
			if ch.Type != ChannelTypeMock && ch.Type != ChannelTypeOpenAI {
				continue
			}
			for _, name := range ch.Models {
				if name == m.Name {
					return &Provider{
						ChannelID:   ch.Id,
						Channel:     strings.TrimSpace(ch.Name),
						ChannelType: ch.Type,
						Model:       m.Name,
						Endpoint:    strings.TrimSpace(ch.Endpoint),
						Secret:      ch.GetRandomSecret(),
					}, nil
				}
			}
		}
	}
	return nil, ErrModelNotConfigured
}

// Generate 调用生图渠道一次；返回图片字节、content-type、扩展名
func Generate(ctx context.Context, p *Provider, prompt, size string) ([]byte, string, string, error) {
	if p == nil {
		return nil, "", "", ErrModelNotConfigured
	}
	switch p.ChannelType {
	case ChannelTypeMock:
		return MockImageSVG(prompt, size)
	case ChannelTypeOpenAI:
		return generateOpenAIImage(ctx, p, prompt, size)
	default:
		return nil, "", "", errors.New("不支持的生图渠道类型")
	}
}

// GenerateWithRetry 调用生图渠道并失败重试；attempts<=0 时默认 2 次
func GenerateWithRetry(ctx context.Context, p *Provider, prompt, size string, attempts int) ([]byte, string, string, error) {
	if attempts <= 0 {
		attempts = 2
	}
	var (
		data        []byte
		contentType string
		ext         string
		err         error
	)
	for attempt := 0; attempt < attempts; attempt++ {
		if cerr := ctx.Err(); cerr != nil {
			return nil, "", "", cerr
		}
		data, contentType, ext, err = Generate(ctx, p, prompt, size)
		if err == nil && len(data) > 0 {
			return data, contentType, ext, nil
		}
		if err == nil {
			err = errors.New("生图接口未返回图片")
		}
	}
	return nil, "", "", err
}

// MockImageSVG 生成占位 SVG（含提示词），用于开发/未接真实模型时验证链路
func MockImageSVG(prompt, size string) ([]byte, string, string, error) {
	width, height := parseSize(size)
	lines := wrapRunes(prompt, 34)
	texts := make([]string, 0, len(lines))
	for i, line := range lines {
		texts = append(texts, fmt.Sprintf(
			`<text x="%d" y="%d" font-family="PingFang SC, Microsoft YaHei, sans-serif" font-size="30" fill="#d7dee8">%s</text>`,
			width/10, height/2+40+i*44, html.EscapeString(line),
		))
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
  <defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0" stop-color="#1e3a5f"/><stop offset="1" stop-color="#0f172a"/>
  </linearGradient></defs>
  <rect width="100%%" height="100%%" fill="url(#g)"/>
  <text x="%d" y="%d" font-family="PingFang SC, Microsoft YaHei, sans-serif" font-size="26" fill="#93c5fd">AI 配图 · Mock</text>
  <text x="%d" y="%d" font-family="PingFang SC, Microsoft YaHei, sans-serif" font-size="22" fill="#64748b">%s</text>
  %s
</svg>`, width, height, width, height, width/10, height/6, width/10, height/6+40, html.EscapeString(size), strings.Join(texts, "\n"))
	return []byte(svg), "image/svg+xml", "svg", nil
}

// parseSize 解析 "1024x1024" 形式的尺寸，非法值回退 1024x1024
func parseSize(size string) (int, int) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(size)), "x")
	if len(parts) == 2 {
		width, werr := strconv.Atoi(strings.TrimSpace(parts[0]))
		height, herr := strconv.Atoi(strings.TrimSpace(parts[1]))
		if werr == nil && herr == nil && width > 0 && height > 0 {
			return width, height
		}
	}
	return 1024, 1024
}

func wrapRunes(text string, max int) []string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) == 0 {
		return []string{""}
	}
	lines := make([]string, 0, len(runes)/max+1)
	for len(runes) > max {
		lines = append(lines, string(runes[:max]))
		runes = runes[max:]
	}
	lines = append(lines, string(runes))
	return lines
}

// DetectImageMeta 按实际字节判断图片类型（方舟可能返回 JPEG，不能硬编码 png）
func DetectImageMeta(data []byte) (string, string) {
	switch http.DetectContentType(data) {
	case "image/jpeg":
		return "image/jpeg", "jpg"
	case "image/png":
		return "image/png", "png"
	case "image/webp":
		return "image/webp", "webp"
	case "image/gif":
		return "image/gif", "gif"
	default:
		return "image/png", "png"
	}
}

type openAIImageResponse struct {
	Data []struct {
		B64JSON string `json:"b64_json"`
		URL     string `json:"url"`
	} `json:"data"`
}

func generateOpenAIImage(ctx context.Context, p *Provider, prompt, size string) ([]byte, string, string, error) {
	if p.Endpoint == "" || p.Secret == "" {
		return nil, "", "", errors.New("生图渠道缺少 endpoint 或密钥")
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"model":           p.Model,
		"prompt":          prompt,
		"n":               1,
		"size":            size,
		"response_format": "b64_json",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.Secret)
	client := &http.Client{Timeout: 120 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 20<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, "", "", fmt.Errorf("生图接口返回 %d: %s", res.StatusCode, truncateRunes(string(body), 200))
	}
	var parsed openAIImageResponse
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Data) == 0 {
		return nil, "", "", errors.New("生图接口返回格式无法解析")
	}
	if parsed.Data[0].B64JSON != "" {
		data, err := base64.StdEncoding.DecodeString(parsed.Data[0].B64JSON)
		if err != nil {
			return nil, "", "", err
		}
		contentType, ext := DetectImageMeta(data)
		return data, contentType, ext, nil
	}
	if parsed.Data[0].URL != "" {
		r, err := client.Get(parsed.Data[0].URL)
		if err != nil {
			return nil, "", "", err
		}
		defer r.Body.Close()
		data, err := io.ReadAll(io.LimitReader(r.Body, 20<<20))
		if err != nil {
			return nil, "", "", err
		}
		contentType, ext := DetectImageMeta(data)
		return data, contentType, ext, nil
	}
	return nil, "", "", errors.New("生图接口未返回图片")
}

// truncateRunes 按 rune 截断，避免截断多字节字符
func truncateRunes(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}
