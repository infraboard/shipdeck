package traffic

import (
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
)

func TestProbeDialAddrsFallsBackToLoopback(t *testing.T) {
	got := probeDialAddrs("host.docker.internal:18087")
	if len(got) != 2 || got[0] != "host.docker.internal:18087" || got[1] != "127.0.0.1:18087" {
		t.Fatalf("dial addrs=%v", got)
	}
	plain := probeDialAddrs("10.0.0.8:8080")
	if len(plain) != 1 || plain[0] != "10.0.0.8:8080" {
		t.Fatalf("plain=%v", plain)
	}
}

func TestKeepUpstreamWeightsDropsUnknownAndKeepsCanary(t *testing.T) {
	existing := apisix.Nodes{
		"demo-payment-slot-b:8080":   0,
		"host.docker.internal:18087": 100,
		"host.docker.internal:18085": 0,
	}
	desired := apisix.Nodes{
		"host.docker.internal:18087": 100,
		"host.docker.internal:18085": 0,
		"host.docker.internal:18089": 0,
	}
	got := keepUpstreamWeights(existing, desired)
	if _, ok := got["demo-payment-slot-b:8080"]; ok {
		t.Fatal("stale node must be dropped")
	}
	if got["host.docker.internal:18087"] != 100 || got["host.docker.internal:18085"] != 0 {
		t.Fatalf("existing weights changed: %v", got)
	}
	if got["host.docker.internal:18089"] != 0 {
		t.Fatalf("new node=%v", got)
	}
}
