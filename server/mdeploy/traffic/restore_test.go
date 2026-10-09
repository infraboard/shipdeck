package traffic_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func TestPlanRestoreServing_CanaryPromoteZero(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:              "lane-api",
				ReleaseShape:        deployunit.SHAPE_MULTI_SLOT,
				SlotRole:            deployunit.SLOT_STABLE,
				CapacityClass:       deployunit.CAPACITY_STANDARD,
				IntendedSessionType: "canary",
			},
		},
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:              "lane-api",
				ReleaseShape:        deployunit.SHAPE_MULTI_SLOT,
				SlotRole:            deployunit.SLOT_CANARY,
				CapacityClass:       deployunit.CAPACITY_STANDARD,
				IntendedSessionType: "canary",
			},
		},
	}
	plan := traffic.PlanRestoreServing(units, deployunit.SLOT_CANARY, false)
	if plan.Kind != traffic.RestorePromoteZero || plan.LaneId != "lane-api" {
		t.Fatalf("canary must promote 0 even if baseline is canary slot: %+v", plan)
	}
}

func TestPlanRestoreServing_GrayMultiSlotSwitch(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:        "lane-pay",
				ReleaseShape:  deployunit.SHAPE_MULTI_SLOT,
				SlotRole:      deployunit.SLOT_A,
				CapacityClass: deployunit.CAPACITY_STANDARD,
			},
		},
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:        "lane-pay",
				ReleaseShape:  deployunit.SHAPE_MULTI_SLOT,
				SlotRole:      deployunit.SLOT_B,
				CapacityClass: deployunit.CAPACITY_STANDARD,
			},
		},
	}
	plan := traffic.PlanRestoreServing(units, deployunit.SLOT_B, true)
	if plan.Kind != traffic.RestoreSwitchSlot || plan.ToSlotRole != deployunit.SLOT_B {
		t.Fatalf("gray on multi_slot must switch to baseline slot: %+v", plan)
	}
}

func TestPlanRestoreServing_BlueGreenSwitch(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:       "lane-order",
				ReleaseShape: deployunit.SHAPE_BLUE_GREEN,
				SlotRole:     deployunit.SLOT_BLUE,
			},
		},
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId:       "lane-order",
				ReleaseShape: deployunit.SHAPE_BLUE_GREEN,
				SlotRole:     deployunit.SLOT_GREEN,
			},
		},
	}
	plan := traffic.PlanRestoreServing(units, deployunit.SLOT_GREEN, false)
	if plan.Kind != traffic.RestoreSwitchSlot || plan.ToSlotRole != deployunit.SLOT_GREEN {
		t.Fatalf("blue_green must switch to baseline slot: %+v", plan)
	}
}

func TestPlanRestoreServing_SingleNone(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ReleaseShape: deployunit.SHAPE_SINGLE, SlotRole: deployunit.SLOT_STABLE}},
	}
	plan := traffic.PlanRestoreServing(units, "", false)
	if plan.Kind != traffic.RestoreNone {
		t.Fatalf("direct must skip traffic restore: %+v", plan)
	}
}
