package channel

import (
	"errors"
	"strings"
	"testing"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
)

// 构造一个仅当 enableWeb=false 时才匹配的 channel 映射
func newWebOnlyChannel() domain.Channel {
	return domain.Channel{
		Mappings: []global.ModelMapping{
			{
				SourceModel: "deepseek-v3-250324",
				Conditions: []global.ModelMappingCondition{
					{
						TargetModel: "deepseek-v3-offline",
						Conditions:  map[string]interface{}{"enableWeb": false},
					},
				},
			},
		},
	}
}

// TestChooseFromFilteredEmpty 回归测试：
// 过滤后没有可用的 channel 时，应返回错误而不是触发 rand.Intn(0) panic
// （panic 信息为 "invalid argument to Intn"）
func TestChooseFromFilteredEmpty(t *testing.T) {
	_, _, err := chooseFromFiltered([]domain.Channel{}, "deepseek-v3-250324", map[string]interface{}{"enableWeb": false})
	if err == nil {
		t.Fatal("expected error when filtered sequence is empty, got nil")
	}
	if !strings.Contains(err.Error(), "no available channel") {
		t.Fatalf("unexpected error message: %v", err)
	}
	if !errors.Is(err, ErrNoAvailableChannel) {
		t.Fatalf("expected error to wrap ErrNoAvailableChannel, got: %v", err)
	}
}

// TestChooseFromFilteredMappingNotMatched 模拟真实场景：
// 渠道支持该模型，但当前请求参数（enableWeb=true）不满足所有映射条件，
// 过滤后列表为空，chooseFromFiltered 应返回错误而不是 panic
func TestChooseFromFilteredMappingNotMatched(t *testing.T) {
	ch := newWebOnlyChannel()

	// enableWeb=true 时映射不匹配，返回空字符串
	if m := ch.GetMappingModel("deepseek-v3-250324", map[string]interface{}{"enableWeb": true}); m != "" {
		t.Fatalf("expected mapping to be filtered out, got %q", m)
	}

	filtered := make([]domain.Channel, 0)
	_, _, err := chooseFromFiltered(filtered, "deepseek-v3-250324", map[string]interface{}{"enableWeb": true})
	if err == nil {
		t.Fatal("expected error when no channel matches mapping conditions, got nil")
	}
}

// TestChooseFromFilteredMatched 验证正常路径：
// 映射条件满足时能选中 channel 并返回映射后的模型
func TestChooseFromFilteredMatched(t *testing.T) {
	ch := newWebOnlyChannel()

	filtered := []domain.Channel{ch}
	got, mappingModel, err := chooseFromFiltered(filtered, "deepseek-v3-250324", map[string]interface{}{"enableWeb": false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.GetId() != ch.GetId() {
		t.Fatalf("expected channel id %d, got %d", ch.GetId(), got.GetId())
	}
	if mappingModel != "deepseek-v3-offline" {
		t.Fatalf("expected mapping model %q, got %q", "deepseek-v3-offline", mappingModel)
	}
}

// TestChooseFromFilteredPriority 最高优先级的渠道组始终优先于低优先级渠道
func TestChooseFromFilteredPriority(t *testing.T) {
	low := domain.Channel{BaseModel: domain.BaseModel{Id: 1}, Name: "low", Priority: 10, Weight: 9999}
	highA := domain.Channel{BaseModel: domain.BaseModel{Id: 2}, Name: "highA", Priority: 100, Weight: 1}
	highB := domain.Channel{BaseModel: domain.BaseModel{Id: 3}, Name: "highB", Priority: 100, Weight: 1}

	for i := 0; i < 200; i++ {
		got, mappingModel, err := chooseFromFiltered([]domain.Channel{low, highA, highB}, "m", map[string]interface{}{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Id != highA.Id && got.Id != highB.Id {
			t.Fatalf("expected high priority channel, got id=%d priority=%d", got.Id, got.Priority)
		}
		if mappingModel != "m" {
			t.Fatalf("expected mapping model m, got %q", mappingModel)
		}
	}
}

// TestChooseFromFilteredWeight 同优先级内按 weight 加权随机；weight<=0 的渠道不分配流量
func TestChooseFromFilteredWeight(t *testing.T) {
	heavy := domain.Channel{BaseModel: domain.BaseModel{Id: 1}, Name: "heavy", Priority: 10, Weight: 9}
	light := domain.Channel{BaseModel: domain.BaseModel{Id: 2}, Name: "light", Priority: 10, Weight: 1}
	zero := domain.Channel{BaseModel: domain.BaseModel{Id: 3}, Name: "zero", Priority: 10, Weight: 0}

	const rounds = 20000
	counts := map[int64]int{}
	for i := 0; i < rounds; i++ {
		got, _, err := chooseFromFiltered([]domain.Channel{heavy, light, zero}, "m", map[string]interface{}{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		counts[got.Id]++
	}
	if counts[zero.Id] != 0 {
		t.Fatalf("weight<=0 channel should never be picked, got %d picks", counts[zero.Id])
	}
	ratio := float64(counts[heavy.Id]) / float64(rounds)
	if ratio < 0.85 || ratio > 0.95 {
		t.Fatalf("expected heavy ratio around 0.9, got %.3f", ratio)
	}
}

// TestChooseFromFilteredAllZeroWeight 权重均为 0 时退化为等概率随机，不会 panic
func TestChooseFromFilteredAllZeroWeight(t *testing.T) {
	a := domain.Channel{BaseModel: domain.BaseModel{Id: 1}, Priority: 5}
	b := domain.Channel{BaseModel: domain.BaseModel{Id: 2}, Priority: 5}
	counts := map[int64]int{}
	for i := 0; i < 1000; i++ {
		got, _, err := chooseFromFiltered([]domain.Channel{a, b}, "m", map[string]interface{}{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		counts[got.Id]++
	}
	if counts[a.Id] == 0 || counts[b.Id] == 0 {
		t.Fatalf("both channels should be picked when weights are all zero: %v", counts)
	}
}
