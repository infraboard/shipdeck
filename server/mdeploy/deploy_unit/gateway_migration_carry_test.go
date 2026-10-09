package deployunit

import "testing"

// TestSingleSourceFacilityPicksLegacyAndRejectsDrift A35 的**来源唯一性**判据 ✓：
// 泳道一致性本应保证全组同一引用 ✓，但数据可能脏 ⇒ 出现两个不同来源时**宁可搬不了也不猜** ✓。
func TestSingleSourceFacilityPicksLegacyAndRejectsDrift(t *testing.T) {
	plan := &GatewayMigrationPlan{
		TargetFacility: "gw-env",
		Items: []GatewayMigrationItem{
			{UnitId: "a", PrevFacilityRef: "gw-legacy"},
			{UnitId: "b", PrevFacilityRef: "gw-legacy"},
		},
	}
	if got := plan.SingleSourceFacility(); got != "gw-legacy" {
		t.Fatalf("应取唯一遗留来源，got %q", got)
	}

	plan.Items[1].PrevFacilityRef = "gw-other"
	if got := plan.SingleSourceFacility(); got != "" {
		t.Fatalf("来源不唯一时必须拒绝猜测，got %q", got)
	}

	plan.Items[1].PrevFacilityRef = ""
	plan.Items[0].PrevFacilityRef = "gw-env"
	if got := plan.SingleSourceFacility(); got != "" {
		t.Fatalf("只剩目标设施/空值时应无来源，got %q", got)
	}
}

func TestNeedsAdmitCarryOnlyWhenGatewayInstanceChanges(t *testing.T) {
	same := &GatewayMigrationPlan{
		TargetFacility: "gw-env",
		Items:          []GatewayMigrationItem{{UnitId: "a", PrevFacilityRef: "gw-env"}},
	}
	if same.NeedsAdmitCarry() {
		t.Fatal("同设施收敛（slot-b 拉起）不换网关实例，无需搬白名单")
	}

	moved := &GatewayMigrationPlan{
		TargetFacility: "gw-env",
		Items: []GatewayMigrationItem{
			{UnitId: "a", PrevFacilityRef: "gw-legacy"},
			{UnitId: "b", PrevFacilityRef: ""},
		},
	}
	if !moved.NeedsAdmitCarry() {
		t.Fatal("有单元换了网关实例就必须搬白名单识别方式")
	}
}
