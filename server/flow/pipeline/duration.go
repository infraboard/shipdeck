package pipeline

import "time"

// SQLExprRunMs 墙钟（含准入等待），与 ComputeDuration 对齐。
const SQLExprRunMs = `GREATEST(TIMESTAMPDIFF(MICROSECOND, start_at, COALESCE(end_at, NOW())) DIV 1000, 0)`

// LiveSlowMs 进行中过久：墙钟 ≥ 15 分钟。
const LiveSlowMs int64 = 15 * 60 * 1000

// PipelineDuration 一次流水线运行的墙钟（不落库）。
type PipelineDuration struct {
	RunMs int64 `json:"run_ms"`
	Live  bool  `json:"live"`
}

func (p *PipelineTask) FillDuration(now time.Time) {
	if p == nil {
		return
	}
	p.Duration = ComputeDuration(p, now)
}

func ComputeDuration(p *PipelineTask, now time.Time) *PipelineDuration {
	out := &PipelineDuration{}
	if p == nil || p.PipelineTaskStatus == nil {
		return out
	}
	if now.IsZero() {
		now = time.Now()
	}
	start := p.StartAt
	if start.IsZero() {
		return out
	}
	end := now
	live := true
	if p.Status.IsComplete() {
		live = false
		if p.EndAt != nil && !p.EndAt.IsZero() {
			end = *p.EndAt
		} else if p.UpdateAt != nil && !p.UpdateAt.IsZero() {
			end = *p.UpdateAt
		}
	} else if p.EndAt != nil && !p.EndAt.IsZero() {
		end = *p.EndAt
		live = false
	}
	out.Live = live
	if end.Before(start) {
		return out
	}
	out.RunMs = end.Sub(start).Milliseconds()
	if out.RunMs < 0 {
		out.RunMs = 0
	}
	return out
}
