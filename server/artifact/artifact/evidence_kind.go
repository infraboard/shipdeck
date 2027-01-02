package artifact

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// EVIDENCE_KIND 制品关联证据类型。
type EVIDENCE_KIND string

// String 返回 D 的可读 JSON 表示，用于日志和调试。
func (k EVIDENCE_KIND) String() string { return string(k) }

const (
	// EVIDENCE_UNIT_TEST 表示单元测试证据。
	EVIDENCE_UNIT_TEST EVIDENCE_KIND = "unit_test"
	// EVIDENCE_COVERAGE 表示覆盖率证据。
	EVIDENCE_COVERAGE EVIDENCE_KIND = "coverage"
	// EVIDENCE_CODE_QUALITY 表示代码质量证据。
	EVIDENCE_CODE_QUALITY EVIDENCE_KIND = "code_quality"
	// EVIDENCE_SAST 表示 SAST 证据。
	EVIDENCE_SAST EVIDENCE_KIND = "sast"
	// EVIDENCE_SCA 表示 SCA 依赖漏洞证据。
	EVIDENCE_SCA EVIDENCE_KIND = "sca"
	// EVIDENCE_IMAGE_SCAN 表示镜像扫描证据。
	EVIDENCE_IMAGE_SCAN EVIDENCE_KIND = "image_scan"
	// EVIDENCE_SBOM 表示 SBOM 证据。
	EVIDENCE_SBOM EVIDENCE_KIND = "sbom"
	// EVIDENCE_SIGNATURE 表示签名/验签证据。
	EVIDENCE_SIGNATURE EVIDENCE_KIND = "signature"
	// EVIDENCE_PROVENANCE 表示构建来源证明证据。
	EVIDENCE_PROVENANCE EVIDENCE_KIND = "provenance"
	// EVIDENCE_IAC_PLAN 表示 IaC plan 扫描证据。
	EVIDENCE_IAC_PLAN EVIDENCE_KIND = "iac_plan"
	// EVIDENCE_PLUGIN 表示通用插件证据。
	EVIDENCE_PLUGIN EVIDENCE_KIND = "plugin"
	// EVIDENCE_MISC 表示其它兜底证据。
	EVIDENCE_MISC EVIDENCE_KIND = "misc"
)

// EVIDENCE_STATUS 工具执行/上报态（非门禁结论、非业务校验结论）。
// 例：signature 校验未通过仍可为 succeeded（已上报 verified=false）；门禁看 metrics / require_verified。
type EVIDENCE_STATUS string

const (
	// EVIDENCE_STATUS_SUCCEEDED 表示工具已成功上报/执行。
	EVIDENCE_STATUS_SUCCEEDED EVIDENCE_STATUS = "succeeded"
	// EVIDENCE_STATUS_FAILED 表示工具执行失败。
	EVIDENCE_STATUS_FAILED EVIDENCE_STATUS = "failed"
	// EVIDENCE_STATUS_ERROR 表示执行发生错误。
	EVIDENCE_STATUS_ERROR EVIDENCE_STATUS = "error"
	// EVIDENCE_STATUS_SKIPPED 表示执行被跳过。
	EVIDENCE_STATUS_SKIPPED EVIDENCE_STATUS = "skipped"
)

// CoreEvidenceKinds 门禁默认六项（不含供应链/长尾）。
func CoreEvidenceKinds() []EVIDENCE_KIND {
	return []EVIDENCE_KIND{
		EVIDENCE_UNIT_TEST, EVIDENCE_COVERAGE, EVIDENCE_CODE_QUALITY,
		EVIDENCE_SAST, EVIDENCE_SCA, EVIDENCE_IMAGE_SCAN,
	}
}

// ValidEvidenceKind 判断 evidence kind 是否合法。
func ValidEvidenceKind(k string) bool {
	switch EVIDENCE_KIND(k) {
	case EVIDENCE_UNIT_TEST, EVIDENCE_COVERAGE, EVIDENCE_CODE_QUALITY,
		EVIDENCE_SAST, EVIDENCE_SCA, EVIDENCE_IMAGE_SCAN,
		EVIDENCE_SBOM, EVIDENCE_SIGNATURE, EVIDENCE_PROVENANCE, EVIDENCE_IAC_PLAN, EVIDENCE_PLUGIN, EVIDENCE_MISC:
		return true
	default:
		return false
	}
}

// ValidEvidenceStatus 判断 evidence 状态是否合法。
func ValidEvidenceStatus(s string) bool {
	switch EVIDENCE_STATUS(s) {
	case EVIDENCE_STATUS_SUCCEEDED, EVIDENCE_STATUS_FAILED,
		EVIDENCE_STATUS_ERROR, EVIDENCE_STATUS_SKIPPED:
		return true
	default:
		return false
	}
}

// EvidenceKindOptions 返回 evidence kind 的字典选项。
func EvidenceKindOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(EVIDENCE_UNIT_TEST), "单元测试"),
		catalog.Opt(string(EVIDENCE_COVERAGE), "覆盖率"),
		catalog.Opt(string(EVIDENCE_CODE_QUALITY), "代码质量"),
		catalog.Opt(string(EVIDENCE_SAST), "SAST"),
		catalog.Opt(string(EVIDENCE_SCA), "SCA 依赖漏洞"),
		catalog.Opt(string(EVIDENCE_IMAGE_SCAN), "镜像扫描"),
		catalog.Opt(string(EVIDENCE_SBOM), "SBOM", catalog.Desc("供应链物料清单")),
		catalog.Opt(string(EVIDENCE_SIGNATURE), "签名校验", catalog.Desc("如 cosign verified")),
		catalog.Opt(string(EVIDENCE_PROVENANCE), "构建来源", catalog.Desc("SLSA / in-toto provenance；需显式启用门禁规则")),
		catalog.Opt(string(EVIDENCE_IAC_PLAN), "IaC Plan 扫描", catalog.Desc("Terraform / OpenTofu plan 扫描；需显式启用门禁规则")),
		catalog.Opt(string(EVIDENCE_PLUGIN), "外部插件证据", catalog.Desc("通用 PluginEvidence：新插件不再新增核心 evidence kind")),
		catalog.Opt(string(EVIDENCE_MISC), "其它证据", catalog.Desc("长尾兜底；列级阈值请升级分型表")),
	}
}

// EvidenceStatusOptions 返回 evidence status 的字典选项。
func EvidenceStatusOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(EVIDENCE_STATUS_SUCCEEDED), "已上报", catalog.Desc("插件已执行并写入证据；不等于门禁通过或校验通过")),
		catalog.Opt(string(EVIDENCE_STATUS_FAILED), "执行失败"),
		catalog.Opt(string(EVIDENCE_STATUS_ERROR), "错误"),
		catalog.Opt(string(EVIDENCE_STATUS_SKIPPED), "跳过"),
	}
}

const (
	// ProfileCriticalityCritical 表示 critical 服务关键级。
	ProfileCriticalityCritical = "critical"
	// ProfileCriticalityHigh 表示 high 服务关键级。
	ProfileCriticalityHigh = "high"
	// ProfileCriticalityMedium 表示 medium 服务关键级。
	ProfileCriticalityMedium = "medium"
	// ProfileCriticalityLow 表示 low 服务关键级。
	ProfileCriticalityLow = "low"
)

// ValidProfileCriticality 判断服务关键级是否合法。
func ValidProfileCriticality(v string) bool {
	switch v {
	case ProfileCriticalityCritical, ProfileCriticalityHigh, ProfileCriticalityMedium, ProfileCriticalityLow:
		return true
	default:
		return false
	}
}
