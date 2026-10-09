package traffic_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func TestAssertLaneTrafficBindingConsistent(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:           deployunit.TRAFFIC_PROVIDER_APISIX,
					GatewayFacilityRef: "gw-1",
				},
			},
		},
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:           deployunit.TRAFFIC_PROVIDER_APISIX,
					GatewayFacilityRef: "gw-1",
				},
			},
		},
	}
	if err := traffic.AssertLaneTrafficBindingConsistent(units); err != nil {
		t.Fatal(err)
	}

	units[1].TrafficBinding.Provider = deployunit.TRAFFIC_PROVIDER_LB
	if err := traffic.AssertLaneTrafficBindingConsistent(units); err == nil {
		t.Fatal("expected provider mismatch")
	}

	units[1].TrafficBinding.Provider = deployunit.TRAFFIC_PROVIDER_APISIX
	units[1].TrafficBinding.GatewayFacilityRef = "gw-2"
	if err := traffic.AssertLaneTrafficBindingConsistent(units); err == nil {
		t.Fatal("expected gateway_facility_ref mismatch")
	}
}

func TestAssertServingSwitchTarget(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_A}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_B}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_GRAY}},
	}
	if err := traffic.AssertServingSwitchTarget(units, deployunit.SLOT_B); err != nil {
		t.Fatal(err)
	}
	if err := traffic.AssertServingSwitchTarget(units, deployunit.SLOT_GRAY); err == nil {
		t.Fatal("expected gray rejected")
	}
	if err := traffic.AssertServingSwitchTarget(units, deployunit.SLOT_BLUE); err == nil {
		t.Fatal("expected missing role rejected")
	}
}

// 白名单挂插件用「单个已解析的入口单元」构路由（InstallAdmitPlugin 的 DeployUnitId 路径）。
// 无泳道的正式入口 lane_id 为空、route id 来自 gateway_ref；这条路径必须和写规则时的
// ServingEntryRouteID 得出同一个 route id，否则插件挂到空路由上，名单永远停在未生效。
func TestBuildRouteContextLaneLessServingKeepsGatewayRefRouteID(t *testing.T) {
	unit := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	unit.Namespace = "default"
	unit.ServiceId = "demo-shop-web"
	unit.EnvironmentId = "prod"
	unit.Name = "demo-shop-web-prod"
	unit.Status = deployunit.UNIT_STATUS_ACTIVE
	unit.SlotRole = deployunit.SLOT_STABLE
	unit.TrafficBinding = &deployunit.TrafficBinding{
		Provider:           deployunit.TRAFFIC_PROVIDER_APISIX,
		GatewayRef:         "demo-shop-web-prod",
		GatewayFacilityRef: "gw-1",
		BackendRef:         "host.docker.internal:30100",
		IsActive:           true,
	}
	if unit.LaneId != "" {
		t.Fatalf("前置条件：正式入口 lane_id 应为空，实际 %q", unit.LaneId)
	}

	route := traffic.BuildRouteContext(unit.Namespace, unit.ServiceId, unit.EnvironmentId,
		unit.LaneId, []*deployunit.DeployUnit{unit})
	if route.Provider != deployunit.TRAFFIC_PROVIDER_APISIX {
		t.Fatalf("provider %q, want apisix", route.Provider)
	}
	got, err := traffic.RouteID(route)
	if err != nil {
		t.Fatal(err)
	}
	if want := deployunit.ServingEntryRouteID([]*deployunit.DeployUnit{unit}); got != want {
		t.Fatalf("route id %q, want %q（写规则与挂插件必须同一口径）", got, want)
	}
}
