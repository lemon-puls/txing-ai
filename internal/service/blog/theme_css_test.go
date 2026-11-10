package blog

import (
	"strings"
	"testing"
)

func TestThemeIsDark(t *testing.T) {
	cases := []struct {
		css  string
		dark bool
	}{
		{`:scope { background: #1a1f27; color: #c3ccd6; }`, true},
		{`:scope { background-color: #ffffff; }`, false},
		{`:scope { background: rgb(15, 20, 27); }`, true},
		{`:scope { background: rgba(250, 246, 239, 1); }`, false},
		{`:scope p { color: #333; }`, false},
	}
	for _, c := range cases {
		if got := themeIsDark(c.css); got != c.dark {
			t.Errorf("themeIsDark(%q) = %v, want %v", c.css, got, c.dark)
		}
	}
}

func TestEnsureCodeReadability(t *testing.T) {
	light := `:scope { background: #fffaf0; color: #3b2f2a; }`
	if got := ensureCodeReadability(light); got != light {
		t.Fatalf("light theme should be untouched")
	}

	dark := `:scope { background: #1a1f27; color: #c3ccd6; }`
	got := ensureCodeReadability(dark)
	if !strings.Contains(got, "--blog-code-bg: #0f141b") {
		t.Fatalf("dark theme should get default code variables")
	}
	if !strings.Contains(got, ".hljs-keyword") {
		t.Fatalf("dark theme should get token palette")
	}

	withVars := `:scope { background: #1a1f27; --blog-code-bg: #101820; --blog-code-text: #e6edf3; }`
	got = ensureCodeReadability(withVars)
	if strings.Contains(got, "--blog-code-bg: #0f141b") {
		t.Fatalf("explicit variables should not be overridden")
	}
	if !strings.Contains(got, ".hljs-string") {
		t.Fatalf("token palette should still be appended")
	}
}
