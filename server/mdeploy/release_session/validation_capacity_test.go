package releasesession_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func ptr(v int) *int { return &v }

func unit(class deployunit.CAPACITY_CLASS, shape deployunit.RELEASE_SHAPE, role deployunit.SLOT_ROLE, desired int) *deployunit.DeployUnit {
	return &deployunit.DeployUnit{
		DesiredReplicas: desired,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			CapacityClass: class,
			ReleaseShape:  shape,
			SlotRole:      role,
			WorkloadSpec:  deployunit.WorkloadSpec{Replicas: ptr(desired)},
		},
	}
}

// 真实事故：灰度槽被闲置回收缩到 0 后，会话期间任何入口都拉不起来
// ⇒ 白名单命中后临时槽没有实例 ⇒ 卡在灰度阶段。试运行必须把它拉回来。
func TestValidationSlotTargetReplicasPullsPrunedGraySlotBack(t *testing.T) {
	gray := unit(deployunit.CAPACITY_VALIDATION, deployunit.SHAPE_GRAY, deployunit.SLOT_GRAY, 0)
	got, ok := releasesession.ValidationSlotTargetReplicas(gray, nil)
	if !ok || got != 1 {
		t.Fatalf("缩 0 的灰度槽试运行应拉回 1 副本，got (%d,%v)", got, ok)
	}
}

// 幂等：已经在跑的槽不被每次 roll 改副本（否则会抹掉运维的手工调整）。
func TestValidationSlotTargetReplicasLeavesRunningSlotAlone(t *testing.T) {
	running := unit(deployunit.CAPACITY_VALIDATION, deployunit.SHAPE_GRAY, deployunit.SLOT_GRAY, 3)
	if got, ok := releasesession.ValidationSlotTargetReplicas(running, nil); ok {
		t.Fatalf("已在跑的校验槽不应被隐式改副本，got (%d,%v)", got, ok)
	}
}

// 显式 target_replicas 优先（含显式缩回 0）。
func TestValidationSlotTargetReplicasHonorsExplicit(t *testing.T) {
	gray := unit(deployunit.CAPACITY_VALIDATION, deployunit.SHAPE_GRAY, deployunit.SLOT_GRAY, 1)
	if got, ok := releasesession.ValidationSlotTargetReplicas(gray, ptr(4)); !ok || got != 4 {
		t.Fatalf("显式 4 应生效，got (%d,%v)", got, ok)
	}
	if got, ok := releasesession.ValidationSlotTargetReplicas(gray, ptr(0)); !ok || got != 0 {
		t.Fatalf("显式 0 应生效，got (%d,%v)", got, ok)
	}
}

// 标准槽（正式容量）不在此处改副本：蓝绿 target / 金丝雀权重 / 滚动策略各自决定。
func TestValidationSlotTargetReplicasSkipsStandardSlots(t *testing.T) {
	stable := unit(deployunit.CAPACITY_STANDARD, deployunit.SHAPE_SINGLE, deployunit.SLOT_STABLE, 0)
	if got, ok := releasesession.ValidationSlotTargetReplicas(stable, nil); ok {
		t.Fatalf("标准槽不应被会话隐式拉起，got (%d,%v)", got, ok)
	}
	if got, ok := releasesession.ValidationSlotTargetReplicas(nil, nil); ok {
		t.Fatalf("空单元应为 no-op，got (%d,%v)", got, ok)
	}
}
