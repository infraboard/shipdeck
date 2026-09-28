package task

import (
	"strings"
	"time"
)

// MySQL 表达式与 ComputeDuration 对齐，供列表排序 / 慢任务筛选。
const (
	SQLExprRunMs   = `(CASE WHEN COALESCE(scheduled_at, start_at) IS NULL THEN 0 ELSE GREATEST(TIMESTAMPDIFF(MICROSECOND, COALESCE(scheduled_at, start_at), COALESCE(end_at, NOW())) DIV 1000, 0) END)`
	SQLExprQueueMs = `(CASE WHEN COALESCE(scheduled_at, start_at) IS NULL THEN GREATEST(TIMESTAMPDIFF(MICROSECOND, create_at, COALESCE(end_at, NOW())) DIV 1000, 0) ELSE GREATEST(TIMESTAMPDIFF(MICROSECOND, create_at, COALESCE(scheduled_at, start_at)) DIV 1000, 0) END)`
	SQLExprTotalMs = `GREATEST(TIMESTAMPDIFF(MICROSECOND, create_at, COALESCE(end_at, NOW())) DIV 1000, 0)`
)

// ParseSince 解析列表/分析用的创建时间下界。
func ParseSince(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// NormalizeDurationWindow 仅接受 catalog 时间窗。
func NormalizeDurationWindow(window string) string {
	switch strings.TrimSpace(window) {
	case "24h", "7d", "30d":
		return window
	default:
		return ""
	}
}

// SinceFromWindow 把 catalog 时间窗换成下界。
func SinceFromWindow(window string, now time.Time) (time.Time, bool) {
	if now.IsZero() {
		now = time.Now()
	}
	switch NormalizeDurationWindow(window) {
	case "24h":
		return now.Add(-24 * time.Hour), true
	case "7d":
		return now.Add(-7 * 24 * time.Hour), true
	case "30d":
		return now.Add(-30 * 24 * time.Hour), true
	default:
		return time.Time{}, false
	}
}

// ResolveListSince 优先用 since；否则用 window。
func ResolveListSince(window, since string, now time.Time) (time.Time, bool) {
	if t, ok := ParseSince(since); ok {
		return t, true
	}
	return SinceFromWindow(window, now)
}

// TaskDuration 排队 / 执行 / 端到端耗时（不落库）。
type TaskDuration struct {
	TotalMs int64 `json:"total_ms"`
	RunMs   int64 `json:"run_ms"`
	QueueMs int64 `json:"queue_ms"`
	Live    bool  `json:"live"`
}

// FillDuration 按 create/scheduled/start/end 填 Duration。
func (t *Task) FillDuration(now time.Time) {
	if t == nil {
		return
	}
	t.Duration = ComputeDuration(t, now)
}

// ComputeDuration 计算一次任务的排队与执行耗时。
func ComputeDuration(t *Task, now time.Time) *TaskDuration {
	if t == nil {
		return &TaskDuration{}
	}
	if now.IsZero() {
		now = time.Now()
	}
	create := t.CreateAt
	anchor := runAnchor(t)
	end, live := durationEnd(t, now)
	out := &TaskDuration{Live: live}
	if create.IsZero() && anchor == nil {
		return out
	}
	startWall := create
	if create.IsZero() && anchor != nil {
		startWall = *anchor
	}
	out.TotalMs = msBetween(startWall, end)
	if anchor != nil {
		out.RunMs = msBetween(*anchor, end)
		if !create.IsZero() {
			out.QueueMs = msBetween(create, *anchor)
		}
	} else if !create.IsZero() {
		out.QueueMs = msBetween(create, end)
	}
	if out.TotalMs < out.QueueMs+out.RunMs && out.TotalMs > 0 {
		// 锚点早于 create_at 时钳制
		if out.QueueMs > out.TotalMs {
			out.QueueMs = 0
		}
	}
	return out
}

func runAnchor(t *Task) *time.Time {
	if t == nil {
		return nil
	}
	if t.ScheduledAt != nil && !t.ScheduledAt.IsZero() {
		return t.ScheduledAt
	}
	if t.StartAt != nil && !t.StartAt.IsZero() {
		return t.StartAt
	}
	return nil
}

func durationEnd(t *Task, now time.Time) (time.Time, bool) {
	if t.EndAt != nil && !t.EndAt.IsZero() {
		return *t.EndAt, false
	}
	if t.Status.IsComplete() {
		if t.UpdateAt != nil && !t.UpdateAt.IsZero() {
			return *t.UpdateAt, false
		}
		return now, false
	}
	return now, true
}

func msBetween(a, b time.Time) int64 {
	if a.IsZero() || b.IsZero() || b.Before(a) {
		return 0
	}
	return b.Sub(a).Milliseconds()
}

// PercentileNearest 最近秩百分位；xs 须已升序。p 为 0–100。
func PercentileNearest(xs []int64, p float64) int64 {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if p <= 0 {
		return xs[0]
	}
	if p >= 100 {
		return xs[n-1]
	}
	idx := int((p / 100) * float64(n-1))
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return xs[idx]
}
