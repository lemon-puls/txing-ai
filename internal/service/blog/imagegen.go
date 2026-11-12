package blog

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
	"strings"
	"time"

	"txing-ai/internal/domain"
)

// 生图能力：优先使用后台标记为 capability=image 的模型，渠道类型决定用哪个适配器。
// 目前支持：
//   - mock-image：本地生成占位 SVG（开发/未接真实模型时验证链路）
//   - image-openai：OpenAI 兼容的 /images/generations（火山方舟 Seedream、gpt-image-1 等）
const (
	ImageChannelTypeMock   = "mock-image"
	ImageChannelTypeOpenAI = "image-openai"

	imageSizeLandscape = "1536x864"
	imageSizeSquare    = "1024x1024"
)

var ErrImageModelNotConfigured = errors.New("未配置可用的生图模型，请先在后台添加 capability=image 的模型并绑定渠道")

type imageProvider struct {
	ChannelID   int64
	Channel     string
	ChannelType string
	Model       string
	Endpoint    string
	Secret      string
}

// resolveImageProvider 选择可用的生图模型与渠道（优先级高者优先）
func (s *Service) resolveImageProvider(ctx context.Context) (*imageProvider, error) {
	var models []domain.Model
	if err := s.db.WithContext(ctx).
		Where("capability = ?", "image").
		Order("`default` DESC, id ASC").
		Find(&models).Error; err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, ErrImageModelNotConfigured
	}
	var channels []domain.Channel
	if err := s.db.WithContext(ctx).
		Where("status = ?", true).
		Order("priority DESC, id ASC").
		Find(&channels).Error; err != nil {
		return nil, err
	}
	for _, m := range models {
		for _, ch := range channels {
			if ch.Type != ImageChannelTypeMock && ch.Type != ImageChannelTypeOpenAI {
				continue
			}
			for _, name := range ch.Models {
				if name == m.Name {
					return &imageProvider{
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
	return nil, ErrImageModelNotConfigured
}

// GenerateImage 调用生图渠道；返回图片字节、content-type、扩展名
func (s *Service) GenerateImage(ctx context.Context, p *imageProvider, prompt, size string) ([]byte, string, string, error) {
	switch p.ChannelType {
	case ImageChannelTypeMock:
		return mockImageSVG(prompt, size)
	case ImageChannelTypeOpenAI:
		return s.generateOpenAIImage(ctx, p, prompt, size)
	default:
		return nil, "", "", errors.New("不支持的生图渠道类型")
	}
}

func mockImageSVG(prompt, size string) ([]byte, string, string, error) {
	width, height := 1536, 864
	if size == imageSizeSquare {
		width, height = 1024, 1024
	}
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

// detectImageMeta 按实际字节判断图片类型（方舟可能返回 JPEG，不能硬编码 png）
func detectImageMeta(data []byte) (string, string) {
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

func (s *Service) generateOpenAIImage(ctx context.Context, p *imageProvider, prompt, size string) ([]byte, string, string, error) {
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
		return nil, "", "", fmt.Errorf("生图接口返回 %d: %s", res.StatusCode, truncateRunesBlog(string(body), 200))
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
		contentType, ext := detectImageMeta(data)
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
		contentType, ext := detectImageMeta(data)
		return data, contentType, ext, nil
	}
	return nil, "", "", errors.New("生图接口未返回图片")
}
