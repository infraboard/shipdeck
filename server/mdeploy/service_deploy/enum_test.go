package servicedeploy

import "testing"

func TestStatusForIntentRollbackNeverWritesSuccess(t *testing.T) {
	if got := StatusForIntent(DEPLOY_INTENT_ROLLBACK, DEPLOY_STATUS_SUCCESS); got != DEPLOY_STATUS_ROLLBACK_SUCCESS {
		t.Fatalf("got %s", got)
	}
	if got := StatusForIntent(DEPLOY_INTENT_ROLLBACK, DEPLOY_STATUS_RUNNING); got != DEPLOY_STATUS_ROLLING_BACK {
		t.Fatalf("got %s", got)
	}
	if got := StatusForIntent(DEPLOY_INTENT_FORWARD, DEPLOY_STATUS_SUCCESS); got != DEPLOY_STATUS_SUCCESS {
		t.Fatalf("got %s", got)
	}
}

func TestSelectableTarget(t *testing.T) {
	if !DEPLOY_STATUS_SUCCESS.IsSelectableTarget() || !DEPLOY_STATUS_ROLLBACK_SUCCESS.IsSelectableTarget() {
		t.Fatal("success families should be selectable")
	}
	if DEPLOY_STATUS_FAILED.IsSelectableTarget() || DEPLOY_STATUS_ROLLING_BACK.IsSelectableTarget() {
		t.Fatal("failed / in-flight must not be selectable")
	}
}

func TestRollbackInFlightAndTerminal(t *testing.T) {
	if !DEPLOY_STATUS_ROLLBACK_PENDING.IsInFlight() || !DEPLOY_STATUS_ROLLING_BACK.IsInFlight() || !DEPLOY_STATUS_ROLLBACK_PAUSED.IsInFlight() {
		t.Fatal("rollback in-flight")
	}
	if !DEPLOY_STATUS_ROLLBACK_SUCCESS.IsTerminal() || !DEPLOY_STATUS_ROLLBACK_FAILED.IsTerminal() {
		t.Fatal("rollback terminal")
	}
	if DEPLOY_STATUS_ROLLBACK_SUCCESS.IsInFlight() {
		t.Fatal("rollback_success must not be in-flight")
	}
}

func TestSnapshotDiffers(t *testing.T) {
	a := &ServiceDeploy{CreateServiceDeploySpec: CreateServiceDeploySpec{ArtifactId: "a", ArtifactTag: "v1"}}
	b := &ServiceDeploy{CreateServiceDeploySpec: CreateServiceDeploySpec{ArtifactId: "a", ArtifactTag: "v1"}}
	if SnapshotDiffers(a, b) {
		t.Fatal("same snapshot")
	}
	b.ArtifactTag = "v2"
	if !SnapshotDiffers(a, b) {
		t.Fatal("tag change is a diff")
	}
}
