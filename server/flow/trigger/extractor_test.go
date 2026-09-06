package trigger

import "testing"

func TestDefaultEventParams(t *testing.T) {
	ev := &ExtractedEvent{
		AppId:          "app-1",
		Branch:         "main",
		Commit:         "abc",
		PullRequestID:  9,
		MRTargetBranch: "develop",
	}
	m := DefaultEventParams(ev)
	if m["app_id"] != "app-1" || m["git_branch"] != "main" || m["git_commit"] != "abc" {
		t.Fatalf("%v", m)
	}
	if m["pr_id"] != 9 || m["mr_target_branch"] != "develop" {
		t.Fatalf("%v", m)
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
