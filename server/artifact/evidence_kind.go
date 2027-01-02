package artifact

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// EVIDENCE_KIND 制品关联证据类型。
type EVIDENCE_KIND string

func (k EVIDENCE_KIND) String() string { return string(k) }

const (
	EVIDENCE_UNIT_TEST    EVIDENCE_KIND = "unit_test"
	EVIDENCE_COVERAGE     EVIDENCE_KIND = "coverage"
	EVIDENCE_CODE_QUALITY EVIDENCE_KIND = "code_quality"
	EVIDENCE_SAST         EVIDENCE_KIND = "sast"
	EVIDENCE_SCA          EVIDENCE_KIND = "sca"
	EVIDENCE_IMAGE_SCAN   EVIDENCE_KIND = "image_scan"
	EVIDENCE_SBOM         EVIDENCE_KIND = "sbom"
	EVIDENCE_SIGNATURE    EVIDENCE_KIND = "signature"
	EVIDENCE_PROVENANCE   EVIDENCE_KIND = "provenance"
	EVIDENCE_IAC_PLAN     EVIDENCE_KIND = "iac_plan"
	EVIDENCE_PLUGIN       EVIDENCE_KIND = "plugin"
	EVIDENCE_MISC         EVIDENCE_KIND = "misc"
)

// EVIDENCE_STATUS 工具执行/上报态（非门禁结论、非业务校验结论）。
// 例：signature 校验未通过仍可为 succeeded（已上报 verified=false）；门禁看 metrics / require_verified。
type EVIDENCE_STATUS string

const (
	EVIDENCE_STATUS_SUCCEEDED EVIDENCE_STATUS = "succeeded"
	EVIDENCE_STATUS_FAILED    EVIDENCE_STATUS = "failed"
	EVIDENCE_STATUS_ERROR     EVIDENCE_STATUS = "error"
	EVIDENCE_STATUS_SKIPPED   EVIDENCE_STATUS = "skipped"
)

// CoreEvidenceKinds 门禁默认六项（不含供应链/长尾）。
func CoreEvidenceKinds() []EVIDENCE_KIND {
	return []EVIDENCE_KIND{
		EVIDENCE_UNIT_TEST, EVIDENCE_COVERAGE, EVIDENCE_CODE_QUALITY,
		EVIDENCE_SAST, EVIDENCE_SCA, EVIDENCE_IMAGE_SCAN,
	}
}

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

func ValidEvidenceStatus(s string) bool {
	switch EVIDENCE_STATUS(s) {
	case EVIDENCE_STATUS_SUCCEEDED, EVIDENCE_STATUS_FAILED,
		EVIDENCE_STATUS_ERROR, EVIDENCE_STATUS_SKIPPED:
		return true
	default:
		return false
	}
}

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

func EvidenceStatusOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(EVIDENCE_STATUS_SUCCEEDED), "已上报", catalog.Desc("插件已执行并写入证据；不等于门禁通过或校验通过")),
		catalog.Opt(string(EVIDENCE_STATUS_FAILED), "执行失败"),
		catalog.Opt(string(EVIDENCE_STATUS_ERROR), "错误"),
		catalog.Opt(string(EVIDENCE_STATUS_SKIPPED), "跳过"),
	}
}

// Re-export application criticality values for profile unique key (avoid import cycle via string).
const (
	ProfileCriticalityCritical = "critical"
	ProfileCriticalityHigh     = "high"
	ProfileCriticalityMedium   = "medium"
	ProfileCriticalityLow      = "low"
)

func ValidProfileCriticality(v string) bool {
	switch v {
	case ProfileCriticalityCritical, ProfileCriticalityHigh, ProfileCriticalityMedium, ProfileCriticalityLow:
		return true
	default:
		return false
	}
}
