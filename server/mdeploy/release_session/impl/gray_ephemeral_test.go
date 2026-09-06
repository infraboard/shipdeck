package impl

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func TestPickGrayTemplateUnitPrefersActiveSlot(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, CapacityClass: deployunit.CAPACITY_STANDARD, ReleaseShape: deployunit.SHAPE_MULTI_SLOT,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: false},
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, CapacityClass: deployunit.CAPACITY_STANDARD, ReleaseShape: deployunit.SHAPE_MULTI_SLOT,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
		}},
	}
	got := pickGrayTemplateUnit(units)
	if got == nil || got.SlotRole != deployunit.SLOT_B {
		t.Fatalf("expected active slot_b, got %v", got)
	}
}

func TestPickGrayTemplateUnitPrefersReplicasWhenNoActive(t *testing.T) {
	three := 3
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, CapacityClass: deployunit.CAPACITY_STANDARD, ReleaseShape: deployunit.SHAPE_MULTI_SLOT,
			WorkloadSpec: deployunit.WorkloadSpec{Replicas: &three},
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, CapacityClass: deployunit.CAPACITY_STANDARD, ReleaseShape: deployunit.SHAPE_MULTI_SLOT,
		}},
	}
	got := pickGrayTemplateUnit(units)
	if got == nil || got.SlotRole != deployunit.SLOT_A {
		t.Fatalf("expected slot_a with replicas, got %v", got)
	}
}
