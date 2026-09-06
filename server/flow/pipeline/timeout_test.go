package pipeline

import (
	"testing"
	"time"
)

func TestDeadlineExceeded(t *testing.T) {
	now := time.Date(2026, 9, 6, 8, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)

	t.Run("zero means unlimited", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = start
		p.TimeoutSecond = 0
		if DeadlineExceeded(p, now) {
			t.Fatal("timeout 0 should not expire")
		}
	})

	t.Run("within budget", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = start
		p.TimeoutSecond = 7200
		if DeadlineExceeded(p, now) {
			t.Fatal("should still be within budget")
		}
	})

	t.Run("expired", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = start
		p.TimeoutSecond = 60
		if !DeadlineExceeded(p, now) {
			t.Fatal("should be expired")
		}
	})

	t.Run("zero start", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = time.Time{}
		p.TimeoutSecond = 1
		if DeadlineExceeded(p, now) {
			t.Fatal("zero start should not expire")
		}
	})
}

func TestShouldEscalateTimeout(t *testing.T) {
	now := time.Date(2026, 9, 6, 8, 0, 0, 0, time.UTC)

	t.Run("under ratio", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = now.Add(-70 * time.Second)
		p.TimeoutSecond = 100
		if ShouldEscalateTimeout(p, now, 0.8) {
			t.Fatal("70/100 should not escalate at 0.8")
		}
	})

	t.Run("at ratio", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = now.Add(-80 * time.Second)
		p.TimeoutSecond = 100
		if !ShouldEscalateTimeout(p, now, 0.8) {
			t.Fatal("80/100 should escalate at 0.8")
		}
	})

	t.Run("already escalated", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = now.Add(-90 * time.Second)
		p.TimeoutSecond = 100
		ts := now.Add(-time.Minute)
		p.EscalationAt = &ts
		if ShouldEscalateTimeout(p, now, 0.8) {
			t.Fatal("already escalated")
		}
	})

	t.Run("already overdue", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = now.Add(-2 * time.Minute)
		p.TimeoutSecond = 60
		if ShouldEscalateTimeout(p, now, 0.8) {
			t.Fatal("overdue should be left to FailTimedOut")
		}
	})

	t.Run("too short", func(t *testing.T) {
		p := NewPipelineTask(NewRunPipelineRequest())
		p.StartAt = now.Add(-50 * time.Second)
		p.TimeoutSecond = 50
		if ShouldEscalateTimeout(p, now, 0.8) {
			t.Fatal("limit < 60 should not escalate")
		}
	})
}
