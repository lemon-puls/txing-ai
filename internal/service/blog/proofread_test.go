package blog

import (
	"encoding/json"
	"testing"

	"txing-ai/internal/vo"
)

func TestParseProofreadFindings(t *testing.T) {
	// 正常数组 + 围栏 + 前后噪声
	raw := "```json\nnoise before [{\"original\":\"的地的\",\"suggestion\":\"的\",\"reason\":\"重复用字\",\"type\":\"typo\"}] noise after\n```"
	got := parseProofreadFindings(raw)
	if len(got) != 1 || got[0].Original != "的地的" || got[0].Type != "typo" {
		t.Fatalf("解析失败: %+v", got)
	}

	// 无意义建议过滤：原文为空 / 无改动 / 锚点超长
	long := make([]rune, 300)
	for i := range long {
		long[i] = '字'
	}
	raw2 := `[{"original":"","suggestion":"x"},{"original":"a","suggestion":"a"},{"original":"` + string(long) + `","suggestion":"b"},{"original":"b","suggestion":"c","type":"unknown"}]`
	got2 := parseProofreadFindings(raw2)
	if len(got2) != 1 || got2[0].Original != "b" || got2[0].Type != "grammar" {
		t.Fatalf("过滤失败: %+v", got2)
	}

	// 非 JSON / 空输出
	if got3 := parseProofreadFindings("没有问题"); len(got3) != 0 {
		t.Fatalf("应容忍非 JSON 输出: %+v", got3)
	}
	var _ = json.Marshal
	var _ = vo.BlogProofreadFinding{}
}

func TestSplitProofreadChunks(t *testing.T) {
	// 短文单块
	one := splitProofreadChunks("短文", 100, 8)
	if len(one) != 1 {
		t.Fatalf("短文应为单块: %d", len(one))
	}

	// 长文按段落边界切，不超块数
	var b []rune
	for i := 0; i < 300; i++ {
		b = append(b, []rune("段落内容。\n\n")...)
	}
	chunks := splitProofreadChunks(string(b), 500, 8)
	if len(chunks) > 8 {
		t.Fatalf("不应超过最大块数: %d", len(chunks))
	}
	total := 0
	joined := ""
	for _, c := range chunks {
		if len([]rune(c)) > 500 {
			t.Fatalf("块超长: %d", len([]rune(c)))
		}
		total += len([]rune(c))
		joined += c
	}
	if joined != string(b) {
		t.Fatalf("切块拼接应还原原文")
	}
}
