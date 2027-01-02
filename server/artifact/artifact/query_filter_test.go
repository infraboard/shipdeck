package artifact

import (
	"testing"
	"time"
)

func TestEvidenceTableCoreKinds(t *testing.T) {
	want := map[EVIDENCE_KIND]string{
		EVIDENCE_UNIT_TEST:    "mflow_artifact_unit_tests",
		EVIDENCE_COVERAGE:     "mflow_artifact_coverage",
		EVIDENCE_CODE_QUALITY: "mflow_artifact_code_qualities",
		EVIDENCE_SAST:         "mflow_artifact_sasts",
		EVIDENCE_SCA:          "mflow_artifact_scas",
		EVIDENCE_IMAGE_SCAN:   "mflow_artifact_image_scans",
	}
	for kind, table := range want {
		if got := EvidenceTable(kind); got != table {
			t.Fatalf("EvidenceTable(%s)=%q, want %s", kind, got, table)
		}
	}
	if EvidenceTable(EVIDENCE_KIND("nope")) != "" {
		t.Fatal("unknown kind should be empty")
	}
}

func TestValidEvalResult(t *testing.T) {
	for _, v := range []string{"pass", "warn", "fail", "off", "PASS"} {
		if !ValidEvalResult(v) {
			t.Fatalf("expected valid: %s", v)
		}
	}
	for _, v := range []string{"", "ok", "blocked"} {
		if ValidEvalResult(v) {
			t.Fatalf("expected invalid: %s", v)
		}
	}
}

func TestLatestPerDeployTargetPinWins(t *testing.T) {
	now := time.Now()
	olderPinned := &AppArtifact{
		Id:                    "old",
		CreateAt:              now.Add(-time.Hour),
		Pinned:                true,
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc", EnvironmentId: "env"},
	}
	newer := &AppArtifact{
		Id:                    "new",
		CreateAt:              now,
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc", EnvironmentId: "env"},
	}
	other := &AppArtifact{
		Id:                    "other",
		CreateAt:              now,
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc2", EnvironmentId: "env"},
	}
	skipped := &AppArtifact{
		Id:                    "skip",
		CreateAt:              now,
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc", EnvironmentId: ""},
	}
	got := LatestPerDeployTarget([]*AppArtifact{newer, olderPinned, other, skipped, nil})
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	byID := map[string]bool{}
	for _, item := range got {
		byID[item.Id] = true
	}
	if !byID["old"] || !byID["other"] {
		t.Fatalf("unexpected set: %+v", byID)
	}
}

func TestLatestPerDeployTargetNewerWins(t *testing.T) {
	now := time.Now()
	a := &AppArtifact{
		Id:                    "a",
		CreateAt:              now.Add(-time.Minute),
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc", EnvironmentId: "env"},
	}
	b := &AppArtifact{
		Id:                    "b",
		CreateAt:              now,
		CreateAppArtifactSpec: CreateAppArtifactSpec{ServiceId: "svc", EnvironmentId: "env"},
	}
	got := LatestPerDeployTarget([]*AppArtifact{a, b})
	if len(got) != 1 || got[0].Id != "b" {
		t.Fatalf("want newer b, got %+v", got)
	}
}

func TestDefaultCatalogOpsEnums(t *testing.T) {
	c := DefaultCatalog()
	if len(c.EvalResults) != 4 {
		t.Fatalf("eval_results=%d", len(c.EvalResults))
	}
	if len(c.DurationWindows) == 0 {
		t.Fatal("duration_windows empty")
	}
	if len(c.VulnFilters) != 3 {
		t.Fatalf("vuln_filters=%d", len(c.VulnFilters))
	}
	if len(c.VulnHist) != 4 {
		t.Fatalf("vuln_hist=%d", len(c.VulnHist))
	}
	if len(c.CoreEvidenceKinds) != 6 {
		t.Fatalf("core_evidence_kinds=%d", len(c.CoreEvidenceKinds))
	}
	if len(c.Criticalities) == 0 {
		t.Fatal("criticalities empty")
	}
}

func TestBumpEvalStatus(t *testing.T) {
	rows := EmptyEvalStatuses()
	BumpEvalStatus(rows, QUALITY_EVAL_FAIL)
	BumpEvalStatus(rows, QUALITY_EVAL_FAIL)
	found := false
	for _, row := range rows {
		if row.Kind == string(QUALITY_EVAL_FAIL) {
			found = true
			if row.Count != 2 {
				t.Fatalf("fail count=%d", row.Count)
			}
		}
	}
	if !found {
		t.Fatal("fail row missing")
	}
}

func TestVulnHistKind(t *testing.T) {
	if VulnHistKind(0) != VulnHistZero || VulnHistKind(-1) != VulnHistZero {
		t.Fatal("zero")
	}
	if VulnHistKind(1) != VulnHist1to4 || VulnHistKind(4) != VulnHist1to4 {
		t.Fatal("1-4")
	}
	if VulnHistKind(5) != VulnHist5to9 || VulnHistKind(9) != VulnHist5to9 {
		t.Fatal("5-9")
	}
	if VulnHistKind(10) != VulnHistGte10 {
		t.Fatal("gte10")
	}
	if VulnHistMinCritical(VulnHist1to4) != 1 || VulnHistMinCritical(VulnHistGte10) != 10 {
		t.Fatal("min")
	}
	rows := EmptyVulnHist()
	BumpVulnHist(rows, VulnHistKind(3))
	BumpVulnHist(rows, VulnHistKind(12))
	got := map[string]int64{}
	for _, row := range rows {
		got[row.Kind] = row.Count
	}
	if got[VulnHist1to4] != 1 || got[VulnHistGte10] != 1 {
		t.Fatalf("%+v", got)
	}
}
