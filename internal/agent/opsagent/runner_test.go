package opsagent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"txing-ai/internal/domain"
)

type fakeInvokableTool struct {
	name string
	fn   func(ctx context.Context, args string) (string, error)
}

func (f *fakeInvokableTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: f.name}, nil
}

func (f *fakeInvokableTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	return f.fn(ctx, argumentsInJSON)
}

func TestRunLoopSuspendsImmediatelyWithoutNextLLM(t *testing.T) {
	ctx := context.Background()
	callCount := 0
	chat := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		callCount++
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{ID: "call-write", Type: "function", Function: schema.FunctionCall{Name: "blog_publish_ingest", Arguments: `{"articleIds":[1]}`}},
				{ID: "call-read", Type: "function", Function: schema.FunctionCall{Name: "blog_list_articles", Arguments: `{}`}},
			},
		}, nil
	}
	pendingJSON := `{"status":"pending_interaction","message":"等待确认","interaction":{"id":42,"kind":"confirmation","title":"发布并汇入","status":"pending"}}`
	tools := map[string]tool.InvokableTool{
		"blog_publish_ingest": &fakeInvokableTool{name: "blog_publish_ingest", fn: func(ctx context.Context, args string) (string, error) {
			return pendingJSON, nil
		}},
		"blog_list_articles": &fakeInvokableTool{name: "blog_list_articles", fn: func(ctx context.Context, args string) (string, error) {
			t.Fatal("同批其他工具不应在挂起前被执行")
			return "", nil
		}},
	}
	cfg := &Config{
		NodeID:            "test",
		NodeLabel:         "test",
		MaxToolRounds:     5,
		IsInteractionTool: func(name string) bool { return name == "blog_publish_ingest" },
	}
	out, err := runLoop(ctx, cfg, chat, tools, []*schema.Message{schema.UserMessage("发布文章")}, 0)
	if err != nil {
		t.Fatalf("runLoop error: %v", err)
	}
	if out.Status != StatusSuspended {
		t.Fatalf("status = %q, want suspended", out.Status)
	}
	if out.PendingInteraction == nil || out.PendingInteraction.Id != 42 || out.PendingToolCallID != "call-write" {
		t.Fatalf("unexpected pending outcome: %+v", out)
	}
	if callCount != 1 {
		t.Fatalf("model called %d times, want exactly 1 (no LLM call after suspend)", callCount)
	}
	// checkpoint: 初始 user + assistant(tool_calls)，尚无 tool message
	if len(out.Messages) != 2 {
		t.Fatalf("checkpoint messages = %d, want 2", len(out.Messages))
	}
	if out.Messages[1].Role != schema.Assistant || len(out.Messages[1].ToolCalls) != 2 {
		t.Fatalf("assistant checkpoint message invalid: %+v", out.Messages[1])
	}
}

func TestAppendResumeToolMessagesAndResume(t *testing.T) {
	ctx := context.Background()
	checkpoint := []*schema.Message{
		schema.UserMessage("发布文章"),
		{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{ID: "call-write", Type: "function", Function: schema.FunctionCall{Name: "blog_publish_ingest", Arguments: `{}`}},
				{ID: "call-other", Type: "function", Function: schema.FunctionCall{Name: "blog_list_articles", Arguments: `{}`}},
			},
		},
	}
	interaction := &domain.OpsAgentInteraction{
		Kind:   domain.OpsInteractionKindConfirmation,
		Status: domain.OpsInteractionStatusExecuted,
		Result: "✅ 执行完成：已发布 10 篇",
	}
	resumed, err := AppendResumeToolMessages(checkpoint, interaction, "call-write")
	if err != nil {
		t.Fatalf("AppendResumeToolMessages: %v", err)
	}
	if len(resumed) != 4 {
		t.Fatalf("resumed messages = %d, want 4", len(resumed))
	}
	if resumed[2].Role != schema.Tool || resumed[2].ToolCallID != "call-write" || !strings.Contains(resumed[2].Content, "已发布 10 篇") {
		t.Fatalf("pending tool result wrong: %+v", resumed[2])
	}
	if resumed[3].ToolCallID != "call-other" || !strings.Contains(resumed[3].Content, "被跳过") {
		t.Fatalf("skipped tool result wrong: %+v", resumed[3])
	}

	called := 0
	chat := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		called++
		if len(msgs) != 4 || msgs[len(msgs)-1].Role != schema.Tool {
			t.Fatalf("resume did not feed tool result messages")
		}
		return schema.AssistantMessage("已全部完成，共发布 10 篇。", nil), nil
	}
	cfg := &Config{NodeID: "test", NodeLabel: "test", MaxToolRounds: 5, IsInteractionTool: func(string) bool { return false }}
	out, err := runLoop(ctx, cfg, chat, map[string]tool.InvokableTool{}, resumed, 1)
	if err != nil {
		t.Fatalf("resume runLoop: %v", err)
	}
	if out.Status != StatusCompleted || called != 1 || !strings.Contains(out.Result, "10 篇") {
		t.Fatalf("unexpected resume outcome: %+v", out)
	}
}

func TestRunLoopExecutesReadToolsAndContinues(t *testing.T) {
	ctx := context.Background()
	call := 0
	chat := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		call++
		if call == 1 {
			return &schema.Message{
				Role: schema.Assistant,
				ToolCalls: []schema.ToolCall{
					{ID: "r1", Type: "function", Function: schema.FunctionCall{Name: "blog_list_articles", Arguments: `{}`}},
				},
			}, nil
		}
		// 第二次调用应看到工具结果
		if len(msgs) < 3 || msgs[2].Role != schema.Tool || msgs[2].ToolCallID != "r1" {
			t.Fatalf("tool result not fed back: %+v", msgs)
		}
		return schema.AssistantMessage("查询完成", nil), nil
	}
	tools := map[string]tool.InvokableTool{
		"blog_list_articles": &fakeInvokableTool{name: "blog_list_articles", fn: func(ctx context.Context, args string) (string, error) {
			return `{"total":1}`, nil
		}},
	}
	cfg := &Config{NodeID: "test", NodeLabel: "test", MaxToolRounds: 5, IsInteractionTool: func(string) bool { return false }}
	out, err := runLoop(ctx, cfg, chat, tools, []*schema.Message{schema.UserMessage("查询")}, 0)
	if err != nil {
		t.Fatalf("runLoop: %v", err)
	}
	if out.Status != StatusCompleted || call != 2 || out.Result != "查询完成" {
		t.Fatalf("unexpected outcome: %+v call=%d", out, call)
	}
}

func TestCheckpointMarshalRoundTrip(t *testing.T) {
	msgs := []*schema.Message{
		schema.UserMessage("hello"),
		{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{ID: "tc1", Type: "function", Function: schema.FunctionCall{Name: "x", Arguments: `{"a":1}`}},
			},
		},
		{Role: schema.Tool, ToolCallID: "tc1", ToolName: "x", Content: "ok"},
	}
	raw, err := MarshalMessages(msgs)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got, err := UnmarshalMessages(raw)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got) != 3 || got[1].ToolCalls[0].ID != "tc1" || got[2].ToolCallID != "tc1" || got[2].Content != "ok" {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestResumeToolResult(t *testing.T) {
	cases := []struct {
		name string
		in   *domain.OpsAgentInteraction
		want string
	}{
		{"answered", &domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "健康巡检"}, "健康巡检"},
		{"executed", &domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusExecuted, Result: "✅ done"}, "✅ done"},
		{"failed", &domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusFailed, Error: "boom"}, "执行失败：boom"},
		{"cancelled", &domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusCancelled}, "用户取消了该操作"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResumeToolResult(tc.in); !strings.Contains(got, tc.want) {
				t.Fatalf("ResumeToolResult = %q, want contains %q", got, tc.want)
			}
		})
	}
}

func TestRunLoopContextCancel(t *testing.T) {
	cfg := &Config{NodeID: "test", NodeLabel: "test", MaxToolRounds: 5, IsInteractionTool: func(string) bool { return false }}
	chat := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		return nil, errors.New("should not be called")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runLoop(ctx, cfg, chat, nil, nil, 0); err == nil {
		t.Fatal("expected context canceled error")
	}
}
