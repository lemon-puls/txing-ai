package wiki

import (
	"testing"

	"txing-ai/internal/domain"
)

// mergeRefsUnion 是更新编译草稿继承目标页溯源的唯一合并入口，
// 覆盖：并集去重、base 顺序优先、空集不 panic。
func TestMergeRefsUnion(t *testing.T) {
	base := []domain.WikiSourceRef{{SourceId: 1, Note: "a"}, {SourceId: 2, Note: "b"}}
	extra := []domain.WikiSourceRef{{SourceId: 2, Note: "b2"}, {SourceId: 3, Note: "c"}}
	got := mergeRefsUnion(base, extra)
	if len(got) != 3 {
		t.Fatalf("期望 3 条并集，得到 %d: %+v", len(got), got)
	}
	if got[0].SourceId != 1 || got[1].SourceId != 2 || got[2].SourceId != 3 {
		t.Fatalf("顺序/内容错误: %+v", got)
	}
	// base 优先：重复来源保留 base 的 note
	if got[1].Note != "b" {
		t.Fatalf("重复来源应保留 base 的 note，得到 %q", got[1].Note)
	}

	if out := mergeRefsUnion(base, nil); len(out) != 2 {
		t.Fatalf("extra 为空应原样返回 base，得到 %+v", out)
	}
	if out := mergeRefsUnion(nil, extra); len(out) != 2 {
		t.Fatalf("base 为空应返回 extra 全部，得到 %+v", out)
	}
	if out := mergeRefsUnion(nil, nil); len(out) != 0 {
		t.Fatalf("双空应返回空，得到 %+v", out)
	}
	// base 内部重复也应去重
	dup := []domain.WikiSourceRef{{SourceId: 1}, {SourceId: 1}}
	if out := mergeRefsUnion(dup, nil); len(out) != 1 {
		t.Fatalf("base 内部重复应去重，得到 %+v", out)
	}
}
