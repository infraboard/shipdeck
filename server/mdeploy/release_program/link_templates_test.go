package releaseprogram_test

import (
	"strings"
	"testing"

	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestBuiltinLinkTemplateSeeds(t *testing.T) {
	seeds := releaseprogram.BuiltinLinkTemplateSeeds()
	if len(seeds) < 2 {
		t.Fatalf("expected builtin templates, got %d", len(seeds))
	}
	for _, tpl := range seeds {
		if tpl.Id == "" || tpl.Name == "" {
			t.Fatalf("invalid seed: %+v", tpl)
		}
		if len(tpl.Members) < 2 {
			t.Fatalf("template %s needs at least 2 member slots", tpl.Id)
		}
	}
}

func TestBuiltinLinkTemplateIDIsNamespaced(t *testing.T) {
	id := releaseprogram.BuiltinLinkTemplateID("proj-a", releaseprogram.BuiltinSeedParallelCanary)
	if id != "proj-a:parallel-canary" {
		t.Fatalf("got %q", id)
	}
	other := releaseprogram.BuiltinLinkTemplateID("proj-b", releaseprogram.BuiltinSeedParallelCanary)
	if id == other {
		t.Fatal("different namespaces must not share primary key")
	}
	seeds := releaseprogram.BuiltinLinkTemplateSeeds()
	rows := releaseprogram.MaterializeBuiltinSeeds("ns1")
	if len(rows) != len(seeds) {
		t.Fatalf("materialize size %d != seeds %d", len(rows), len(seeds))
	}
	for _, row := range rows {
		if row.Namespace != "ns1" || !strings.HasPrefix(row.Id, "ns1:") {
			t.Fatalf("bad materialized row: %+v", row)
		}
	}
}

func TestCreateLinkTemplateRequestValidate(t *testing.T) {
	req := &releaseprogram.CreateLinkTemplateRequest{
		Name: "test",
		Members: []releaseprogram.LinkTemplateMember{
			{Order: 0, Phase: "core"},
		},
	}
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for single member")
	}
	req.Members = append(req.Members, releaseprogram.LinkTemplateMember{Order: 0, Phase: "core"})
	req.DefaultSessionType = string(releasesession.SESSION_DIRECT)
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for invalid session type")
	}
	req.DefaultSessionType = string(releasesession.SESSION_CANARY)
	req.EntryPhase = "missing"
	if err := req.Validate(); err == nil {
		t.Fatal("expected error for invalid entry_phase")
	}
	req.EntryPhase = "core"
	req.DefaultSessionType = string(releasesession.SESSION_GRAY)
	if err := req.Validate(); err == nil {
		t.Fatal("expected error: gray is phase, not link-template formal type")
	}
}

func TestDefaultReleaseProgramCatalog(t *testing.T) {
	cat := releaseprogram.DefaultReleaseProgramCatalog()
	if len(cat.Statuses) == 0 || len(cat.Phases) == 0 {
		t.Fatal("expected static catalog fields")
	}
	if cat.LinkTemplates != nil {
		t.Fatal("link_templates should be loaded from DB, not static catalog")
	}
}
