package adapter

import (
	"context"
	"errors"
	"testing"

	adaptercommon "txing-ai/internal/adapter/common"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging"
	"txing-ai/internal/iface"

	"go.uber.org/zap"
)

func init() {
	// 单测环境未初始化日志，使用 nop logger 避免 log.Error/Warn 空指针
	logging.Logger = zap.NewNop()
}

type fakeChannel struct {
	channelType string
	retry       int
}

func (f *fakeChannel) GetId() int64                                                  { return 1 }
func (f *fakeChannel) GetType() string                                               { return f.channelType }
func (f *fakeChannel) GetRetry() int                                                 { return f.retry }
func (f *fakeChannel) GetRandomSecret() string                                       { return "secret" }
func (f *fakeChannel) GetEndpoint() string                                           { return "http://localhost" }
func (f *fakeChannel) GetMappingModel(model string, _ map[string]interface{}) string { return model }

type fakeRequester struct {
	attempts int
	onCall   func(attempt int, hook global.Hook) error
}

func (f *fakeRequester) StreamChat(_ context.Context, _ *adaptercommon.ChatConfig, hook global.Hook) error {
	f.attempts++
	return f.onCall(f.attempts, hook)
}

type fakeFactory struct {
	requester *fakeRequester
}

func (f *fakeFactory) CreateChatRequester(_ iface.ChannelConfig) (adaptercommon.ChatRequester, error) {
	return f.requester, nil
}

func withFakeFactory(t *testing.T, channelType string, requester *fakeRequester) {
	t.Helper()
	old, existed := chatRequesterFactories[channelType]
	chatRequesterFactories[channelType] = &fakeFactory{requester: requester}
	t.Cleanup(func() {
		if existed {
			chatRequesterFactories[channelType] = old
		} else {
			delete(chatRequesterFactories, channelType)
		}
	})
}

func TestNewChatRequestRetriesBeforeAnyOutput(t *testing.T) {
	const channelType = "test-retry-before-output"
	requester := &fakeRequester{}
	requester.onCall = func(attempt int, hook global.Hook) error {
		if attempt < 3 {
			return errors.New("temporary failure")
		}
		return hook(&global.Chunk{Content: "ok"})
	}
	withFakeFactory(t, channelType, requester)

	ch := &fakeChannel{channelType: channelType, retry: 2}
	var got string
	err := NewChatRequest(context.Background(), ch, &adaptercommon.ChatConfig{}, func(chunk *global.Chunk) error {
		got += chunk.Content
		return nil
	})
	if err != nil {
		t.Fatalf("expected success after retry, got %v", err)
	}
	if requester.attempts != 3 {
		t.Fatalf("attempts = %d, want 3", requester.attempts)
	}
	if got != "ok" {
		t.Fatalf("output = %q, want ok", got)
	}
}

func TestNewChatRequestDoesNotRetryAfterOutput(t *testing.T) {
	const channelType = "test-retry-after-output"
	requester := &fakeRequester{}
	requester.onCall = func(attempt int, hook global.Hook) error {
		// 先输出一段内容再失败：不允许重试，避免重复推送
		_ = hook(&global.Chunk{Content: "partial"})
		return errors.New("stream broken")
	}
	withFakeFactory(t, channelType, requester)

	ch := &fakeChannel{channelType: channelType, retry: 3}
	err := NewChatRequest(context.Background(), ch, &adaptercommon.ChatConfig{}, func(chunk *global.Chunk) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected error when stream breaks after output")
	}
	if requester.attempts != 1 {
		t.Fatalf("attempts = %d, want 1 (no retry after output)", requester.attempts)
	}
}

func TestNewChatRequestNoRetryWhenRetryZero(t *testing.T) {
	const channelType = "test-retry-zero"
	requester := &fakeRequester{}
	requester.onCall = func(attempt int, hook global.Hook) error {
		return errors.New("fail")
	}
	withFakeFactory(t, channelType, requester)

	ch := &fakeChannel{channelType: channelType, retry: 0}
	if err := NewChatRequest(context.Background(), ch, &adaptercommon.ChatConfig{}, nil); err == nil {
		t.Fatal("expected error")
	}
	if requester.attempts != 1 {
		t.Fatalf("attempts = %d, want 1", requester.attempts)
	}
}
