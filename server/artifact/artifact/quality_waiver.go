package artifact

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
)

// MaxQualityWaiverDuration 是质量 waiver 的最长有效期（90 天）；到期后自动失效，不保留永久豁免。
const MaxQualityWaiverDuration = 90 * 24 * time.Hour

// QualityWaiverStatus 是质量 waiver 读取时计算出的状态。
type QualityWaiverStatus string

const (
	// QUALITY_WAIVER_STATUS_PENDING 表示质量 waiver 待审批。
	QUALITY_WAIVER_STATUS_PENDING QualityWaiverStatus = "pending"
	// QUALITY_WAIVER_STATUS_ACTIVE 表示质量 waiver 生效。
	QUALITY_WAIVER_STATUS_ACTIVE QualityWaiverStatus = "active"
	// QUALITY_WAIVER_STATUS_REVOKED 表示质量 waiver 已撤销。
	QUALITY_WAIVER_STATUS_REVOKED QualityWaiverStatus = "revoked"
	// QUALITY_WAIVER_STATUS_EXPIRED 表示质量 waiver 已到期。
	QUALITY_WAIVER_STATUS_EXPIRED QualityWaiverStatus = "expired"
)

// QualityWaiverApprovalStatus 是例外的独立审批状态；legacy / 空值按已通过兼容。
type QualityWaiverApprovalStatus string

const (
	// QUALITY_WAIVER_APPROVAL_PENDING 表示质量 waiver 待审批。
	QUALITY_WAIVER_APPROVAL_PENDING QualityWaiverApprovalStatus = "pending"
	// QUALITY_WAIVER_APPROVAL_APPROVED 表示质量 waiver 已审批通过。
	QUALITY_WAIVER_APPROVAL_APPROVED QualityWaiverApprovalStatus = "approved"
	// QUALITY_WAIVER_APPROVAL_REJECTED 表示质量 waiver 已驳回。
	QUALITY_WAIVER_APPROVAL_REJECTED QualityWaiverApprovalStatus = "rejected"
)

// ArtifactQualityWaiver 是对某一质量门禁失败项的有时限豁免。
//
// 它只放宽“这一项证据是否满足质量门禁”的判断，不修改证据、不改变门禁阈值，
// 也不能代替发布审批。ArtifactId 为空时作用于整个 服务 × 环境 × 检查项；
// 非空时只作用于该制品。
type ArtifactQualityWaiver struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index;not null" description:"所属空间 code"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" gorm:"column:service_id;type:varchar(64);index;not null" description:"服务 Id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;not null" description:"环境 Id"`
	// Kind：证据类型，如 sast / sca / coverage。
	Kind EVIDENCE_KIND `json:"kind" gorm:"column:kind;type:varchar(32);index;not null" description:"证据类型，如 sast / sca / coverage"`
	// ArtifactId：制品 Id；空表示服务×环境范围。
	ArtifactId string `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id；空表示服务×环境范围"`
	// Owner：豁免负责人。
	Owner string `json:"owner" gorm:"column:owner;type:varchar(100);not null" description:"豁免负责人"`
	// Reason：豁免原因。
	Reason string `json:"reason" gorm:"column:reason;type:varchar(1000);not null" description:"豁免原因"`
	// Ticket：工单 / 审批链接。
	Ticket string `json:"ticket,omitempty" gorm:"column:ticket;type:varchar(255)" description:"工单 / 审批链接"`
	// ExpiresAt：到期时间。
	ExpiresAt time.Time `json:"expires_at" gorm:"column:expires_at;not null;index" description:"到期时间"`
	// CreatedBy：申请人。
	CreatedBy string `json:"created_by" gorm:"column:created_by;type:varchar(60)" description:"申请人"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"created_at" gorm:"column:create_at" description:"创建时间"`
	// ApprovalStatus：pending|approved|rejected；空=兼容旧数据按已通过。
	ApprovalStatus QualityWaiverApprovalStatus `json:"approval_status" gorm:"column:approval_status;type:varchar(16);not null;default:''" description:"pending|approved|rejected；空=兼容旧数据按已通过"`
	// ApprovedBy：审批人（不可与申请人相同）。
	ApprovedBy string `json:"approved_by,omitempty" gorm:"column:approved_by;type:varchar(60)" description:"审批人（不可与申请人相同）"`
	// ApprovedAt：审批时间。
	ApprovedAt *time.Time `json:"approved_at,omitempty" gorm:"column:approved_at" description:"审批时间"`
	// RevokedBy：撤销人。
	RevokedBy string `json:"revoked_by,omitempty" gorm:"column:revoked_by;type:varchar(60)" description:"撤销人"`
	// RevokedAt：撤销时间。
	RevokedAt *time.Time `json:"revoked_at,omitempty" gorm:"column:revoked_at" description:"撤销时间"`
	// Status：active|revoked|expired（读取时计算）。
	Status QualityWaiverStatus `json:"status" gorm:"-" description:"active|revoked|expired（读取时计算）"`
}

// TableName 返回 r 的数据库表名。
func (w *ArtifactQualityWaiver) TableName() string { return "mflow_artifact_quality_waivers" }

// IsApproved 判断 r 是否已审批通过（兼容空状态）。
func (w *ArtifactQualityWaiver) IsApproved() bool {
	if w == nil {
		return false
	}
	return w.ApprovalStatus == "" || w.ApprovalStatus == QUALITY_WAIVER_APPROVAL_APPROVED
}

// IsActive 判断 r 在给定时间是否仍生效。
func (w *ArtifactQualityWaiver) IsActive(now time.Time) bool {
	return w != nil && w.IsApproved() && w.RevokedAt == nil && w.ExpiresAt.After(now)
}

// FillStatus 根据时间与审批/撤销字段填充 r 的读取状态。
func (w *ArtifactQualityWaiver) FillStatus(now time.Time) {
	if w == nil {
		return
	}
	switch {
	case w.RevokedAt != nil:
		w.Status = QUALITY_WAIVER_STATUS_REVOKED
	case !w.ExpiresAt.After(now):
		w.Status = QUALITY_WAIVER_STATUS_EXPIRED
	case w.ApprovalStatus == QUALITY_WAIVER_APPROVAL_PENDING:
		w.Status = QUALITY_WAIVER_STATUS_PENDING
	case w.ApprovalStatus == QUALITY_WAIVER_APPROVAL_REJECTED:
		w.Status = QUALITY_WAIVER_STATUS_REVOKED
	default:
		w.Status = QUALITY_WAIVER_STATUS_ACTIVE
	}
}

// CreateArtifactQualityWaiverRequest 是创建质量 waiver 的请求。
type CreateArtifactQualityWaiverRequest struct {
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" description:"服务 Id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	// Kind：证据类型，如 sast / sca / coverage。
	Kind EVIDENCE_KIND `json:"kind" description:"证据类型，如 sast / sca / coverage"`
	// ArtifactId：制品 Id；空表示服务×环境范围。
	ArtifactId string `json:"artifact_id,omitempty" description:"制品 Id；空表示服务×环境范围"`
	// Owner：豁免负责人。
	Owner string `json:"owner" description:"豁免负责人"`
	// Reason：豁免原因。
	Reason string `json:"reason" description:"豁免原因"`
	// Ticket：工单 / 审批链接。
	Ticket string `json:"ticket,omitempty" description:"工单 / 审批链接"`
	// ExpiresAt：到期时间（必填，最长 90 天）。
	ExpiresAt time.Time `json:"expires_at" description:"到期时间（必填，最长 90 天）"`
	// CreatedBy：创建人，由当前会话决定。
	CreatedBy string `json:"-" description:"创建人，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *CreateArtifactQualityWaiverRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Owner = strings.TrimSpace(r.Owner)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Ticket = strings.TrimSpace(r.Ticket)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *CreateArtifactQualityWaiverRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.ServiceId == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if !ValidEvidenceKind(string(r.Kind)) {
		return exception.NewBadRequest("invalid evidence kind: %s", r.Kind)
	}
	if r.Owner == "" {
		return exception.NewBadRequest("owner is required")
	}
	if r.Reason == "" {
		return exception.NewBadRequest("reason is required")
	}
	if r.ExpiresAt.IsZero() {
		return exception.NewBadRequest("expires_at is required")
	}
	now := time.Now()
	if !r.ExpiresAt.After(now) {
		return exception.NewBadRequest("expires_at must be in the future")
	}
	if r.ExpiresAt.After(now.Add(MaxQualityWaiverDuration)) {
		return exception.NewBadRequest("quality waiver validity cannot exceed 90 days")
	}
	return nil
}

// QueryArtifactQualityWaiversRequest 是质量 waiver 查询条件。
type QueryArtifactQualityWaiversRequest struct {
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" form:"service_id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" form:"environment_id"`
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"kind" form:"kind"`
	// ActiveOnly：是否只返回仍生效的记录。
	ActiveOnly bool `json:"active_only" form:"active_only"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *QueryArtifactQualityWaiversRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Kind = EVIDENCE_KIND(strings.ToLower(strings.TrimSpace(string(r.Kind))))
}

// Validate 校验 t 的必填字段和业务约束。
func (r *QueryArtifactQualityWaiversRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Kind != "" && !ValidEvidenceKind(string(r.Kind)) {
		return exception.NewBadRequest("invalid evidence kind: %s", r.Kind)
	}
	return nil
}

// ApproveArtifactQualityWaiverRequest 是审批质量 waiver 的请求。
type ApproveArtifactQualityWaiverRequest struct {
	// Id：资源 Id。
	Id string `json:"id"`
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
	// ApprovedBy：审批人。
	ApprovedBy string `json:"-"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *ApproveArtifactQualityWaiverRequest) Normalize() {
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ApprovedBy = strings.TrimSpace(r.ApprovedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *ApproveArtifactQualityWaiverRequest) Validate() error {
	if r == nil || r.Id == "" {
		return exception.NewBadRequest("id is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.ApprovedBy == "" {
		return exception.NewBadRequest("approved_by is required")
	}
	return nil
}

// RevokeArtifactQualityWaiverRequest 是撤销质量 waiver 的请求。
type RevokeArtifactQualityWaiverRequest struct {
	// Id：例外 Id。
	Id string `json:"id" description:"例外 Id"`
	// Namespace：所属空间 code，由当前会话决定。
	Namespace string `json:"-" description:"所属空间 code，由当前会话决定"`
	// RevokedBy：撤销人，由当前会话决定。
	RevokedBy string `json:"-" description:"撤销人，由当前会话决定"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *RevokeArtifactQualityWaiverRequest) Normalize() {
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.RevokedBy = strings.TrimSpace(r.RevokedBy)
}

// Validate 校验 t 的必填字段和业务约束。
func (r *RevokeArtifactQualityWaiverRequest) Validate() error {
	if r == nil || r.Id == "" {
		return exception.NewBadRequest("id is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

// ArtifactQualityWaiverSet 是质量 waiver 查询结果集合。
type ArtifactQualityWaiverSet struct {
	// Items：质量门禁例外列表。
	Items []*ArtifactQualityWaiver `json:"items" description:"质量门禁例外列表"`
}

// MatchQualityWaiver 从已经按 服务 × 环境 过滤的例外中，找到适合该失败项的一条。
// 制品级例外优先于服务×环境的通用例外。
func MatchQualityWaiver(waivers []*ArtifactQualityWaiver, kind EVIDENCE_KIND, artifactID string, now time.Time) *ArtifactQualityWaiver {
	var general *ArtifactQualityWaiver
	for _, w := range waivers {
		if w == nil || !w.IsActive(now) || w.Kind != kind {
			continue
		}
		if w.ArtifactId != "" && w.ArtifactId != artifactID {
			continue
		}
		if w.ArtifactId != "" && w.ArtifactId == artifactID {
			return w
		}
		if general == nil {
			general = w
		}
	}
	return general
}

// ApplyQualityWaivers 给失败的质量门禁项附上命中例外；返回被豁免的项数。
// 不把 Passed 改为 true：原始证据事实不变，是否放行由 Waived / Blocked 表达。
func ApplyQualityWaivers(results []QualityEvalReason, waivers []*ArtifactQualityWaiver, artifactID string, now time.Time) int {
	waived := 0
	for i := range results {
		if results[i].Passed {
			continue
		}
		w := MatchQualityWaiver(waivers, results[i].Kind, artifactID, now)
		if w == nil {
			continue
		}
		expires := w.ExpiresAt
		results[i].Waived = true
		results[i].WaiverId = w.Id
		results[i].WaiverOwner = w.Owner
		results[i].WaiverReason = w.Reason
		results[i].WaiverExpiresAt = &expires
		waived++
	}
	return waived
}

// NewArtifactQualityWaiver 根据请求构造处于 pending 状态的质量 waiver。
func NewArtifactQualityWaiver(in *CreateArtifactQualityWaiverRequest) *ArtifactQualityWaiver {
	now := time.Now()
	return &ArtifactQualityWaiver{
		Id:             uuid.NewString(),
		Namespace:      in.Namespace,
		ServiceId:      in.ServiceId,
		EnvironmentId:  in.EnvironmentId,
		Kind:           in.Kind,
		ArtifactId:     in.ArtifactId,
		Owner:          in.Owner,
		Reason:         in.Reason,
		Ticket:         in.Ticket,
		ExpiresAt:      in.ExpiresAt,
		CreatedBy:      in.CreatedBy,
		CreateAt:       now,
		ApprovalStatus: QUALITY_WAIVER_APPROVAL_PENDING,
	}
}
