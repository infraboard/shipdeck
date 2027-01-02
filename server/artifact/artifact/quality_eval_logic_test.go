package artifact

import (
	"strings"
	"testing"
	"time"
)

func TestEvaluateAgainstProfileUnitTest(t *testing.T) {
	profile := DefaultQualityProfiles()[2] // medium
	latest := map[string]*EvidenceSummary{
		"unit_test": {
			Kind: EVIDENCE_UNIT_TEST, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics:    map[string]any{"failed": 0, "pass_rate": 0.95},
			RecordedAt: time.Now(),
		},
		"coverage": {
			Kind: EVIDENCE_COVERAGE, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics: map[string]any{"line_rate": 0.75},
		},
		"sast": {
			Kind: EVIDENCE_SAST, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics: map[string]any{"critical": 0, "high": 2},
		},
		"sca": {
			Kind: EVIDENCE_SCA, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics: map[string]any{"critical": 0, "high": 1},
		},
		"image_scan": {
			Kind: EVIDENCE_IMAGE_SCAN, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics: map[string]any{"critical": 0, "high": 0},
		},
	}
	pass, reasons := EvaluateAgainstProfile(profile, latest)
	if !pass {
		t.Fatalf("expected pass, reasons=%+v", reasons)
	}
}

func TestEvaluateMissingRequired(t *testing.T) {
	profile := DefaultQualityProfiles()[2]
	pass, reasons := EvaluateAgainstProfile(profile, map[string]*EvidenceSummary{})
	if pass {
		t.Fatal("expected fail")
	}
	found := false
	for _, r := range reasons {
		if r.Kind == EVIDENCE_UNIT_TEST && !r.Passed {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unit_test fail: %+v", reasons)
	}
}

func TestEvaluateFailedStatusNotCountedAsPass(t *testing.T) {
	profile := &ArtifactQualityProfile{
		Enabled: true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_UNIT_TEST, Require: true, MaxFailed: intPtr(0)},
		},
	}
	latest := map[string]*EvidenceSummary{
		"unit_test": {
			Kind: EVIDENCE_UNIT_TEST, Status: EVIDENCE_STATUS_FAILED,
			Metrics: map[string]any{"failed": 0, "pass_rate": 1.0},
		},
	}
	pass, reasons := EvaluateAgainstProfile(profile, latest)
	if pass {
		t.Fatalf("failed status must not pass: %+v", reasons)
	}
}

func TestPickSucceededLatestIgnoresNewerFailed(t *testing.T) {
	now := time.Now()
	items := []*EvidenceSummary{
		{Kind: EVIDENCE_UNIT_TEST, Status: EVIDENCE_STATUS_FAILED, RecordedAt: now.Add(time.Minute), Summary: "new fail"},
		{Kind: EVIDENCE_UNIT_TEST, Status: EVIDENCE_STATUS_SUCCEEDED, RecordedAt: now, Summary: "old ok",
			Metrics: map[string]any{"failed": 0}},
	}
	got := PickSucceededLatest(items)
	s := got["unit_test"]
	if s == nil || s.Status != EVIDENCE_STATUS_SUCCEEDED || s.Summary != "old ok" {
		t.Fatalf("want older succeeded, got %+v", s)
	}
}

func TestEvaluateCoverageMinDiffRate(t *testing.T) {
	profile := &ArtifactQualityProfile{
		Enabled: true,
		Rules: []QualityRule{
			{Kind: EVIDENCE_COVERAGE, Require: true, MinDiffRate: f64Ptr(0.80)},
		},
	}
	latest := map[string]*EvidenceSummary{
		"coverage": {
			Kind: EVIDENCE_COVERAGE, Status: EVIDENCE_STATUS_SUCCEEDED,
			Metrics: map[string]any{
				"line_rate": 0.95, "diff_rate": 0.5,
				"base_ref": "HEAD~1", "diff_instrumented": 10,
			},
		},
	}
	pass, reasons := EvaluateAgainstProfile(profile, latest)
	if pass {
		t.Fatalf("expected fail on diff_rate: %+v", reasons)
	}
	found := false
	for _, r := range reasons {
		if r.Kind == EVIDENCE_COVERAGE && !r.Passed {
			found = true
			if !strings.Contains(r.Message, "增量覆盖率未达标") {
				t.Fatalf("want productized message, got %q", r.Message)
			}
			if !strings.Contains(r.Actual, "%") || !strings.Contains(r.Expected, "%") {
				t.Fatalf("want percent labels in actual/expected, got %q / %q", r.Actual, r.Expected)
			}
		}
	}
	if !found {
		t.Fatalf("expected coverage fail reason: %+v", reasons)
	}

	latest["coverage"].Metrics["diff_rate"] = 0.85
	pass, _ = EvaluateAgainstProfile(profile, latest)
	if !pass {
		t.Fatal("expected pass when diff_rate meets threshold")
	}

	// 无 base_ref：跳过 min_diff_rate，不因 0 误杀
	latest["coverage"].Metrics = map[string]any{"line_rate": 0.95, "diff_rate": 0}
	pass, _ = EvaluateAgainstProfile(profile, latest)
	if !pass {
		t.Fatal("expected pass when base_ref absent (skip min_diff_rate)")
	}

	// diff_status=git_error：即使有 base_ref 也不按 diff_rate 考核
	latest["coverage"].Metrics = map[string]any{
		"line_rate": 0.95, "diff_rate": 0, "base_ref": "main",
		"diff_instrumented": 0, "diff_status": "git_error",
	}
	pass, reasons = EvaluateAgainstProfile(profile, latest)
	if !pass {
		t.Fatalf("expected pass when diff_status=git_error, reasons=%+v", reasons)
	}

	// diff_status=ok 且不达标
	latest["coverage"].Metrics = map[string]any{
		"line_rate": 0.95, "diff_rate": 0.5, "base_ref": "main",
		"diff_instrumented": 10, "diff_status": "ok",
	}
	pass, _ = EvaluateAgainstProfile(profile, latest)
	if pass {
		t.Fatal("expected fail when diff_status=ok and below min_diff_rate")
	}
}

func TestRatingRank(t *testing.T) {
	if ratingRank("A") <= ratingRank("B") {
		t.Fatal("A should > B")
	}
}
