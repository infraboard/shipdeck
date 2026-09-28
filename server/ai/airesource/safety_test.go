package airesource_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
)

func TestSafetyFloorRejectsStrippedBody(t *testing.T) {
	req := &airesource.UpsertOverlayRequest{
		Namespace: "pay",
		Kind:      airesource.KindStandard,
		Audience:  airesource.AudienceAll,
		Title:     "全员底线",
		Body:      "本项目随便写，不提安全",
	}
	if err := req.Validate(); err == nil {
		t.Fatal("must keep safety clauses")
	}
}

func TestSafetyFloorRejectsDisable(t *testing.T) {
	off := false
	req := &airesource.UpsertOverlayRequest{
		Namespace: "pay",
		Kind:      airesource.KindStandard,
		Audience:  airesource.AudienceAll,
		Title:     "全员底线",
		Body:      airesource.BaselineByID(airesource.BaselineID(airesource.KindStandard, airesource.AudienceAll, airesource.LogicalNameDefault)).Body,
		Enabled:   &off,
	}
	if err := req.Validate(); err == nil {
		t.Fatal("must not disable safety floor")
	}
}

func TestSafetyFloorAllowsAppend(t *testing.T) {
	base := airesource.BaselineByID(airesource.BaselineID(airesource.KindStandard, airesource.AudienceAll, airesource.LogicalNameDefault))
	req := &airesource.UpsertOverlayRequest{
		Namespace: "pay",
		Kind:      airesource.KindStandard,
		Audience:  airesource.AudienceAll,
		Title:     "全员底线",
		Body:      base.Body + "\n- 本空间额外：联系人是值班群。\n",
	}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestMergeHits_DisabledSkillStaysVisible(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "ov-off",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindSkill,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "研发交付技能",
		Body:        "off",
		Enabled:     false,
	}
	hits := airesource.MergeHits(airesource.BaselineResources(), []*airesource.Resource{ov}, "dev", airesource.KindSkill, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "dev" && h.Kind == airesource.KindSkill {
			found = h
		}
	}
	if found == nil || found.Enabled {
		t.Fatalf("disabled overlay must still be listed: %+v", found)
	}
}

func TestMergeHits_SafetyFloorIgnoreDisable(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "ov-all-off",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceAll,
		Consume:     airesource.ConsumeBoth,
		Title:       "全员底线",
		Body:        "gone",
		Enabled:     false,
	}
	hits := airesource.MergeHits(airesource.BaselineResources(), []*airesource.Resource{ov}, "all", airesource.KindStandard, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "all" && h.Kind == airesource.KindStandard {
			found = h
		}
	}
	if found == nil || !found.Enabled {
		t.Fatal("safety floor must ignore disable overlay")
	}
	if !strings.Contains(found.Body, "API Key") {
		t.Fatal("baseline body must remain")
	}
}

func TestAppendPeerTitles(t *testing.T) {
	primary := airesource.ComposeHits(airesource.BaselineResources(), nil, nil, "test", "", "", true)
	out := airesource.AppendPeerTitles(airesource.BaselineResources(), nil, nil, "test", "", "", primary)
	var sawOpsTitle, opsHasBody, testHasBody bool
	for _, h := range out {
		if h.Audience == "ops" && h.Kind == airesource.KindStandard {
			sawOpsTitle = true
			if h.BodyElided && h.Body == "" {
				// ok
			} else {
				t.Fatalf("ops should be title-only: %+v", h)
			}
		}
		if h.Audience == "ops" && h.Body != "" {
			opsHasBody = true
		}
		if h.Audience == "test" && h.Kind == airesource.KindStandard && h.Body != "" {
			testHasBody = true
		}
	}
	if !sawOpsTitle {
		t.Fatal("test search should see ops titles")
	}
	if opsHasBody {
		t.Fatal("peer body must be elided")
	}
	if !testHasBody {
		t.Fatal("current role body must remain")
	}
}
