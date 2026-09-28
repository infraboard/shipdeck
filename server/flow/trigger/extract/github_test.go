package extract

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/trigger"
)

func TestGitHubExtractor_Push(t *testing.T) {
	body := []byte(`{
		"ref":"refs/heads/main",
		"after":"abc123",
		"repository":{"full_name":"acme/app"},
		"sender":{"login":"alice"},
		"head_commit":{"id":"abc123","added":["svc/main.go"],"modified":[],"removed":[]}
	}`)
	ev, err := (&GitHubExtractor{}).Extract(context.Background(), map[string][]string{
		"X-GitHub-Event":    {"push"},
		"X-GitHub-Delivery": {"deliv-1"},
	}, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Provider != trigger.EVENT_PROVIDER_GITHUB || ev.EventType != trigger.EVENT_TYPE_PUSH_REQUEST {
		t.Fatalf("%+v", ev)
	}
	if ev.Branch != "main" || ev.RepoPath != "acme/app" || ev.Commit != "abc123" {
		t.Fatalf("%+v", ev)
	}
	if ev.ProviderEventID != "deliv-1" || len(ev.ChangedPaths) != 1 {
		t.Fatalf("%+v", ev)
	}
}

func TestGitHubExtractor_PullRequestMerged(t *testing.T) {
	body := []byte(`{
		"action":"closed",
		"repository":{"full_name":"acme/app"},
		"pull_request":{
			"number":9,
			"title":"Feat",
			"merged":true,
			"user":{"login":"bob"},
			"head":{"ref":"feat","sha":"deadbeef"},
			"base":{"ref":"main","sha":"cafebabe"}
		}
	}`)
	ev, err := (&GitHubExtractor{}).Extract(context.Background(), map[string][]string{
		"X-GitHub-Event": {"pull_request"},
	}, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventType != trigger.EVENT_TYPE_MERGE_REQUEST || ev.SubEvent != trigger.SUB_EVENT_MR_MERGE {
		t.Fatalf("%+v", ev)
	}
	if ev.PullRequestID != 9 || ev.MRTargetBranch != "main" || ev.Commit != "deadbeef" {
		t.Fatalf("%+v", ev)
	}
	if ev.MRTargetCommit != "cafebabe" {
		t.Fatalf("want base sha, got %+v", ev)
	}
}

func TestGitHubExtractor_CreateTag(t *testing.T) {
	body := []byte(`{"ref":"v1.2.3","ref_type":"tag","repository":{"full_name":"acme/app"}}`)
	ev, err := (&GitHubExtractor{}).Extract(context.Background(), map[string][]string{
		"X-GitHub-Event": {"create"},
	}, body)
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventType != trigger.EVENT_TYPE_ADD_TAG || ev.Tag != "v1.2.3" {
		t.Fatalf("%+v", ev)
	}
}
