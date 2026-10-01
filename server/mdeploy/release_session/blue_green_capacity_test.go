package releasesession_test

import (
	"strings"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestValidateBlueGreenCapacityChange(t *testing.T) {
	t.Parallel()
	primary := &deployunit.DeployUnit{
		Id: "u-pri", DesiredReplicas: 10, ReadyReplicas: 10,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_GREEN,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
		},
	}
	opposite := &deployunit.DeployUnit{
		Id: "u-opp", DesiredReplicas: 0, ReadyReplicas: 0,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_BLUE},
	}
	units := []*deployunit.DeployUnit{primary, opposite}

	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 11, "", 0); err == nil {
		t.Fatal("expected reject expand primary")
	}
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 9, "", 0); err == nil || !strings.Contains(err.Error(), "Ready") {
		t.Fatalf("expected reject shrink primary without opposite ready: %v", err)
	}
	opposite.ReadyReplicas = 2
	opposite.DesiredReplicas = 2
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 8, "", 0); err != nil {
		t.Fatal(err)
	}
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-opp", 3, "", 0); err != nil {
		t.Fatal(err)
	}
	// 对侧上界：基线 10 时对侧不可扩到 11
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-opp", 11, "", 10); err == nil || !strings.Contains(err.Error(), "基线上限") {
		t.Fatalf("expected opposite ceiling: %v", err)
	}
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-opp", 10, "", 10); err != nil {
		t.Fatal(err)
	}
	if !releasesession.IsBlueGreenPrimaryShrink(units, "u-pri", 8, "") {
		t.Fatal("expected primary shrink")
	}
	if releasesession.IsBlueGreenPrimaryShrink(units, "u-opp", 3, "") {
		t.Fatal("opposite expand is not primary shrink")
	}
	got := releasesession.BlueGreenCapacityRemark(units, "u-pri", 8, "")
	if !strings.Contains(got, "缩主侧") || !strings.Contains(got, "10→8") {
		t.Fatalf("remark=%q", got)
	}
	// 容量下限：对侧 2 + 主侧目标 7 = 9 < 基线 10
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 7, "", 10); err == nil || !strings.Contains(err.Error(), "基线") {
		t.Fatalf("expected baseline floor: %v", err)
	}
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 8, "", 10); err != nil {
		t.Fatal(err)
	}
}

func TestValidateBlueGreenWaitOppositeReady(t *testing.T) {
	t.Parallel()
	primary := &deployunit.DeployUnit{
		Id: "u-pri", DesiredReplicas: 1, ReadyReplicas: 1,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_GREEN,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
		},
	}
	opposite := &deployunit.DeployUnit{
		Id: "u-opp", DesiredReplicas: 3, ReadyReplicas: 2, // 未全部 Ready
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_BLUE},
	}
	units := []*deployunit.DeployUnit{primary, opposite}

	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 0, "", 3); err == nil || !strings.Contains(err.Error(), "尚未稳定") {
		t.Fatalf("expected reject shrink while opposite settling: %v", err)
	}
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-opp", 4, "", 3); err == nil || !strings.Contains(err.Error(), "尚未完成") {
		t.Fatalf("expected reject further +N while opposite settling: %v", err)
	}
	// 撤回对侧本批（缩对侧）仍允许
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-opp", 2, "", 3); err != nil {
		t.Fatal(err)
	}
	opposite.ReadyReplicas = 3
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 0, "", 3); err != nil {
		t.Fatal(err)
	}
	// 合计下界按 Ready：对侧 Ready=2 Desired=3 时，即使 Desired 够也不能缩到合计 Ready < B
	opposite.ReadyReplicas = 2
	opposite.DesiredReplicas = 2 // settled at 2
	if err := releasesession.ValidateBlueGreenCapacityChange(units, "u-pri", 0, "", 3); err == nil || !strings.Contains(err.Error(), "基线") {
		t.Fatalf("expected Ready-based baseline floor: %v", err)
	}
}

func TestUnitCurrentDesiredRespectsZero(t *testing.T) {
	t.Parallel()
	u := &deployunit.DeployUnit{Id: "u", DesiredReplicas: 0, ReadyReplicas: 3}
	primary := &deployunit.DeployUnit{
		Id: "u", DesiredReplicas: 0, ReadyReplicas: 3,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_BLUE,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
		},
	}
	opp := &deployunit.DeployUnit{
		Id: "o", DesiredReplicas: 3, ReadyReplicas: 3,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_GREEN},
	}
	// desired=0 时再设 0 不是扩容
	if err := releasesession.ValidateBlueGreenCapacityChange([]*deployunit.DeployUnit{primary, opp}, "u", 0, "blue", 0); err != nil {
		t.Fatal(err)
	}
	// desired=0 时设 1 是扩主侧 → 拒绝
	if err := releasesession.ValidateBlueGreenCapacityChange([]*deployunit.DeployUnit{primary, opp}, "u", 1, "blue", 0); err == nil {
		t.Fatal("expected reject expand primary from desired 0")
	}
	_ = u
}

func TestEnsureBaselinePrimaryKeepsOldSide(t *testing.T) {
	t.Parallel()
	primary := &deployunit.DeployUnit{
		Id: "u-blue", DesiredReplicas: 3, ReadyReplicas: 0,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:     deployunit.SLOT_BLUE,
			WorkloadSpec: deployunit.WorkloadSpec{ArtifactId: "art-old"},
		},
	}
	opposite := &deployunit.DeployUnit{
		Id: "u-green", DesiredReplicas: 3, ReadyReplicas: 3,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_GREEN,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
			WorkloadSpec:   deployunit.WorkloadSpec{ArtifactId: "art-new"},
		},
	}
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_BLUE_GREEN,
			ArtifactId:  "art-new",
		},
		Progress: releasesession.SessionProgress{ActiveSlotRole: "green"},
	}
	releasesession.EnsureBaselinePrimary(sess, []*deployunit.DeployUnit{primary, opposite})
	if sess.Progress.BaselinePrimarySlotRole != "blue" {
		t.Fatalf("baseline=%q want blue (not flipped active green)", sess.Progress.BaselinePrimarySlotRole)
	}
	if releasesession.CapacityPrimaryHint(sess) != "blue" {
		t.Fatal(releasesession.CapacityPrimaryHint(sess))
	}
	if !releasesession.IsBlueGreenPrimaryShrink([]*deployunit.DeployUnit{primary, opposite}, "u-blue", 2, releasesession.CapacityPrimaryHint(sess)) {
		t.Fatal("expected shrink on baseline primary blue")
	}
	if releasesession.IsBlueGreenPrimaryShrink([]*deployunit.DeployUnit{primary, opposite}, "u-green", 2, releasesession.CapacityPrimaryHint(sess)) {
		t.Fatal("must not treat active green as capacity primary")
	}
}

func TestReconcileBaselinePrimaryFlipsWrongNail(t *testing.T) {
	t.Parallel()
	// baseline 误钉成接流新侧 green；blue 仍跑旧制品
	oldSide := &deployunit.DeployUnit{
		Id: "u-blue", DesiredReplicas: 2, ReadyReplicas: 2,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:     deployunit.SLOT_BLUE,
			WorkloadSpec: deployunit.WorkloadSpec{ArtifactId: "art-old"},
		},
	}
	newSide := &deployunit.DeployUnit{
		Id: "u-green", DesiredReplicas: 3, ReadyReplicas: 3,
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_GREEN,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
			WorkloadSpec:   deployunit.WorkloadSpec{ArtifactId: "art-new"},
		},
	}
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_BLUE_GREEN,
			ArtifactId:  "art-new",
		},
		Progress: releasesession.SessionProgress{
			ActiveSlotRole:          "green",
			BaselinePrimarySlotRole: "green",
		},
	}
	if !releasesession.ReconcileBaselinePrimary(sess, []*deployunit.DeployUnit{oldSide, newSide}) {
		t.Fatal("expected reconcile")
	}
	if sess.Progress.BaselinePrimarySlotRole != "blue" {
		t.Fatalf("baseline=%q want blue", sess.Progress.BaselinePrimarySlotRole)
	}

	// 两侧同为本场制品时不纠偏（开场主侧仍可能接流更多）
	oldSide.WorkloadSpec.ArtifactId = "art-new"
	sess.Progress.BaselinePrimarySlotRole = "green"
	if releasesession.ReconcileBaselinePrimary(sess, []*deployunit.DeployUnit{oldSide, newSide}) {
		t.Fatal("same artifact must not flip baseline")
	}
}
