package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

func TestCheckProtoVer(t *testing.T) {
	i := &AgentServiceImpl{MinAgentProto: 2, MaxAgentProto: 2}
	if err := i.checkProtoVer(1); agent.CodeOf(err) != agent.CodeProtoTooOld {
		t.Fatalf("got %v", err)
	}
	if err := i.checkProtoVer(3); agent.CodeOf(err) != agent.CodeProtoUnsupported {
		t.Fatalf("got %v", err)
	}
	if err := i.checkProtoVer(2); err != nil {
		t.Fatal(err)
	}
	if err := i.checkProtoVer(0); agent.CodeOf(err) != agent.CodeProtoTooOld {
		t.Fatalf("zero should be too old before defaulting at register, got %v", err)
	}
}
