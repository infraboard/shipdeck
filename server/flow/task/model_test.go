package task

import (
	"testing"
	"time"
)

func TestDAGNodeName(t *testing.T) {
	s := &TaskSpec{Name: "docker_runner", NodeName: "build"}
	if s.DAGNodeName() != "build" {
		t.Fatalf("got %s", s.DAGNodeName())
	}
	s.NodeName = ""
	if s.DAGNodeName() != "docker_runner" {
		t.Fatalf("fallback got %s", s.DAGNodeName())
	}
}

func TestSTATUS_IsComplete(t *testing.T) {
	if !STATUS_SUCCESS.IsComplete() || !STATUS_FAILED.IsComplete() || !STATUS_SKIP.IsComplete() {
		t.Fatal("terminal should complete")
	}
	if STATUS_RUNNING.IsComplete() || STATUS_PENDDING.IsComplete() ||
		STATUS_QUEUED.IsComplete() || STATUS_SCHEDULING.IsComplete() || STATUS_DISPATCHED.IsComplete() {
		t.Fatal("non-terminal")
	}
	if !STATUS_QUEUED.IsActive() || !STATUS_SCHEDULING.IsActive() {
		t.Fatal("pre-run active")
	}
}

func TestTaskValidate_RequiresAgentLabel(t *testing.T) {
	spec := NewTaskSpec()
	if err := spec.Validate(); err == nil {
		t.Fatal("empty agent label should fail")
	}
	spec.AgentLable = map[string]string{"env_name": "dev"}
	if err := spec.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestResetForRerun_KeepsPipelineTaskId(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.PipelineTaskId = "pipe-1"
	tk.Success("ok")
	tk.ResetForRerun()
	if tk.PipelineTaskId != "pipe-1" {
		t.Fatalf("pipeline id lost: %s", tk.PipelineTaskId)
	}
	if tk.Status != STATUS_PENDDING {
		t.Fatalf("status=%s", tk.Status)
	}
}

func TestIsScheduleTimeoutUsesUpdateAtWhenNoClock(t *testing.T) {
	past := time.Now().Add(-2 * time.Minute)
	tk := &Task{}
	tk.Status = STATUS_SCHEDULING
	tk.UpdateAt = &past
	if !tk.IsScheduleTimeout(60) {
		t.Fatal("orphan scheduling should timeout on update_at")
	}
	now := time.Now()
	tk.UpdateAt = &now
	if tk.IsScheduleTimeout(60) {
		t.Fatal("fresh update_at should not timeout")
	}
	tk.Status = STATUS_QUEUED
	tk.UpdateAt = &past
	if tk.IsScheduleTimeout(60) {
		t.Fatal("queued is not schedule-pending")
	}
}
