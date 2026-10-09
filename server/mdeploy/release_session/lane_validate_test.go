package releasesession_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestValidateSessionLaneGrayNeedsServing(t *testing.T) {
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_GRAY, nil); err == nil {
		t.Fatal("expected gray session to require a serving unit")
	}
	single := []*deployunit.DeployUnit{
		{Status: deployunit.UNIT_STATUS_ACTIVE, CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE, ReleaseShape: deployunit.SHAPE_SINGLE, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_GRAY, single); err != nil {
		t.Fatal(err)
	}
}

func TestValidateSessionLaneCanaryRequiresPair(t *testing.T) {
	onlyStable := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_CANARY, onlyStable); err == nil {
		t.Fatal("expected canary session to require canary verify slot")
	}
	pair := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_CANARY, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_CANARY, pair); err != nil {
		t.Fatal(err)
	}
}

func TestValidateSessionLaneSlotRolloutRequiresAB(t *testing.T) {
	onlyA := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_SLOT_ROLLOUT, onlyA); err == nil {
		t.Fatal("expected slot_rollout session to require slot_b")
	}
	// 金丝雀角色不能冒充灰度滚动的对等槽。
	wrongRoles := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_CANARY, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_SLOT_ROLLOUT, wrongRoles); err == nil {
		t.Fatal("expected slot_rollout to reject stable/canary roles")
	}
	pair := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
		}},
	}
	if err := releasesession.ValidateSessionLane(releasesession.SESSION_SLOT_ROLLOUT, pair); err != nil {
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

// TestSessionServingLane 真实场景：会话在预发阶段建单（direct、不带泳道），推进到灰度/正式后
// 按泳道的动作（promote_weight / switch / 蓝绿同步 / 回滚）必须解析回正式接流泳道。
func TestSessionServingLane(t *testing.T) {
	active := func(slot deployunit.SLOT_ROLE, shape deployunit.RELEASE_SHAPE, lane string, capacity deployunit.CAPACITY_CLASS, trafficActive bool) *deployunit.DeployUnit {
		u := &deployunit.DeployUnit{
			Status: deployunit.UNIT_STATUS_ACTIVE,
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				LaneId: lane, SlotRole: slot, ReleaseShape: shape, CapacityClass: capacity,
			},
		}
		if trafficActive {
			u.TrafficBinding = &deployunit.TrafficBinding{IsActive: true}
		}
		return u
	}

	// 预发 + 灰度 + 正式双槽同环境：只有 slot_a 在接流。
	units := []*deployunit.DeployUnit{
		active(deployunit.SLOT_PRE_RELEASE, deployunit.SHAPE_PRE_RELEASE, "demo-shop-api-prod-validate", deployunit.CAPACITY_VALIDATION, false),
		active(deployunit.SLOT_GRAY, deployunit.SHAPE_GRAY, "demo-shop-api-prod-gray", deployunit.CAPACITY_VALIDATION, false),
		active(deployunit.SLOT_A, deployunit.SHAPE_MULTI_SLOT, "demo-shop-api-prod-serving", deployunit.CAPACITY_STANDARD, true),
		active(deployunit.SLOT_B, deployunit.SHAPE_MULTI_SLOT, "demo-shop-api-prod-serving", deployunit.CAPACITY_STANDARD, false),
	}

	t.Run("按泳道的会话已有 lane_id 时原样返回", func(t *testing.T) {
		got := releasesession.SessionServingLane(releasesession.SESSION_GRAY, "demo-shop-api-prod-serving", units)
		if got != "demo-shop-api-prod-serving" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("灰度会话 lane_id 为空时回落到正式槽泳道", func(t *testing.T) {
		got := releasesession.SessionServingLane(releasesession.SESSION_GRAY, "", units)
		if got != "demo-shop-api-prod-serving" {
			t.Fatalf("expected serving lane, got %q", got)
		}
	})

	t.Run("金丝雀会话 lane_id 为空时回落到正式槽泳道", func(t *testing.T) {
		got := releasesession.SessionServingLane(releasesession.SESSION_CANARY, "", units)
		if got != "demo-shop-api-prod-serving" {
			t.Fatalf("expected serving lane, got %q", got)
		}
	})

	t.Run("直发会话不需要泳道", func(t *testing.T) {
		got := releasesession.SessionServingLane(releasesession.SESSION_DIRECT, "", units)
		if got != "" {
			t.Fatalf("expected empty lane for direct session, got %q", got)
		}
	})

	t.Run("没有正式槽时不猜泳道", func(t *testing.T) {
		got := releasesession.SessionServingLane(releasesession.SESSION_GRAY, "", units[:2])
		if got != "" {
			t.Fatalf("expected empty lane without serving unit, got %q", got)
		}
	})
}
