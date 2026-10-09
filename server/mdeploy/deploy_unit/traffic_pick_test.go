package deployunit

import (
	"strings"
	"testing"
)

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

func TestServingEntryRouteIDUsesServingGatewayRef(t *testing.T) {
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
	if got := ServingEntryRouteID([]*DeployUnit{pre, serving}); got != "demo-shop-web-prod" {
		t.Fatalf("route %q", got)
	}
	if got := AdmitGatewayFacilityRef([]*DeployUnit{pre, serving}); got != "gw-1" {
		t.Fatalf("facility %q", got)
	}
}

// 单槽正式（single/stable）没有泳道也没有 gateway_ref：入口路由就是单元自己的名字。
// 真实场景：demo-worker-prod（无 lane_id、无 gateway_ref）⇒ 旧口径解析为空 ⇒ 白名单永远写不进去。
func TestServingEntryRouteIDFallsBackToSingleSlotName(t *testing.T) {
	serving := NewDeployUnit(*NewCreateDeployUnitSpec())
	serving.Name = "demo-worker-prod"
	serving.Status = UNIT_STATUS_ACTIVE
	serving.ReleaseShape = SHAPE_SINGLE
	serving.SlotRole = SLOT_STABLE
	serving.Exposure.Enabled = true
	serving.TrafficBinding = &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}

	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.Name = "demo-worker-prod-gray"
	gray.Status = UNIT_STATUS_ACTIVE
	gray.ReleaseShape = SHAPE_GRAY
	gray.SlotRole = SLOT_GRAY
	gray.LaneId = "demo-worker-prod-gray-lane"
	gray.TrafficBinding = &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}

	if got := ServingEntryRouteID([]*DeployUnit{serving, gray}); got != "demo-worker-prod" {
		t.Fatalf("route %q", got)
	}
}

// 没有入口（暴露未开）时**不编造**路由 id，并给出"先给正式槽配入口"的改法。
func TestServingEntryRouteIDRefusesWithoutEntry(t *testing.T) {
	serving := NewDeployUnit(*NewCreateDeployUnitSpec())
	serving.Name = "demo-worker-prod"
	serving.Status = UNIT_STATUS_ACTIVE
	serving.ReleaseShape = SHAPE_SINGLE
	serving.SlotRole = SLOT_STABLE
	serving.TrafficBinding = &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}

	if got := ServingEntryRouteID([]*DeployUnit{serving}); got != "" {
		t.Fatalf("expected empty route id without entry, got %q", got)
	}
	if got := ServingEntryRouteProblem([]*DeployUnit{serving}); !strings.Contains(got, "还没有网关入口") {
		t.Fatalf("problem %q", got)
	}
}

// 灰度/预发单元**自己**不能当正式入口（PickServingUnit 会跳过它们）。
func TestServingEntryRouteIDIgnoresGrayOnlyLane(t *testing.T) {
	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.Name = "demo-worker-prod-gray"
	gray.Status = UNIT_STATUS_ACTIVE
	gray.ReleaseShape = SHAPE_GRAY
	gray.SlotRole = SLOT_GRAY
	gray.LaneId = "demo-worker-prod-gray-lane"
	gray.Exposure.Enabled = true
	gray.TrafficBinding = &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}

	if got := ServingEntryRouteID([]*DeployUnit{gray}); got != "" {
		t.Fatalf("expected empty route id for gray-only lane, got %q", got)
	}
	if got := ServingEntryRouteProblem([]*DeployUnit{gray}); !strings.Contains(got, "还没有正式部署单元") {
		t.Fatalf("problem %q", got)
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
