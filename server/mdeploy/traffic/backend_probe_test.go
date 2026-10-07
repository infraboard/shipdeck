package traffic_test

import (
	"context"
	"net"
	"strings"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func TestAssertWeightedBackendsReachable(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	live := ln.Addr().String()

	route := &traffic.RouteContext{
		Units: []*deployunit.DeployUnit{
			{
				CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
					SlotRole: deployunit.SLOT_BLUE,
					TrafficBinding: &deployunit.TrafficBinding{
						BackendRef: live,
					},
				},
				DesiredReplicas: 2,
			},
			{
				CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
					SlotRole: deployunit.SLOT_GREEN,
					TrafficBinding: &deployunit.TrafficBinding{
						BackendRef: "127.0.0.1:1", // 几乎必然拒绝
					},
				},
				DesiredReplicas: 0,
			},
		},
	}

	if err := traffic.AssertWeightedBackendsReachable(context.Background(), route, map[string]int{"blue": 100, "green": 0}); err != nil {
		t.Fatalf("live blue should pass: %v", err)
	}
	if err := traffic.AssertWeightedBackendsReachable(context.Background(), route, map[string]int{"blue": 0, "green": 100}); err == nil {
		t.Fatal("dead green with weight should fail")
	} else if !strings.Contains(err.Error(), "不可达") {
		t.Fatalf("want 不可达, got %v", err)
	}
}
