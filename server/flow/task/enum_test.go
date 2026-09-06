package task

import "testing"

func TestOccupiesSlot(t *testing.T) {
	if STATUS_QUEUED.OccupiesSlot() {
		t.Fatal("queued must not occupy")
	}
	if STATUS_PENDDING.OccupiesSlot() {
		t.Fatal("pending must not occupy")
	}
	if STATUS_WAITING.OccupiesSlot() {
		t.Fatal("waiting must not occupy")
	}
	if !STATUS_SCHEDULING.OccupiesSlot() || !STATUS_DISPATCHED.OccupiesSlot() || !STATUS_RUNNING.OccupiesSlot() {
		t.Fatal("scheduling/dispatched/running occupy")
	}
}
