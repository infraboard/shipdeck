package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestSameLineage(t *testing.T) {
	t.Parallel()
	up := apprelease.ArtifactLineageView{Id: "a1", Digest: "sha256:aaa"}
	if !apprelease.SameLineage(up, up) {
		t.Fatal("same id")
	}
	if !apprelease.SameLineage(up, apprelease.ArtifactLineageView{Id: "a2", Digest: "sha256:aaa"}) {
		t.Fatal("same digest")
	}
	if !apprelease.SameLineage(up, apprelease.ArtifactLineageView{Id: "a2", PromotedFromId: "a1"}) {
		t.Fatal("promoted_from")
	}
	if apprelease.SameLineage(up, apprelease.ArtifactLineageView{Id: "a2", Digest: "sha256:bbb"}) {
		t.Fatal("different digest should fail")
	}
	if apprelease.SameLineage(up, apprelease.ArtifactLineageView{}) {
		t.Fatal("empty candidate")
	}
}

func TestLineageMissingServices(t *testing.T) {
	t.Parallel()
	prev := []apprelease.ServiceBinding{
		{ServiceId: "pay", ArtifactId: "dev-pay"},
		{ServiceId: "user", ArtifactId: "dev-user"},
	}
	arts := map[string]apprelease.ArtifactLineageView{
		"dev-pay":  {Id: "dev-pay", Digest: "sha256:p1"},
		"dev-user": {Id: "dev-user", Digest: "sha256:u1"},
		"test-pay": {Id: "test-pay", Digest: "sha256:p1", PromotedFromId: "dev-pay"},
		"old-user": {Id: "old-user", Digest: "sha256:other"},
	}
	next := []apprelease.ServiceBinding{
		{ServiceId: "pay", ArtifactId: "test-pay"},
		{ServiceId: "user", ArtifactId: "old-user"},
	}
	miss := apprelease.LineageMissingServices(prev, next, arts)
	if len(miss) != 1 || miss[0] != "user" {
		t.Fatalf("want [user], got %#v", miss)
	}
	miss = apprelease.LineageMissingServices(prev, nil, arts)
	if len(miss) != 2 {
		t.Fatalf("empty next should miss both, got %#v", miss)
	}
}

func TestPrevStage(t *testing.T) {
	t.Parallel()
	rel := &apprelease.ApplicationRelease{
		Stages: []apprelease.ReleaseStage{
			{StageKey: "dev", Order: 1},
			{StageKey: "test", Order: 2},
			{StageKey: "prod", Order: 3},
		},
	}
	if p := apprelease.PrevStage(rel, &rel.Stages[0]); p != nil {
		t.Fatal("first has no prev")
	}
	if p := apprelease.PrevStage(rel, &rel.Stages[1]); p == nil || p.StageKey != "dev" {
		t.Fatalf("test prev=%v", p)
	}
	if p := apprelease.PrevStage(rel, &rel.Stages[2]); p == nil || p.StageKey != "test" {
		t.Fatalf("prod prev=%v", p)
	}
}
