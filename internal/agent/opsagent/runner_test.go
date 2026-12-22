package opsagent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"txing-ai/internal/agent/workflow/types"
	"txing-ai/internal/domain"
	"txing-ai/internal/global"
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

type fakeChatModel struct {
	streamResponses []*schema.Message
	generateResp    *schema.Message
	streamErr       error
	generateErr     error
	bindErr         error
	bindCalled      int
	boundTools      []*schema.ToolInfo
	streamCalls     [][]*schema.Message
	generateCalls   [][]*schema.Message
}

func (f *fakeChatModel) BindTools(tools []*schema.ToolInfo) error {
	f.bindCalled++
	f.boundTools = tools
	return f.bindErr
}

func (f *fakeChatModel) Generate(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	f.generateCalls = append(f.generateCalls, in)
	if f.generateErr != nil {
		return nil, f.generateErr
	}
	if f.generateResp != nil {
		return f.generateResp, nil
	}
	return schema.AssistantMessage("", nil), nil
}

func (f *fakeChatModel) Stream(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	idx := len(f.streamCalls)
	f.streamCalls = append(f.streamCalls, in)
	if f.streamErr != nil {
		return nil, f.streamErr
	}
	if idx >= len(f.streamResponses) {
		return schema.StreamReaderFromArray([]*schema.Message{schema.AssistantMessage("fallback", nil)}), nil
	}
	resp := f.streamResponses[idx]
	if resp == nil {
		return schema.StreamReaderFromArray([]*schema.Message{}), nil
	}
	return schema.StreamReaderFromArray([]*schema.Message{resp}), nil
}

type fakeResolver struct {
	info *types.ModelInfo
	err  error
}

func (r *fakeResolver) Resolve(modelName string) (*types.ModelInfo, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.info, nil
}

func TestRunWithFakeStreamingModel(t *testing.T) {
	dbTool := &fakeInvokableTool{name: "read_tool", fn: func(ctx context.Context, args string) (string, error) {
		return `{"ok":true}`, nil
	}}
	fake := &fakeChatModel{
		streamResponses: []*schema.Message{
			{
				Role: schema.Assistant,
				ToolCalls: []schema.ToolCall{
					{ID: "c1", Type: "function", Function: schema.FunctionCall{Name: "read_tool", Arguments: `{"x":1}`}},
				},
			},
			schema.AssistantMessage("最终结果", nil),
		},
	}
	var chunks []*global.Chunk
	cfg := &Config{
		NodeID: "n", NodeLabel: "运营助手", SystemPrompt: "SYS", ChatModel: fake,
		Tools: []tool.BaseTool{dbTool}, Stream: true,
		IsInteractionTool: func(string) bool { return false },
		Callback:          func(c *global.Chunk) error { chunks = append(chunks, c); return nil },
	}
	out, err := Run(context.Background(), cfg, []*schema.Message{schema.UserMessage("hello")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if out.Status != StatusCompleted || out.Result != "最终结果" || out.Rounds != 2 {
		t.Fatalf("unexpected outcome: %+v", out)
	}
	if fake.bindCalled != 1 || len(fake.boundTools) != 1 || fake.boundTools[0].Name != "read_tool" {
		t.Fatalf("tools not bound: %+v", fake.boundTools)
	}
	if len(fake.streamCalls) != 2 {
		t.Fatalf("stream calls = %d, want 2", len(fake.streamCalls))
	}
	first := fake.streamCalls[0]
	if len(first) != 2 || first[0].Role != schema.System || first[0].Content != "SYS" || first[1].Role != schema.User {
		t.Fatalf("system prompt not prepended correctly: %+v", first)
	}
	second := fake.streamCalls[1]
	if second[len(second)-1].Role != schema.Tool || second[len(second)-1].ToolCallID != "c1" {
		t.Fatalf("tool result not appended before second LLM call: %+v", second)
	}
	sawFinal := false
	for _, c := range chunks {
		if c.Content == "最终结果" {
			sawFinal = true
		}
	}
	if !sawFinal {
		t.Fatal("callback did not receive final content")
	}
}

func TestResumeWithFakeStreamingModel(t *testing.T) {
	checkpoint := []*schema.Message{
		schema.UserMessage("task"),
		{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{ID: "w1", Type: "function", Function: schema.FunctionCall{Name: "write_tool", Arguments: `{}`}}}},
	}
	inter := &domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusExecuted, Result: "已执行"}
	msgs, err := AppendResumeToolMessages(checkpoint, inter, "w1")
	if err != nil {
		t.Fatalf("AppendResumeToolMessages: %v", err)
	}
	fake := &fakeChatModel{streamResponses: []*schema.Message{schema.AssistantMessage("恢复完成", nil)}}
	cfg := &Config{NodeID: "n", NodeLabel: "n", ChatModel: fake, Stream: true, SystemPrompt: "SYS"}
	out, err := Resume(context.Background(), cfg, msgs, 3)
	if err != nil {
		t.Fatalf("Resume: %v", err)
	}
	if out.Status != StatusCompleted || out.Result != "恢复完成" || out.Rounds != 4 {
		t.Fatalf("unexpected resume outcome: %+v", out)
	}
	if fake.streamCalls[0][len(fake.streamCalls[0])-1].Content != "已执行" {
		t.Fatalf("resume did not feed execution result")
	}
}

func TestExecuteValidationAndModelErrors(t *testing.T) {
	if _, err := Run(context.Background(), nil, nil); err == nil {
		t.Fatal("nil config must fail")
	}
	if _, err := Run(context.Background(), &Config{}, nil); err == nil {
		t.Fatal("nil resolver/chat model must fail")
	}
	if _, err := Run(context.Background(), &Config{ModelName: "m", Resolver: &fakeResolver{err: errors.New("boom")}}, nil); err == nil {
		t.Fatal("resolver error must propagate")
	}
	fakeBindErr := &fakeChatModel{bindErr: errors.New("bind fail")}
	toolA := &fakeInvokableTool{name: "a", fn: func(context.Context, string) (string, error) { return "", nil }}
	if _, err := Run(context.Background(), &Config{ChatModel: fakeBindErr, Tools: []tool.BaseTool{toolA}}, nil); err == nil {
		t.Fatal("BindTools error must propagate")
	}
	fakeStreamErr := &fakeChatModel{streamErr: errors.New("stream fail")}
	if _, err := Run(context.Background(), &Config{ChatModel: fakeStreamErr, Stream: true}, []*schema.Message{schema.UserMessage("x")}); err == nil {
		t.Fatal("stream error must propagate")
	}
}

func TestSelectToolsAndNonStream(t *testing.T) {
	ctx := context.Background()
	toolA := &fakeInvokableTool{name: "a", fn: func(context.Context, string) (string, error) { return "A", nil }}
	toolB := &fakeInvokableTool{name: "b", fn: func(context.Context, string) (string, error) { return "B", nil }}
	cfg := &Config{ToolNames: []string{"b", "missing"}, Tools: []tool.BaseTool{toolA, toolB}}
	got := selectTools(ctx, cfg)
	if len(got) != 1 {
		t.Fatalf("selectTools len = %d, want 1", len(got))
	}
	if len(selectTools(ctx, &Config{Tools: []tool.BaseTool{toolA, toolB}})) != 2 {
		t.Fatal("empty ToolNames should return all tools")
	}
	fake := &fakeChatModel{generateResp: schema.AssistantMessage("non-stream", nil)}
	out, err := Run(ctx, &Config{ChatModel: fake, Stream: false}, []*schema.Message{schema.UserMessage("x")})
	if err != nil || out.Result != "non-stream" {
		t.Fatalf("non-stream run failed: out=%+v err=%v", out, err)
	}
}

func TestStreamChatModelEdgeCases(t *testing.T) {
	cfg := &Config{NodeID: "n", NodeLabel: "n", Callback: func(*global.Chunk) error { return nil }}
	// 空 chunks 返回空 assistant
	emptyModel := &emptyStreamChatModel{}
	msg, err := streamChatModel(context.Background(), emptyModel, cfg, nil)
	if err != nil || msg == nil || msg.Role != schema.Assistant {
		t.Fatalf("empty stream should return assistant msg: %+v err=%v", msg, err)
	}
	// 正常 chunk 拼接
	chunkModel := &chunkStreamChatModel{}
	msg, err = streamChatModel(context.Background(), chunkModel, cfg, nil)
	if err != nil || msg.Content != "ab" {
		t.Fatalf("chunk concat failed: %+v err=%v", msg, err)
	}
	// callback 返回错误应传播
	cfg.Callback = func(*global.Chunk) error { return errors.New("client gone") }
	if _, err := streamChatModel(context.Background(), chunkModel, cfg, nil); err == nil {
		t.Fatal("callback error must propagate")
	}
}

type emptyStreamChatModel struct{}

func (e *emptyStreamChatModel) BindTools([]*schema.ToolInfo) error { return nil }
func (e *emptyStreamChatModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return nil, nil
}
func (e *emptyStreamChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return schema.StreamReaderFromArray([]*schema.Message{}), nil
}

type chunkStreamChatModel struct{}

func (c *chunkStreamChatModel) BindTools([]*schema.ToolInfo) error { return nil }
func (c *chunkStreamChatModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return nil, nil
}
func (c *chunkStreamChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return schema.StreamReaderFromArray([]*schema.Message{
		{Role: schema.Assistant, Content: "a"},
		{Role: schema.Assistant, Content: "b", ToolCalls: []schema.ToolCall{{ID: "x", Function: schema.FunctionCall{Name: "t", Arguments: "{}"}}}},
	}), nil
}

func TestAppendResumeToolMessagesErrorsAndHelpers(t *testing.T) {
	if _, err := AppendResumeToolMessages(nil, nil, "x"); err == nil {
		t.Fatal("nil interaction must fail")
	}
	if _, err := AppendResumeToolMessages(nil, &domain.OpsAgentInteraction{}, "x"); err == nil {
		t.Fatal("empty pendingToolCallID must fail")
	}
	if _, err := AppendResumeToolMessages([]*schema.Message{schema.UserMessage("x")}, &domain.OpsAgentInteraction{}, "w1"); err == nil {
		t.Fatal("missing pending tool call anchor must fail")
	}
	raw, err := MarshalMessages(nil)
	if err != nil || raw != "[]" {
		t.Fatalf("marshal empty: %q err=%v", raw, err)
	}
	if msgs, err := UnmarshalMessages(""); err != nil || len(msgs) != 0 {
		t.Fatalf("unmarshal empty: %+v err=%v", msgs, err)
	}
	if _, err := UnmarshalMessages("{bad"); err == nil {
		t.Fatal("unmarshal invalid should fail")
	}
	// 覆盖 ResumeToolResult 其他分支
	_ = ResumeToolResult(&domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusCancelled})
	_ = ResumeToolResult(&domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusFailed})
	_ = ResumeToolResult(&domain.OpsAgentInteraction{Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusConfirmed})
	_ = ResumeToolResult(&domain.OpsAgentInteraction{Status: "unknown", Error: "e"})
}
