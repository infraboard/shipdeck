package gateway

import "testing"

func TestIsOrphanManagedRoute(t *testing.T) {
	live := BuildRouteLiveIndex([]LiveUnitRef{
		{LaneId: "lane-a", ServiceId: "svc-1", Live: true},
		{LaneId: "lane-a", ServiceId: "svc-2", Live: true},
		{LaneId: "lane-b", ServiceId: "svc-1", Live: false}, // deleting
		{LaneId: "lane-c", ServiceId: "svc-9", Live: true},
	})

	cases := []struct {
		name              string
		managed           bool
		laneID, serviceID string
		want              bool
	}{
		{"unmanaged", false, "lane-x", "svc-1", false},
		{"managed no labels at all", true, "", "", true},
		{"live same service", true, "lane-a", "svc-1", false},
		{"cross service dead", true, "lane-a", "svc-other", true},
		{"legacy no service label", true, "lane-a", "", false},
		{"deleting only", true, "lane-b", "svc-1", true},
		{"unknown lane", true, "lane-z", "svc-1", true},
		{"other lane live", true, "lane-c", "svc-9", false},
		// 真实误判回归（APISIX_K8S_MIGRATION.md §4.10③）：入口路由只有 service 标签、
		// 没有 lane 标签（平台本来就写不出 lane）⇒ 服务还活着就**不是**孤儿。
		{"entry route no lane but service live", true, "", "svc-1", false},
		{"entry route no lane and service gone", true, "", "svc-gone", true},
	}
	for _, c := range cases {
		got := IsOrphanManagedRoute(c.managed, c.laneID, c.serviceID, live)
		if got != c.want {
			t.Fatalf("%s: got=%v want=%v", c.name, got, c.want)
		}
	}
}

func TestBuildRouteLiveIndex_SkipsEmptyLane(t *testing.T) {
	live := BuildRouteLiveIndex([]LiveUnitRef{
		{LaneId: "", ServiceId: "svc-1", Live: true},
		{LaneId: "  ", ServiceId: "svc-1", Live: true},
	})
	if live.HasLive("lane-a", "svc-1") {
		t.Fatal("expected empty")
	}
	// 无泳道的单元仍然要让"服务还活着"成立（否则入口路由会被误判孤儿）。
	if !live.HasLiveService("svc-1") {
		t.Fatal("expected service live index to include lane-less unit")
	}
}

func TestBuildRouteLiveIndex_ServiceIndexSkipsDeleting(t *testing.T) {
	live := BuildRouteLiveIndex([]LiveUnitRef{
		{LaneId: "lane-a", ServiceId: "svc-1", Live: false},
		{LaneId: "", ServiceId: "svc-2", Live: true},
	})
	if live.HasLiveService("svc-1") {
		t.Fatal("deleting unit must not keep service alive")
	}
	if !live.HasLiveService("svc-2") {
		t.Fatal("expected svc-2 alive")
	}
}
