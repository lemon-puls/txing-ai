package chat

import (
	"context"
	"strings"
	"testing"
	"time"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/service/imagegen"
	"txing-ai/internal/utils"
)

// 生图任务：先回 generating，完成后终态带 images + completed，且空正文不替换为默认文案
func TestImageSessionEmitsGeneratingAndCompleted(t *testing.T) {
	m := &StreamManager{sessions: make(map[int64]*StreamSession)}
	conv := &domain.Conversation{BaseModel: domain.BaseModel{Id: 9}, UserID: 1}
	release := make(chan struct{})

	s := m.StartWithProducer(nil, conv, true, func(ctx context.Context, emit func(streamEvent) error) error {
		if err := emit(streamEvent{ImageStatus: global.ImageStatusGenerating}); err != nil {
			return err
		}
		<-release
		return emit(streamEvent{
			ImageStatus: global.ImageStatusCompleted,
			Images:      []global.GeneratedImage{{Key: "chat/images/1/9/a.png", URL: "https://signed"}},
		})
	})

	fs := &fakeSender{}
	if err := s.Attach(fs); err != nil {
		t.Fatalf("attach failed: %v", err)
	}
	close(release)
	<-s.Done()

	if !waitUntil(time.Second, func() bool {
		msgs := fs.messages()
		return len(msgs) > 0 && msgs[len(msgs)-1].End
	}) {
		t.Fatal("no end frame received")
	}

	msgs := fs.messages()
	var sawGenerating bool
	for _, msg := range msgs {
		if msg.ImageStatus == global.ImageStatusGenerating {
			sawGenerating = true
		}
	}
	if !sawGenerating {
		t.Fatalf("generating status not sent: %+v", msgs)
	}

	last := msgs[len(msgs)-1]
	if last.ImageStatus != global.ImageStatusCompleted {
		t.Fatalf("expected completed, got %q", last.ImageStatus)
	}
	if len(last.Images) != 1 || last.Images[0].Key != "chat/images/1/9/a.png" {
		t.Fatalf("images missing from end frame: %+v", last.Images)
	}
	if last.Content != "" {
		t.Fatalf("successful image should not be replaced by default text, got %q", last.Content)
	}
}

// 用户停止生成：终态 imageStatus=failed + "已停止生成"
func TestImageSessionStopMarksFailed(t *testing.T) {
	m := &StreamManager{sessions: make(map[int64]*StreamSession)}
	conv := &domain.Conversation{BaseModel: domain.BaseModel{Id: 10}, UserID: 1}

	s := m.StartWithProducer(nil, conv, true, func(ctx context.Context, emit func(streamEvent) error) error {
		if err := emit(streamEvent{ImageStatus: global.ImageStatusGenerating}); err != nil {
			return err
		}
		<-ctx.Done()
		return ctx.Err()
	})

	fs := &fakeSender{}
	if err := s.Attach(fs); err != nil {
		t.Fatalf("attach failed: %v", err)
	}
	if !waitUntil(time.Second, func() bool {
		for _, msg := range fs.messages() {
			if msg.ImageStatus == global.ImageStatusGenerating {
				return true
			}
		}
		return false
	}) {
		t.Fatal("generating status not observed before stop")
	}

	m.Cancel(conv.Id)
	<-s.Done()

	if !waitUntil(time.Second, func() bool {
		msgs := fs.messages()
		return len(msgs) > 0 && msgs[len(msgs)-1].End
	}) {
		t.Fatal("no end frame received")
	}
	last := fs.messages()[len(fs.messages())-1]
	if last.ImageStatus != global.ImageStatusFailed || last.Content != imageStoppedMessage {
		t.Fatalf("unexpected stop frame: %+v", last)
	}
}

// regenerate 未带内容时从历史回退提示词与比例
func TestResolveImagePromptRegenerateFallback(t *testing.T) {
	conv := &domain.Conversation{FormattedMessage: []global.Message{
		{Role: global.User, Content: "赛博朋克城市夜景"},
		{Role: global.Assistant, GeneratedImages: []global.GeneratedImage{{
			Key: "k", Ratio: imagegen.Ratio16x9, Size: "1536x864",
		}}},
	}}
	prompt, ratio := resolveImagePrompt(conv, &dto.WsMessageRequest{Regenerate: true})
	if prompt != "赛博朋克城市夜景" || ratio != "16:9" {
		t.Fatalf("unexpected fallback: prompt=%q ratio=%q", prompt, ratio)
	}

	prompt, ratio = resolveImagePrompt(conv, &dto.WsMessageRequest{Content: "海边日落", ImageRatio: "4:3"})
	if prompt != "海边日落" || ratio != "4:3" {
		t.Fatalf("explicit values should win: prompt=%q ratio=%q", prompt, ratio)
	}
}

func TestTruncateImagePrompt(t *testing.T) {
	long := strings.Repeat("图", imagePromptMaxRunes+50)
	got := truncateImagePrompt(long)
	if len([]rune(got)) != imagePromptMaxRunes {
		t.Fatalf("expected %d runes, got %d", imagePromptMaxRunes, len([]rune(got)))
	}
	if truncateImagePrompt("  海边日落  ") != "海边日落" {
		t.Fatalf("trim failed")
	}
}

// 有图片时缓冲区不算空，避免 GetOrDefault 覆盖成功结果
func TestChatRespBufferWithImagesIsNotEmpty(t *testing.T) {
	b := utils.NewChatRespBuffer()
	b.WriteImages(global.ImageStatusCompleted, []global.GeneratedImage{{Key: "k"}})
	if b.IsEmpty() {
		t.Fatal("buffer with images should not be empty")
	}
	if content, _ := b.GetOrDefault("default"); content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
}
