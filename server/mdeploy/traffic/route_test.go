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
