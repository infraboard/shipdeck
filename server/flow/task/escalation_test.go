package task

import "testing"

func TestShouldEscalateParked(t *testing.T) {
	if ShouldEscalateParked(50, 50, 0.8) {
		t.Fatal("limit < 60 should skip")
	}
	if ShouldEscalateParked(79, 100, 0.8) {
		t.Fatal("below ratio")
	}
	if !ShouldEscalateParked(80, 100, 0.8) {
		t.Fatal("at ratio should escalate")
	}
	if !ShouldEscalateParked(90, 100, 0) {
		t.Fatal("default ratio 0.8")
	}
}

func TestMarkPendingAuditClearsEscalation(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.StatusExtras[StatusExtraEscalationAt] = "2026-01-01T00:00:00Z"
	tk.StatusExtras[StatusExtraEscalationKind] = "waiting"
	tk.StatusExtras[StatusExtraEscalationMsg] = "soon"
	tk.StatusExtras[StatusExtraFirstWaitingAt] = "2026-01-01T00:00:00Z"
	tk.MarkPendingAudit("need review", AuditReasonFailureReview)
	if tk.StatusExtras[StatusExtraEscalationAt] != "" {
		t.Fatal("escalation should clear on audit")
	}
	if tk.StatusExtras[StatusExtraFirstWaitingAt] != "" {
		t.Fatal("first_waiting_at should clear on audit")
	}
	if tk.StatusExtras[StatusExtraAuditReason] != AuditReasonFailureReview {
		t.Fatalf("audit reason: %v", tk.StatusExtras[StatusExtraAuditReason])
	}
}

func TestMarkWaitingClearsEscalationOnNewPeriod(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.StatusExtras[StatusExtraEscalationAt] = "old"
	tk.MarkWaiting("deferred", map[string]string{"_progress": "1/2"})
	if tk.StatusExtras[StatusExtraEscalationAt] != "" {
		t.Fatal("new waiting period should clear escalation")
	}
	if tk.StatusExtras[StatusExtraFirstWaitingAt] == "" {
		t.Fatal("first_waiting_at should be set")
	}
	// 同累计等待期内再 MarkWaiting：保留 first_waiting_at 与（若有）escalation
	tk.StatusExtras[StatusExtraEscalationAt] = "keep"
	prev := tk.StatusExtras[StatusExtraFirstWaitingAt]
	tk.MarkWaiting("deferred again", nil)
	if tk.StatusExtras[StatusExtraFirstWaitingAt] != prev {
		t.Fatal("first_waiting_at must stick across rounds")
	}
	if tk.StatusExtras[StatusExtraEscalationAt] != "keep" {
		t.Fatal("escalation should stick within same parked period")
	}
}
