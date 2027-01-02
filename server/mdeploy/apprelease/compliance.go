package apprelease

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

const ComplianceEvidenceSchemaVersion = "v1"

// ExportComplianceEvidenceRequest 按一次发版导出只读证据包。
type ExportComplianceEvidenceRequest struct {
	ApplicationReleaseId string `json:"application_release_id"`
	Namespace            string `json:"-"`
}

func (r *ExportComplianceEvidenceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

// ComplianceArtifactEvidence 是发版绑定制品的证据摘要。
type ComplianceArtifactEvidence struct {
	ArtifactId    string                      `json:"artifact_id"`
	ServiceId     string                      `json:"service_id,omitempty"`
	EnvironmentId string                      `json:"environment_id,omitempty"`
	Digest        string                      `json:"digest,omitempty"`
	Name          string                      `json:"name,omitempty"`
	Repository    string                      `json:"repository,omitempty"`
	Tag           string                      `json:"tag,omitempty"`
	Evidence      []*artifact.EvidenceSummary `json:"evidence,omitempty"`
}

// ComplianceEvidencePackage 是一个发版单时点的合规证据只读聚合。
//
// 不新增事实源：Release 本身含阶段 gate_snapshot、quality_eval、验证轨与执行面；
// Approvals 来自审批单；Artifacts 来自已绑定制品的最新证据摘要。
type ComplianceEvidencePackage struct {
	SchemaVersion string                       `json:"schema_version"`
	GeneratedAt   time.Time                    `json:"generated_at"`
	Namespace     string                       `json:"namespace"`
	ReleaseId     string                       `json:"release_id"`
	Release       *ApplicationReleaseDetail    `json:"release"`
	Approvals     []*ApprovalTicket            `json:"approvals,omitempty"`
	Artifacts     []ComplianceArtifactEvidence `json:"artifacts,omitempty"`
	Warnings      []string                     `json:"warnings,omitempty"`
}
