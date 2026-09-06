package handlers

import (
	"testing"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestMapExecutionResultStatus(t *testing.T) {
	cases := []struct {
		name string
		in   *script.ExecutionResult
		want task.STATUS
	}{
		{"nil", nil, task.STATUS_FAILED},
		{"skipped", &script.ExecutionResult{Skipped: true, Success: true}, task.STATUS_SKIP},
		{"deferred", &script.ExecutionResult{Deferred: true, Success: true}, task.STATUS_WAITING},
		{"manual_gate", &script.ExecutionResult{ManualGate: true}, task.STATUS_PENDING_AUDIT},
		{"retry", &script.ExecutionResult{Retry: true}, task.STATUS_FAILED},
		{"success", &script.ExecutionResult{Success: true}, task.STATUS_SUCCESS},
		{"failed", &script.ExecutionResult{Success: false}, task.STATUS_FAILED},
	}
	for _, tc := range cases {
		if got := mapExecutionResultStatus(tc.in); got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestConvertExecutionResultToTaskStatus(t *testing.T) {
	start := time.Now().Add(-time.Minute)
	end := time.Now()
	st := convertExecutionResultToTaskStatus(&script.ExecutionResult{
		Success:      true,
		Message:      "ok",
		StartTime:    start,
		EndTime:      &end,
		ExitCode:     0,
		OutputParams: map[string]string{"image": "app:1"},
		Command:      "echo hi",
		Duration:     time.Second,
	})
	if st.Status != task.STATUS_SUCCESS {
		t.Fatalf("status=%s", st.Status)
	}
	if st.Output["image"] != "app:1" {
		t.Fatalf("output=%v", st.Output)
	}
	if st.StatusExtras["executed_command"] != "echo hi" {
		t.Fatalf("extras=%v", st.StatusExtras)
	}
}
