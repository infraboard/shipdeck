package artifact

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// QueryArtifactsByVulnerabilityRequest 按 CVE / OSV / GHSA 等漏洞标识查询已建立 finding snapshot 的 artifact。
// 只读查询；不懒生成 snapshot，也不扫描报告。
type QueryArtifactsByVulnerabilityRequest struct {
	Namespace       string `json:"-"`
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
	ArtifactId    string        `json:"artifact_id"`
	Digest        string        `json:"digest,omitempty"`
	ServiceId     string        `json:"service_id,omitempty"`
	EnvironmentId string        `json:"environment_id,omitempty"`
	EvidenceId    string        `json:"evidence_id,omitempty"`
	EvidenceKind  EVIDENCE_KIND `json:"evidence_kind,omitempty"`
	Tool          string        `json:"tool,omitempty"`
}

// ArtifactVulnerabilityMatchSet 是漏洞反查命中制品的结果集合。
type ArtifactVulnerabilityMatchSet struct {
	Total int                           `json:"total"`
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
