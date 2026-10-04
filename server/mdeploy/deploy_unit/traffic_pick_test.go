package deployunit

import "testing"

func blueGreenUnit(name string, role SLOT_ROLE, ready int, active bool) *DeployUnit {
	unit := NewDeployUnit(*NewCreateDeployUnitSpec())
	unit.Name = name
	unit.CapacityClass = CAPACITY_STANDARD
	unit.ReleaseShape = SHAPE_BLUE_GREEN
	unit.SlotRole = role
	unit.LaneId = "serving"
	unit.Status = UNIT_STATUS_ACTIVE
	unit.ReadyReplicas = ready
	unit.TrafficBinding = &TrafficBinding{IsActive: active}
	return unit
}

func TestPickTrafficUnitBlueGreenAfterCutover(t *testing.T) {
	green := blueGreenUnit("green", SLOT_GREEN, 0, false)
	blue := blueGreenUnit("blue", SLOT_BLUE, 3, true)
	got := PickTrafficUnit([]*DeployUnit{green, blue})
	if got != blue {
		t.Fatalf("expected blue (ready 3), got %s", got.Name)
	}
}

func TestPickTrafficUnitSkipsPreAndGray(t *testing.T) {
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.Name = "pre"
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	pre.SlotRole = SLOT_PRE_RELEASE
	pre.ReadyReplicas = 1
	pre.TrafficBinding = &TrafficBinding{IsActive: true}

	stable := NewDeployUnit(*NewCreateDeployUnitSpec())
	stable.Name = "stable"
	stable.CapacityClass = CAPACITY_STANDARD
	stable.SlotRole = SLOT_STABLE
	stable.ReadyReplicas = 2
	stable.Status = UNIT_STATUS_ACTIVE

	got := PickTrafficUnit([]*DeployUnit{pre, stable})
	if got != stable {
		t.Fatalf("expected stable, got %s", got.Name)
	}
}

func TestAdmitRouteIDUsesServingGatewayRef(t *testing.T) {
	serving := NewDeployUnit(*NewCreateDeployUnitSpec())
	serving.Status = UNIT_STATUS_ACTIVE
	serving.ReleaseShape = SHAPE_SINGLE
	serving.SlotRole = SLOT_STABLE
	serving.TrafficBinding = &TrafficBinding{
		GatewayRef:         "demo-shop-web-prod",
		GatewayFacilityRef: "gw-1",
		IsActive:           true,
	}
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.Status = UNIT_STATUS_ACTIVE
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	pre.SlotRole = SLOT_PRE_RELEASE
	pre.LaneId = "demo-shop-web-prod-pre-lane"
	pre.TrafficBinding = &TrafficBinding{GatewayFacilityRef: "gw-1", IsActive: true}
	if got := AdmitRouteID(PickServingUnit([]*DeployUnit{pre, serving})); got != "demo-shop-web-prod" {
		t.Fatalf("route %q", got)
	}
	if got := AdmitGatewayFacilityRef([]*DeployUnit{pre, serving}); got != "gw-1" {
		t.Fatalf("facility %q", got)
	}
}

func TestPickTrafficUnitPrefersReadyOverStaleActive(t *testing.T) {
	drained := blueGreenUnit("green", SLOT_GREEN, 0, true)
	serving := blueGreenUnit("blue", SLOT_BLUE, 2, false)
	got := PickTrafficUnit([]*DeployUnit{drained, serving})
	if got != serving {
		t.Fatalf("expected the side that still has ready replicas, got %s", got.Name)
	}
}
