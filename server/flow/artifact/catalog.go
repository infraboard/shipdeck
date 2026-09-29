package artifact

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

type CatalogResponse struct {
	Types             []*catalog.Option `json:"types" description:"类型枚举"`
	Statuses          []*catalog.Option `json:"statuses" description:"状态枚举"`
	Variants          []*catalog.Option `json:"variants" description:"变体枚举"`
	Platforms         []*catalog.Option `json:"platforms" description:"平台枚举"`
	Priorities        []*catalog.Option `json:"priorities" description:"优先级枚举"`
	EvidenceKinds     []*catalog.Option `json:"evidence_kinds" description:"证据类型枚举"`
	EvidenceStatuses  []*catalog.Option `json:"evidence_statuses" description:"证据状态枚举"`
	QualityOnFails    []*catalog.Option `json:"quality_on_fails" description:"质量失败策略枚举"`
	DurationWindows   []*catalog.Option `json:"duration_windows" description:"运营时间窗"`
	EvalResults       []*catalog.Option `json:"eval_results" description:"门禁结论"`
	Criticalities     []*catalog.Option `json:"criticalities" description:"服务关键级"`
	VulnFilters       []*catalog.Option `json:"vuln_filters" description:"严重漏洞数下限"`
	VulnHist          []*catalog.Option `json:"vuln_hist" description:"窗口严重漏洞分布桶"`
	CoreEvidenceKinds []*catalog.Option `json:"core_evidence_kinds" description:"门禁六项证据"`
	DeployVerifyKinds []*catalog.Option `json:"deploy_verify_kinds" description:"生产门禁可选的发布验证"`
}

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

func DeployVerifyKindOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt("e2e", "端到端", catalog.Desc("认测试或集成环境的正式阶段、公网入口。不认预发和灰度")),
		catalog.Opt("integration", "集成", catalog.Desc("认测试或集成环境的正式阶段、公网入口。不认预发和灰度")),
		catalog.Opt("dast", "安全", catalog.Desc("环境侧 DAST。认测试或集成环境的正式阶段、公网入口")),
		catalog.Opt("loadtest", "压测", catalog.Desc("只认有没有成功跑过。不把数字当成生产容量")),
	}
}

func EvalResultOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(QUALITY_EVAL_PASS), "门禁通过"),
		catalog.Opt(string(QUALITY_EVAL_WARN), "门禁告警"),
		catalog.Opt(string(QUALITY_EVAL_FAIL), "门禁未通过"),
		catalog.Opt(string(QUALITY_EVAL_OFF), "未评估"),
	}
}

func VulnFilterOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt("1", "严重 ≥ 1"),
		catalog.Opt("5", "严重 ≥ 5"),
		catalog.Opt("10", "严重 ≥ 10"),
	}
}

const (
	VulnHistZero  = "0"
	VulnHist1to4  = "1"
	VulnHist5to9  = "5"
	VulnHistGte10 = "10"
)

func VulnHistOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(VulnHistZero, "无严重"),
		catalog.Opt(VulnHist1to4, "严重 1–4"),
		catalog.Opt(VulnHist5to9, "严重 5–9"),
		catalog.Opt(VulnHistGte10, "严重 ≥ 10"),
	}
}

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
