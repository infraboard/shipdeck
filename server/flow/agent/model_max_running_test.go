package agent

import "testing"

func TestGetMaxRunningTasksDefaultOne(t *testing.T) {
	req := NewCreateAgentRequest()
	if req.GetMaxRunningTasks() != 1 {
		t.Fatalf("new agent default max=%d", req.GetMaxRunningTasks())
	}
	req.SetMaxRunningTasks(0)
	if req.GetMaxRunningTasks() != 0 {
		t.Fatal("0 is explicit unlimited")
	}
	var empty CreateAgentRequest
	if empty.GetMaxRunningTasks() != 1 {
		t.Fatal("nil pointer defaults to 1")
	}
}
