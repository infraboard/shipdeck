package task

import (
	"testing"
	"time"
)

func TestNormalizeCancelMode(t *testing.T) {
	if NormalizeCancelMode("", false) != CancelModeGraceful {
		t.Fatal("default graceful")
	}
	if NormalizeCancelMode("force", false) != CancelModeForce {
		t.Fatal("force string")
	}
	if NormalizeCancelMode("graceful", true) != CancelModeForce {
		t.Fatal("force flag wins")
	}
}

func TestClampTerminationGraceSec(t *testing.T) {
	if ClampTerminationGraceSec(0) != DefaultTerminationGraceSec {
		t.Fatal("default")
	}
	if ClampTerminationGraceSec(301) != MaxTerminationGraceSec {
		t.Fatal("cap")
	}
	if ClampTerminationGraceSec(10) != 10 {
		t.Fatal("pass through")
	}
}

func TestCancelDeadlineAt(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	g := CancelDeadlineAt(now, CancelModeGraceful, 30, 15)
	if g.Sub(now) != 45*time.Second {
		t.Fatalf("graceful deadline %v", g.Sub(now))
	}
	f := CancelDeadlineAt(now, CancelModeForce, 30, 15)
	if f.Sub(now) != 15*time.Second {
		t.Fatalf("force deadline %v", f.Sub(now))
	}
}

func TestIsCancelRequested(t *testing.T) {
	st := NewTaskStatus()
	if st.IsCancelRequested() {
		t.Fatal("empty")
	}
	now := time.Now()
	st.CancelRequestedAt = &now
	if !st.IsCancelRequested() {
		t.Fatal("set")
	}
	st.ClearCancelRequest()
	if st.IsCancelRequested() {
		t.Fatal("cleared")
	}
}
