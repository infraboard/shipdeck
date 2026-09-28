package airesource_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/knowledge"
)

func TestResolveApplyAudience(t *testing.T) {
	a, b, err := airesource.ResolveApplyAudience("role_dev", "")
	if err != nil || a != "dev" || b != "role_dev" {
		t.Fatalf("role_dev: %s %s %v", a, b, err)
	}
	if _, _, err := airesource.ResolveApplyAudience("", ""); err == nil {
		t.Fatal("empty must fail")
	}
	a, b, err = airesource.ResolveApplyAudience("onboarding", "")
	if err != nil || a != "all" || b != "onboarding" {
		t.Fatalf("onboarding without audience: %s %s %v", a, b, err)
	}
}

func TestBuildApplyPlan_DevDisablesOthers(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ActiveAudience != "dev" {
		t.Fatalf("active=%s", plan.ActiveAudience)
	}
	var upsert, disable []string
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "..") {
			t.Fatalf("unsafe path %s", f.Path)
		}
		if f.Mode == airesource.ApplyModeUpsert {
			upsert = append(upsert, f.Path)
			if strings.Contains(f.Path, "/skills/") || strings.Contains(f.Path, "/mcp/") || strings.HasSuffix(f.Path, ".json") {
				if strings.Contains(f.Content, "alwaysApply") {
					t.Fatalf("skills/mcp must not use alwaysApply: %s", f.Path)
				}
			} else if !strings.Contains(f.Content, "alwaysApply: true") {
				t.Fatalf("upsert should alwaysApply: %s", f.Path)
			}
		}
		if f.Mode == airesource.ApplyModeDisable {
			disable = append(disable, f.Path)
			if strings.Contains(f.Path, "/skills/") {
				continue
			}
			if !strings.Contains(f.Content, "alwaysApply: false") {
				t.Fatalf("disable should alwaysApply false: %s", f.Path)
			}
		}
		if strings.Contains(strings.ToLower(f.Content), "sk-") || strings.Contains(f.Content, "SHIPDECK_API_KEY=sd_") {
			t.Fatal("leak")
		}
	}
	if len(upsert) != 4 {
		t.Fatalf("want 4 upsert (2 rules + 2 skills), got %v", upsert)
	}
	joinedU := strings.Join(upsert, " ")
	if !strings.Contains(joinedU, "shipdeck-all.mdc") || !strings.Contains(joinedU, "shipdeck-dev.mdc") {
		t.Fatalf("upsert paths %v", upsert)
	}
	if !strings.Contains(joinedU, "shipdeck-all-default/SKILL.md") || !strings.Contains(joinedU, "shipdeck-dev-default/SKILL.md") {
		t.Fatalf("skill upsert paths %v", upsert)
	}
	joinedD := strings.Join(disable, " ")
	if !strings.Contains(joinedD, "shipdeck-test.mdc") || !strings.Contains(joinedD, "shipdeck-ops.mdc") {
		t.Fatalf("disable %v", disable)
	}
	if !strings.Contains(joinedD, "shipdeck-test-default/SKILL.md") || !strings.Contains(joinedD, "shipdeck-ops-default/SKILL.md") {
		t.Fatalf("disable skills %v", disable)
	}
	if strings.Contains(joinedD, "shipdeck-dev.mdc") {
		t.Fatal("must not disable active role")
	}
	allContent, roleContent := "", ""
	for _, f := range plan.Files {
		if strings.HasSuffix(f.Path, "shipdeck-all.mdc") {
			allContent = f.Content
		}
		if strings.HasSuffix(f.Path, "shipdeck-dev.mdc") {
			roleContent = f.Content
		}
	}
	if !strings.Contains(allContent, "角色基线") || !strings.Contains(roleContent, "研发") {
		t.Fatalf("pin body missing source markers")
	}
	if plan.Revision < 1 {
		t.Fatal("plan revision")
	}
}

func TestBuildApplyPlan_SpaceOverlayWins(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "ov-dev-std",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindStandard,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "本项目研发规范",
		Body:        "UNIQUE_SPACE_OVERLAY_BODY",
		Revision:    3,
		Enabled:     true,
	}
	hits := airesource.MergeHits(airesource.BaselineResources(), []*airesource.Resource{ov}, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	var role string
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "shipdeck-dev.mdc") && f.Mode == airesource.ApplyModeUpsert {
			role = f.Content
		}
	}
	if !strings.Contains(role, "UNIQUE_SPACE_OVERLAY_BODY") {
		t.Fatal("overlay body must appear in active role file")
	}
	if strings.Contains(role, "覆盖率、SAST") {
		t.Fatal("baseline body must not remain after space overlay")
	}
	if !strings.Contains(role, "本项目覆盖") {
		t.Fatal("source marker should say 本项目覆盖")
	}
}

func TestBuildApplyPlan_IncludesSkillPaths(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	var sawAll, sawDev bool
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "..") || strings.HasPrefix(f.Path, "/") {
			t.Fatalf("unsafe skill path %s", f.Path)
		}
		if strings.Contains(f.Path, "shipdeck-all-default/SKILL.md") && f.Mode == airesource.ApplyModeUpsert {
			sawAll = true
			if !strings.Contains(f.Content, "name: shipdeck-all-default") {
				t.Fatal("skill header")
			}
		}
		if strings.Contains(f.Path, "shipdeck-dev-default/SKILL.md") && f.Mode == airesource.ApplyModeUpsert {
			sawDev = true
		}
	}
	if !sawAll || !sawDev {
		t.Fatal("apply plan must include all + active audience skills")
	}
}

func TestBuildApplyPlan_SkipsLivePlaybook(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range plan.Files {
		if f.Mode != airesource.ApplyModeUpsert {
			continue
		}
		if strings.Contains(f.Content, "何时问平台") || strings.Contains(f.Content, "研发提问手册") {
			t.Fatalf("live playbook must not pin into %s", f.Path)
		}
	}
}

func TestBuildApplyPlan_PinPlaybookWhenBoth(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "ov-pb",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindPlaybook,
		LogicalName: airesource.LogicalNameDefault,
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumeBoth,
		Title:       "可钉提问手册",
		Body:        "PINNED_PLAYBOOK_BODY",
		Enabled:     true,
	}
	hits := airesource.MergeHits(airesource.BaselineResources(), []*airesource.Resource{ov}, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	var role string
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "shipdeck-dev.mdc") && f.Mode == airesource.ApplyModeUpsert {
			role = f.Content
		}
	}
	if !strings.Contains(role, "PINNED_PLAYBOOK_BODY") {
		t.Fatal("consume=both playbook should pin")
	}
}

func TestBuildApplyPlan_SkipsKnowledge(t *testing.T) {
	kb := airesource.HitFromKnowledge(&knowledge.Entry{
		ID:             "kb_secret",
		Namespace:      "pay",
		Title:          "不该钉盘",
		InlineMarkdown: "KNOWLEDGE_MUST_NOT_PIN",
		Enabled:        true,
	}, true)
	hits := append(airesource.MergeHits(airesource.BaselineResources(), nil, "dev", "", "", true), kb)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range plan.Files {
		if strings.Contains(f.Content, "KNOWLEDGE_MUST_NOT_PIN") {
			t.Fatalf("knowledge must not be pinned: %s", f.Path)
		}
	}
}

func TestBuildApplyPlan_RequiresAudience(t *testing.T) {
	_, err := airesource.BuildApplyPlan("pay", "cursor", "", "", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestPinLayoutWhitelist(t *testing.T) {
	for _, l := range airesource.DefaultPinLayouts() {
		for _, p := range []string{l.AllPath, l.RolePath, l.SkillPath, l.McpPath} {
			if p == "" || strings.Contains(p, "..") || strings.HasPrefix(p, "/") {
				t.Fatalf("bad path %s", p)
			}
		}
		if !strings.HasPrefix(l.McpPath, ".shipdeck/mcp/") {
			t.Fatalf("mcp snippet must stay under .shipdeck/mcp/: %s", l.McpPath)
		}
		if strings.Contains(l.McpPath, ".cursor/mcp.json") {
			t.Fatal("must not write user MCP wiring file")
		}
	}
}

func TestAllowedPinPath(t *testing.T) {
	if !airesource.IsAllowedPinPath("AGENTS.md") {
		t.Fatal("AGENTS.md should be allowed")
	}
	if airesource.IsAllowedPinPath("../.ssh/id_rsa") {
		t.Fatal(".. must be rejected")
	}
	if airesource.IsAllowedPinPath("/etc/passwd") {
		t.Fatal("abs path must be rejected")
	}
}

func TestBuildApplyPlan_OnboardingWithoutAudience(t *testing.T) {
	hits := airesource.MergeHits(airesource.BaselineResources(), nil, "all", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "onboarding", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ActiveAudience != "all" || plan.Bundle != "onboarding" {
		t.Fatalf("active=%s bundle=%s", plan.ActiveAudience, plan.Bundle)
	}
	var upsert, disable []string
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "..") {
			t.Fatalf("unsafe path %s", f.Path)
		}
		if f.Mode == airesource.ApplyModeUpsert {
			upsert = append(upsert, f.Path)
		}
		if f.Mode == airesource.ApplyModeDisable {
			disable = append(disable, f.Path)
		}
	}
	joinedU := strings.Join(upsert, " ")
	if !strings.Contains(joinedU, "shipdeck-all.mdc") || !strings.Contains(joinedU, "shipdeck-all-default/SKILL.md") {
		t.Fatalf("onboarding upsert %v", upsert)
	}
	if strings.Contains(joinedU, "shipdeck-dev.mdc") || strings.Contains(joinedU, "shipdeck-test.mdc") || strings.Contains(joinedU, "shipdeck-ops.mdc") {
		t.Fatalf("onboarding must not pin job role rules: %v", upsert)
	}
	joinedD := strings.Join(disable, " ")
	if !strings.Contains(joinedD, "shipdeck-dev.mdc") || !strings.Contains(joinedD, "shipdeck-test.mdc") || !strings.Contains(joinedD, "shipdeck-ops.mdc") {
		t.Fatalf("must disable job roles: %v", disable)
	}
	if !strings.Contains(strings.Join(plan.Warnings, "\n"), "我是研发/测试/运维") {
		t.Fatalf("warnings %v", plan.Warnings)
	}
}

func TestBuildApplyPlan_McpSnippet(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "snip-dev",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   "pay",
		Kind:        airesource.KindMcpSnippet,
		LogicalName: "extra",
		Audience:    airesource.AudienceDev,
		Consume:     airesource.ConsumePin,
		Title:       "额外 MCP",
		Body:        `{"mcpServers":{"demo":{"command":"npx"}}}`,
		Enabled:     true,
	}
	hits := airesource.MergeHits(airesource.BaselineResources(), []*airesource.Resource{ov}, "dev", "", "", true)
	plan, err := airesource.BuildApplyPlan("pay", "cursor", "role_dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	var saw string
	for _, f := range plan.Files {
		if strings.Contains(f.Path, "..") {
			t.Fatalf("unsafe %s", f.Path)
		}
		if strings.Contains(f.Path, ".cursor/mcp.json") {
			t.Fatal("must not overwrite user mcp.json")
		}
		if strings.HasSuffix(f.Path, "shipdeck-dev-extra.json") {
			saw = f.Path
			if f.Mode != airesource.ApplyModeCreateOnly {
				t.Fatalf("mode %s want create_only", f.Mode)
			}
			if !strings.Contains(f.Content, `"mcpServers"`) {
				t.Fatal("snippet body missing")
			}
		}
	}
	if saw != ".shipdeck/mcp/shipdeck-dev-extra.json" {
		t.Fatalf("mcp path %q", saw)
	}
}

func TestBuildApplyPlan_McpSnippetRejectsKey(t *testing.T) {
	ov := &airesource.Resource{
		ID:          "snip-leak",
		OwnerScope:  airesource.OwnerScopeNamespace,
		Kind:        airesource.KindMcpSnippet,
		LogicalName: "leak",
		Audience:    airesource.AudienceAll,
		Consume:     airesource.ConsumePin,
		Title:       "leak",
		Body:        `{"env":{"SHIPDECK_API_KEY":"sd_live_xxx"}}`,
		Enabled:     true,
	}
	hits := []*airesource.Hit{{
		ID: ov.ID, Kind: ov.Kind, LogicalName: ov.LogicalName, Audience: ov.Audience, Title: ov.Title, Body: ov.Body, Enabled: true,
	}}
	if _, err := airesource.BuildApplyPlan("pay", "cursor", "onboarding", "", hits); err == nil {
		t.Fatal("key leak must fail")
	}
}

func TestValidateMcpSnippetBody(t *testing.T) {
	if err := airesource.ValidateMcpSnippetBody(`{"mcpServers":{}}`); err != nil {
		t.Fatal(err)
	}
	if err := airesource.ValidateMcpSnippetBody("not json"); err == nil {
		t.Fatal("must reject non-json")
	}
	if err := airesource.ValidateMcpSnippetBody(`{"SHIPDECK_API_KEY":"sd_x"}`); err == nil {
		t.Fatal("must reject key")
	}
}
