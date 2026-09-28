package deployunit

import "testing"

func TestListHealthFromStored(t *testing.T) {
	running := &DeployUnit{Phase: PHASE_RUNNING, ReadyReplicas: 2, DesiredReplicas: 2}
	if got := ListHealthFromStored(running); got != WORKLOAD_HEALTH_HEALTHY {
		t.Fatalf("running ready: got %s", got)
	}
	short := &DeployUnit{Phase: PHASE_RUNNING, ReadyReplicas: 1, DesiredReplicas: 2}
	if got := ListHealthFromStored(short); got != WORKLOAD_HEALTH_DEGRADED {
		t.Fatalf("running short: got %s", got)
	}
	if got := ListHealthFromStored(&DeployUnit{Phase: PHASE_FAILED}); got != WORKLOAD_HEALTH_FAILED {
		t.Fatalf("failed: got %s", got)
	}
	if got := ListHealthFromStored(&DeployUnit{Phase: PHASE_DEPLOYING}); got != WORKLOAD_HEALTH_PROGRESSING {
		t.Fatalf("deploying: got %s", got)
	}
	if got := ListHealthFromStored(&DeployUnit{Phase: PHASE_STOPPED}); got != WORKLOAD_HEALTH_ABSENT {
		t.Fatalf("stopped: got %s", got)
	}
}

func TestIsUnhealthyStored(t *testing.T) {
	if IsUnhealthyStored(&DeployUnit{Phase: PHASE_RUNNING, ReadyReplicas: 2, DesiredReplicas: 2}) {
		t.Fatal("healthy running should not match")
	}
	if !IsUnhealthyStored(&DeployUnit{Phase: PHASE_RUNNING, ReadyReplicas: 0, DesiredReplicas: 2}) {
		t.Fatal("ready short should match")
	}
	if !IsUnhealthyStored(&DeployUnit{Phase: PHASE_FAILED}) {
		t.Fatal("failed should match")
	}
	if IsUnhealthyStored(&DeployUnit{Phase: PHASE_STOPPED}) {
		t.Fatal("stopped is intentional, not 不健康")
	}
	if IsUnhealthyStored(&DeployUnit{Phase: PHASE_DEPLOYING}) {
		t.Fatal("deploying is in progress, not 不健康")
	}
}

func TestNeedsLaneRemediation(t *testing.T) {
	if NeedsLaneRemediation(&DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{ReleaseShape: SHAPE_SINGLE}}) {
		t.Fatal("single should not need lane remediation")
	}
	if !NeedsLaneRemediation(&DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{ReleaseShape: SHAPE_BLUE_GREEN}}) {
		t.Fatal("blue_green should need lane remediation")
	}
	if !NeedsLaneRemediation(&DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{LaneId: "lane-1"},
		LaneIntegrity:        &LaneIntegrityView{SiblingIds: []string{"a", "b"}},
	}) {
		t.Fatal("multi sibling lane should need remediation")
	}
}
