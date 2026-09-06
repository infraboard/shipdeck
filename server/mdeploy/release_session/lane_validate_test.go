package releasesession_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestValidateSessionLaneGrayRequiresAB(t *testing.T) {
	onlyA := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_GRAY, onlyA); err == nil {
		t.Fatal("expected gray session to require slot_b")
	}
	pair := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_GRAY, pair); err != nil {
		t.Fatal(err)
	}
}

func TestValidateSessionLaneCanaryRequiresAB(t *testing.T) {
	onlyA := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_CANARY, onlyA); err == nil {
		t.Fatal("expected canary session to require slot_b")
	}
	pair := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_CANARY, pair); err != nil {
		t.Fatal(err)
	}
}

func TestPersistentStandardLaneUnitsSkipsGray(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_GRAY, ReleaseShape: deployunit.SHAPE_GRAY, CapacityClass: deployunit.CAPACITY_VALIDATION,
		}},
	}
	out := releasesession.PersistentStandardLaneUnits(units)
	if len(out) != 1 || out[0].SlotRole != deployunit.SLOT_A {
		t.Fatalf("expected only standard unit, got %d", len(out))
	}
}
