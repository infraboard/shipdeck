//go:build integration

package traffic_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
	"github.com/infraboard/shipdeck/server/pkg/apisix"
)

func liveAPISIX(t *testing.T) (traffic.AdminClient, func()) {
	t.Helper()
	base := envOr("APISIX_ADMIN_URL", "http://127.0.0.1:9180")
	key := envOr("APISIX_ADMIN_KEY", "edd1c9f034335f136f87ad84b625c8f1")
	cli, err := apisix.New(apisix.Config{BaseURL: base, APIKey: key, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if err := cli.Ping(t.Context()); err != nil {
		t.Skipf("APISIX Admin API not reachable (run make apisix-up): %v", err)
	}
	return cli, func() { _ = cli.Close() }
}

func envOr(v, fallback string) string {
	if v = os.Getenv(v); v != "" {
		return v
	}
	return fallback
}

func integrationLaneUnits() []*deployunit.DeployUnit {
	return []*deployunit.DeployUnit{
		{
			Id: "it-blue",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				AppId:     "app-it",
				ServiceId: "svc-it",
				SlotRole:  deployunit.SLOT_BLUE,
				Exposure: deployunit.ExposureSpec{
					Enabled:    true,
					PathPrefix: "/mdeploy-traffic-it/*",
					Hosts:      []string{"traffic-it.local"},
				},
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
					BackendRef: "127.0.0.1:8081",
					IsActive:   true,
				},
			},
		},
		{
			Id: "it-green",
			CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
				AppId:     "app-it",
				ServiceId: "svc-it",
				SlotRole:  deployunit.SLOT_GREEN,
				Exposure: deployunit.ExposureSpec{
					Enabled:    true,
					PathPrefix: "/mdeploy-traffic-it/*",
					Hosts:      []string{"traffic-it.local"},
				},
				TrafficBinding: &deployunit.TrafficBinding{
					Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
					BackendRef: "127.0.0.1:8082",
				},
			},
		},
	}
}

func cleanupLaneResources(t *testing.T, cli traffic.AdminClient, laneID string) {
	t.Helper()
	ctx := t.Context()
	grayID := traffic.GrayRouteID(laneID)
	_ = cli.DeleteRoute(ctx, grayID)
	_ = cli.DeleteUpstream(ctx, grayID)
	_ = cli.DeleteRoute(ctx, laneID)
	_ = cli.DeleteUpstream(ctx, laneID)
}

func TestIntegration_APISIXAdapter_LaneSwitchPromoteWhitelist(t *testing.T) {
	cli, closeCli := liveAPISIX(t)
	defer closeCli()

	laneID := fmt.Sprintf("mdeploy-it-%d", time.Now().UnixNano())
	t.Cleanup(func() { cleanupLaneResources(t, cli, laneID) })

	ad := traffic.APISIXAdapter{Client: cli}
	units := integrationLaneUnits()
	route := traffic.BuildRouteContext("default", "svc-it", "env-it", laneID, units)
	ctx := t.Context()

	if err := ad.SwitchBlueGreen(ctx, route, deployunit.SLOT_BLUE, deployunit.SLOT_GREEN); err != nil {
		t.Fatalf("switch: %v", err)
	}
	got, err := ad.Observe(ctx, route)
	if err != nil {
		t.Fatal(err)
	}
	if got["green"] != 100 || got["blue"] != 0 {
		t.Fatalf("after switch observe=%v", got)
	}

	if err := ad.SetWeights(ctx, route, map[string]int{"blue": 80, "green": 20}); err != nil {
		t.Fatalf("set weights: %v", err)
	}
	got, err = ad.Observe(ctx, route)
	if err != nil {
		t.Fatal(err)
	}
	if got["blue"] != 80 || got["green"] != 20 {
		t.Fatalf("after promote observe=%v", got)
	}

	grayUnits := append(units, &deployunit.DeployUnit{
		Id: "it-gray",
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_GRAY,
			TrafficBinding: &deployunit.TrafficBinding{
				Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
				BackendRef: "127.0.0.1:8099",
			},
		},
	})
	grayRoute := traffic.BuildRouteContext("default", "svc-it", "env-it", laneID, grayUnits)
	if err := ad.ApplyWhitelist(ctx, grayRoute, &deployunit.TrafficPolicy{Uids: []string{"u-it"}}); err != nil {
		t.Fatalf("whitelist: %v", err)
	}
	got, err = ad.Observe(ctx, route)
	if err != nil {
		t.Fatal(err)
	}
	if got["blue"] != 80 || got["green"] != 20 {
		t.Fatalf("whitelist must preserve canary weights, observe=%v", got)
	}

	if err := ad.ReleaseGray(ctx, grayRoute); err != nil {
		t.Fatalf("release gray: %v", err)
	}
}
