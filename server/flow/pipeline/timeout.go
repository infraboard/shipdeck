package pipeline

import (
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// CodePipelineTimeout 整单超时失败码（看门狗写入 Message 前缀）。
const CodePipelineTimeout = "PIPELINE_TIMEOUT"

// DeadlineExceeded 流水线是否已超过 TimeoutSecond。0 表示不限制。
func DeadlineExceeded(p *PipelineTask, now time.Time) bool {
	if p == nil || p.TimeoutSecond <= 0 {
		return false
	}
	start := p.StartAt
	if start.IsZero() {
		return false
	}
	return !now.Before(start.Add(time.Duration(p.TimeoutSecond) * time.Second))
}

// ShouldEscalateTimeout 整单超时前告警：已告警过或时限过短则否。
func ShouldEscalateTimeout(p *PipelineTask, now time.Time, ratio float64) bool {
	if p == nil || p.TimeoutSecond < 60 || p.StartAt.IsZero() {
		return false
	}
	if p.EscalationAt != nil && !p.EscalationAt.IsZero() {
		return false
	}
	if DeadlineExceeded(p, now) {
		return false
	}
	elapsed := int(now.Sub(p.StartAt).Seconds())
	if elapsed < 0 {
		elapsed = 0
	}
	return task.ShouldEscalateParked(elapsed, int(p.TimeoutSecond), ratio)
}
