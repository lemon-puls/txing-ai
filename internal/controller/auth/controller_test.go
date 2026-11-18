package auth

import (
	"errors"
	"testing"

	oauthsvc "txing-ai/internal/service/oauth"
)

func TestSafeRedirectPath(t *testing.T) {
	cases := map[string]string{
		"":                 "/",
		"/":                "/",
		"/blog/foo?x=1":    "/blog/foo?x=1",
		"//evil.com":       "/",
		"https://evil.com": "/",
		"javascript:alert": "/",
	}
	for in, want := range cases {
		if got := safeRedirectPath(in); got != want {
			t.Fatalf("safeRedirectPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestErrorCodeMapping(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{oauthsvc.ErrAdminEmailConflict, "admin_email_conflict"},
		{oauthsvc.ErrUserDisabled, "user_disabled"},
		{oauthsvc.ErrBindingTaken, "binding_taken"},
		{oauthsvc.ErrUserAlreadyBound, "user_already_bound"},
		{oauthsvc.ErrNotLoggedIn, "not_logged_in"},
		{oauthsvc.ErrGithubUnavailable, "github_unavailable"},
		{oauthsvc.ErrNotConfigured, "oauth_failed"},
		{errors.New("other"), "oauth_failed"},
	}
	for _, tc := range cases {
		if got := errorCode(tc.err); got != tc.want {
			t.Fatalf("errorCode(%v) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
