package knowledge_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/knowledge"
)

func TestMatchSurface_Explicit(t *testing.T) {
	e := &knowledge.Entry{
		Enabled:  true,
		Surfaces: []string{"pipeline_task_failed"},
		Tags:     []string{"other"},
	}
	if !knowledge.MatchSurface(e, "pipeline_task_failed") {
		t.Fatal("expected match")
	}
	if knowledge.MatchSurface(e, "release_session") {
		t.Fatal("expected no match")
	}
}

func TestMatchSurface_TagFallback(t *testing.T) {
	e := &knowledge.Entry{
		Enabled: true,
		Tags:    []string{"agent", "ops"},
	}
	if !knowledge.MatchSurface(e, "pipeline_task_failed") {
		t.Fatal("agent tag should match pipeline_task_failed defaults")
	}
}

func TestMatchSurface_Star(t *testing.T) {
	e := &knowledge.Entry{Enabled: true, Surfaces: []string{"*"}}
	if !knowledge.MatchSurface(e, "anything") {
		t.Fatal("star")
	}
}

func TestUpsertValidate(t *testing.T) {
	req := &knowledge.UpsertEntryRequest{Namespace: "ns", Title: "t"}
	if err := req.Validate(); err == nil {
		t.Fatal("need body or uri")
	}
	req.URI = "https://wiki.example/runbook"
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
}
