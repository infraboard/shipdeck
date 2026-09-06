package task

import "testing"

func TestFailCodeAllowsAutoRetry(t *testing.T) {
	if !FailCodeAllowsAutoRetry("") {
		t.Fatal("plugin fail retries")
	}
	if FailCodeAllowsAutoRetry("CONFIRM_TIMEOUT") {
		t.Fatal("confirm timeout must not retry")
	}
	if FailCodeAllowsAutoRetry("DISPATCH_ACK_TIMEOUT") {
		t.Fatal("ack_timeout must not retry")
	}
	if !FailCodeAllowsAutoRetry("AGENT_EXEC_LOST") {
		t.Fatal("exec lost should retry via max_retry")
	}
	if !FailCodeAllowsAutoRetry("AGENT_DELETED") {
		t.Fatal("deleted should retry via max_retry")
	}
	if !FailCodeAllowsAutoRetry("AGENT_OFFLINE_ACTIVE") {
		t.Fatal("offline active should retry via max_retry")
	}
	if FailCodeAllowsAutoRetry("SCHEDULE_WAIT_TIMEOUT") {
		t.Fatal("queue wait timeout must not auto-retry")
	}
}

func TestFailedCodeSetsExtra(t *testing.T) {
	st := NewTaskStatus()
	st.FailedCode("AGENT_EXEC_LOST", "gone")
	if st.FailCode() != "AGENT_EXEC_LOST" {
		t.Fatalf("code=%s", st.FailCode())
	}
	if st.Status != STATUS_FAILED {
		t.Fatalf("status=%s", st.Status)
	}
}
