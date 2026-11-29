package blog

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"txing-ai/internal/domain"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestIngestEligibility(t *testing.T) {
	cases := []struct {
		name string
		a    domain.BlogArticle
		want bool
		why  string
	}{
		{"eligible", domain.BlogArticle{Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPublic, AllowIngest: true}, true, ""},
		{"draft", domain.BlogArticle{Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPublic, AllowIngest: true}, false, IngestReasonNotPublished},
		{"private", domain.BlogArticle{Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPrivate, AllowIngest: true}, false, IngestReasonNotPublic},
		{"password", domain.BlogArticle{Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPassword, AllowIngest: true}, false, IngestReasonNotPublic},
		{"disabled", domain.BlogArticle{Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPublic, AllowIngest: false}, false, IngestReasonIngestDisabled},
	}
	for _, c := range cases {
		got, reason := ingestEligibility(c.a)
		if got != c.want || reason != c.why {
			t.Fatalf("%s: got (%v,%q), want (%v,%q)", c.name, got, reason, c.want, c.why)
		}
	}
}

func TestBuildIngestStatus(t *testing.T) {
	eligible := domain.BlogArticle{BaseModel: domain.BaseModel{Id: 1}, Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPublic, AllowIngest: true, ContentMD: "hello"}
	const kbKey = "blog"
	const kbID = int64(2)

	t.Run("no source eligible", func(t *testing.T) {
		st := buildIngestStatus(eligible, kbKey, kbID, nil, nil)
		if st.State != IngestStateNotIngested || !st.Eligible || st.Reason != "" {
			t.Fatalf("unexpected: %+v", st)
		}
		if st.WikiKBKey != kbKey || st.WikiKBID != kbID {
			t.Fatalf("kb info: %+v", st)
		}
		if st.SourceID != 0 || st.SourceStatus != "" {
			t.Fatalf("source should be omitted: %+v", st)
		}
	})

	t.Run("no source ineligible", func(t *testing.T) {
		a := eligible
		a.Status = domain.BlogStatusDraft
		st := buildIngestStatus(a, kbKey, kbID, nil, nil)
		if st.State != IngestStateNotEligible || st.Eligible || st.Reason != IngestReasonNotPublished {
			t.Fatalf("unexpected: %+v", st)
		}
	})

	t.Run("compiling", func(t *testing.T) {
		for _, status := range []string{domain.WikiSourceStatusPending, domain.WikiSourceStatusIngesting} {
			st := buildIngestStatus(eligible, kbKey, kbID, &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: status}, nil)
			if st.State != IngestStateCompiling || st.SourceID != 7 || st.SourceStatus != status {
				t.Fatalf("%s unexpected: %+v", status, st)
			}
		}
	})

	t.Run("failed", func(t *testing.T) {
		st := buildIngestStatus(eligible, kbKey, kbID, &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: domain.WikiSourceStatusFailed, ErrorMsg: "boom"}, nil)
		if st.State != IngestStateFailed || st.ErrorMsg != "boom" {
			t.Fatalf("unexpected: %+v", st)
		}
	})

	t.Run("ingested pending review wins over changed", func(t *testing.T) {
		src := &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: domain.WikiSourceStatusIngested, ContentHash: sha256Hex("old")}
		st := buildIngestStatus(eligible, kbKey, kbID, src, map[int64]int{7: 2})
		if st.State != IngestStatePendingReview || st.DraftCount != 2 || !st.ContentChanged {
			t.Fatalf("unexpected: %+v", st)
		}
	})

	t.Run("ingested outdated", func(t *testing.T) {
		src := &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: domain.WikiSourceStatusIngested, ContentHash: sha256Hex("old")}
		st := buildIngestStatus(eligible, kbKey, kbID, src, map[int64]int{7: 0})
		if st.State != IngestStateOutdated || !st.ContentChanged || st.DraftCount != 0 {
			t.Fatalf("unexpected: %+v", st)
		}
	})

	t.Run("ingested stored", func(t *testing.T) {
		src := &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: domain.WikiSourceStatusIngested, ContentHash: sha256Hex("hello")}
		st := buildIngestStatus(eligible, kbKey, kbID, src, nil)
		if st.State != IngestStateStored || st.ContentChanged {
			t.Fatalf("unexpected: %+v", st)
		}
	})

	t.Run("failed but ineligible keeps reason", func(t *testing.T) {
		a := eligible
		a.Visibility = domain.BlogVisibilityPrivate
		st := buildIngestStatus(a, kbKey, kbID, &domain.WikiSource{BaseModel: domain.BaseModel{Id: 7}, Status: domain.WikiSourceStatusFailed}, nil)
		if st.State != IngestStateFailed || st.Eligible || st.Reason != IngestReasonNotPublic {
			t.Fatalf("unexpected: %+v", st)
		}
	})
}

func TestArticleContentChanged(t *testing.T) {
	if articleContentChanged("hello", sha256Hex("hello")) {
		t.Fatal("same content should not be changed")
	}
	if !articleContentChanged("hello", sha256Hex("world")) {
		t.Fatal("different content should be changed")
	}
	if !articleContentChanged("hello", "") {
		t.Fatal("empty source hash should be treated as changed")
	}
}
