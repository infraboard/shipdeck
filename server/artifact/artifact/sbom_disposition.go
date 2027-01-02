package artifact

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// MaxSBOMDispositionDuration 是人工安全评估允许的最长有效期（90 天）。
const MaxSBOMDispositionDuration = 90 * 24 * time.Hour

// SBOMDispositionDecision 是 finding 人工安全评估的处置枚举。
type SBOMDispositionDecision string

const (
	// SBOM_DISPOSITION_WARN：评估后保留告警，但不按 block 级风险处理。
	SBOM_DISPOSITION_WARN SBOMDispositionDecision = "warn"
	// SBOM_DISPOSITION_NOT_AFFECTED：评估后确认该 finding 对当前制品无影响。
	SBOM_DISPOSITION_NOT_AFFECTED SBOMDispositionDecision = "not_affected"
)

const (
	// SBOM_DISPOSITION_APPROVAL_PENDING 表示人工安全评估待审批。
	SBOM_DISPOSITION_APPROVAL_PENDING = "pending"
	// SBOM_DISPOSITION_APPROVAL_APPROVED 表示人工安全评估已审批通过。
	SBOM_DISPOSITION_APPROVAL_APPROVED = "approved"
)

const (
	// SBOM_DISPOSITION_STATUS_PENDING 表示人工安全评估待审批。
	SBOM_DISPOSITION_STATUS_PENDING = "pending"
	// SBOM_DISPOSITION_STATUS_ACTIVE 表示人工安全评估生效。
	SBOM_DISPOSITION_STATUS_ACTIVE = "active"
	// SBOM_DISPOSITION_STATUS_EXPIRED 表示人工安全评估已到期。
	SBOM_DISPOSITION_STATUS_EXPIRED = "expired"
	// SBOM_DISPOSITION_STATUS_REVOKED 表示人工安全评估已撤销。
	SBOM_DISPOSITION_STATUS_REVOKED = "revoked"
)

// ArtifactSBOMFindingDisposition 是安全团队对「具体 artifact × component × finding」的人工安全评估标签。
// 它不是 bypass：原始检测事实仍保留，只是把 active 评估标签纳入 effective_verdict。
// 不挂到全局 component 上：同一组件在不同制品/环境的风险上下文不同，全局人工标签会影响所有使用者。
type ArtifactSBOMFindingDisposition struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index;not null"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id" gorm:"column:artifact_id;type:varchar(64);index;not null"`
	// ArtifactDigest：所属 artifact 的 digest。
	ArtifactDigest string `json:"artifact_digest,omitempty" gorm:"column:artifact_digest;type:varchar(256)"`
	// ComponentName：组件名称。
	ComponentName string `json:"component_name" gorm:"column:component_name;type:varchar(512);not null"`
	// ComponentVersion：组件版本。
	ComponentVersion string `json:"component_version,omitempty" gorm:"column:component_version;type:varchar(255)"`
	// ComponentPurl：组件 purl。
	ComponentPurl string `json:"component_purl,omitempty" gorm:"column:component_purl;type:varchar(1024)"`
	// FindingFingerprint：finding 指纹。
	FindingFingerprint string `json:"finding_fingerprint" gorm:"column:finding_fingerprint;type:varchar(128);index;not null"`
	// VulnerabilityId：漏洞编号。
	VulnerabilityId string `json:"vulnerability_id,omitempty" gorm:"column:vulnerability_id;type:varchar(128)"`
	// Severity：严重级。
	Severity string `json:"severity,omitempty" gorm:"column:severity;type:varchar(32)"`
	// Decision：人工安全评估 decision（warn|not_affected）。
	Decision SBOMDispositionDecision `json:"decision" gorm:"column:decision;type:varchar(32);not null"`
	// Owner：负责人。
	Owner string `json:"owner" gorm:"column:owner;type:varchar(100);not null"`
	// Reason：原因。
	Reason string `json:"reason" gorm:"column:reason;type:varchar(1000);not null"`
	// Ticket：工单或审批链接。
	Ticket string `json:"ticket,omitempty" gorm:"column:ticket;type:varchar(255)"`
	// ExpiresAt：到期时间。
	ExpiresAt time.Time `json:"expires_at" gorm:"column:expires_at;not null;index"`
	// ApprovalStatus：审批状态（pending|approved 等）。
	ApprovalStatus string `json:"approval_status" gorm:"column:approval_status;type:varchar(16);not null;default:'pending'"`
	// CreatedBy：创建人。
	CreatedBy string `json:"created_by" gorm:"column:created_by;type:varchar(60)"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"created_at" gorm:"column:create_at"`
	// ApprovedBy：审批人。
	ApprovedBy string `json:"approved_by,omitempty" gorm:"column:approved_by;type:varchar(60)"`
	// ApprovedAt：审批时间。
	ApprovedAt *time.Time `json:"approved_at,omitempty" gorm:"column:approved_at"`
	// RevokedBy：撤销人。
	RevokedBy string `json:"revoked_by,omitempty" gorm:"column:revoked_by;type:varchar(60)"`
	// RevokedAt：撤销时间。
	RevokedAt *time.Time `json:"revoked_at,omitempty" gorm:"column:revoked_at"`
	// Status：状态。
	Status string `json:"status" gorm:"-"`
}

// TableName 返回 n 的数据库表名。
func (d *ArtifactSBOMFindingDisposition) TableName() string {
	return "mflow_artifact_sbom_finding_dispositions"
}

// FillStatus 根据时间与审批/撤销字段填充 n 的读取状态。
func (d *ArtifactSBOMFindingDisposition) FillStatus(now time.Time) {
	switch {
	case d.RevokedAt != nil:
		d.Status = SBOM_DISPOSITION_STATUS_REVOKED
	case !d.ExpiresAt.After(now):
		d.Status = SBOM_DISPOSITION_STATUS_EXPIRED
	case d.ApprovalStatus == SBOM_DISPOSITION_APPROVAL_PENDING:
		d.Status = SBOM_DISPOSITION_STATUS_PENDING
	default:
		d.Status = SBOM_DISPOSITION_STATUS_ACTIVE
	}
}

// IsActive 判断 n 在给定时间是否仍生效。
func (d *ArtifactSBOMFindingDisposition) IsActive(now time.Time) bool {
	return d != nil && d.RevokedAt == nil && d.ExpiresAt.After(now) &&
		d.ApprovalStatus == SBOM_DISPOSITION_APPROVAL_APPROVED
}

// CreateSBOMDispositionRequest 是创建 SBOM finding 人工安全评估的请求。
type CreateSBOMDispositionRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"-"`
	// FindingFingerprint：finding 指纹。
	FindingFingerprint string `json:"finding_fingerprint"`
	// Decision：人工安全评估 decision（warn|not_affected）。
	Decision SBOMDispositionDecision `json:"decision"`
	// Owner：负责人。
	Owner string `json:"owner"`
	// Reason：原因。
	Reason string `json:"reason"`
	// Ticket：工单或审批链接。
	Ticket string `json:"ticket,omitempty"`
	// ExpiresAt：到期时间。
	ExpiresAt time.Time `json:"expires_at"`
	// CreatedBy：创建人。
	CreatedBy string `json:"-"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CreateSBOMDispositionRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.FindingFingerprint = strings.TrimSpace(r.FindingFingerprint)
	r.Decision = SBOMDispositionDecision(strings.ToLower(strings.TrimSpace(string(r.Decision))))
	r.Owner = strings.TrimSpace(r.Owner)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Ticket = strings.TrimSpace(r.Ticket)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CreateSBOMDispositionRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" || r.ArtifactId == "" {
		return exception.NewBadRequest("namespace and artifact_id are required")
	}
	if r.FindingFingerprint == "" {
		return exception.NewBadRequest("finding_fingerprint is required")
	}
	if len(r.FindingFingerprint) > 128 {
		return exception.NewBadRequest("finding_fingerprint max 128")
	}
	if r.Decision != SBOM_DISPOSITION_WARN && r.Decision != SBOM_DISPOSITION_NOT_AFFECTED {
		return exception.NewBadRequest("decision must be warn or not_affected")
	}
	if r.Owner == "" || r.Reason == "" {
		return exception.NewBadRequest("owner and reason are required")
	}
	if r.ExpiresAt.IsZero() {
		return exception.NewBadRequest("expires_at is required")
	}
	now := time.Now()
	if !r.ExpiresAt.After(now) {
		return exception.NewBadRequest("expires_at must be in the future")
	}
	if r.ExpiresAt.After(now.Add(MaxSBOMDispositionDuration)) {
		return exception.NewBadRequest("expires_at cannot exceed 90 days")
	}
	if r.CreatedBy == "" {
		return exception.NewBadRequest("created_by is required")
	}
	return nil
}

// QuerySBOMDispositionsRequest 是 SBOM finding 人工安全评估查询条件。
type QuerySBOMDispositionsRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"-"`
	// ActiveOnly：是否只返回仍生效的记录。
	ActiveOnly bool `json:"active_only" form:"active_only"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QuerySBOMDispositionsRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QuerySBOMDispositionsRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" || r.ArtifactId == "" {
		return exception.NewBadRequest("namespace and artifact_id are required")
	}
	return nil
}

// ApproveSBOMDispositionRequest 是审批人工安全评估的请求。
type ApproveSBOMDispositionRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"-"`
	// Id：资源 Id。
	Id string `json:"id"`
	// ApprovedBy：审批人。
	ApprovedBy string `json:"-"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *ApproveSBOMDispositionRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Id = strings.TrimSpace(r.Id)
	r.ApprovedBy = strings.TrimSpace(r.ApprovedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *ApproveSBOMDispositionRequest) Validate() error {
	if r == nil || r.Namespace == "" || r.ArtifactId == "" || r.Id == "" || r.ApprovedBy == "" {
		return exception.NewBadRequest("namespace, artifact_id, id and approved_by are required")
	}
	return nil
}

// RevokeSBOMDispositionRequest 是撤销人工安全评估的请求。
type RevokeSBOMDispositionRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"-"`
	// Id：资源 Id。
	Id string `json:"id"`
	// RevokedBy：撤销人。
	RevokedBy string `json:"-"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *RevokeSBOMDispositionRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Id = strings.TrimSpace(r.Id)
	r.RevokedBy = strings.TrimSpace(r.RevokedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *RevokeSBOMDispositionRequest) Validate() error {
	if r == nil || r.Namespace == "" || r.ArtifactId == "" || r.Id == "" || r.RevokedBy == "" {
		return exception.NewBadRequest("namespace, artifact_id, id and revoked_by are required")
	}
	return nil
}

// ArtifactSBOMFindingDispositionSet 是人工安全评估查询结果集合。
type ArtifactSBOMFindingDispositionSet struct {
	// Items：列表项。
	Items []*ArtifactSBOMFindingDisposition `json:"items"`
}
