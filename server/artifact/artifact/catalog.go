package artifact

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogResponse 是制品字典与枚举选项的响应。
type CatalogResponse struct {
	// Types：类型枚举。
	Types []*catalog.Option `json:"types" description:"类型枚举"`
	// Statuses：状态枚举。
	Statuses []*catalog.Option `json:"statuses" description:"状态枚举"`
	// Variants：变体枚举。
	Variants []*catalog.Option `json:"variants" description:"变体枚举"`
	// Platforms：平台枚举。
	Platforms []*catalog.Option `json:"platforms" description:"平台枚举"`
	// Priorities：优先级枚举。
	Priorities []*catalog.Option `json:"priorities" description:"优先级枚举"`
	// EvidenceKinds：证据类型枚举。
	EvidenceKinds []*catalog.Option `json:"evidence_kinds" description:"证据类型枚举"`
	// EvidenceStatuses：证据状态枚举。
	EvidenceStatuses []*catalog.Option `json:"evidence_statuses" description:"证据状态枚举"`
	// QualityOnFails：质量失败策略枚举。
	QualityOnFails []*catalog.Option `json:"quality_on_fails" description:"质量失败策略枚举"`
	// DurationWindows：运营时间窗。
	DurationWindows []*catalog.Option `json:"duration_windows" description:"运营时间窗"`
	// EvalResults：门禁结论。
	EvalResults []*catalog.Option `json:"eval_results" description:"门禁结论"`
	// Criticalities：服务关键级。
	Criticalities []*catalog.Option `json:"criticalities" description:"服务关键级"`
	// VulnFilters：严重漏洞数下限。
	VulnFilters []*catalog.Option `json:"vuln_filters" description:"严重漏洞数下限"`
	// VulnHist：窗口严重漏洞分布桶。
	VulnHist []*catalog.Option `json:"vuln_hist" description:"窗口严重漏洞分布桶"`
	// CoreEvidenceKinds：门禁六项证据。
	CoreEvidenceKinds []*catalog.Option `json:"core_evidence_kinds" description:"门禁六项证据"`
	// DeployVerifyKinds：生产门禁可选的发布验证。
	DeployVerifyKinds []*catalog.Option `json:"deploy_verify_kinds" description:"生产门禁可选的发布验证"`
}

// DefaultCatalog 返回制品枚举、证据类型和评估选项的默认字典。
func DefaultCatalog() *CatalogResponse {
	return &CatalogResponse{
		Types:             TypeOptions(),
		Statuses:          StatusOptions(),
		Variants:          VariantOptions(),
		Platforms:         PlatformOptions(),
		Priorities:        PriorityOptions(),
		EvidenceKinds:     EvidenceKindOptions(),
		EvidenceStatuses:  EvidenceStatusOptions(),
		QualityOnFails:    QualityOnFailOptions(),
		DurationWindows:   task.DefaultTaskCatalog().DurationWindows,
		EvalResults:       EvalResultOptions(),
		Criticalities:     application.CriticalityOptions(),
		VulnFilters:       VulnFilterOptions(),
		VulnHist:          VulnHistOptions(),
		CoreEvidenceKinds: CoreEvidenceKindOptions(),
		DeployVerifyKinds: DeployVerifyKindOptions(),
	}
}

// DeployVerifyKindOptions 返回部署验证类证据的可选值。
func DeployVerifyKindOptions() []*catalog.Option {
	// 验证轨报告在发版单阶段上。生产门禁不再提供这些可选项。
	return nil
}

// EvalResultOptions 返回质量门禁评估结论的可选值。
func EvalResultOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(QUALITY_EVAL_PASS), "门禁通过"),
		catalog.Opt(string(QUALITY_EVAL_WARN), "门禁告警"),
		catalog.Opt(string(QUALITY_EVAL_FAIL), "门禁未通过"),
		catalog.Opt(string(QUALITY_EVAL_OFF), "未评估"),
	}
}

// VulnFilterOptions 返回漏洞筛选条件的可选值。
func VulnFilterOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt("1", "严重 ≥ 1"),
		catalog.Opt("5", "严重 ≥ 5"),
		catalog.Opt("10", "严重 ≥ 10"),
	}
}

const (
	// VulnHistZero 是漏洞历史统计中 critical=0 的桶名。
	VulnHistZero = "0"
	// VulnHist1to4 是漏洞历史统计中 critical 为 1–4 的桶名。
	VulnHist1to4 = "1"
	// VulnHist5to9 是漏洞历史统计中 critical 为 5–9 的桶名。
	VulnHist5to9 = "5"
	// VulnHistGte10 是漏洞历史统计中 critical>=10 的桶名。
	VulnHistGte10 = "10"
)

// VulnHistOptions 返回漏洞历史统计窗口的可选值。
func VulnHistOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(VulnHistZero, "无严重"),
		catalog.Opt(VulnHist1to4, "严重 1–4"),
		catalog.Opt(VulnHist5to9, "严重 5–9"),
		catalog.Opt(VulnHistGte10, "严重 ≥ 10"),
	}
}

// VulnHistKind 将 critical 数量映射为漏洞历史统计桶名。
func VulnHistKind(critical int) string {
	if critical <= 0 {
		return VulnHistZero
	}
	if critical < 5 {
		return VulnHist1to4
	}
	if critical < 10 {
		return VulnHist5to9
	}
	return VulnHistGte10
}

// VulnHistMinCritical 返回漏洞历史统计桶的下界。
func VulnHistMinCritical(kind string) int {
	switch strings.TrimSpace(kind) {
	case VulnHist1to4:
		return 1
	case VulnHist5to9:
		return 5
	case VulnHistGte10:
		return 10
	default:
		return 0
	}
}

// CoreEvidenceKindOptions 返回六项核心证据类型的字典选项。
func CoreEvidenceKindOptions() []*catalog.Option {
	out := []*catalog.Option{}
	for _, k := range CoreEvidenceKinds() {
		for _, opt := range EvidenceKindOptions() {
			if opt != nil && opt.Value == string(k) {
				out = append(out, opt)
				break
			}
		}
	}
	return out
}
