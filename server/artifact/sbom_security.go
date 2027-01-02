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
	SBOM_COMPONENT_VERDICT_VULNERABLE       = "vulnerable"
	SBOM_COMPONENT_VERDICT_ATTENTION        = "attention"
	SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING = "no_known_finding"
	SBOM_COMPONENT_VERDICT_UNASSESSED       = "unassessed"
)

const (
	SBOM_VIEW_CONCLUSION_NO_COMPONENTS      = "no_components"
	SBOM_VIEW_CONCLUSION_UNASSESSED         = "unassessed"
	SBOM_VIEW_CONCLUSION_VULNERABLE         = "vulnerable"
	SBOM_VIEW_CONCLUSION_ATTENTION          = "attention"
	SBOM_VIEW_CONCLUSION_PARTIALLY_ASSESSED = "partially_assessed"
	SBOM_VIEW_CONCLUSION_NO_KNOWN_FINDING   = "no_known_finding"
	SBOM_COMPONENT_VERDICT_WARN             = "warn"
	SBOM_COMPONENT_VERDICT_NOT_AFFECTED     = "not_affected"
)

type QueryArtifactSBOMSecurityRequest struct {
	ArtifactId string `json:"-" validate:"required" description:"制品 Id"`
	Namespace  string `json:"-" description:"所属空间 code，由当前会话决定"`
}

func (r *QueryArtifactSBOMSecurityRequest) Normalize() {
	if r == nil {
		return
	}
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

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
	Disposition      *ArtifactSBOMFindingDisposition `json:"disposition,omitempty"`
	EffectiveVerdict string                          `json:"effective_verdict,omitempty" description:"处置后的 finding 结论"`
}

// ArtifactSBOMComponentSecurity 是组件索引 + 当前 finding snapshot 推导出的安全结论。
type ArtifactSBOMComponentSecurity struct {
	SBOMComponent
	Verdict          string                    `json:"verdict" description:"原始 finding verdict：vulnerable|attention|no_known_finding|unassessed"`
	EffectiveVerdict string                    `json:"effective_verdict" description:"应用 active disposition 后的 verdict；可能有 warn / not_affected"`
	HighestSeverity  string                    `json:"highest_severity,omitempty" description:"最高 finding 严重级（如 CRITICAL）"`
	Findings         []ArtifactSBOMFindingView `json:"findings,omitempty" description:"与该组件 name+installed_version 匹配的当前 finding"`
}

type SBOMSecuritySummary struct {
	Total          int `json:"total"`
	Vulnerable     int `json:"vulnerable"`
	Attention      int `json:"attention"`
	NoKnownFinding int `json:"no_known_finding"`
	Unassessed     int `json:"unassessed"`
}

type SBOMFindingSnapshotRef struct {
	EvidenceId string        `json:"evidence_id"`
	Kind       EVIDENCE_KIND `json:"kind"`
	Tool       string        `json:"tool,omitempty"`
	RecordedAt time.Time     `json:"recorded_at"`
}

// ArtifactSBOMSecurityView 是制品详情 SBOM 安全 tab 的响应。
type ArtifactSBOMSecurityView struct {
	ArtifactId       string                           `json:"artifact_id"`
	Digest           string                           `json:"digest,omitempty"`
	SBOMEvidenceId   string                           `json:"sbom_evidence_id,omitempty"`
	Format           string                           `json:"format,omitempty"`
	SBOMSha256       string                           `json:"sbom_sha256,omitempty"`
	ComponentsSha256 string                           `json:"components_sha256,omitempty"`
	ComponentCount   int                              `json:"component_count"`
	Conclusion       string                           `json:"conclusion"`
	Summary          SBOMSecuritySummary              `json:"summary"`
	Components       []*ArtifactSBOMComponentSecurity `json:"components"`
	FindingSnapshots []*SBOMFindingSnapshotRef        `json:"finding_snapshots,omitempty"`
	Warnings         []string                         `json:"warnings,omitempty"`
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
