package task

import (
	"strings"
	"testing"
)

func TestApplyReportedTaskStatusKeepsDurableExtras(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.StatusExtras[StatusExtraWakeAfterSec] = "45"
	tk.StatusExtras[StatusExtraAuditTimeout] = "3600"
	tk.StatusExtras[StatusExtraAttempt] = "3"
	tk.StatusExtras[StatusExtraMaxRetry] = "2"
	tk.CallbackToken = "tok-1"
	tk.TaskState = map[string]string{"ticket_id": "WO-1"}

	reported := *NewTaskStatus()
	reported.Status = STATUS_WAITING
	reported.Message = "poll"
	reported.StatusExtras = map[string]string{
		"executed_command": "sh run.sh",
		"completion":       "deferred",
	}
	reported.Output = map[string]string{"_progress": "1/3"}

	tk.ApplyReportedTaskStatus(reported)
	if tk.StatusExtras[StatusExtraWakeAfterSec] != "45" {
		t.Fatalf("wake_after lost: %v", tk.StatusExtras)
	}
	if tk.StatusExtras[StatusExtraAuditTimeout] != "3600" {
		t.Fatalf("audit_timeout lost")
	}
	if tk.StatusExtras[StatusExtraAttempt] != "3" {
		t.Fatalf("attempt lost")
	}
	if tk.StatusExtras["executed_command"] != "sh run.sh" {
		t.Fatalf("agent extras missing")
	}
	if tk.CallbackToken != "tok-1" {
		t.Fatalf("callback token lost")
	}
	if tk.TaskState["ticket_id"] != "WO-1" {
		t.Fatalf("state lost")
	}

	tk.MarkWaiting("poll", map[string]string{
		"ticket_id":       "WO-1",
		"_wake_after_sec": "10",
		"_progress":       "1/3",
	})
	if tk.Attempt() != 4 {
		t.Fatalf("attempt after mark=%d", tk.Attempt())
	}
	if tk.StatusExtras[StatusExtraFirstWaitingAt] == "" {
		t.Fatal("first_waiting_at missing")
	}
	// output 覆盖间隔
	if tk.StatusExtras[StatusExtraWakeAfterSec] != "10" {
		t.Fatalf("wake_after=%s", tk.StatusExtras[StatusExtraWakeAfterSec])
	}
	if tk.StatusExtras[StatusExtraAuditTimeout] != "3600" {
		t.Fatal("audit_timeout cleared by MarkWaiting")
	}
}

func TestApplyReportedKeepsConfirmHop(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.AppendDispatchHop(DispatchHop{Hop: "schedule", At: "1", AgentID: "a"})
	tk.AppendDispatchHop(DispatchHop{Hop: "confirm", At: "2", AgentID: "a"})
	reported := *NewTaskStatus()
	reported.Status = STATUS_SUCCESS
	reported.StatusExtras = map[string]string{"exit": "0"}
	tk.ApplyReportedTaskStatus(reported)
	raw := tk.StatusExtras[StatusExtraDispatchTrace]
	if !strings.Contains(raw, "confirm") {
		t.Fatalf("confirm hop lost: %s", raw)
	}
}

func TestResetForRerunKeepsFirstWaitingAt(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.StatusExtras[StatusExtraFirstWaitingAt] = "2026-01-01T00:00:00Z"
	tk.StatusExtras[StatusExtraWakeAfterSec] = "30"
	tk.TaskState = map[string]string{"cursor": "100"}
	tk.ResetForRerun()
	if tk.StatusExtras[StatusExtraFirstWaitingAt] != "2026-01-01T00:00:00Z" {
		t.Fatal("first_waiting_at lost on reset")
	}
	if tk.StatusExtras[StatusExtraWakeAfterSec] != "30" {
		t.Fatal("wake_after lost on reset")
	}
	if tk.TaskState["cursor"] != "100" {
		t.Fatal("state lost on reset")
	}
	tk.ClearStatefulFields()
	if len(tk.TaskState) != 0 {
		t.Fatal("clear should empty state")
	}
	if tk.StatusExtras[StatusExtraFirstWaitingAt] != "" {
		t.Fatal("clear should drop first_waiting_at")
	}
}
