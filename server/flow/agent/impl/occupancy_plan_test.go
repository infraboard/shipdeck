package impl

import "testing"

// TestOccupancyRepairPlanCoversUnindexedSessions 钉住"未入索引的 agent 也要对账" ✓。
//
// 真实故障（2026-10-07 ✓）：集群 agent 的 `env` 为空 ⇒ 不进 `agent:idx:*` ⇒ 旧实现
// （`counts` ∪ `LiveIDs`(idx)）**漏掉它** ⇒ 占槽泄漏永远不自愈 ✗（只能人工 repair ✗）。
func TestOccupancyRepairPlanCoversUnindexedSessions(t *testing.T) {
	plan := occupancyRepairPlan(nil, []string{"cluster-agent"})
	if got, ok := plan["cluster-agent"]; !ok || got != 0 {
		t.Fatalf("无账本占槽的在册 session 必须被校正到 0，got=%v ok=%v", got, ok)
	}
}

// TestOccupancyRepairPlanPrefersLedger 账本占槽必须压过 session 默认值 ✓（否则会把在跑任务算成 0 ✗）。
func TestOccupancyRepairPlanPrefersLedger(t *testing.T) {
	plan := occupancyRepairPlan(map[string]int{"ag-1": 3}, []string{"ag-1", "ag-2"})
	if plan["ag-1"] != 3 {
		t.Fatalf("账本占槽优先，want 3 got %d", plan["ag-1"])
	}
	if plan["ag-2"] != 0 {
		t.Fatalf("无账本占槽的 session 归零，want 0 got %d", plan["ag-2"])
	}
}

// TestOccupancyRepairPlanEdgeCases 空白 id / 负数 / 重复去重 ✓（Redis 键不能被污染 ✗）。
func TestOccupancyRepairPlanEdgeCases(t *testing.T) {
	plan := occupancyRepairPlan(
		map[string]int{"  ": 0, "ag-neg": -5},
		[]string{"", "  ", "ag-neg"},
	)
	if _, ok := plan[""]; ok {
		t.Fatal("空 id 不得进入计划")
	}
	if got := plan["ag-neg"]; got != 0 {
		t.Fatalf("负数必须归零，got %d", got)
	}
	if len(plan) != 1 {
		t.Fatalf("重复 id 应去重，plan=%v", plan)
	}
}
