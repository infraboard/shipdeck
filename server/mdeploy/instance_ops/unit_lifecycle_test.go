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

func TestEvaluateUnitScale(t *testing.T) {
	running := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{Kind: deployunit.KIND_DEPLOYMENT},
		Phase:                deployunit.PHASE_RUNNING,
		Status:               deployunit.UNIT_STATUS_ACTIVE,
	}
	withDep := RuntimeWorkload{HasDeployment: true}
	if ok, _ := EvaluateUnitScale(running, withDep); !ok {
		t.Fatal("running deployment should allow scale")
	}
	sts := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{Kind: deployunit.KIND_STATEFULSET},
		Phase:                deployunit.PHASE_RUNNING,
		Status:               deployunit.UNIT_STATUS_ACTIVE,
	}
	if ok, reason := EvaluateUnitScale(sts, withDep); ok || reason == "" {
		t.Fatalf("statefulset should block, ok=%v reason=%q", ok, reason)
	}
	released := &deployunit.DeployUnit{Phase: deployunit.PHASE_RELEASED, Status: deployunit.UNIT_STATUS_ACTIVE}
	if ok, _ := EvaluateUnitScale(released, withDep); ok {
		t.Fatal("released should block scale")
	}
}
