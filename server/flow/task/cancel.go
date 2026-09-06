package task

import (
	"strings"
	"time"
)

const (
	CancelModeGraceful = "graceful"
	CancelModeForce    = "force"

	DefaultTerminationGraceSec = 30
	DefaultCancelSlackSec      = 15
	MaxTerminationGraceSec     = 300
)

type CancelTaskRequest struct {
	TaskId    string `json:"task_id" description:"任务 Id"`
	Namespace string `json:"namespace,omitempty" description:"所属空间（可选）"`
	Reason    string `json:"reason,omitempty" description:"取消原因"`
	// Force 立刻 SIGKILL；未先点取消也允许。
	Force bool `json:"force,omitempty" description:"强制取消"`
}

func NormalizeCancelMode(mode string, force bool) string {
	if force || strings.EqualFold(strings.TrimSpace(mode), CancelModeForce) {
		return CancelModeForce
	}
	return CancelModeGraceful
}

func ClampTerminationGraceSec(sec int) int {
	if sec <= 0 {
		return DefaultTerminationGraceSec
	}
	if sec > MaxTerminationGraceSec {
		return MaxTerminationGraceSec
	}
	return sec
}

func (t *Task) EffectiveTerminationGraceSec() int {
	if t == nil {
		return DefaultTerminationGraceSec
	}
	if t.TerminationGraceSec > 0 {
		return ClampTerminationGraceSec(t.TerminationGraceSec)
	}
	return DefaultTerminationGraceSec
}

func (t *TaskStatus) IsCancelRequested() bool {
	return t != nil && t.CancelRequestedAt != nil && !t.CancelRequestedAt.IsZero()
}

func (t *TaskStatus) ClearCancelRequest() {
	if t == nil {
		return
	}
	t.CancelRequestedAt = nil
	t.CancelMode = ""
	t.CancelDeadline = nil
}

func CancelDeadlineAt(now time.Time, mode string, graceSec, slackSec int) time.Time {
	if slackSec <= 0 {
		slackSec = DefaultCancelSlackSec
	}
	if NormalizeCancelMode(mode, false) == CancelModeForce {
		return now.Add(time.Duration(slackSec) * time.Second)
	}
	return now.Add(time.Duration(ClampTerminationGraceSec(graceSec)+slackSec) * time.Second)
}
