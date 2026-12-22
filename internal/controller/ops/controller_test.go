package ops

import (
	"strings"
	"testing"

	"txing-ai/internal/domain"
)

// TestStripLatinOpening 历史消息英文开场白剥离矩阵：
// 整句英文开场剥除、中文开头的模型名保持原样、纯英文消息整条剥除
func TestStripLatinOpening(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "英文开场+中文正文：剥除英文前缀",
			in:   "I'll start by checking the existing models to avoid duplicates and match the naming style.两个模型提案均已生成，请确认。",
			want: "两个模型提案均已生成，请确认。",
		},
		{
			name: "英文开场（含撇号缩写）",
			in:   "Let me generate proposals for both models now.先查询已有条目。",
			want: "先查询已有条目。",
		},
		{
			name: "中文开头不动",
			in:   "我先查询现有模型，避免重复。",
			want: "我先查询现有模型，避免重复。",
		},
		{
			name: "模型名开头（英文词不足3个）不动",
			in:   "GLM-5 与 mimo-pro 是两个不同的模型。",
			want: "GLM-5 与 mimo-pro 是两个不同的模型。",
		},
		{
			name: "两个英文词开头不动（未达阈值）",
			in:   "mimo flash pro 是小米的模型系列。",
			want: "mimo flash pro 是小米的模型系列。",
		},
		{
			name: "纯英文消息整条剥除",
			in:   "I will check the existing models first.",
			want: "",
		},
		{
			name: "无汉字且非英文句子保持原样",
			in:   "GLM-5 / mimo-v2.6",
			want: "GLM-5 / mimo-v2.6",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := stripLatinOpening(c.in); got != c.want {
				t.Errorf("stripLatinOpening(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestBuildOpsHistoryIncludesInteractionsAndToolCalls(t *testing.T) {
	msgs := []domain.OpsChatMessage{
		{Role: "user", Content: "把未发布文章前 10 篇发布并汇入知识库"},
		{
			Role:    "assistant",
			Content: "已生成确认请求，请确认。",
			ToolCalls: []domain.OpsChatToolCall{
				{Id: "tc1", Name: "blog_list_articles", Params: `{"status":"unpublished"}`, Status: "running"},
				{Id: "tc1", Name: "blog_list_articles", Params: `{"status":"unpublished"}`, Result: `{"total":50}`, Status: "completed"},
			},
			Interactions: []domain.OpsInteraction{{
				Id: 12, Kind: domain.OpsInteractionKindConfirmation, Title: "发布并汇入知识库（10 篇文章）",
				Status: domain.OpsInteractionStatusExecuted, Result: "✅ 执行完成：新发布 10 篇",
			}},
		},
	}
	history := buildOpsHistory(msgs)
	if len(history) != 2 {
		t.Fatalf("history len = %d, want 2", len(history))
	}
	content := history[1].Content
	for _, want := range []string{"blog_list_articles", "统一交互记录", "id=12", "status", "执行完成"} {
		if want == "status" {
			if !strings.Contains(content, "状态=executed") {
				t.Fatalf("history missing interaction status: %s", content)
			}
			continue
		}
		if !strings.Contains(content, want) {
			t.Fatalf("history missing %q: %s", want, content)
		}
	}
}

func TestBuildContinuationInput(t *testing.T) {
	cases := []struct {
		name string
		in   domain.OpsAgentInteraction
		want []string
	}{
		{
			name: "question answered",
			in:   domain.OpsAgentInteraction{Title: "下一步", Status: domain.OpsInteractionStatusAnswered, Result: "做一次健康巡检"},
			want: []string{"用户已回答", "做一次健康巡检", "继续"},
		},
		{
			name: "confirmation executed",
			in:   domain.OpsAgentInteraction{Title: "发布文章", Status: domain.OpsInteractionStatusExecuted, Result: "已发布 10 篇"},
			want: []string{"已执行完成", "已发布 10 篇", "总结结果"},
		},
		{
			name: "confirmation failed",
			in:   domain.OpsAgentInteraction{Title: "发布文章", Status: domain.OpsInteractionStatusFailed, Error: "网络错误"},
			want: []string{"执行失败", "网络错误", "不要伪造成功"},
		},
		{
			name: "confirmation cancelled",
			in:   domain.OpsAgentInteraction{Title: "删除页面", Status: domain.OpsInteractionStatusCancelled},
			want: []string{"取消了操作", "删除页面"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildContinuationInput(&tc.in)
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Fatalf("continuation input missing %q: %s", w, got)
				}
			}
		})
	}
}

func TestFormatInteractionsTruncatesLongResult(t *testing.T) {
	long := strings.Repeat("结果", 500)
	out := formatInteractionsForHistory([]domain.OpsInteraction{{
		Id: 1, Kind: domain.OpsInteractionKindQuestion, Title: "问题",
		Status: domain.OpsInteractionStatusAnswered, Result: long,
	}})
	if len([]rune(out)) > 700 {
		t.Fatalf("history interaction summary too long: %d runes", len([]rune(out)))
	}
	if !strings.Contains(out, "状态=answered") {
		t.Fatalf("missing status: %s", out)
	}
}
