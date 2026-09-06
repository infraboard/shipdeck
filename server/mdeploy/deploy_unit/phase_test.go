package deployunit

import "testing"

func TestNormalizePhase(t *testing.T) {
	cases := map[string]UNIT_PHASE{
		"":            PHASE_UNKNOWN,
		"running":     PHASE_RUNNING,
		"DEPLOYING":   PHASE_DEPLOYING,
		"degraded":    PHASE_DEGRADED,
		"stopped":     PHASE_STOPPED,
		"scaled_down": PHASE_STOPPED, // 历史别名
		"released":    PHASE_RELEASED,
		"not-a-real":  PHASE_UNKNOWN,
	}
	for in, want := range cases {
		if got := NormalizePhase(in); got != want {
			t.Fatalf("NormalizePhase(%q)=%q want %q", in, got, want)
		}
	}
}

func TestDerivePhaseFromReplicas(t *testing.T) {
	if got := DerivePhaseFromReplicas(0, 0, false); got != PHASE_PENDING {
		t.Fatalf("pending: %s", got)
	}
	if got := DerivePhaseFromReplicas(0, 0, true); got != PHASE_STOPPED {
		t.Fatalf("stopped: %s", got)
	}
	if got := DerivePhaseFromReplicas(0, 2, true); got != PHASE_FAILED {
		t.Fatalf("failed: %s", got)
	}
	if got := DerivePhaseFromReplicas(1, 2, true); got != PHASE_DEGRADED {
		t.Fatalf("degraded: %s", got)
	}
	if got := DerivePhaseFromReplicas(2, 2, true); got != PHASE_RUNNING {
		t.Fatalf("running: %s", got)
	}
}

func TestCatalogCoversPhases(t *testing.T) {
	c := DefaultDeployUnitCatalog()
	if len(c.Phases) != len(knownPhases) {
		t.Fatalf("phases catalog=%d known=%d", len(c.Phases), len(knownPhases))
	}
	if c.PhaseTooltip == "" || c.LifecycleTooltip == "" {
		t.Fatal("tooltips empty")
	}
	for _, p := range c.Phases {
		if p.Detail == "" || p.Hint == "" {
			t.Fatalf("phase %q missing hint/detail", p.Value)
		}
	}
	if len(c.Statuses) != 3 {
		t.Fatalf("statuses=%d", len(c.Statuses))
	}
}
