package deployunit

import (
	"testing"
	"time"
)

func TestLastReleaseOutcome(t *testing.T) {
	if LastReleaseOutcome("completed") != LAST_RELEASE_SUCCEEDED {
		t.Fatal("completed")
	}
	if LastReleaseOutcome("failed") != LAST_RELEASE_FAILED {
		t.Fatal("failed")
	}
	if LastReleaseOutcome("awaiting_user") != LAST_RELEASE_IN_PROGRESS {
		t.Fatal("in_progress")
	}
}

func TestLastReleaseOutcomeFromDeploy(t *testing.T) {
	if LastReleaseOutcomeFromDeploy("success", "from-1") != LAST_RELEASE_ROLLED_BACK {
		t.Fatal("rollback deploy")
	}
	if LastReleaseOutcomeFromDeploy("rollback_success", "from-1") != LAST_RELEASE_ROLLED_BACK {
		t.Fatal("rollback_success family")
	}
	if LastReleaseOutcomeFromDeploy("success", "") != LAST_RELEASE_SUCCEEDED {
		t.Fatal("plain success")
	}
	if LastReleaseOutcomeFromDeploy("running", "from-1") != LAST_RELEASE_IN_PROGRESS {
		t.Fatal("rolling")
	}
}

func TestChooseLastRelease_PrefersNewerRollback(t *testing.T) {
	older := time.Date(2026, 9, 14, 1, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	got := ChooseLastRelease(
		&LastReleaseCandidate{
			At:   older,
			View: &LastReleaseView{Outcome: LAST_RELEASE_SUCCEEDED, ReleaseSessionId: "sess"},
		},
		&LastReleaseCandidate{
			At: newer,
			View: &LastReleaseView{
				Outcome:         LAST_RELEASE_ROLLED_BACK,
				ServiceDeployId: "dep-rb",
			},
		},
	)
	if got == nil || got.Outcome != LAST_RELEASE_ROLLED_BACK || got.ServiceDeployId != "dep-rb" {
		t.Fatalf("want rollback deploy, got %+v", got)
	}
}

func TestParseRemarkLabeledID(t *testing.T) {
	got := ParseRemarkLabeledID("remediation=r1 application_release=rel-9", "application_release")
	if got != "rel-9" {
		t.Fatalf("got %q", got)
	}
}
