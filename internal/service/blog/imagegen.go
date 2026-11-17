package blog

import (
	"context"

	"txing-ai/internal/service/imagegen"
)

// 生图能力统一由 internal/service/imagegen 提供（与对话生图共用）：
// provider 解析、mock-image / image-openai 调用、字节类型探测与失败重试都在共享包内。
// 这里保留博客侧的类型别名与薄封装，避免改动 ai_image.go 的业务语义。
const (
	ImageChannelTypeMock   = imagegen.ChannelTypeMock
	ImageChannelTypeOpenAI = imagegen.ChannelTypeOpenAI

	// 博客配图尺寸：横版 / 方图
	imageSizeLandscape = "1536x864"
	imageSizeSquare    = "1024x1024"
)

var ErrImageModelNotConfigured = imagegen.ErrModelNotConfigured

type imageProvider = imagegen.Provider

// resolveImageProvider 选择可用的生图模型与渠道（优先级高者优先）
func (s *Service) resolveImageProvider(ctx context.Context) (*imageProvider, error) {
	return imagegen.ResolveProvider(ctx, s.db)
}

// GenerateImage 调用生图渠道；返回图片字节、content-type、扩展名
func (s *Service) GenerateImage(ctx context.Context, p *imageProvider, prompt, size string) ([]byte, string, string, error) {
	return imagegen.Generate(ctx, p, prompt, size)
}

// GenerateImageWithRetry 调用生图渠道并失败重试
func (s *Service) GenerateImageWithRetry(ctx context.Context, p *imageProvider, prompt, size string, attempts int) ([]byte, string, string, error) {
	return imagegen.GenerateWithRetry(ctx, p, prompt, size, attempts)
}
