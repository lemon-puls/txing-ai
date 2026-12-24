package site

import "testing"

func TestParseFeatureStates(t *testing.T) {
	states := parseFeatureStates("")
	if !states["about"] || !states["chat"] {
		t.Fatalf("empty config should default all enabled: %v", states)
	}
	states = parseFeatureStates(`{"about":false,"unknown":false,"chat":false}`)
	if states["about"] || states["chat"] {
		t.Fatalf("saved false should apply: %v", states)
	}
	if states["blog"] != true {
		t.Fatalf("missing key should default true: %v", states)
	}
	if _, ok := states["unknown"]; ok {
		t.Fatalf("unknown key should be ignored: %v", states)
	}
	states = parseFeatureStates("not-json")
	if !states["about"] {
		t.Fatalf("corrupt config should default all enabled: %v", states)
	}
}

func TestApplyFeatureUpdates(t *testing.T) {
	next, err := applyFeatureUpdates(map[string]bool{"about": true, "chat": true}, map[string]bool{"about": false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if next["about"] != false || next["chat"] != true {
		t.Fatalf("update not merged correctly: %v", next)
	}
	if _, err := applyFeatureUpdates(defaultFeatureStates(), map[string]bool{"nope": false}); err == nil {
		t.Fatalf("expected unknown feature error")
	}
}
