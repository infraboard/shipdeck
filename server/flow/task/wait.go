package task

import (
	"strings"
	"time"
)

// 容量等待原因（queued.wait_reason）。权威值走 catalog。
const (
	WaitReasonOccupancy = "occupancy"
	WaitReasonNoAgent   = "no_agent"
	WaitReasonEnvPaused = "env_paused"
)

func (t *Task) EnvName() string {
	if t == nil || t.AgentLable == nil {
		return ""
	}
	return strings.TrimSpace(t.AgentLable["env_name"])
}

func (r *TaskStatus) MarkCapacityWait(reason string, deadline, queuedAt time.Time) {
	now := time.Now()
	if r.StartAt == nil {
		r.setStartAt(now)
	}
	r.Status = STATUS_QUEUED
	r.WaitReason = reason
	if !deadline.IsZero() {
		r.QueueDeadline = &deadline
	}
	if r.WaitQueuedAt == nil {
		if queuedAt.IsZero() {
			queuedAt = now
		}
		r.WaitQueuedAt = &queuedAt
	}
	r.UpdateAt = &now
}

func (r *TaskStatus) ClearCapacityWait() {
	r.WaitReason = ""
	r.QueueDeadline = nil
	r.WaitQueuedAt = nil
}

func (r *TaskStatus) HasCapacityWait() bool {
	return r != nil && r.Status == STATUS_QUEUED && strings.TrimSpace(r.WaitReason) != ""
}
