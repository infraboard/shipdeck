package impl

import (
	"context"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

func TestGatewayDrainRejectsRegister(t *testing.T) {
	i := &AgentServiceImpl{agents: map[string]*agent.Connection{}}
	if err := i.DrainGateway(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	_, err := i.RegisterAgent(context.Background(), &agent.AgentRegistryRequest{AgentId: "a1"})
	if err == nil || !strings.Contains(err.Error(), agent.CodeGWDraining) {
		t.Fatalf("want GW_DRAINING, got %v", err)
	}
}

func TestGatewayDrainKeepsExistingConn(t *testing.T) {
	i := &AgentServiceImpl{
		agents: map[string]*agent.Connection{
			"a1": {Agent: &agent.Agent{Id: "a1"}, Epoch: 3},
		},
	}
	if err := i.DrainGateway(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if !i.Has("a1") {
		t.Fatal("existing connection must remain writable")
	}
	ep, ok := i.Epoch("a1")
	if !ok || ep != 3 {
		t.Fatalf("epoch=%d ok=%v", ep, ok)
	}
}

func TestFilterKey(t *testing.T) {
	if filterKey(agent.CodeScheduleOccupancyFull) != "full" {
		t.Fatal()
	}
	if filterKey(agent.CodePresenceNoSession) != "no_session" {
		t.Fatal()
	}
	if filterKey(agent.CodeInvDisabled) != "disabled" {
		t.Fatal()
	}
	if filterKey(agent.CodeAgentDraining) != "draining" {
		t.Fatal()
	}
}
