package apprelease

import "testing"

func TestMergeAutoLatestBindingsKeepsSession(t *testing.T) {
	no := uint64(3)
	got := MergeAutoLatestBindings(
		[]ServiceBinding{{
			ServiceId: "svc", ArtifactId: "old", SessionId: "sess-1", DeployUnitId: "unit-1", ConfigReleaseNo: &no,
		}},
		[]ServiceBinding{{ServiceId: "svc", ArtifactId: "new"}},
	)
	if len(got) != 1 || got[0].ArtifactId != "new" || got[0].SessionId != "sess-1" || got[0].DeployUnitId != "unit-1" {
		t.Fatalf("%+v", got)
	}
	if got[0].ConfigReleaseNo == nil || *got[0].ConfigReleaseNo != 3 {
		t.Fatalf("config release: %+v", got[0].ConfigReleaseNo)
	}
}

func TestAnnotateBindingGit(t *testing.T) {
	rel := &ApplicationRelease{
		Stages: []ReleaseStage{{
			Bindings: []ServiceBinding{
				{ServiceId: "a", ArtifactId: "art-1"},
				{ServiceId: "b", ArtifactId: " missing "},
				{ServiceId: "c", ArtifactId: "art-2"},
			},
		}},
	}
	AnnotateBindingGit(rel, map[string]ArtifactGit{
		"art-1":   {Ref: "main", Sha: "82f33adc0324"},
		"missing": {Ref: "", Sha: ""},
	})
	if rel.Stages[0].Bindings[0].GitRef != "main" || rel.Stages[0].Bindings[0].GitSha != "82f33adc0324" {
		t.Fatalf("art-1: %+v", rel.Stages[0].Bindings[0])
	}
	if rel.Stages[0].Bindings[1].GitRef != "" || rel.Stages[0].Bindings[1].GitSha != "" {
		t.Fatalf("blank artifact should stay empty: %+v", rel.Stages[0].Bindings[1])
	}
	if rel.Stages[0].Bindings[2].GitRef != "" {
		t.Fatalf("unknown artifact should stay empty: %+v", rel.Stages[0].Bindings[2])
	}
}
