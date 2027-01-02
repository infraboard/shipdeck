package artifact

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// QueryArtifactsByVulnerabilityRequest 按 CVE / OSV / GHSA 等漏洞标识查询已建立 finding snapshot 的 artifact。
// 只读查询；不懒生成 snapshot，也不扫描报告。
type QueryArtifactsByVulnerabilityRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// VulnerabilityId：漏洞编号。
	VulnerabilityId string `json:"vulnerability_id"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QueryArtifactsByVulnerabilityRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.VulnerabilityId = strings.TrimSpace(r.VulnerabilityId)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QueryArtifactsByVulnerabilityRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.VulnerabilityId == "" {
		return exception.NewBadRequest("vulnerability_id is required")
	}
	if len(r.VulnerabilityId) > 128 {
		return exception.NewBadRequest("vulnerability_id max 128")
	}
	return nil
}

// ArtifactVulnerabilityMatch 是 finding snapshot 命中的 artifact；exposure 查询按 Digest 再聚合。
type ArtifactVulnerabilityMatch struct {
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id,omitempty"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id,omitempty"`
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `json:"evidence_id,omitempty"`
	// EvidenceKind：证据类型。
	EvidenceKind EVIDENCE_KIND `json:"evidence_kind,omitempty"`
	// Tool：采集工具。
	Tool string `json:"tool,omitempty"`
}

// ArtifactVulnerabilityMatchSet 是漏洞反查命中制品的结果集合。
type ArtifactVulnerabilityMatchSet struct {
	// Total：总数。
	Total int `json:"total"`
	// Items：列表项。
	Items []*ArtifactVulnerabilityMatch `json:"items"`
}

// FindingMatchesVulnerability 匹配 Finding.CveIds 或 RuleId（image_scan 通常把 CVE 放在 RuleId），大小写不敏感。
func FindingMatchesVulnerability(f Finding, vulnerabilityID string) bool {
	vulnerabilityID = strings.TrimSpace(vulnerabilityID)
	if vulnerabilityID == "" {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(f.RuleId), vulnerabilityID) {
		return true
	}
	for _, id := range f.CveIds {
		if strings.EqualFold(strings.TrimSpace(id), vulnerabilityID) {
			return true
		}
	}
	return false
}
