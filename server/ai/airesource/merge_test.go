package airesource_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
)

func TestMatchesAudienceFilter(t *testing.T) {
	if !airesource.MatchesAudienceFilter("test", "test") {
		t.Fatal("exact")
	}
	if !airesource.MatchesAudienceFilter("all", "test") {
		t.Fatal("all should attach to test search")
	}
	if airesource.MatchesAudienceFilter("dev", "test") {
		t.Fatal("dev must not leak into test")
	}
	if !airesource.MatchesAudienceFilter("dev", "") {
		t.Fatal("empty filter includes all")
	}
}

func TestMergeHits_EmptySpaceGetsBaselines(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "test", "", "", true)
	var sawAll, sawTest, sawDev bool
	for _, h := range hits {
		if h.Audience == "all" {
			sawAll = true
			if h.OwnerScope != airesource.OwnerScopeRole {
				t.Fatalf("all should be role baseline, got %s", h.OwnerScope)
			}
		}
		if h.Audience == "test" {
			sawTest = true
		}
		if h.Audience == "dev" {
			sawDev = true
		}
	}
	if !sawAll || !sawTest {
		t.Fatal("test search must include all + test baselines")
	}
	if sawDev {
		t.Fatal("test search must not include dev baseline")
	}
}

func TestMergeHits_SpaceWinsSameKey(t *testing.T) {
	base := airesource.BaselineResources()
	overlay := &airesource.Resource{
		ID:          "res_space_dev",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "本空间覆盖率 80%",
		Body:        "覆盖率必须 ≥ 80%",
		Revision:    2,
		Enabled:     true,
	}
	hits := airesource.MergeHits(base, []*airesource.Resource{overlay}, "dev", airesource.KindStandard, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "dev" && h.Kind == airesource.KindStandard {
			found = h
		}
	}
	if found == nil {
		t.Fatal("missing dev standard")
	}
	if !found.Overridden || found.OwnerScope != airesource.OwnerScopeNamespace {
		t.Fatalf("want space win, got %+v", found)
	}
	if found.Body != overlay.Body || found.Title != overlay.Title {
		t.Fatalf("body/title not overlay: %+v", found)
	}
	if found.BaselineID != airesource.BaselineID(airesource.KindStandard, "dev", airesource.LogicalNameDefault) {
		t.Fatalf("baseline id lost: %s", found.BaselineID)
	}
}

func TestParseBaselineID(t *testing.T) {
	kind, audience, name, err := airesource.ParseBaselineID("role.standard.dev.default")
	if err != nil || kind != "standard" || audience != "dev" || name != "default" {
		t.Fatalf("%s %s %s %v", kind, audience, name, err)
	}
	if _, _, _, err := airesource.ParseBaselineID("res_abc"); err == nil {
		t.Fatal("non-baseline must fail")
	}
}

func TestComposeHits_PlatformWinsOverBuiltin(t *testing.T) {
	plat := &airesource.Resource{
		ID:          "base_plat_dev",
		OwnerScope:  airesource.OwnerScopeRole,
		Namespace:   airesource.PlatformNamespace,
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "平台改过的研发规范",
		Body:        "PLATFORM_BASELINE_BODY",
		Revision:    2,
		Enabled:     true,
	}
	hits := airesource.ComposeHits(airesource.BaselineResources(), []*airesource.Resource{plat}, nil, "dev", airesource.KindStandard, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "dev" && h.Kind == airesource.KindStandard {
			found = h
		}
	}
	if found == nil {
		t.Fatal("missing dev standard")
	}
	if !found.PlatformEdited || found.Overridden {
		t.Fatalf("want platform edit without space overlay, got %+v", found)
	}
	if found.Body != plat.Body || found.PlatformID != plat.ID {
		t.Fatalf("platform body/id: %+v", found)
	}
	if found.BaselineID != airesource.BaselineID(airesource.KindStandard, "dev", airesource.LogicalNameDefault) {
		t.Fatalf("baseline id lost: %s", found.BaselineID)
	}
}

func TestComposeHits_SpaceWinsOverPlatform(t *testing.T) {
	plat := &airesource.Resource{
		ID:          "base_plat_dev",
		OwnerScope:  airesource.OwnerScopeRole,
		Namespace:   airesource.PlatformNamespace,
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "平台改过的研发规范",
		Body:        "PLATFORM_BASELINE_BODY",
		Revision:    2,
		Enabled:     true,
	}
	space := &airesource.Resource{
		ID:          "res_space_dev",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "本空间覆盖率 80%",
		Body:        "UNIQUE_SPACE_OVERLAY_BODY",
		Revision:    3,
		Enabled:     true,
	}
	hits := airesource.ComposeHits(airesource.BaselineResources(), []*airesource.Resource{plat}, []*airesource.Resource{space}, "dev", airesource.KindStandard, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "dev" && h.Kind == airesource.KindStandard {
			found = h
		}
	}
	if found == nil {
		t.Fatal("missing")
	}
	if !found.Overridden || found.Body != space.Body {
		t.Fatalf("space must win over platform: %+v", found)
	}
	if !found.PlatformEdited || found.PlatformID != plat.ID {
		t.Fatal("platform edited flag should remain under space overlay")
	}
}

func TestComposeHits_RevertPlatformRestoresBuiltin(t *testing.T) {
	hits := airesource.ComposeHits(airesource.BaselineResources(), nil, nil, "dev", airesource.KindStandard, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.Audience == "dev" && h.Kind == airesource.KindStandard {
			found = h
		}
	}
	if found == nil || found.PlatformEdited {
		t.Fatalf("want builtin: %+v", found)
	}
	if !strings.Contains(found.Body, "覆盖率、SAST") {
		t.Fatalf("builtin body missing: %s", found.Body)
	}
}

func TestComposeHits_PlatformExtraSkill(t *testing.T) {
	plat := &airesource.Resource{
		ID:          "base_skill_foo",
		OwnerScope:  airesource.OwnerScopeRole,
		Namespace:   airesource.PlatformNamespace,
		Kind:        airesource.KindSkill,
		LogicalName: "foo",
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "额外技能",
		Body:        "EXTRA_SKILL_BODY",
		Revision:    1,
		Enabled:     true,
	}
	hits := airesource.ComposeHits(airesource.BaselineResources(), []*airesource.Resource{plat}, nil, "dev", airesource.KindSkill, "", true)
	var found *airesource.Hit
	for _, h := range hits {
		if h.LogicalName == "foo" {
			found = h
		}
	}
	if found == nil || !found.PlatformEdited || found.BaselineID != "" {
		t.Fatalf("extra skill: %+v", found)
	}
	if found.Body != plat.Body {
		t.Fatal("extra skill body")
	}
}

func TestMergeHits_Query(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "", "", "覆盖率", true)
	if len(hits) == 0 {
		t.Fatal("expected coverage-related hits")
	}
	for _, h := range hits {
		if h.Audience != "dev" && h.Audience != "all" && h.Audience != "test" {
			t.Fatalf("覆盖率 unexpected audience %s", h.Audience)
		}
	}
}
