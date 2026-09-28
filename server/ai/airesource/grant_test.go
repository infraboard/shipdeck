package airesource_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
)

func TestGrantHintDoesNotHideSearch(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "ops", airesource.KindSkill, "", true)
	var saw *airesource.Hit
	for _, h := range hits {
		if h != nil && h.Audience == airesource.AudienceOps && h.Kind == airesource.KindSkill {
			saw = h
		}
	}
	if saw == nil {
		t.Fatal("ops skill must remain searchable")
	}
	if saw.GrantHint != "needs_purpose=L3" {
		t.Fatalf("grant_hint=%q", saw.GrantHint)
	}
}

func TestGrantHintWarnings(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "ops", airesource.KindSkill, "", true)
	warn := airesource.GrantHintWarnings(hits, "L0")
	joined := strings.Join(warn, "\n")
	if !strings.Contains(joined, "L3") {
		t.Fatalf("L0 should warn L3: %v", warn)
	}
	if len(airesource.GrantHintWarnings(hits, "L3")) != 0 {
		t.Fatal("L3 must not warn")
	}
}

func TestUpsertMcpSnippetValidate(t *testing.T) {
	req := &airesource.UpsertOverlayRequest{
		Namespace: "pay",
		Kind:      airesource.KindMcpSnippet,
		Audience:  airesource.AudienceAll,
		Title:     "extra",
		Body:      `{"mcpServers":{}}`,
	}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	if req.Consume != airesource.ConsumePin {
		t.Fatalf("consume=%s", req.Consume)
	}
	req.Body = `{"SHIPDECK_API_KEY":"sd_x"}`
	if err := req.Validate(); err == nil {
		t.Fatal("key must fail")
	}
}
