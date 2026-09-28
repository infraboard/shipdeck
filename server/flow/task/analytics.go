package task

import (
	"sort"
	"strings"
	"time"
)

const (
	// AnalyticsSampleCap 分析窗口内最多纳入的任务条数（新→旧）。
	AnalyticsSampleCap = 8000

	HistLt30s   = "lt_30s"
	Hist30s1m   = "30s_1m"
	Hist1m5m    = "1m_5m"
	Hist5m15m   = "5m_15m"
	Hist15m30m  = "15m_30m"
	HistGte30m  = "gte_30m"
)

var durationHistOrder = []string{HistLt30s, Hist30s1m, Hist1m5m, Hist5m15m, Hist15m30m, HistGte30m}

func DurationHistBucket(ms int64) string {
	switch {
	case ms < 30_000:
		return HistLt30s
	case ms < 60_000:
		return Hist30s1m
	case ms < 300_000:
		return Hist1m5m
	case ms < 900_000:
		return Hist5m15m
	case ms < 1_800_000:
		return Hist15m30m
	default:
		return HistGte30m
	}
}

func EmptyDurationHist() []*CountRow {
	return emptyHist()
}

func BumpDurationHist(rows []*CountRow, ms int64) {
	bumpHist(rows, ms)
}

func emptyHist() []*CountRow {
	out := make([]*CountRow, 0, len(durationHistOrder))
	for _, k := range durationHistOrder {
		out = append(out, &CountRow{Kind: k})
	}
	return out
}

func bumpHist(rows []*CountRow, ms int64) {
	k := DurationHistBucket(ms)
	for _, row := range rows {
		if row != nil && row.Kind == k {
			row.Count++
			return
		}
	}
}

func orderedStatusCounts(counts map[string]int) []*CountRow {
	var out []*CountRow
	seen := map[string]bool{}
	for _, opt := range DefaultTaskCatalog().Statuses {
		if opt == nil {
			continue
		}
		k := opt.Value
		if n := counts[k]; n > 0 {
			out = append(out, &CountRow{Kind: k, Count: n})
			seen[k] = true
		}
	}
	for k, n := range counts {
		if n > 0 && !seen[k] {
			out = append(out, &CountRow{Kind: k, Count: n})
		}
	}
	return out
}

// QueryTaskAnalyticsRequest 任务执行分析。
type QueryTaskAnalyticsRequest struct {
	Namespace  string `json:"namespace" form:"namespace"`
	Window     string `json:"window" form:"window" description:"24h|7d|30d"`
	RefJobName string `json:"ref_job_name" form:"ref_job_name"`
}

// WindowDuration 解析 catalog 时间窗。
func (r *QueryTaskAnalyticsRequest) WindowDuration() time.Duration {
	switch r.NormalizedWindow() {
	case "7d":
		return 7 * 24 * time.Hour
	case "30d":
		return 30 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

// NormalizedWindow 仅接受 catalog 时间窗，其它值回落到 24h。
func (r *QueryTaskAnalyticsRequest) NormalizedWindow() string {
	if r == nil {
		return "24h"
	}
	switch r.Window {
	case "7d", "30d", "24h":
		return r.Window
	default:
		return "24h"
	}
}

func (r *QueryTaskAnalyticsRequest) Since(now time.Time) time.Time {
	if r == nil {
		return now.Add(-24 * time.Hour)
	}
	r.Window = r.NormalizedWindow()
	return now.Add(-r.WindowDuration())
}

// TaskAnalytics 任务执行分析快照。
type TaskAnalytics struct {
	Window     string         `json:"window"`
	Since      time.Time      `json:"since"`
	Sampled    int            `json:"sampled"`
	Completed  int            `json:"completed"`
	Failed     int            `json:"failed"`
	Live       int            `json:"live"`
	FailRate   float64        `json:"fail_rate"`
	RunP50Ms   int64          `json:"run_p50_ms"`
	RunP95Ms   int64          `json:"run_p95_ms"`
	QueueP50Ms int64          `json:"queue_p50_ms"`
	QueueP95Ms int64          `json:"queue_p95_ms"`
	SlowJobs   []*SlowJobRow   `json:"slow_jobs"`
	SlowAgents []*SlowAgentRow `json:"slow_agents"`
	Slowest    []*SlowTaskRow  `json:"slowest"`
	Capped     bool           `json:"capped"`
	RunHist    []*CountRow    `json:"run_hist"`
	QueueHist  []*CountRow    `json:"queue_hist"`
	Statuses   []*CountRow    `json:"statuses"`
}

type CountRow struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type SlowJobRow struct {
	JobKey     string `json:"job_key"`
	Count      int    `json:"count"`
	RunP50Ms   int64  `json:"run_p50_ms"`
	RunP95Ms   int64  `json:"run_p95_ms"`
	RunMaxMs   int64  `json:"run_max_ms"`
	QueueP95Ms int64  `json:"queue_p95_ms"`
}

type SlowAgentRow struct {
	AgentId    string `json:"agent_id"`
	Count      int    `json:"count"`
	RunP50Ms   int64  `json:"run_p50_ms"`
	RunP95Ms   int64  `json:"run_p95_ms"`
	RunMaxMs   int64  `json:"run_max_ms"`
	QueueP95Ms int64  `json:"queue_p95_ms"`
}

type SlowTaskRow struct {
	Id             string        `json:"id"`
	Name           string        `json:"name"`
	RefJobName     string        `json:"ref_job_name"`
	Status         STATUS        `json:"status"`
	ScheduledAgent string        `json:"scheduled_agent"`
	PipelineTaskId string        `json:"pipeline_task_id,omitempty"`
	Duration       *TaskDuration `json:"duration"`
}

func jobKeyOf(t *Task) string {
	if t == nil {
		return ""
	}
	if k := strings.TrimSpace(t.RefJobName); k != "" {
		return k
	}
	return strings.TrimSpace(t.Name)
}

// BuildTaskAnalytics 从样本聚合分析快照（纯计算，便于单测）。
func BuildTaskAnalytics(items []*Task, window string, since, now time.Time) *TaskAnalytics {
	out := &TaskAnalytics{
		Window:    window,
		Since:     since,
		Sampled:   len(items),
		SlowJobs:   []*SlowJobRow{},
		SlowAgents: []*SlowAgentRow{},
		Slowest:    []*SlowTaskRow{},
		RunHist:   emptyHist(),
		QueueHist: emptyHist(),
	}
	type jobAcc struct {
		runs   []int64
		queues []int64
		maxRun int64
	}
	jobs := map[string]*jobAcc{}
	agents := map[string]*jobAcc{}
	statusCounts := map[string]int{}
	var runSamples, queueSamples []int64
	var slowest []*Task

	for _, t := range items {
		if t == nil {
			continue
		}
		t.FillDuration(now)
		d := t.Duration
		if d == nil {
			continue
		}
		if k := strings.TrimSpace(string(t.Status)); k != "" {
			statusCounts[k]++
		}
		if d.Live {
			out.Live++
		}
		if t.Status.IsComplete() {
			out.Completed++
			if t.Status == STATUS_FAILED {
				out.Failed++
			}
			runSamples = append(runSamples, d.RunMs)
			queueSamples = append(queueSamples, d.QueueMs)
			bumpHist(out.RunHist, d.RunMs)
			bumpHist(out.QueueHist, d.QueueMs)
			key := jobKeyOf(t)
			if key == "" {
				key = "（未命名）"
			}
			acc := jobs[key]
			if acc == nil {
				acc = &jobAcc{}
				jobs[key] = acc
			}
			acc.runs = append(acc.runs, d.RunMs)
			acc.queues = append(acc.queues, d.QueueMs)
			if d.RunMs > acc.maxRun {
				acc.maxRun = d.RunMs
			}
			if aid := strings.TrimSpace(t.GetScheduledAgentId()); aid != "" {
				ag := agents[aid]
				if ag == nil {
					ag = &jobAcc{}
					agents[aid] = ag
				}
				ag.runs = append(ag.runs, d.RunMs)
				ag.queues = append(ag.queues, d.QueueMs)
				if d.RunMs > ag.maxRun {
					ag.maxRun = d.RunMs
				}
			}
		}
		if d.RunMs > 0 {
			slowest = append(slowest, t)
		}
	}
	out.Statuses = orderedStatusCounts(statusCounts)
	if out.Completed > 0 {
		out.FailRate = float64(out.Failed) / float64(out.Completed)
	}
	sort.Slice(runSamples, func(i, j int) bool { return runSamples[i] < runSamples[j] })
	sort.Slice(queueSamples, func(i, j int) bool { return queueSamples[i] < queueSamples[j] })
	out.RunP50Ms = PercentileNearest(runSamples, 50)
	out.RunP95Ms = PercentileNearest(runSamples, 95)
	out.QueueP50Ms = PercentileNearest(queueSamples, 50)
	out.QueueP95Ms = PercentileNearest(queueSamples, 95)

	type ranked struct {
		key string
		acc *jobAcc
		p95 int64
	}
	var rows []ranked
	for k, acc := range jobs {
		sort.Slice(acc.runs, func(i, j int) bool { return acc.runs[i] < acc.runs[j] })
		sort.Slice(acc.queues, func(i, j int) bool { return acc.queues[i] < acc.queues[j] })
		rows = append(rows, ranked{key: k, acc: acc, p95: PercentileNearest(acc.runs, 95)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].p95 != rows[j].p95 {
			return rows[i].p95 > rows[j].p95
		}
		return rows[i].acc.maxRun > rows[j].acc.maxRun
	})
	const maxJobs = 20
	if len(rows) > maxJobs {
		rows = rows[:maxJobs]
	}
	for _, r := range rows {
		out.SlowJobs = append(out.SlowJobs, &SlowJobRow{
			JobKey:     r.key,
			Count:      len(r.acc.runs),
			RunP50Ms:   PercentileNearest(r.acc.runs, 50),
			RunP95Ms:   r.p95,
			RunMaxMs:   r.acc.maxRun,
			QueueP95Ms: PercentileNearest(r.acc.queues, 95),
		})
	}

	var agentRows []ranked
	for k, acc := range agents {
		sort.Slice(acc.runs, func(i, j int) bool { return acc.runs[i] < acc.runs[j] })
		sort.Slice(acc.queues, func(i, j int) bool { return acc.queues[i] < acc.queues[j] })
		agentRows = append(agentRows, ranked{key: k, acc: acc, p95: PercentileNearest(acc.queues, 95)})
	}
	sort.Slice(agentRows, func(i, j int) bool {
		if agentRows[i].p95 != agentRows[j].p95 {
			return agentRows[i].p95 > agentRows[j].p95
		}
		ri := PercentileNearest(agentRows[i].acc.runs, 95)
		rj := PercentileNearest(agentRows[j].acc.runs, 95)
		if ri != rj {
			return ri > rj
		}
		return agentRows[i].acc.maxRun > agentRows[j].acc.maxRun
	})
	const maxAgents = 20
	if len(agentRows) > maxAgents {
		agentRows = agentRows[:maxAgents]
	}
	for _, r := range agentRows {
		out.SlowAgents = append(out.SlowAgents, &SlowAgentRow{
			AgentId:    r.key,
			Count:      len(r.acc.runs),
			RunP50Ms:   PercentileNearest(r.acc.runs, 50),
			RunP95Ms:   PercentileNearest(r.acc.runs, 95),
			RunMaxMs:   r.acc.maxRun,
			QueueP95Ms: r.p95,
		})
	}

	sort.Slice(slowest, func(i, j int) bool {
		di, dj := slowest[i].Duration, slowest[j].Duration
		if di == nil || dj == nil {
			return false
		}
		if di.RunMs != dj.RunMs {
			return di.RunMs > dj.RunMs
		}
		return slowest[i].CreateAt.After(slowest[j].CreateAt)
	})
	const maxSlowest = 30
	if len(slowest) > maxSlowest {
		slowest = slowest[:maxSlowest]
	}
	for _, t := range slowest {
		out.Slowest = append(out.Slowest, &SlowTaskRow{
			Id:             t.Id,
			Name:           t.Name,
			RefJobName:     t.RefJobName,
			Status:         t.Status,
			ScheduledAgent: t.GetScheduledAgentId(),
			PipelineTaskId: t.PipelineTaskId,
			Duration:       t.Duration,
		})
	}
	return out
}
