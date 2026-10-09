package releasesession

import (
	"strings"
	"testing"
)

// 回收清单是"给用户看的承诺"，用用例把每一条钉死。
//
// 严守两条红线（改动回归会立刻红）：
//  1. 共享的**持久**灰度验证槽绝不能出现 delete ✗（删了会影响同环境其它会话 / 下次会话要重建）；
//  2. 白名单规则与灰度槽必须**成对**出现在清单里 ✓ ——
//     只撤规则不缩槽正是用户报的问题（"规则删了，灰度部署还在跑，这不是浪费资源吗？"）。

func TestBuildReclaimPlan_GraySessionPairsRuleAndSlot(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{
		WhitelistRulePresent: true,
		GraySlotID:           "unit-gray-1",
		GraySlotName:         "demo-payment-prod-gray",
		GraySlotEphemeral:    false,
		GraySlotReplicas:     1,
		GatewayTagSynced:     true,
	})

	if plan.Empty() {
		t.Fatal("灰度过会话应产出回收清单")
	}
	if !plan.HasKind(ReclaimGrayWhitelist) {
		t.Error("缺白名单规则回收项")
	}
	if !plan.HasKind(ReclaimGraySlot) {
		t.Error("缺灰度验证槽回收项（正是'规则删了槽还在跑'的根因）")
	}
	if !plan.HasKind(ReclaimGatewayTag) {
		t.Error("缺网关染色回收项")
	}
	if !plan.Recoverable {
		t.Error("持久槽缩到 0 + 撤规则都可恢复，Recoverable 应为 true")
	}

	for _, it := range plan.Items {
		if it.Kind != ReclaimGraySlot {
			continue
		}
		if it.Action != ReclaimScaleZero {
			t.Errorf("持久灰度槽必须缩到 0，实际 %q", it.Action)
		}
		if it.TargetId != "unit-gray-1" {
			t.Errorf("灰度槽回收项要带单元 Id，实际 %q", it.TargetId)
		}
	}
	// 界面文案由后端下发（前端不再维护一份枚举映射）。
	for _, it := range plan.Items {
		if it.KindLabel == "" || it.ActionLabel == "" {
			t.Errorf("回收项 %q 缺界面文案（kind_label / action_label）", it.Kind)
		}
	}
}

func TestBuildReclaimPlan_EphemeralSlotIsDeleted(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{
		GraySlotID:        "unit-eph-1",
		GraySlotName:      "demo-payment-prod-gray-4e99d12f",
		GraySlotEphemeral: true,
		GraySlotReplicas:  1,
	})
	if plan.HasKind(ReclaimGrayWhitelist) {
		t.Error("没有规则就不该列白名单项")
	}
	var got *ReclaimItem
	for idx := range plan.Items {
		if plan.Items[idx].Kind == ReclaimGraySlot {
			got = &plan.Items[idx]
		}
	}
	if got == nil {
		t.Fatal("缺灰度槽回收项")
	}
	if got.Action != ReclaimDelete {
		t.Errorf("会话级临时槽应删除，实际 %q", got.Action)
	}
	if plan.Recoverable {
		t.Error("删除不可恢复，Recoverable 应为 false")
	}
}

func TestBuildReclaimPlan_AlreadyZeroSlotNotListed(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{
		GraySlotID:       "unit-gray-1",
		GraySlotName:     "demo-payment-prod-gray",
		GraySlotReplicas: 0,
	})
	if plan.HasKind(ReclaimGraySlot) {
		t.Error("已经缩到 0 的槽不必再列（避免重复写、界面噪音）")
	}
	if !plan.Empty() {
		t.Errorf("没有任何要回收的资源时应为空清单，实际 %+v", plan.Items)
	}
}

func TestBuildReclaimPlan_WhitelistDeletionPendingBlocks(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{
		WhitelistRulePresent:     true,
		WhitelistDeletionPending: true,
	})
	if !plan.HasKind(ReclaimGrayWhitelist) {
		t.Fatal("待确认删除的规则也要列出来（用户要看得到它在撤）")
	}
	if plan.Items[0].BlockReason == "" {
		t.Error("插件未确认删除时必须给出 BlockReason，界面才能提示'等插件确认'")
	}
}

func TestBuildReclaimPlan_EmptyWhenNothingToReclaim(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{})
	if !plan.Empty() {
		t.Errorf("无资源应空清单，实际 %+v", plan.Items)
	}
	if plan.ItemCount() != 0 {
		t.Errorf("ItemCount 应为 0，实际 %d", plan.ItemCount())
	}
	if !strings.Contains(plan.Summary, "没有") {
		t.Errorf("空清单摘要应明说没有要回收的，实际 %q", plan.Summary)
	}
	if plan.HasKind(ReclaimGrayWhitelist) || plan.HasKind(ReclaimGraySlot) {
		t.Error("空清单不该命中任何类别")
	}
}

func TestBuildReclaimPlan_SummaryNamesActions(t *testing.T) {
	plan := BuildReclaimPlan(ReclaimFacts{
		WhitelistRulePresent: true,
		GraySlotID:           "unit-gray-1",
		GraySlotName:         "demo-payment-prod-gray",
		GraySlotReplicas:     1,
	})
	sum := plan.Summary
	if !strings.Contains(sum, "撤掉 · 灰度白名单规则") {
		t.Errorf("摘要要写清动作+类别（可读分隔），实际 %q", sum)
	}
	if !strings.Contains(sum, "缩到 0 · 灰度白名单验证槽") {
		t.Errorf("摘要要包含缩容条目，实际 %q", sum)
	}
}
