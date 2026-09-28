package trigger

import "testing"

func TestDefaultEventParams(t *testing.T) {
	ev := &ExtractedEvent{
		AppId:          "app-1",
		Branch:         "main",
		Commit:         "abc",
		PullRequestID:  9,
		MRTargetBranch: "develop",
		MRTargetCommit: "baseSHA",
		MRSourceCommit: "headSHA",
	}
	m := DefaultEventParams(ev)
	if m["app_id"] != "app-1" || m["git_branch"] != "main" || m["git_commit"] != "abc" {
		t.Fatalf("%v", m)
	}
	if m["pr_id"] != 9 || m["mr_target_branch"] != "develop" {
		t.Fatalf("%v", m)
	}
	if m["base_ref"] != "baseSHA" || m["compare_ref"] != "headSHA" {
		t.Fatalf("want base/compare from MR commits, got %v", m)
	}

	push := &ExtractedEvent{Commit: "after1", BeforeCommit: "before1"}
	pm := DefaultEventParams(push)
	if pm["base_ref"] != "before1" || pm["compare_ref"] != "after1" {
		t.Fatalf("push base/compare: %v", pm)
	}

	branchOnly := &ExtractedEvent{MRTargetBranch: "main", Commit: "c1"}
	bm := DefaultEventParams(branchOnly)
	if bm["base_ref"] != "origin/main" {
		t.Fatalf("want origin/main fallback, got %v", bm)
	}
}

func TestEVENT_PROVIDER_Validate(t *testing.T) {
	if err := EVENT_PROVIDER_CUSTOM.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := EVENT_PROVIDER_GITLAB.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := EVENT_PROVIDER("bitbucket").Validate(); err == nil {
		t.Fatal("bitbucket should be invalid")
	}
}
