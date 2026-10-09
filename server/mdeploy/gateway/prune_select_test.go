package gateway

import "testing"

func pruneTestLive() RouteLiveIndex {
	return BuildRouteLiveIndex([]LiveUnitRef{
		{LaneId: "demo-shop-api-prod-serving", ServiceId: "svc-api", Live: true},
		{LaneId: "", ServiceId: "svc-web", Live: true}, // 单槽正式入口（无 lane）
		{LaneId: "", ServiceId: "svc-worker", Live: true},
		{LaneId: "demo-order-prod-validate", ServiceId: "svc-order", Live: true},
		{LaneId: "dead-lane", ServiceId: "svc-gone", Live: false},
	})
}

func TestSelectOrphanRoutes_KeepsLiveEntries(t *testing.T) {
	live := pruneTestLive()
	views := []OrphanView{
		// 线上正式入口：只有 service 标签、没有 lane 标签 ⇒ **不是**孤儿（真实误判回归）。
		{Id: "demo-shop-web-prod", Managed: true, ServiceId: "svc-web"},
		{Id: "demo-worker-prod-production", Managed: true, ServiceId: "svc-worker"},
		// 在用 gray 路由同样只有 service 标签 ⇒ 不是孤儿。
		{Id: "demo-shop-web-prod--gray", Managed: true, ServiceId: "svc-web"},
		// 泳道活着 ⇒ 不是孤儿。
		{Id: "demo-shop-api-prod-serving", Managed: true, LaneId: "demo-shop-api-prod-serving", ServiceId: "svc-api"},
		// 人工建的路由（非纳管）⇒ 永不碰。
		{Id: "hand-made", Managed: false, ServiceId: "svc-web"},
		// 泳道已死 ⇒ 真孤儿。
		{Id: "demo-order-prod-old", Managed: true, LaneId: "dead-lane", ServiceId: "svc-gone"},
		// 既无 lane 也无 service 标签 ⇒ 真连不上 ⇒ 真孤儿。
		{Id: "stray-route", Managed: true},
	}
	got := SelectOrphanRoutes(views, live, nil, "")
	ids := make([]string, 0, len(got))
	for _, s := range got {
		ids = append(ids, s.Id)
	}
	if len(ids) != 2 || ids[0] != "demo-order-prod-old" || ids[1] != "stray-route" {
		t.Fatalf("unexpected orphan set: %v", ids)
	}
}

func TestSelectOrphanRoutes_KeepSetHoldsBack(t *testing.T) {
	live := pruneTestLive()
	views := []OrphanView{
		{Id: "stray-route", Managed: true},
	}
	keep := map[string]struct{}{"stray-route": {}}
	got := SelectOrphanRoutes(views, live, keep, "")
	if len(got) != 1 || !got[0].Held {
		t.Fatalf("expected held-back selection, got %+v", got)
	}
}

func TestSelectOrphanRoutes_LaneFilter(t *testing.T) {
	live := pruneTestLive()
	views := []OrphanView{
		{Id: "a", Managed: true, LaneId: "dead-lane", ServiceId: "svc-gone"},
		{Id: "b", Managed: true, LaneId: "other-dead", ServiceId: "svc-gone"},
	}
	if got := SelectOrphanRoutes(views, live, nil, "dead-lane"); len(got) != 1 || got[0].Id != "a" {
		t.Fatalf("lane filter failed: %+v", got)
	}
}

func TestSelectOrphanUpstreams_ReferenceCount(t *testing.T) {
	views := []OrphanView{
		{Id: "demo-shop-api-prod--gray", Managed: true},              // 无名上游：真孤儿
		{Id: "in-use-by-route", Managed: true},                        // 有路由引用 ⇒ 不是孤儿
		{Id: "hand-made-up", Managed: false},                          // 人工建 ⇒ 永不碰
	}
	refCounts := map[string]int{"in-use-by-route": 1}
	got := SelectOrphanUpstreams(views, refCounts, nil, "")
	if len(got) != 1 || got[0].Id != "demo-shop-api-prod--gray" {
		t.Fatalf("unexpected upstream orphan set: %+v", got)
	}
}

func TestSelectOrphanUpstreams_LaneFilterUsesUpstreamLabel(t *testing.T) {
	views := []OrphanView{
		{Id: "u1", Managed: true, LaneId: "lane-1"},
		{Id: "u2", Managed: true, LaneId: "lane-2"},
	}
	got := SelectOrphanUpstreams(views, nil, nil, "lane-2")
	if len(got) != 1 || got[0].Id != "u2" {
		t.Fatalf("lane filter failed: %+v", got)
	}
}
