package blog

import "testing"

func TestCoverKey(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"/covers/a.svg", "/covers/a.svg"},
		{"  /covers/b.svg  ", "/covers/b.svg"},
		{"media/1.jpg", "media/1.jpg"},
		{"https://static.ai.txing.vip/media/1.jpg?q-sign-algorithm=sha1&q-ak=x", "media/1.jpg"},
		{"https://static.ai.txing.vip/media/1.jpg", "media/1.jpg"},
	}
	for _, c := range cases {
		if got := coverKey(c.in); got != c.want {
			t.Errorf("coverKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// 未配置 COS 客户端时不得返回裸 key（前端会 403），应退回存库值
func TestResolveCoverURLWithoutCOS(t *testing.T) {
	s := &Service{}
	if got := s.resolveCoverURL("/covers/a.svg"); got != "/covers/a.svg" {
		t.Errorf("static path = %q, want unchanged", got)
	}
	if got := s.resolveCoverURL("media/1.jpg"); got != "media/1.jpg" {
		t.Errorf("key without cos = %q, want fallback to stored value", got)
	}
	if got := s.resolveCoverURL(""); got != "" {
		t.Errorf("empty = %q, want empty", got)
	}
}
