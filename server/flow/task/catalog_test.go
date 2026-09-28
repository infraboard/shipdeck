package task

import "testing"

func TestDefaultTaskCatalogCancelModes(t *testing.T) {
	c := DefaultTaskCatalog()
	if c == nil || len(c.CancelModes) != 2 {
		t.Fatalf("cancel_modes=%v", c)
	}
	if c.CancelModes[0].Value != CancelModeGraceful || c.CancelModes[1].Value != CancelModeForce {
		t.Fatalf("values=%s %s", c.CancelModes[0].Value, c.CancelModes[1].Value)
	}
	seen := map[string]bool{}
	for _, h := range c.Hops {
		if h != nil {
			seen[h.Value] = true
		}
	}
	for _, hop := range []string{"reattach", "reclaim", "wait", "cancel"} {
		if !seen[hop] {
			t.Fatalf("missing hop %s", hop)
		}
	}
	for _, w := range c.WaitReasons {
		if w != nil {
			seen[w.Value] = true
		}
	}
	if !seen[WaitReasonOccupancy] || !seen[WaitReasonNoAgent] || !seen[WaitReasonEnvPaused] {
		t.Fatal("wait_reasons incomplete")
	}
	if len(c.SlowQueueFilters) != 3 {
		t.Fatalf("slow_queue_filters=%d", len(c.SlowQueueFilters))
	}
}
