package deployunit

import "testing"

func TestValidateLaneIntegrityBlueGreen(t *testing.T) {
	units := []*DeployUnit{
		{CreateDeployUnitSpec: CreateDeployUnitSpec{SlotRole: SLOT_BLUE, ReleaseShape: SHAPE_BLUE_GREEN}},
	}
	view := AssessLaneIntegrity(SHAPE_BLUE_GREEN, units)
	if view == nil || view.Complete || len(view.Missing) == 0 || view.Missing[0] != string(SLOT_GREEN) {
		t.Fatalf("expected incomplete blue_green missing green, got %+v", view)
	}
	if err := ValidateLaneIntegrity(SHAPE_BLUE_GREEN, units); err == nil {
		t.Fatal("expected incomplete blue_green lane")
	}
	units = append(units, &DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{SlotRole: SLOT_GREEN, ReleaseShape: SHAPE_BLUE_GREEN},
	})
	view = AssessLaneIntegrity(SHAPE_BLUE_GREEN, units)
	if view == nil || !view.Complete {
		t.Fatalf("expected complete blue_green, got %+v", view)
	}
	if err := ValidateLaneIntegrity(SHAPE_BLUE_GREEN, units); err != nil {
		t.Fatal(err)
	}
}

func TestValidateLaneIntegrityMultiSlot(t *testing.T) {
	if err := ValidateLaneIntegrity(SHAPE_MULTI_SLOT, []*DeployUnit{{}}); err == nil {
		t.Fatal("expected at least 2 slots")
	}
	if err := ValidateLaneIntegrity(SHAPE_MULTI_SLOT, []*DeployUnit{{}, {}}); err != nil {
		t.Fatal(err)
	}
}

func TestAssertLaneConsistentWithExisting(t *testing.T) {
	existing := []*DeployUnit{{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			CapacityClass: CAPACITY_STANDARD,
			ReleaseShape:  SHAPE_BLUE_GREEN,
			Platform:      PLATFORM_K8S,
			LaneId:        "lane-1",
		},
	}}
	spec := NewCreateDeployUnitSpec()
	spec.LaneId = "lane-1"
	spec.CapacityClass = CAPACITY_VALIDATION
	spec.ReleaseShape = SHAPE_BLUE_GREEN
	spec.Platform = PLATFORM_K8S
	if err := AssertLaneConsistentWithExisting(spec, existing); err == nil {
		t.Fatal("expected capacity_class mismatch")
	}
	spec.CapacityClass = CAPACITY_STANDARD
	spec.TrafficBinding = nil
	if err := AssertLaneConsistentWithExisting(spec, existing); err != nil {
		t.Fatal(err)
	}
}

func TestAssertLaneConsistentTrafficBinding(t *testing.T) {
	existing := []*DeployUnit{{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			CapacityClass: CAPACITY_STANDARD,
			ReleaseShape:  SHAPE_BLUE_GREEN,
			Platform:      PLATFORM_K8S,
			LaneId:        "lane-1",
			TrafficBinding: &TrafficBinding{
				Provider:           TRAFFIC_PROVIDER_APISIX,
				GatewayFacilityRef: "gw-1",
				BackendRef:         "10.0.1.11:8080",
			},
		},
	}}
	spec := NewCreateDeployUnitSpec()
	spec.LaneId = "lane-1"
	spec.CapacityClass = CAPACITY_STANDARD
	spec.ReleaseShape = SHAPE_BLUE_GREEN
	spec.Platform = PLATFORM_K8S
	spec.SlotRole = SLOT_GREEN
	spec.TrafficBinding = &TrafficBinding{
		Provider:           TRAFFIC_PROVIDER_LB,
		GatewayFacilityRef: "gw-1",
		BackendRef:         "10.0.1.12:8080",
	}
	if err := AssertLaneConsistentWithExisting(spec, existing); err == nil {
		t.Fatal("expected provider mismatch")
	}
	spec.TrafficBinding.Provider = TRAFFIC_PROVIDER_APISIX
	spec.TrafficBinding.GatewayFacilityRef = "gw-other"
	if err := AssertLaneConsistentWithExisting(spec, existing); err == nil {
		t.Fatal("expected gateway_facility_ref mismatch")
	}
	spec.TrafficBinding.GatewayFacilityRef = "gw-1"
	if err := AssertLaneConsistentWithExisting(spec, existing); err != nil {
		t.Fatal(err)
	}
}

func TestLaneSiblingsFromUnits(t *testing.T) {
	got := LaneSiblingsFromUnits([]*DeployUnit{
		{
			Id: "u-blue",
			CreateDeployUnitSpec: CreateDeployUnitSpec{
				Name:           "shop-blue",
				SlotRole:       SLOT_BLUE,
				TrafficBinding: &TrafficBinding{IsActive: true},
			},
		},
		{
			Id: "u-green",
			CreateDeployUnitSpec: CreateDeployUnitSpec{
				Name:     "shop-green",
				SlotRole: SLOT_GREEN,
			},
		},
	})
	if len(got) != 2 || got[0].Name != "shop-blue" || !got[0].IsActive || got[1].IsActive {
		t.Fatalf("%+v", got)
	}
}
