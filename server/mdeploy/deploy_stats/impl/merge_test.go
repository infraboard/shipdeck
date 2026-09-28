package impl

import (
	"testing"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"
)

func TestMergeOccupancySpacesAddsIdleTenant(t *testing.T) {
	now := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)
	spaces := []*deploystats.NamedRow{
		{Key: "busy", Namespace: "busy", Summary: deploystats.Counters{ForwardTerminal: 4}.Summary()},
	}
	occ := map[string]*occRow{
		"busy": {Namespace: "busy", UnitCount: 2, ServiceCount: 2, LastDeployAt: &now},
		"idle": {Namespace: "idle", UnitCount: 13, ServiceCount: 9},
	}
	got := mergeOccupancySpaces(spaces, occ)
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].UnitCount != 2 || got[0].LastDeployAt == nil {
		t.Fatalf("busy overlay %+v", got[0])
	}
	var idle *deploystats.NamedRow
	for _, row := range got {
		if row.Key == "idle" {
			idle = row
		}
	}
	if idle == nil || idle.UnitCount != 13 || idle.ForwardTerminal != 0 {
		t.Fatalf("idle %+v", idle)
	}
}

func TestMergeOccupancyAppsAddsIdleApp(t *testing.T) {
	apps := []*deploystats.NamedRow{
		{Key: "a1", Namespace: "ns", AppId: "a1", Summary: deploystats.Counters{ForwardTerminal: 3}.Summary()},
	}
	occ := []appOccRow{
		{Namespace: "ns", AppId: "a1", UnitCount: 4, ServiceCount: 2},
		{Namespace: "ns", AppId: "a2", UnitCount: 1, ServiceCount: 1},
	}
	got := mergeOccupancyApps(apps, occ)
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].ServiceCount != 2 {
		t.Fatalf("overlay service_count=%d", got[0].ServiceCount)
	}
	var idle *deploystats.NamedRow
	for _, row := range got {
		if row.AppId == "a2" {
			idle = row
		}
	}
	if idle == nil || idle.ForwardTerminal != 0 || idle.ServiceCount != 1 {
		t.Fatalf("idle app %+v", idle)
	}
}

func TestMergeOccupancyServicesAddsIdleService(t *testing.T) {
	svcs := []*deploystats.NamedRow{
		{Key: "s1", AppId: "a1", ServiceId: "s1", Summary: deploystats.Counters{Failed: 1}.Summary()},
	}
	occ := []svcOccRow{
		{Namespace: "ns", AppId: "a1", ServiceId: "s1", UnitCount: 2},
		{Namespace: "ns", AppId: "a1", ServiceId: "s2", UnitCount: 1},
	}
	got := mergeOccupancyServices(svcs, occ)
	if len(got) != 2 {
		t.Fatalf("len=%d", len(got))
	}
	if got[0].UnitCount != 2 {
		t.Fatalf("overlay unit_count=%d", got[0].UnitCount)
	}
	found := false
	for _, row := range got {
		if row.ServiceId == "s2" && row.ForwardTerminal == 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing idle service %+v", got)
	}
}
