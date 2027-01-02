package artifact

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// CheckIACApplyRequest 是 apply Job 在真正执行 Terraform/OpenTofu apply 之前调用的预检入参。
// PlanDigest 必须等于本次 plan 文件的 sha256（由 iac_plan_normalizer Job 提交的 plugin metrics）。
type CheckIACApplyRequest struct {
	// ArtifactId：制品 Id。
	ArtifactId string `json:"artifact_id" validate:"required" description:"制品 Id"`
	// PlanDigest：本次 plan 文件的摘要，如 sha256:...
	PlanDigest string `json:"plan_digest" validate:"required" description:"本次 plan 文件的摘要，如 sha256:..."`
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CheckIACApplyRequest) Normalize() {
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.PlanDigest = strings.TrimSpace(r.PlanDigest)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CheckIACApplyRequest) Validate() error {
	if r == nil || r.ArtifactId == "" {
		return exception.NewBadRequest("artifact_id is required")
	}
	if r.PlanDigest == "" {
		return exception.NewBadRequest("plan_digest is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

// CheckIACApplyResponse 为 apply 前置预检结果；allowed=false 时不应执行 apply。
type CheckIACApplyResponse struct {
	// Allowed：是否允许执行。
	Allowed bool `json:"allowed"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id"`
	// PlanDigest：IaC plan 文件的摘要。
	PlanDigest string `json:"plan_digest"`
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `json:"evidence_id,omitempty"`
	// Reason：原因。
	Reason string `json:"reason,omitempty"`
	// QualityEval：质量门禁评估结果。
	QualityEval *ArtifactQualityEval `json:"quality_eval,omitempty"`
}
