package artifact

import (
	"testing"
	"time"
)

func testBaselineFinding(fp, sev string) Finding {
	return Finding{Fingerprint: fp, FingerprintVersion: FindingFingerprintVersion, Kind: EVIDENCE_SAST, Severity: sev, RuleId: "rule"}
}

func TestBuildFindingBaselineEntriesCountsDuplicates(t *testing.T) {
	items := BuildFindingBaselineEntries([]Finding{
		testBaselineFinding("fp1", "HIGH"),
		testBaselineFinding("fp1", "HIGH"),
		testBaselineFinding("fp2", "LOW"),
	})
	if len(items) != 2 {
		t.Fatalf("want 2 entries, got %d", len(items))
	}
	if items[0].Fingerprint != "fp1" || items[0].AcceptedCount != 2 || items[0].Severity != "HIGH" {
		t.Fatalf("unexpected first entry: %+v", items[0])
	}
}

func TestCompareFindingsToBaselineCountsNewAndSeverityChange(t *testing.T) {
	now := time.Now()
	baseline := &ArtifactFindingBaseline{
		Kind:      EVIDENCE_SAST,
		ExpiresAt: now.Add(time.Hour),
		Entries: []FindingBaselineEntry{
			{Fingerprint: "fp1", FingerprintVersion: FindingFingerprintVersion, Severity: "HIGH", AcceptedCount: 2},
			{Fingerprint: "fp2", FingerprintVersion: FindingFingerprintVersion, Severity: "LOW", AcceptedCount: 1},
		},
	}
	findings := []Finding{
		testBaselineFinding("fp1", "HIGH"),
		testBaselineFinding("fp1", "HIGH"),
		testBaselineFinding("fp1", "HIGH"), // one new occurrence
		testBaselineFinding("fp2", "HIGH"), // severity changed from LOW -> new
		testBaselineFinding("fp-new", "CRITICAL"),
	}
	got := CompareFindingsToBaseline(findings, baseline, now)
	if !got.Applied || got.Total != 5 || got.Accepted != 2 || got.New != 3 {
		t.Fatalf("unexpected delta: %+v", got)
	}
	if got.NewCritical != 1 || got.NewHigh != 2 {
		t.Fatalf("unexpected severity counts: %+v", got)
	}
}

func TestCompareFindingsToExpiredOrRevokedBaselineShowsAllNew(t *testing.T) {
	now := time.Now()
	findings := []Finding{testBaselineFinding("fp1", "HIGH")}
	for _, b := range []*ArtifactFindingBaseline{
		{ExpiresAt: now.Add(-time.Second)},
		{ExpiresAt: now.Add(time.Hour), RevokedAt: &now},
	} {
		got := CompareFindingsToBaseline(findings, b, now)
		if got.Applied || got.New != 1 || got.Accepted != 0 {
			t.Fatalf("expected fallback all-new for %+v, got %+v", b, got)
		}
	}
}
