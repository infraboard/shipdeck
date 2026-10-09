package traffic_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func TestWebhookAdapter_SwitchBlueGreen(t *testing.T) {
	var got traffic.WebhookPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	traffic.GetConfig().WebhookURL = srv.URL
	route := traffic.BuildRouteContext("ns", "svc", "env", "lane-1", []*deployunit.DeployUnit{
		{
			Id: "u-blue",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				SlotRole: deployunit.SLOT_BLUE,
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_LB,
					BackendRef: "pool-blue",
					IsActive:   true,
				},
			},
		},
		{
			Id: "u-green",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				SlotRole: deployunit.SLOT_GREEN,
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_LB,
					BackendRef: "pool-green",
				},
			},
		},
	})
	executed, err := traffic.ExecuteSwitch(context.Background(), route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN)
	if err != nil {
		t.Fatal(err)
	}
	if !executed {
		t.Fatal("expected adapter execution")
	}
	if got.Kind != "switch_blue_green" {
		t.Fatalf("kind=%s", got.Kind)
	}
	if got.FromSlotRole != "blue" || got.ToSlotRole != "green" {
		t.Fatalf("from=%s to=%s", got.FromSlotRole, got.ToSlotRole)
	}
	if len(got.Slots) != 2 {
		t.Fatalf("slots=%d", len(got.Slots))
	}
}

func TestBuildWeightSplit(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_BLUE,
			TrafficBinding: &deployunit.TrafficBinding{IsActive: true},
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole:       deployunit.SLOT_GREEN,
			TrafficBinding: &deployunit.TrafficBinding{},
		}},
	}
	w := traffic.BuildWeightSplit(units, 30)
	if w["green"] != 30 || w["blue"] != 70 {
		t.Fatalf("weights=%v", w)
	}
}

func TestBuildWeightSplit_MultiSlotCanaryConvention(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_STABLE, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
			IntendedSessionType: "canary",
		}},
		{CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_CANARY, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
			IntendedSessionType: "canary",
		}},
	}
	w := traffic.BuildWeightSplit(units, 30)
	if w["canary"] != 30 || w["stable"] != 70 {
		t.Fatalf("weights=%v", w)
	}
}

// 灰度滚动：候选（新版本）槽由会话指定，A/B 交替，不能假设 slot_b 一定是新槽。
func TestBuildWeightSplitForLane_SlotRolloutCandidate(t *testing.T) {
	units := []*deployunit.DeployUnit{
		{Id: "a", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_A, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
			IntendedSessionType: "slot_rollout",
		}},
		{Id: "b", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B, ReleaseShape: deployunit.SHAPE_MULTI_SLOT, CapacityClass: deployunit.CAPACITY_STANDARD,
			IntendedSessionType: "slot_rollout",
		}},
	}
	// 新版本落在 slot_a：slot_a 接 30%，slot_b 接 70%。
	w := traffic.BuildWeightSplitForLane(units, 30, deployunit.SLOT_A)
	if w["slot_a"] != 30 || w["slot_b"] != 70 {
		t.Fatalf("candidate=slot_a weights=%v", w)
	}
	// 交替后新版本落在 slot_b。
	w = traffic.BuildWeightSplitForLane(units, 30, deployunit.SLOT_B)
	if w["slot_b"] != 30 || w["slot_a"] != 70 {
		t.Fatalf("candidate=slot_b weights=%v", w)
	}
}

func TestBuildRouteContext_PrefersLaneWebhookURL(t *testing.T) {
	route := traffic.BuildRouteContext("ns", "svc", "env", "lane", []*deployunit.DeployUnit{
		{
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_LB,
					BackendRef: "https://traffic.example/hook",
				},
			},
		},
	})
	if route.WebhookURL != "https://traffic.example/hook" {
		t.Fatalf("webhook=%q", route.WebhookURL)
	}
	if !route.LegacyBackendWebhook {
		t.Fatal("expected LegacyBackendWebhook")
	}
	if route.GatewayRef != "" {
		t.Fatalf("gateway=%q", route.GatewayRef)
	}
}

func TestExecuteObserve_WebhookNotMarkedExecuted(t *testing.T) {
	route := &traffic.RouteContext{
		Provider:   deployunit.TRAFFIC_PROVIDER_LB,
		WebhookURL: "https://traffic.example/hook",
	}
	w, executed, err := traffic.ExecuteObserve(context.Background(), route)
	if err != nil {
		t.Fatal(err)
	}
	if executed {
		t.Fatal("webhook observe must not report executed")
	}
	if len(w) != 0 {
		t.Fatalf("weights=%v", w)
	}
}
