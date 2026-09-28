package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestApplyRemediationCompleteToStage(t *testing.T) {
	t.Parallel()

	if apprelease.ApplyRemediationCompleteToStage(nil) {
		t.Fatal("nil stage should be no-op")
	}

	stage := &apprelease.ReleaseStage{
		StageKey: "test",
		Status:   apprelease.STAGE_STATUS_ROLLING_BACK,
		ExecutionRef: &apprelease.ExecutionRef{
			ReleaseSessionId: "sess-leftover",
			RemediationId:    "rem-1",
		},
	}
	if !apprelease.ApplyRemediationCompleteToStage(stage) {
		t.Fatal("expected stage rewrite")
	}
	if stage.Status != apprelease.STAGE_STATUS_FAILED {
		t.Fatalf("status=%s, want failed", stage.Status)
	}
	if stage.ExecutionRef != nil {
		t.Fatal("execution_ref should be cleared so the env lock and busy-open 409 release")
	}

	idle := &apprelease.ReleaseStage{
		StageKey: "test",
		Status:   apprelease.STAGE_STATUS_FAILED,
	}
	if apprelease.ApplyRemediationCompleteToStage(idle) {
		t.Fatal("already-failed with no ref should be no-op")
	}
}
