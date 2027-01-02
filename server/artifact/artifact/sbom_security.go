package artifact

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// SBOM 组件安全结论。no_known_finding 只表示「当前已索引的最新 SCA/image_scan snapshot 没匹配到」，
// 不是「绝对安全」；unassessed 表示没有可用 finding snapshot，安全结论未知。
const (
	// SBOM_COMPONENT_VERDICT_VULNERABLE 表示存在未被评估消除的漏洞风险。
	SBOM_COMPONENT_VERDICT_VULNERABLE = "vulnerable"
	// SBOM_COMPONENT_VERDICT_ATTENTION 表示需要关注但不按冲突处理的风险。
	SBOM_COMPONENT_VERDICT_ATTENTION = "attention"
	// SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING 表示当前没有匹配到已知 finding。
	SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING = "no_known_finding"
	// SBOM_COMPONENT_VERDICT_UNASSESSED 表示缺少可用 finding snapshot，尚未评估。
	SBOM_COMPONENT_VERDICT_UNASSESSED = "unassessed"
)

const (
	// SBOM_VIEW_CONCLUSION_NO_COMPONENTS 表示没有 SBOM 组件可评估。
	SBOM_VIEW_CONCLUSION_NO_COMPONENTS = "no_components"
	// SBOM_VIEW_CONCLUSION_UNASSESSED 表示还未完成评估。
	SBOM_VIEW_CONCLUSION_UNASSESSED = "unassessed"
	// SBOM_VIEW_CONCLUSION_VULNERABLE 表示存在未被评估消除的漏洞风险。
	SBOM_VIEW_CONCLUSION_VULNERABLE = "vulnerable"
	// SBOM_VIEW_CONCLUSION_ATTENTION 表示存在需要关注但非阻断的评估结果。
	SBOM_VIEW_CONCLUSION_ATTENTION = "attention"
	// SBOM_VIEW_CONCLUSION_PARTIALLY_ASSESSED 表示仅部分 finding 有人工评估。
	SBOM_VIEW_CONCLUSION_PARTIALLY_ASSESSED = "partially_assessed"
	// SBOM_VIEW_CONCLUSION_NO_KNOWN_FINDING 表示没有已知 finding。
	SBOM_VIEW_CONCLUSION_NO_KNOWN_FINDING = "no_known_finding"
	// SBOM_COMPONENT_VERDICT_WARN 表示组件存在告警但不按阻断处理。
	SBOM_COMPONENT_VERDICT_WARN = "warn"
	// SBOM_COMPONENT_VERDICT_NOT_AFFECTED 表示经评估组件不受影响。
	SBOM_COMPONENT_VERDICT_NOT_AFFECTED = "not_affected"
)

// QueryArtifactSBOMSecurityRequest 是 SBOM 组件安全视图查询请求。
type QueryArtifactSBOMSecurityRequest struct {
	// ArtifactId：制品 Id。
	ArtifactId string `json:"-" validate:"required" description:"制品 Id"`
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QueryArtifactSBOMSecurityRequest) Normalize() {
	if r == nil {
		return
	}
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QueryArtifactSBOMSecurityRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.ArtifactId == "" {
		return exception.NewBadRequest("artifact_id is required")
	}
	return nil
}

// ArtifactSBOMFindingView 是带 disposition 的 finding 视图。
// Finding 内嵌后原有 severity/cve_ids/rule_id 等 JSON 字段保持扁平；disposition 仅绑定该 finding 和当前 artifact。
type ArtifactSBOMFindingView struct {
	Finding
	// Disposition：生效中的人工安全评估。
	Disposition *ArtifactSBOMFindingDisposition `json:"disposition,omitempty"`
	// EffectiveVerdict：处置后的 finding 结论。
	EffectiveVerdict string `json:"effective_verdict,omitempty" description:"处置后的 finding 结论"`
}

// ArtifactSBOMComponentSecurity 是组件索引 + 当前 finding snapshot 推导出的安全结论。
type ArtifactSBOMComponentSecurity struct {
	SBOMComponent
	// Verdict：原始 finding verdict：vulnerable|attention|no_known_finding|unassessed。
	Verdict string `json:"verdict" description:"原始 finding verdict：vulnerable|attention|no_known_finding|unassessed"`
	// EffectiveVerdict：应用 active disposition 后的 verdict；可能有 warn / not_affected。
	EffectiveVerdict string `json:"effective_verdict" description:"应用 active disposition 后的 verdict；可能有 warn / not_affected"`
	// HighestSeverity：最高 finding 严重级（如 CRITICAL）。
	HighestSeverity string `json:"highest_severity,omitempty" description:"最高 finding 严重级（如 CRITICAL）"`
	// Findings：与该组件 name+installed_version 匹配的当前 finding。
	Findings []ArtifactSBOMFindingView `json:"findings,omitempty" description:"与该组件 name+installed_version 匹配的当前 finding"`
}

// SBOMSecuritySummary 是 SBOM 安全视图的组件计数摘要。
type SBOMSecuritySummary struct {
	// Total：总数。
	Total int `json:"total"`
	// Vulnerable：存在风险漏洞的组件数。
	Vulnerable int `json:"vulnerable"`
	// Attention：需关注（非阻断）的组件数。
	Attention int `json:"attention"`
	// NoKnownFinding：无可匹配已知 finding 的组件数。
	NoKnownFinding int `json:"no_known_finding"`
	// Unassessed：缺少可控 finding snapshot 的组件数。
	Unassessed int `json:"unassessed"`
}

// SBOMFindingSnapshotRef 是 SBOM 安全视图中引用的 finding snapshot 元数据。
type SBOMFindingSnapshotRef struct {
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `json:"evidence_id"`
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"kind"`
	// Tool：采集工具。
	Tool string `json:"tool,omitempty"`
	// RecordedAt：证据记录时间。
	RecordedAt time.Time `json:"recorded_at"`
}

// ArtifactSBOMSecurityView 是制品详情 SBOM 安全 tab 的响应。
type ArtifactSBOMSecurityView struct {
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty"`
	// SBOMEvidenceId：SBOM 证据 Id。
	SBOMEvidenceId string `json:"sbom_evidence_id,omitempty"`
	// Format：格式（如 spdx|cyclonedx）。
	Format string `json:"format,omitempty"`
	// SBOMSha256：SBOM 原报告摘要。
	SBOMSha256 string `json:"sbom_sha256,omitempty"`
	// ComponentsSha256：规范化组件集合的摘要。
	ComponentsSha256 string `json:"components_sha256,omitempty"`
	// ComponentCount：组件数。
	ComponentCount int `json:"component_count"`
	// Conclusion：组合安全结论。
	Conclusion string `json:"conclusion"`
	// Summary：摘要。
	Summary SBOMSecuritySummary `json:"summary"`
	// Components：组件列表。
	Components []*ArtifactSBOMComponentSecurity `json:"components"`
	// FindingSnapshots：引用的 finding snapshot 元数据列表。
	FindingSnapshots []*SBOMFindingSnapshotRef `json:"finding_snapshots,omitempty"`
	// Warnings：告警列表。
	Warnings []string `json:"warnings,omitempty"`
}

// FindingMatchesSBOMComponent 按 package/module 名称 + installed_version 匹配 finding。
// 仅做当前已索引数据的启发式匹配；命名规范差异可能漏配，因此结论不能替代完整漏洞分析。
func FindingMatchesSBOMComponent(f Finding, c SBOMComponent) bool {
	if strings.TrimSpace(f.InstalledVersion) == "" {
		return false
	}
	if !sameSBOMVersion(f.InstalledVersion, c.Version) {
		return false
	}
	name := strings.ToLower(strings.TrimSpace(c.Name))
	if name == "" {
		return false
	}
	for _, candidate := range []string{f.Package, f.Module} {
		n := strings.ToLower(strings.TrimSpace(candidate))
		if n == "" {
			continue
		}
		if n == name || strings.HasSuffix(n, "/"+name) {
			return true
		}
	}
	return false
}

func sameSBOMVersion(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == b {
		return true
	}
	return strings.TrimPrefix(a, "v") == strings.TrimPrefix(b, "v")
}

// SBOMVerdictForFindings 按最高严重级分类；no_known_finding 需 caller 确认存在 snapshot。
func SBOMVerdictForFindings(findings []Finding) (verdict, highest string) {
	if len(findings) == 0 {
		return SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING, ""
	}
	rank := 0
	for _, f := range findings {
		r := sbomSeverityRank(f.Severity)
		if r > rank {
			rank = r
			highest = strings.ToUpper(strings.TrimSpace(f.Severity))
		}
	}
	if rank >= 3 { // CRITICAL / HIGH
		return SBOM_COMPONENT_VERDICT_VULNERABLE, highest
	}
	if highest == "" {
		highest = "UNKNOWN"
	}
	return SBOM_COMPONENT_VERDICT_ATTENTION, highest
}

func sbomSeverityRank(severity string) int {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL":
		return 4
	case "HIGH":
		return 3
	case "MEDIUM":
		return 2
	case "LOW":
		return 1
	default:
		return 0
	}
}

// SBOMComponentsSHA256 对当前组件集合做确定性 JSON 摘要（不含 verdict/findings）。
func SBOMComponentsSHA256(components []SBOMComponent) string {
	if len(components) == 0 {
		return ""
	}
	copied := make([]SBOMComponent, len(components))
	for i, c := range components {
		copied[i] = c
		hashes := append([]string(nil), c.Hashes...)
		sort.Strings(hashes)
		copied[i].Hashes = hashes
	}
	sort.Slice(copied, func(i, j int) bool {
		a, b := copied[i], copied[j]
		return strings.Join([]string{a.Name, a.Version, a.Type, a.Purl, a.Supplier, strings.Join(a.Hashes, ",")}, "\x00") <
			strings.Join([]string{b.Name, b.Version, b.Type, b.Purl, b.Supplier, strings.Join(b.Hashes, ",")}, "\x00")
	})
	body, err := json.Marshal(copied)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(body)
	return "sha256:" + hex.EncodeToString(sum[:])
}
