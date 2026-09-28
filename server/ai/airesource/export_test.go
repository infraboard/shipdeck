package airesource_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
)

func TestBuildExportBundle_PathsUnderShipdeck(t *testing.T) {
	hits := []*airesource.Hit{
		{
			ID: "role.standard.all.default", Kind: airesource.KindStandard, Audience: airesource.AudienceAll,
			LogicalName: "default", Title: "全员", Body: "API Key\n门禁\n审批\n", Enabled: true, Consume: airesource.ConsumePin, Revision: 1,
		},
		{
			ID: "role.playbook.dev.default", Kind: airesource.KindPlaybook, Audience: airesource.AudienceDev,
			LogicalName: "default", Title: "研发手册", Body: "先看流水线", Enabled: true, Consume: airesource.ConsumeLive, Revision: 2,
		},
		{
			ID: "role.skill.dev.default", Kind: airesource.KindSkill, Audience: airesource.AudienceDev,
			LogicalName: "default", Title: "研发 skill", Body: "skill body", Enabled: true, Consume: airesource.ConsumePin, Revision: 1,
		},
		{
			ID: "ns.mcp", Kind: airesource.KindMcpSnippet, Audience: airesource.AudienceAll,
			LogicalName: "extra", Title: "extra mcp", Body: `{"mcpServers":{}}`, Enabled: true, Consume: airesource.ConsumePin,
		},
		{
			ID: "kb1", Kind: airesource.KindKnowledge, Audience: airesource.AudienceAll,
			Title: "知识", Body: "secret runbook", Enabled: true,
		},
	}
	bundle, err := airesource.BuildExportBundle("pay", "dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Format != "team_repo_snippet" {
		t.Fatalf("format=%s", bundle.Format)
	}
	if bundle.Revision != 2 {
		t.Fatalf("revision=%d", bundle.Revision)
	}
	paths := map[string]bool{}
	for _, f := range bundle.Files {
		paths[f.Path] = true
		if !strings.HasPrefix(f.Path, "shipdeck/") {
			t.Fatalf("path outside shipdeck/: %s", f.Path)
		}
		if strings.Contains(f.Path, "skills/") && !strings.Contains(f.Path, "shipdeck/skills/") {
			t.Fatalf("skill path collision risk: %s", f.Path)
		}
	}
	if !paths["shipdeck/all/standard__default.md"] {
		t.Fatalf("missing all standard: %#v", paths)
	}
	if !paths["shipdeck/dev/playbook__default.md"] {
		t.Fatalf("missing playbook: %#v", paths)
	}
	if !paths["shipdeck/skills/dev/default.md"] {
		t.Fatalf("missing skill: %#v", paths)
	}
	if !paths["shipdeck/mcp/extra.json"] {
		t.Fatalf("missing mcp: %#v", paths)
	}
	for _, f := range bundle.Files {
		if f.Kind == airesource.KindKnowledge {
			t.Fatal("knowledge must not export")
		}
	}
	foundLiveNote := false
	for _, f := range bundle.Files {
		if f.Kind == airesource.KindPlaybook && strings.Contains(f.Note, "live") {
			foundLiveNote = true
		}
	}
	if !foundLiveNote {
		t.Fatal("expected live note on playbook")
	}
}

func TestBuildExportBundle_RejectsKey(t *testing.T) {
	hits := []*airesource.Hit{
		{
			ID: "bad", Kind: airesource.KindMcpSnippet, Audience: airesource.AudienceAll,
			LogicalName: "bad", Title: "bad", Body: `{"SHIPDECK_API_KEY":"sd_x"}`, Enabled: true,
		},
	}
	if _, err := airesource.BuildExportBundle("pay", "", "", hits); err == nil {
		t.Fatal("expected key rejection")
	}
}

func TestBuildExportBundle_SkipsDisabledAndOpsWhenDev(t *testing.T) {
	hits := []*airesource.Hit{
		{
			ID: "ops", Kind: airesource.KindStandard, Audience: airesource.AudienceOps,
			LogicalName: "default", Title: "运维", Body: "ops body", Enabled: true, Consume: airesource.ConsumePin,
		},
		{
			ID: "off", Kind: airesource.KindStandard, Audience: airesource.AudienceDev,
			LogicalName: "off", Title: "关", Body: "off", Enabled: false, Consume: airesource.ConsumePin,
		},
		{
			ID: "dev", Kind: airesource.KindStandard, Audience: airesource.AudienceDev,
			LogicalName: "default", Title: "研发", Body: "dev body", Enabled: true, Consume: airesource.ConsumePin,
		},
	}
	bundle, err := airesource.BuildExportBundle("pay", "dev", "", hits)
	if err != nil {
		t.Fatal(err)
	}
	if len(bundle.Files) != 1 {
		t.Fatalf("want 1 file, got %d %#v", len(bundle.Files), bundle.Files)
	}
	if bundle.Files[0].Audience != airesource.AudienceDev {
		t.Fatalf("audience=%s", bundle.Files[0].Audience)
	}
}
