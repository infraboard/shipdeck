package artifact

import (
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

type QueryArtifactAnalyticsRequest struct {
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Window    string `json:"window" form:"window" description:"时间窗 24h|7d|30d"`
}

func (r *QueryArtifactAnalyticsRequest) NormalizedWindow() string {
	w := ""
	if r != nil {
		w = r.Window
	}
	if n := task.NormalizeDurationWindow(w); n != "" {
		return n
	}
	return "24h"
}

func (r *QueryArtifactAnalyticsRequest) Since(now time.Time) time.Time {
	t, ok := task.SinceFromWindow(r.NormalizedWindow(), now)
	if !ok {
		return now.Add(-24 * time.Hour)
	}
	return t
}

type ArtifactAnalytics struct {
	Window           string              `json:"window" description:"时间窗"`
	AvailableCount   int64               `json:"available_count" description:"当前空间 available 行数"`
	LatestCount      int                 `json:"latest_count" description:"按服务×环境去重后的在库可发数"`
	WindowRegistered int64               `json:"window_registered" description:"窗口内新登记条数"`
	Capped           bool                `json:"capped" description:"是否触及样本上限"`
	PassRate         float64             `json:"pass_rate" description:"在库可发门禁通过率 0-1"`
	WindowScans      int64               `json:"window_scans" description:"窗口内去重后的扫描 digest 数"`
	WindowCritical   int64               `json:"window_critical" description:"窗口内严重≥1 的 digest 数"`
	EvalStatuses     []*AnalyticsCount   `json:"eval_statuses" description:"门禁结论构成"`
	MissingKinds     []*AnalyticsMissing `json:"missing_kinds" description:"六项缺检"`
	VulnHist         []*AnalyticsCount   `json:"vuln_hist" description:"窗口内严重数分布"`
	FailServices     []*AnalyticsService `json:"fail_services" description:"门禁未通过/告警服务排行"`
	VulnServices     []*AnalyticsService `json:"vuln_services" description:"严重漏洞服务排行"`
}

type AnalyticsCount struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
}

type AnalyticsMissing struct {
	Kind    string `json:"kind"`
	Missing int64  `json:"missing"`
	Total   int64  `json:"total"`
}

type AnalyticsService struct {
	ServiceId   string `json:"service_id"`
	ServiceName string `json:"service_name,omitempty"`
	FailCount   int64  `json:"fail_count,omitempty"`
	WarnCount   int64  `json:"warn_count,omitempty"`
	Total       int64  `json:"total,omitempty"`
	Critical    int    `json:"critical,omitempty"`
	High        int    `json:"high,omitempty"`
}

func EmptyEvalStatuses() []*AnalyticsCount {
	out := make([]*AnalyticsCount, 0, 4)
	for _, opt := range EvalResultOptions() {
		if opt != nil {
			out = append(out, &AnalyticsCount{Kind: opt.Value})
		}
	}
	return out
}

func BumpEvalStatus(rows []*AnalyticsCount, result QUALITY_EVAL_RESULT) {
	k := string(result)
	for _, row := range rows {
		if row != nil && row.Kind == k {
			row.Count++
			return
		}
	}
}

func EmptyMissingKinds() []*AnalyticsMissing {
	out := make([]*AnalyticsMissing, 0, 6)
	for _, k := range CoreEvidenceKinds() {
		out = append(out, &AnalyticsMissing{Kind: string(k)})
	}
	return out
}

func BumpMissing(rows []*AnalyticsMissing, kind string, missing bool) {
	for _, row := range rows {
		if row == nil || row.Kind != kind {
			continue
		}
		row.Total++
		if missing {
			row.Missing++
		}
		return
	}
}

func EmptyVulnHist() []*AnalyticsCount {
	out := make([]*AnalyticsCount, 0, 4)
	for _, opt := range VulnHistOptions() {
		if opt != nil {
			out = append(out, &AnalyticsCount{Kind: opt.Value})
		}
	}
	return out
}

func BumpVulnHist(rows []*AnalyticsCount, kind string) {
	for _, row := range rows {
		if row != nil && row.Kind == kind {
			row.Count++
			return
		}
	}
}
