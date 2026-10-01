package artifact

import "testing"

func TestSelectReportRawRef(t *testing.T) {
	reports := []EvidenceReport{
		{Name: "diff", Title: "增量覆盖", Sort: 0, RawRef: "osf://diff"},
		{Name: "full", Title: "全量覆盖", Sort: 1, RawRef: "osf://full"},
	}
	got, err := SelectReportRawRef("osf://diff", reports, "")
	if err != nil || got != "osf://diff" {
		t.Fatalf("primary: %q %v", got, err)
	}
	got, err = SelectReportRawRef("osf://diff", reports, "full")
	if err != nil || got != "osf://full" {
		t.Fatalf("named: %q %v", got, err)
	}
	if _, err := SelectReportRawRef("osf://diff", reports, "missing"); err == nil {
		t.Fatal("missing name should fail")
	}
	if _, err := SelectReportRawRef("", nil, ""); err == nil {
		t.Fatal("empty primary should fail")
	}
	sast, err := SelectReportRawRef("osf://sast", nil, "")
	if err != nil || sast != "osf://sast" {
		t.Fatalf("single: %q %v", sast, err)
	}
	got, err = SelectReportRawRef("osf://stale", reports, "")
	if err != nil || got != "osf://diff" {
		t.Fatalf("child table wins: %q %v", got, err)
	}
}

func TestValidateReportsRejectsBadRef(t *testing.T) {
	req := &ReportEvidenceRequest{
		Kind:      EVIDENCE_COVERAGE,
		Digest:    "sha256:abc",
		Namespace: "default",
		Reports: []EvidenceReportInput{
			{Name: "diff", Title: "增量覆盖", RawRef: "/tmp/a.html"},
		},
	}
	req.Normalize()
	if err := req.Validate(); err == nil {
		t.Fatal("local path must be rejected")
	}
	dup := &ReportEvidenceRequest{
		Kind:      EVIDENCE_SAST,
		Digest:    "sha256:abc",
		Namespace: "default",
		Reports: []EvidenceReportInput{
			{Name: "a", RawRef: "osf://a"},
			{Name: "a", RawRef: "osf://b"},
		},
	}
	dup.Normalize()
	if err := dup.Validate(); err == nil {
		t.Fatal("duplicate name must be rejected")
	}
}

func TestNormalizeReportsPromotesPrimary(t *testing.T) {
	req := &ReportEvidenceRequest{
		Kind:      EVIDENCE_COVERAGE,
		Digest:    "sha256:abc",
		Namespace: "default",
		Reports: []EvidenceReportInput{
			{Name: "full", Title: "全量覆盖", Sort: 1, RawRef: "osf://full"},
			{Name: "diff", Title: "增量覆盖", Sort: 0, RawRef: "osf://diff"},
		},
	}
	req.Normalize()
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	if req.RawRef != "osf://diff" {
		t.Fatalf("primary raw_ref = %s", req.RawRef)
	}
	if req.Reports[0].Name != "diff" || req.Reports[1].Name != "full" {
		t.Fatalf("order: %+v", req.Reports)
	}
}
