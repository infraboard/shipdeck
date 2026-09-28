package pipeline

import (
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

const (
	AnalyticsSampleCap = 3000

	AnomalyFailed        = "failed"
	AnomalyTimeout       = "timeout"
	AnomalyCanceled      = "canceled"
	AnomalyAdmissionWait = "admission_wait"
	AnomalyAudit         = "audit"
	AnomalyWaiting       = "waiting"
	AnomalyEscalation    = "escalation"
	AnomalyLiveSlow      = "live_slow"
)

type QueryPipelineAnalyticsRequest struct {
	Namespace  string `json:"namespace" form:"namespace"`
	Window     string `json:"window" form:"window" description:"24h|7d|30d"`
	TemplateId string `json:"template_id" form:"template_id"`
}

func (r *QueryPipelineAnalyticsRequest) NormalizedWindow() string {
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

func (r *QueryPipelineAnalyticsRequest) WindowDuration() time.Duration {
	switch r.NormalizedWindow() {
	case "7d":
		return 7 * 24 * time.Hour
	case "30d":
		return 30 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func NormalizeAnomalyKind(kind string) string {
	k := strings.ToLower(strings.TrimSpace(kind))
	switch k {
	case AnomalyFailed, AnomalyTimeout, AnomalyCanceled,
		AnomalyAdmissionWait, AnomalyAudit, AnomalyWaiting,
		AnomalyEscalation, AnomalyLiveSlow:
		return k
	default:
		return ""
	}
}

func (r *QueryPipelineAnalyticsRequest) Since(now time.Time) time.Time {
	if r == nil {
		return now.Add(-24 * time.Hour)
	}
	r.Window = r.NormalizedWindow()
	return now.Add(-r.WindowDuration())
}

type PipelineAnalytics struct {
	Window     string             `json:"window"`
	Since      time.Time          `json:"since"`
	Sampled    int                `json:"sampled"`
	Completed  int                `json:"completed"`
	Failed     int                `json:"failed"`
	Canceled   int                `json:"canceled"`
	Live       int                `json:"live"`
	FailRate   float64            `json:"fail_rate"`
	CancelRate float64            `json:"cancel_rate"`
	RunP50Ms   int64              `json:"run_p50_ms"`
	RunP95Ms   int64              `json:"run_p95_ms"`
	Anomalies  []*AnomalyKindRow  `json:"anomalies"`
	RunHist    []*task.CountRow   `json:"run_hist"`
	Statuses   []*task.CountRow   `json:"statuses"`
	SlowTpls   []*SlowTemplateRow `json:"slow_templates"`
	Slowest    []*SlowPipelineRow `json:"slowest"`
	Abnormal   []*SlowPipelineRow `json:"abnormal"`
	Capped     bool               `json:"capped"`
}

type AnomalyKindRow struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type SlowTemplateRow struct {
	TemplateId   string `json:"template_id"`
	TemplateName string `json:"template_name"`
	Count        int    `json:"count"`
	FailCount    int    `json:"fail_count"`
	RunP50Ms     int64  `json:"run_p50_ms"`
	RunP95Ms     int64  `json:"run_p95_ms"`
	RunMaxMs     int64  `json:"run_max_ms"`
}

type SlowPipelineRow struct {
	Id             string            `json:"id"`
	TemplateId     string            `json:"template_id"`
	TemplateName   string            `json:"template_name"`
	Status         STATUS            `json:"status"`
	AdmissionState ADMISSION_STATE   `json:"admission_state,omitempty"`
	TriggerSource  TRIGGER_SOURCE    `json:"trigger_source,omitempty"`
	RunBy          string            `json:"run_by,omitempty"`
	Duration       *PipelineDuration `json:"duration"`
	Anomalies      []string          `json:"anomalies,omitempty"`
}

type ParkedIndex struct {
	Audit   map[string]bool
	Waiting map[string]bool
}

func ClassifyAnomalies(p *PipelineTask, parked *ParkedIndex) []string {
	if p == nil {
		return nil
	}
	var out []string
	msg := p.Message
	if strings.Contains(msg, CodePipelineTimeout) || strings.Contains(msg, CodeAdmissionWaitTimeout) {
		out = append(out, AnomalyTimeout)
	}
	if p.Status == STATUS_FAILED {
		out = append(out, AnomalyFailed)
	}
	if IsAdmissionWaiting(p) {
		out = append(out, AnomalyAdmissionWait)
	}
	if len(p.CurrentAuditTaskIds) > 0 || (parked != nil && parked.Audit[p.Id]) {
		out = append(out, AnomalyAudit)
	}
	if parked != nil && parked.Waiting[p.Id] {
		out = append(out, AnomalyWaiting)
	}
	if p.EscalationAt != nil && !p.EscalationAt.IsZero() {
		out = append(out, AnomalyEscalation)
	}
	if p.Duration != nil && p.Duration.Live && p.Duration.RunMs >= LiveSlowMs {
		out = append(out, AnomalyLiveSlow)
	}
	if p.Status == STATUS_CANCELED {
		out = append(out, AnomalyCanceled)
	}
	return out
}

func templateKeyOf(p *PipelineTask) (id, name string) {
	if p == nil {
		return "", "（未命名）"
	}
	id = strings.TrimSpace(p.TemplateId)
	name = strings.TrimSpace(p.TemplateName)
	if name == "" {
		name = strings.TrimSpace(p.Description)
	}
	if id == "" {
		id = "（未命名）"
	}
	if name == "" {
		name = id
	}
	return id, name
}

func BuildPipelineAnalytics(items []*PipelineTask, window string, since, now time.Time, parked *ParkedIndex) *PipelineAnalytics {
	out := &PipelineAnalytics{
		Window:    window,
		Since:     since,
		Sampled:   len(items),
		Anomalies: []*AnomalyKindRow{},
		RunHist:   task.EmptyDurationHist(),
		SlowTpls:  []*SlowTemplateRow{},
		Slowest:   []*SlowPipelineRow{},
		Abnormal:  []*SlowPipelineRow{},
	}
	type tplAcc struct {
		name   string
		runs   []int64
		fails  int
		maxRun int64
	}
	tpls := map[string]*tplAcc{}
	kindCount := map[string]int{}
	statusCounts := map[string]int{}
	var runSamples []int64
	var slowest []*PipelineTask
	var abnormal []*PipelineTask

	for _, p := range items {
		if p == nil {
			continue
		}
		p.FillDuration(now)
		d := p.Duration
		if d == nil {
			continue
		}
		kinds := ClassifyAnomalies(p, parked)
		if k := strings.TrimSpace(string(p.Status)); k != "" {
			statusCounts[k]++
		}
		if d.Live {
			out.Live++
		}
		if p.Status.IsComplete() {
			out.Completed++
			if p.Status == STATUS_FAILED {
				out.Failed++
			}
			if p.Status == STATUS_CANCELED {
				out.Canceled++
			}
			runSamples = append(runSamples, d.RunMs)
			task.BumpDurationHist(out.RunHist, d.RunMs)
			tid, name := templateKeyOf(p)
			acc := tpls[tid]
			if acc == nil {
				acc = &tplAcc{name: name}
				tpls[tid] = acc
			}
			acc.runs = append(acc.runs, d.RunMs)
			if p.Status == STATUS_FAILED {
				acc.fails++
			}
			if d.RunMs > acc.maxRun {
				acc.maxRun = d.RunMs
			}
		}
		if d.RunMs > 0 {
			slowest = append(slowest, p)
		}
		if len(kinds) > 0 {
			abnormal = append(abnormal, p)
			for _, k := range kinds {
				kindCount[k]++
			}
		}
	}
	out.Statuses = orderedPipelineStatusCounts(statusCounts)
	if out.Completed > 0 {
		out.FailRate = float64(out.Failed) / float64(out.Completed)
		out.CancelRate = float64(out.Canceled) / float64(out.Completed)
	}
	sort.Slice(runSamples, func(i, j int) bool { return runSamples[i] < runSamples[j] })
	out.RunP50Ms = task.PercentileNearest(runSamples, 50)
	out.RunP95Ms = task.PercentileNearest(runSamples, 95)

	kindOrder := []string{
		AnomalyFailed, AnomalyTimeout, AnomalyCanceled,
		AnomalyAdmissionWait, AnomalyAudit, AnomalyWaiting,
		AnomalyEscalation, AnomalyLiveSlow,
	}
	for _, k := range kindOrder {
		if n := kindCount[k]; n > 0 {
			out.Anomalies = append(out.Anomalies, &AnomalyKindRow{Kind: k, Count: n})
		}
	}

	type ranked struct {
		id  string
		acc *tplAcc
		p95 int64
	}
	var rows []ranked
	for id, acc := range tpls {
		sort.Slice(acc.runs, func(i, j int) bool { return acc.runs[i] < acc.runs[j] })
		rows = append(rows, ranked{id: id, acc: acc, p95: task.PercentileNearest(acc.runs, 95)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].p95 != rows[j].p95 {
			return rows[i].p95 > rows[j].p95
		}
		return rows[i].acc.maxRun > rows[j].acc.maxRun
	})
	if len(rows) > 20 {
		rows = rows[:20]
	}
	for _, r := range rows {
		out.SlowTpls = append(out.SlowTpls, &SlowTemplateRow{
			TemplateId:   r.id,
			TemplateName: r.acc.name,
			Count:        len(r.acc.runs),
			FailCount:    r.acc.fails,
			RunP50Ms:     task.PercentileNearest(r.acc.runs, 50),
			RunP95Ms:     r.p95,
			RunMaxMs:     r.acc.maxRun,
		})
	}

	sortRuns := func(xs []*PipelineTask) {
		sort.Slice(xs, func(i, j int) bool {
			di, dj := xs[i].Duration, xs[j].Duration
			if di == nil || dj == nil {
				return false
			}
			if di.RunMs != dj.RunMs {
				return di.RunMs > dj.RunMs
			}
			return xs[i].StartAt.After(xs[j].StartAt)
		})
	}
	sortRuns(slowest)
	sortRuns(abnormal)
	const maxRows = 30
	if len(slowest) > maxRows {
		slowest = slowest[:maxRows]
	}
	if len(abnormal) > maxRows {
		abnormal = abnormal[:maxRows]
	}
	toRow := func(p *PipelineTask) *SlowPipelineRow {
		tid, name := templateKeyOf(p)
		return &SlowPipelineRow{
			Id:             p.Id,
			TemplateId:     tid,
			TemplateName:   name,
			Status:         p.Status,
			AdmissionState: p.AdmissionState,
			TriggerSource:  p.TriggerSource,
			RunBy:          firstNonEmpty(p.RunBy, p.CreateBy),
			Duration:       p.Duration,
			Anomalies:      ClassifyAnomalies(p, parked),
		}
	}
	for _, p := range slowest {
		out.Slowest = append(out.Slowest, toRow(p))
	}
	for _, p := range abnormal {
		out.Abnormal = append(out.Abnormal, toRow(p))
	}
	return out
}

func orderedPipelineStatusCounts(counts map[string]int) []*task.CountRow {
	var out []*task.CountRow
	seen := map[string]bool{}
	for _, opt := range DefaultPipelineTaskCatalog().Statuses {
		if opt == nil {
			continue
		}
		k := opt.Value
		if n := counts[k]; n > 0 {
			out = append(out, &task.CountRow{Kind: k, Count: n})
			seen[k] = true
		}
	}
	for k, n := range counts {
		if n > 0 && !seen[k] {
			out = append(out, &task.CountRow{Kind: k, Count: n})
		}
	}
	return out
}

func firstNonEmpty(xs ...string) string {
	for _, s := range xs {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
