package gateway

import "testing"

func TestPlanReconcileLanes_GroupsAndFlags(t *testing.T) {
	refs := []ReconcileLaneRef{
		{ServiceId: "svc-a", LaneId: "lane-a", Serving: true},
		{ServiceId: "svc-a", LaneId: "lane-a", Serving: true}, // 同泳道下一槽
		{ServiceId: "svc-a", LaneId: "lane-pre", PreRelease: true},
		{ServiceId: "svc-a", LaneId: "lane-gray"}, // 只有灰度 ⇒ 跳过
		{ServiceId: "svc-b", LaneId: "", Serving: true},
	}
	got := PlanReconcileLanes(refs, "")
	if len(got) != 3 {
		t.Fatalf("got %d lanes want 3: %+v", len(got), got)
	}
	if got[0].ServiceId != "svc-a" || got[0].LaneId != "lane-a" || !got[0].EnsureServing || got[0].EnsurePreRelease || got[0].SkipReason != "" {
		t.Fatalf("lane[0]=%+v", got[0])
	}
	if got[1].ServiceId != "svc-a" || got[1].LaneId != "lane-pre" || got[1].EnsureServing || !got[1].EnsurePreRelease || got[1].PreUnitCount != 1 {
		t.Fatalf("lane[1]=%+v", got[1])
	}
	// 空 lane 的单槽正式单元也要能对账（线上 `demo-shop-web-prod` 就是这个形态）。
	if got[2].ServiceId != "svc-b" || got[2].LaneId != "" || !got[2].EnsureServing {
		t.Fatalf("lane[2]=%+v", got[2])
	}
}

func TestPlanReconcileLanes_MixedLaneSameKey(t *testing.T) {
	// 同 service + lane 同时有 serving 与 pre（历史形态）⇒ 两个动作都要出。
	got := PlanReconcileLanes([]ReconcileLaneRef{
		{ServiceId: "svc-a", LaneId: "lane-x", Serving: true},
		{ServiceId: "svc-a", LaneId: "lane-x", PreRelease: true},
	}, "")
	if len(got) != 1 {
		t.Fatalf("got %d want 1", len(got))
	}
	if !got[0].EnsureServing || !got[0].EnsurePreRelease {
		t.Fatalf("want both flags: %+v", got[0])
	}
}

func TestPlanReconcileLanes_LaneFilter(t *testing.T) {
	refs := []ReconcileLaneRef{
		{ServiceId: "svc-a", LaneId: "lane-a", Serving: true},
		{ServiceId: "svc-b", LaneId: "lane-b", Serving: true},
	}
	got := PlanReconcileLanes(refs, "lane-b")
	if len(got) != 1 || got[0].LaneId != "lane-b" {
		t.Fatalf("got %+v", got)
	}
	if n := len(PlanReconcileLanes(refs, "missing")); n != 0 {
		t.Fatalf("missing filter should yield 0, got %d", n)
	}
}

func TestPlanReconcileLanes_SkipsGrayOnly(t *testing.T) {
	got := PlanReconcileLanes([]ReconcileLaneRef{
		{ServiceId: "svc-a", LaneId: "lane-gray"},
	}, "")
	if len(got) != 0 {
		t.Fatalf("gray-only lane must be skipped, got %+v", got)
	}
}

func TestPlanReconcileLanes_AmbiguousPreLaneSkipped(t *testing.T) {
	// 全链路预发泳道：两个服务的预发单元共用同一 lane_id ⇒ 预发不自动收敛，但**都要出现在结果里**。
	got := PlanReconcileLanes([]ReconcileLaneRef{
		{ServiceId: "svc-gw", LaneId: "lane-pre", PreRelease: true},
		{ServiceId: "svc-inv", LaneId: "lane-pre", PreRelease: true},
	}, "")
	if len(got) != 2 {
		t.Fatalf("got %d want 2: %+v", len(got), got)
	}
	for _, l := range got {
		if l.EnsurePreRelease {
			t.Fatalf("ambiguous pre lane must not be auto-reconciled: %+v", l)
		}
		if l.SkipReason == "" {
			t.Fatalf("expected a human-readable skip reason: %+v", l)
		}
		if l.PreUnitCount != 2 {
			t.Fatalf("PreUnitCount=%d want 2", l.PreUnitCount)
		}
	}
}

func TestPreLaneAmbiguous(t *testing.T) {
	if PreLaneAmbiguous(1) {
		t.Fatal("single pre unit is not ambiguous")
	}
	if !PreLaneAmbiguous(2) {
		t.Fatal("two pre units sharing a lane id are ambiguous")
	}
}
