package agent

import "testing"

func TestDefaultAgentCatalogStatuses(t *testing.T) {
	c := DefaultAgentCatalog()
	if c == nil || len(c.Statuses) != 2 {
		t.Fatalf("statuses=%v", c)
	}
	if c.Statuses[0].Value != StatusToString[STATUS_ONLINE] || c.Statuses[1].Value != StatusToString[STATUS_OFFLINE] {
		t.Fatalf("status values %s %s", c.Statuses[0].Value, c.Statuses[1].Value)
	}
	if len(c.CancelModes) != 2 {
		t.Fatal("cancel_modes")
	}
	seen := map[string]bool{}
	for _, e := range c.Errors {
		if e != nil {
			seen[e.Value] = true
		}
	}
	for _, code := range []string{CodeAgentDeleted, CodeAgentExecLost, CodeGWDraining, CodeScheduleOccupancyFull} {
		if !seen[code] {
			t.Fatalf("missing error %s", code)
		}
	}
}
