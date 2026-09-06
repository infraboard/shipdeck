package task

import "testing"

func TestInterpretExitCode(t *testing.T) {
	cases := []struct {
		code int
		want Completion
	}{
		{0, CompletionSuccess},
		{1, CompletionFailure},
		{2, CompletionRetry},
		{42, CompletionDeferred},
		{43, CompletionSkip},
		{44, CompletionManualGate},
		{99, CompletionFailure},
	}
	for _, tc := range cases {
		if got := InterpretExitCode(tc.code); got != tc.want {
			t.Fatalf("InterpretExitCode(%d)=%s want %s", tc.code, got, tc.want)
		}
	}
}

func TestEffectiveOnFailurePolicy(t *testing.T) {
	t.Run("default block", func(t *testing.T) {
		tk := &Task{}
		if tk.EffectiveOnFailurePolicy() != ON_FAILURE_BLOCK {
			t.Fatal(tk.EffectiveOnFailurePolicy())
		}
	})
	t.Run("ignore_error continue", func(t *testing.T) {
		v := true
		tk := &Task{TaskSpec: TaskSpec{IgnoreError: &v}}
		if tk.EffectiveOnFailurePolicy() != ON_FAILURE_CONTINUE {
			t.Fatal(tk.EffectiveOnFailurePolicy())
		}
	})
	t.Run("explicit pause", func(t *testing.T) {
		tk := &Task{TaskSpec: TaskSpec{OnFailurePolicy: ON_FAILURE_PAUSE}}
		if !tk.ShouldPauseOnFailure() {
			t.Fatal("expected pause")
		}
	})
}

func TestMarkWaiting(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.MarkWaiting("poll", map[string]string{
		"ticket_id":       "WO-1",
		"_wake_after_sec": "60",
		"_progress":       "1/10",
	})
	if tk.Status != STATUS_WAITING {
		t.Fatalf("status=%s", tk.Status)
	}
	if tk.TaskState["ticket_id"] != "WO-1" {
		t.Fatalf("state=%v", tk.TaskState)
	}
	if tk.WakeAt == nil {
		t.Fatal("wake_at nil")
	}
	if tk.Attempt() != 1 {
		t.Fatalf("attempt=%d", tk.Attempt())
	}
	if tk.CallbackToken == "" || tk.Output[OutputKeyCallbackToken] == "" {
		t.Fatal("callback token missing")
	}
}

func TestEnsureCallbackTokenStable(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	a := tk.EnsureCallbackToken()
	b := tk.EnsureCallbackToken()
	if a == "" || a != b {
		t.Fatalf("token unstable: %q %q", a, b)
	}
}

func TestAuditReasonLabel(t *testing.T) {
	if AuditReasonLabel(AuditReasonManualGate) != "人工门禁" {
		t.Fatal(AuditReasonLabel(AuditReasonManualGate))
	}
	if AuditReasonLabel(AuditReasonFailureReview) != "失败待审" {
		t.Fatal(AuditReasonLabel(AuditReasonFailureReview))
	}
}

func TestOnWaitTimeoutAction(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	if tk.OnWaitTimeoutAction() != OnWaitTimeoutFail {
		t.Fatal("default fail")
	}
	tk.InitEmbeddedFields()
	tk.StatusExtras[StatusExtraOnWaitTimeout] = OnWaitTimeoutWake
	if tk.OnWaitTimeoutAction() != OnWaitTimeoutWake {
		t.Fatal("want wake")
	}
}
