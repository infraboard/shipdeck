package assistant_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
)

func TestApplyAgentDebugCatalog_OffHidesLd(t *testing.T) {
	t.Cleanup(authz.SetAgentDebugEnabledForTest(false))
	c := assistant.DefaultAICatalog()
	assistant.ApplyAgentDebugCatalog(c)
	if c.AgentDebugEnabled {
		t.Fatal("expected off")
	}
	for _, p := range c.AgentPurposes {
		if p != nil && p.Value == "Ld" {
			t.Fatal("Ld must be hidden when debug config is off")
		}
	}
}

func TestApplyAgentDebugCatalog_OnKeepsLd(t *testing.T) {
	t.Cleanup(authz.SetAgentDebugEnabledForTest(true))
	c := assistant.DefaultAICatalog()
	assistant.ApplyAgentDebugCatalog(c)
	if !c.AgentDebugEnabled {
		t.Fatal("expected on")
	}
	found := false
	for _, p := range c.AgentPurposes {
		if p != nil && p.Value == "Ld" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Ld must be listed when debug config is on")
	}
}
