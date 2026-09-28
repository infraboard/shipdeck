package extract

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/trigger"
)

func TestGitLabExtractor_Push(t *testing.T) {
	body := []byte(`{
		"object_kind":"push",
		"ref":"refs/heads/main",
		"after":"abc123",
		"user_username":"alice",
		"project":{"path_with_namespace":"group/proj"},
		"commits":[{"added":["services/a.go"],"modified":["README.md"],"removed":[]}]
	}`)
	ev, err := (&GitLabExtractor{}).Extract(context.Background(), map[string][]string{
		"X-Gitlab-Event": {"Push Hook"},
	}, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventType != trigger.EVENT_TYPE_PUSH_REQUEST || ev.Branch != "main" || ev.Commit != "abc123" {
		t.Fatalf("%+v", ev)
	}
	if ev.RepoPath != "group/proj" {
		t.Fatalf("repo=%s", ev.RepoPath)
	}
	if len(ev.ChangedPaths) != 2 {
		t.Fatalf("changed_paths=%v", ev.ChangedPaths)
	}
}

func TestGitLabExtractor_MR(t *testing.T) {
	body := []byte(`{
		"object_kind":"merge_request",
		"user":{"username":"bob","name":"Bob"},
		"object_attributes":{
			"source_branch":"feat",
			"target_branch":"main",
			"title":"Add feat",
			"iid":12,
			"action":"open",
			"last_commit":{"id":"def456"},
			"diff_refs":{"base_sha":"aaa111","head_sha":"def456"}
		},
		"project":{"path_with_namespace":"g/p"}
	}`)
	ev, err := (&GitLabExtractor{}).Extract(context.Background(), nil, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventType != trigger.EVENT_TYPE_MERGE_REQUEST || ev.SubEvent != trigger.SUB_EVENT_MR_OPEN {
		t.Fatalf("%+v", ev)
	}
	if ev.PullRequestID != 12 || ev.Commit != "def456" || ev.MRTargetBranch != "main" {
		t.Fatalf("%+v", ev)
	}
	if ev.MRTargetCommit != "aaa111" {
		t.Fatalf("want base_sha, got %+v", ev)
	}
}

func TestCustomExtractor(t *testing.T) {
	body := []byte(`{"event_type":"order.created","app_id":"a1","branch":"main"}`)
	ev, err := (&CustomExtractor{}).Extract(context.Background(), nil, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Provider != trigger.EVENT_PROVIDER_CUSTOM || ev.EventType != "order.created" || ev.AppId != "a1" {
		t.Fatalf("%+v", ev)
	}
}
