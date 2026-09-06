package instanceops

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func TestEvaluateUnitDelete(t *testing.T) {
	unit := func(phase deployunit.UNIT_PHASE) *deployunit.DeployUnit {
		return &deployunit.DeployUnit{Phase: phase, Status: deployunit.UNIT_STATUS_ACTIVE}
	}
	noWorkload := RuntimeWorkload{}
	withDep := RuntimeWorkload{HasDeployment: true}

	if ok, _ := EvaluateUnitDelete(unit(deployunit.PHASE_RUNNING), noWorkload); ok {
		t.Fatal("running without workload should still require release")
	}
	if ok, reason := EvaluateUnitDelete(unit(deployunit.PHASE_RUNNING), noWorkload); ok || reason == "" {
		t.Fatalf("expected reason, got ok=%v reason=%q", ok, reason)
	}
	if ok, _ := EvaluateUnitDelete(unit(deployunit.PHASE_RELEASED), noWorkload); !ok {
		t.Fatal("released should allow delete")
	}
	if ok, _ := EvaluateUnitDelete(unit(deployunit.PHASE_PENDING), noWorkload); !ok {
		t.Fatal("pending never deployed should allow delete")
	}
	if ok, _ := EvaluateUnitDelete(unit(deployunit.PHASE_RELEASED), withDep); ok {
		t.Fatal("released but still has deployment should block delete")
	}
}
