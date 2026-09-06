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
		{"managed missing lane", true, "", "svc-1", true},
		{"live same service", true, "lane-a", "svc-1", false},
		{"cross service dead", true, "lane-a", "svc-other", true},
		{"legacy no service label", true, "lane-a", "", false},
		{"deleting only", true, "lane-b", "svc-1", true},
		{"unknown lane", true, "lane-z", "svc-1", true},
		{"other lane live", true, "lane-c", "svc-9", false},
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
}
