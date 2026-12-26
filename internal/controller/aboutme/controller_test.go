package aboutme

import "testing"

func TestReplaceMarkdownCosRefs(t *testing.T) {
	calls := 0
	sign := func(key string) (string, bool) {
		calls++
		if key == "bad/key.jpg" {
			return "", false
		}
		return "https://cdn.example/" + key + "?sign=1", true
	}
	in := "A ![图](cos://about/oj/a.jpg)\nB ![图](cos://about/oj/a.jpg)\nC ![图](cos://bad/key.jpg)"
	got := replaceMarkdownCosRefs(in, sign)
	want := "A ![图](https://cdn.example/about/oj/a.jpg?sign=1)\nB ![图](https://cdn.example/about/oj/a.jpg?sign=1)\nC ![图](cos://bad/key.jpg)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if calls != 2 {
		t.Fatalf("expected 2 sign calls (cached + failed), got %d", calls)
	}
	if replaceMarkdownCosRefs("plain text", sign) != "plain text" {
		t.Fatalf("plain text should be unchanged")
	}
}
