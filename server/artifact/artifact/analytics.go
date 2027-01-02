package artifact

import (
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// QueryArtifactAnalyticsRequest 是空间制品质量分析查询条件。
type QueryArtifactAnalyticsRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	// Window：时间窗 24h|7d|30d。
	Window string `json:"window" form:"window" description:"时间窗 24h|7d|30d"`
}

// NormalizedWindow 返回规范化后的分析时间窗。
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

// Since 返回分析时间窗的起始时间。
func (r *QueryArtifactAnalyticsRequest) Since(now time.Time) time.Time {
	t, ok := task.SinceFromWindow(r.NormalizedWindow(), now)
	if !ok {
		return now.Add(-24 * time.Hour)
	}
	return t
}

// ArtifactAnalytics 是空间制品质量分析结果。
type ArtifactAnalytics struct {
	// Window：时间窗。
	Window string `json:"window" description:"时间窗"`
	// AvailableCount：当前空间 available 行数。
	AvailableCount int64 `json:"available_count" description:"当前空间 available 行数"`
	// LatestCount：按服务×环境去重后的在库可发数。
	LatestCount int `json:"latest_count" description:"按服务×环境去重后的在库可发数"`
	// WindowRegistered：窗口内新登记条数。
	WindowRegistered int64 `json:"window_registered" description:"窗口内新登记条数"`
	// Capped：是否触及样本上限。
	Capped bool `json:"capped" description:"是否触及样本上限"`
	// PassRate：在库可发门禁通过率 0-1。
	PassRate float64 `json:"pass_rate" description:"在库可发门禁通过率 0-1"`
	// WindowScans：窗口内去重后的扫描 digest 数。
	WindowScans int64 `json:"window_scans" description:"窗口内去重后的扫描 digest 数"`
	// WindowCritical：窗口内严重≥1 的 digest 数。
	WindowCritical int64 `json:"window_critical" description:"窗口内严重≥1 的 digest 数"`
	// EvalStatuses：门禁结论构成。
	EvalStatuses []*AnalyticsCount `json:"eval_statuses" description:"门禁结论构成"`
	// MissingKinds：六项缺检。
	MissingKinds []*AnalyticsMissing `json:"missing_kinds" description:"六项缺检"`
	// VulnHist：窗口内严重数分布。
	VulnHist []*AnalyticsCount `json:"vuln_hist" description:"窗口内严重数分布"`
	// FailServices：门禁未通过/告警服务排行。
	FailServices []*AnalyticsService `json:"fail_services" description:"门禁未通过/告警服务排行"`
	// VulnServices：严重漏洞服务排行。
	VulnServices []*AnalyticsService `json:"vuln_services" description:"严重漏洞服务排行"`
}

// AnalyticsCount 是分析结果中按类型/状态分组的计数行。
type AnalyticsCount struct {
	// Kind：类型。
	Kind string `json:"kind"`
	// Count：计数。
	Count int64 `json:"count"`
}

// AnalyticsMissing 是缺失某类证据的统计行。
type AnalyticsMissing struct {
	// Kind：类型。
	Kind string `json:"kind"`
	// Missing：缺失的证据类型。
	Missing int64 `json:"missing"`
	// Total：总数。
	Total int64 `json:"total"`
}

// AnalyticsService 是按服务汇总的制品分析结果。
type AnalyticsService struct {
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id"`
	// ServiceName：服务名称。
	ServiceName string `json:"service_name,omitempty"`
	// FailCount：失败数量。
	FailCount int64 `json:"fail_count,omitempty"`
	// WarnCount：告警数量。
	WarnCount int64 `json:"warn_count,omitempty"`
	// Total：总数。
	Total int64 `json:"total,omitempty"`
	// Critical：严重级 finding 数。
	Critical int `json:"critical,omitempty"`
	// High：高危 finding 数。
	High int `json:"high,omitempty"`
}

// EmptyEvalStatuses 构造所有评估结论的空计数行。
func EmptyEvalStatuses() []*AnalyticsCount {
	out := make([]*AnalyticsCount, 0, 4)
	for _, opt := range EvalResultOptions() {
		if opt != nil {
			out = append(out, &AnalyticsCount{Kind: opt.Value})
		}
	}
	return out
}

// BumpEvalStatus 为指定评估结论的计数行加一。
func BumpEvalStatus(rows []*AnalyticsCount, result QUALITY_EVAL_RESULT) {
	k := string(result)
	for _, row := range rows {
		if row != nil && row.Kind == k {
			row.Count++
			return
		}
	}
}

// EmptyMissingKinds 构造所有证据类型的空缺失计数行。
func EmptyMissingKinds() []*AnalyticsMissing {
	out := make([]*AnalyticsMissing, 0, 6)
	for _, k := range CoreEvidenceKinds() {
		out = append(out, &AnalyticsMissing{Kind: string(k)})
	}
	return out
}

// BumpMissing 根据缺失标记更新对应证据类型的计数行。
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

// EmptyVulnHist 构造所有漏洞历史统计桶的空计数行。
func EmptyVulnHist() []*AnalyticsCount {
	out := make([]*AnalyticsCount, 0, 4)
	for _, opt := range VulnHistOptions() {
		if opt != nil {
			out = append(out, &AnalyticsCount{Kind: opt.Value})
		}
	}
	return out
}

// BumpVulnHist 为指定漏洞历史桶的计数行加一。
func BumpVulnHist(rows []*AnalyticsCount, kind string) {
	for _, row := range rows {
		if row != nil && row.Kind == kind {
			row.Count++
			return
		}
	}
}
