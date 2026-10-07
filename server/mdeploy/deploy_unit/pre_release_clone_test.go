package deployunit

import "testing"

func TestPreReleaseNameFromServing(t *testing.T) {
	cases := map[string]string{
		"demo-shop-web-prod":        "demo-shop-web-prod-pre",
		"demo-shop-api-prod-slot-a": "demo-shop-api-prod-pre",
		"demo-order-prod-blue":      "demo-order-prod-pre",
		"demo-order-prod-green":     "demo-order-prod-pre",
		"demo-worker-prod":          "demo-worker-prod-pre",
		"already-pre":               "already-pre",
	}
	for in, want := range cases {
		if got := PreReleaseNameFromServing(in); got != want {
			t.Fatalf("%s: got %s want %s", in, got, want)
		}
	}
}

func TestPreReleaseLaneFromServing(t *testing.T) {
	if got := PreReleaseLaneFromServing("shop-web-prod-serving", ""); got != "shop-web-prod-validate" {
		t.Fatalf("serving suffix: %s", got)
	}
	if got := PreReleaseLaneFromServing("lane-a", ""); got != "lane-a-pre" {
		t.Fatalf("plain: %s", got)
	}
	if got := PreReleaseLaneFromServing("", "demo-shop-web-prod"); got != "demo-shop-web-prod-pre-lane" {
		t.Fatalf("empty from name: %s", got)
	}
}

func TestPickServingUnitSkipsPreAndGray(t *testing.T) {
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.Status = UNIT_STATUS_ACTIVE
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	pre.SlotRole = SLOT_PRE_RELEASE
	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.Status = UNIT_STATUS_ACTIVE
	gray.ReleaseShape = SHAPE_GRAY
	gray.SlotRole = SLOT_GRAY
	slotA := NewDeployUnit(*NewCreateDeployUnitSpec())
	slotA.Id = "a"
	slotA.Status = UNIT_STATUS_ACTIVE
	slotA.ReleaseShape = SHAPE_MULTI_SLOT
	slotA.SlotRole = SLOT_A
	slotB := NewDeployUnit(*NewCreateDeployUnitSpec())
	slotB.Id = "b"
	slotB.Status = UNIT_STATUS_ACTIVE
	slotB.ReleaseShape = SHAPE_MULTI_SLOT
	slotB.SlotRole = SLOT_B
	slotB.TrafficBinding = &TrafficBinding{IsActive: true}
	got := PickServingUnit([]*DeployUnit{pre, gray, slotA, slotB})
	if got == nil || got.Id != "b" {
		t.Fatalf("want active slot_b, got %#v", got)
	}
}

func TestBuildPreReleaseSpecDoesNotShareServingLane(t *testing.T) {
	one := 2
	serving := &DeployUnit{
		Id: "serve-1",
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Namespace:      "default",
			AppId:          "app",
			ServiceId:      "svc",
			EnvironmentId:  "env",
			Name:           "demo-shop-web-prod",
			Platform:       PLATFORM_K8S,
			Kind:           KIND_DEPLOYMENT,
			LaneId:         "shop-web-prod-serving",
			CapacityClass:  CAPACITY_STANDARD,
			ReleaseShape:   SHAPE_SINGLE,
			SlotRole:       SLOT_STABLE,
			WorkloadSpec:   WorkloadSpec{Replicas: &one, KindSpec: map[string]any{"deployment_name": "demo-shop-web-prod"}},
			TrafficBinding: &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true, GatewayFacilityRef: "gw-1", GatewayRef: "serving-route"},
			Exposure:       ExposureSpec{Enabled: true, PathPrefix: "/payments*", Hosts: []string{"shop.xxx.com"}},
		},
	}
	spec := BuildPreReleaseSpec(serving, false)
	if spec.LaneId == serving.LaneId {
		t.Fatal("pre-release must not share serving lane")
	}
	if spec.LaneId != "shop-web-prod-validate" {
		t.Fatalf("lane %s", spec.LaneId)
	}
	if spec.ReleaseShape != SHAPE_PRE_RELEASE || spec.SlotRole != SLOT_PRE_RELEASE {
		t.Fatalf("shape/slot %s %s", spec.ReleaseShape, spec.SlotRole)
	}
	if spec.CapacityClass != CAPACITY_VALIDATION {
		t.Fatalf("class %s", spec.CapacityClass)
	}
	if spec.TrafficBinding == nil || !spec.TrafficBinding.IsActive {
		t.Fatal("pre-release Route is active on its own lane, not serving")
	}
	if spec.TrafficBinding.GatewayRef != "" {
		t.Fatal("pre-release must not reuse serving gateway_ref")
	}
	if !spec.Exposure.Enabled || spec.Exposure.Hosts[0] != "pre.shop.xxx.com" {
		t.Fatalf("host %#v", spec.Exposure.Hosts)
	}
	if spec.Exposure.PathPrefix != "/payments*" {
		t.Fatalf("path %s", spec.Exposure.PathPrefix)
	}
	if spec.Name == serving.Name {
		t.Fatal("name must differ")
	}
	if spec.WorkloadSpec.KindSpec["deployment_name"] == "demo-shop-web-prod" {
		t.Fatal("k8s deployment_name must not reuse serving")
	}
}

func TestGrayNameAndLaneFromServing(t *testing.T) {
	if got := GrayNameFromServing("demo-shop-api-prod-slot-a"); got != "demo-shop-api-prod-gray" {
		t.Fatalf("name %s", got)
	}
	if got := GrayLaneFromServing("shop-web-prod-serving", ""); got != "shop-web-prod-gray" {
		t.Fatalf("lane %s", got)
	}
	if got := GrayLaneFromServing("", "demo-shop-web-prod"); got != "demo-shop-web-prod-gray-lane" {
		t.Fatalf("empty lane %s", got)
	}
}

func TestFindGrayUnitSkipsEphemeral(t *testing.T) {
	eph := NewDeployUnit(*NewCreateDeployUnitSpec())
	eph.Status = UNIT_STATUS_ACTIVE
	eph.ReleaseShape = SHAPE_GRAY
	eph.SlotRole = SLOT_GRAY
	eph.Labels = map[string]string{LabelEphemeralGray: "true"}
	persist := NewDeployUnit(*NewCreateDeployUnitSpec())
	persist.Id = "g1"
	persist.Status = UNIT_STATUS_ACTIVE
	persist.ReleaseShape = SHAPE_GRAY
	persist.SlotRole = SLOT_GRAY
	if got := FindGrayUnit([]*DeployUnit{eph, persist}); got == nil || got.Id != "g1" {
		t.Fatalf("want persistent gray, got %#v", got)
	}
}

func TestBuildGraySpecIndependentLane(t *testing.T) {
	one := 2
	serving := &DeployUnit{
		Id: "serve-1",
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Namespace:     "default",
			AppId:         "app",
			ServiceId:     "svc",
			EnvironmentId: "env",
			Name:          "demo-shop-web-prod",
			Platform:      PLATFORM_K8S,
			Kind:          KIND_DEPLOYMENT,
			LaneId:        "shop-web-prod-serving",
			CapacityClass: CAPACITY_STANDARD,
			ReleaseShape:  SHAPE_SINGLE,
			SlotRole:      SLOT_STABLE,
			WorkloadSpec:  WorkloadSpec{Replicas: &one, KindSpec: map[string]any{"deployment_name": "demo-shop-web-prod"}},
			TrafficBinding: &TrafficBinding{
				Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true,
				GatewayFacilityRef: "gw-1", BackendRef: "10.0.0.1:8080",
			},
		},
	}
	spec := BuildGraySpec(serving, false)
	if spec.LaneId == serving.LaneId {
		t.Fatal("gray must not share serving lane")
	}
	if spec.ReleaseShape != SHAPE_GRAY || spec.SlotRole != SLOT_GRAY {
		t.Fatalf("shape/slot %s %s", spec.ReleaseShape, spec.SlotRole)
	}
	if spec.TrafficBinding == nil || spec.TrafficBinding.IsActive {
		t.Fatal("gray must not take public traffic")
	}
	if spec.TrafficBinding.BackendRef != "10.0.0.1:8080" {
		t.Fatalf("backend %s", spec.TrafficBinding.BackendRef)
	}
	if spec.Name != "demo-shop-web-prod-gray" {
		t.Fatalf("name %s", spec.Name)
	}
}

func TestBuildGraySpecFallsBackManualWithoutBackend(t *testing.T) {
	serving := &DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Name:           "svc-prod",
			LaneId:         "svc-prod-serving",
			ReleaseShape:   SHAPE_SINGLE,
			SlotRole:       SLOT_STABLE,
			TrafficBinding: &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true},
		},
	}
	spec := BuildGraySpec(serving, false)
	if spec.TrafficBinding == nil || spec.TrafficBinding.Provider != TRAFFIC_PROVIDER_MANUAL {
		t.Fatalf("want manual when backend missing, got %#v", spec.TrafficBinding)
	}
}

func TestPreReleaseHost(t *testing.T) {
	if got := PreReleaseHost("shop.xxx.com", "x"); got != "pre.shop.xxx.com" {
		t.Fatalf("%s", got)
	}
	if got := PreReleaseHost("pre.shop.xxx.com", "x"); got != "pre.shop.xxx.com" {
		t.Fatalf("no stack: %s", got)
	}
	if got := PreReleaseHost("", "Demo Shop"); got != "pre.demo-shop.local" {
		t.Fatalf("local: %s", got)
	}
}

func TestPreReleaseExposureNeedsHeal(t *testing.T) {
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	pre.SlotRole = SLOT_PRE_RELEASE
	pre.Exposure = ExposureSpec{Enabled: true, PathPrefix: "/"}
	pre.TrafficBinding = &TrafficBinding{Provider: TRAFFIC_PROVIDER_MANUAL, GatewayRef: "demo-shop-web-prod", IsActive: false}
	if !PreReleaseExposureNeedsHeal(pre) {
		t.Fatal("old pre unit without host / apisix must heal")
	}
	ApplyPreReleaseExposureToUnit(pre, &DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Name:     "demo-shop-web-prod",
			Exposure: ExposureSpec{Enabled: true, PathPrefix: "/", Hosts: []string{}},
			TrafficBinding: &TrafficBinding{
				Provider: TRAFFIC_PROVIDER_APISIX, GatewayFacilityRef: "gw-1", GatewayRef: "serving",
			},
		},
	}, false)
	if PreReleaseExposureNeedsHeal(pre) {
		t.Fatalf("healed still dirty hosts=%v tb=%#v prefix=%s", pre.Exposure.Hosts, pre.TrafficBinding, pre.Exposure.PathPrefix)
	}
	if pre.Exposure.PathPrefix != "/*" {
		t.Fatalf("root prefix must persist as catch-all, got %q", pre.Exposure.PathPrefix)
	}
	if pre.Exposure.Hosts[0] != "pre.demo-shop-web-prod.local" {
		t.Fatalf("host %v", pre.Exposure.Hosts)
	}
	if pre.TrafficBinding.GatewayRef != "" || pre.TrafficBinding.Provider != TRAFFIC_PROVIDER_APISIX || !pre.TrafficBinding.IsActive {
		t.Fatalf("tb %#v", pre.TrafficBinding)
	}
}

func TestWaveDisplayRank(t *testing.T) {
	pre := NewDeployUnit(*NewCreateDeployUnitSpec())
	pre.ReleaseShape = SHAPE_PRE_RELEASE
	gray := NewDeployUnit(*NewCreateDeployUnitSpec())
	gray.ReleaseShape = SHAPE_GRAY
	formal := NewDeployUnit(*NewCreateDeployUnitSpec())
	formal.ReleaseShape = SHAPE_SINGLE
	if WaveDisplayRank(pre) >= WaveDisplayRank(gray) || WaveDisplayRank(gray) >= WaveDisplayRank(formal) {
		t.Fatalf("want pre < gray < formal")
	}
}
