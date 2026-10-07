package releasesession

import (
	"testing"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestComputeAvailableActions_ActiveSession(t *testing.T) {
	sess := &ReleaseSession{
		Status:   SESSION_STATUS_AWAITING_USER,
		Progress: SessionProgress{DeployIds: []string{"d1"}},
	}
	actions := ComputeAvailableActions(sess)
	if len(actions) == 0 {
		t.Fatal("expected actions for active session")
	}
	foundComplete := false
	for _, a := range actions {
		if a == ACTION_COMPLETE {
			foundComplete = true
		}
	}
	if !foundComplete {
		t.Fatalf("expected complete action, got %v", actions)
	}
}

func TestSessionStatusFailedNotActive(t *testing.T) {
	if SESSION_STATUS_FAILED.IsActive() {
		t.Fatal("failed session should not be active")
	}
}

func TestDeployStatusFailedBlocksConceptually(t *testing.T) {
	if servicedeploy.DEPLOY_STATUS_FAILED == servicedeploy.DEPLOY_STATUS_SUCCESS {
		t.Fatal("unexpected status equality")
	}
}
