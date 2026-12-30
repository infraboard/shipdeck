package serviceaccount

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// WorkloadIdentityBinding 将外部 OIDC subject 显式绑定到本空间的 SA。
// 只有 enabled 且 subject 完全匹配时才允许 ExchangeWorkloadToken。
type WorkloadIdentityBinding struct {
	Id               string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace        string    `json:"namespace" gorm:"column:namespace;type:varchar(100);index;not null;uniqueIndex:idx_workload_binding_key,priority:1"`
	ServiceAccountId uint64    `json:"service_account_id" gorm:"column:service_account_id;index;not null;uniqueIndex:idx_workload_binding_key,priority:2"`
	OIDCSubject      string    `json:"oidc_subject" gorm:"column:oidc_subject;type:varchar(255);not null;uniqueIndex:idx_workload_binding_key,priority:3"`
	Description      string    `json:"description,omitempty" gorm:"column:description;type:varchar(500)"`
	Enabled          bool      `json:"enabled" gorm:"column:enabled;not null"`
	CreatedBy        string    `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(60)"`
	CreatedAt        time.Time `json:"created_at" gorm:"column:created_at"`
}

func (WorkloadIdentityBinding) TableName() string { return "mcenter_workload_identity_bindings" }

type CreateWorkloadIdentityBindingRequest struct {
	Namespace        string `json:"-" description:"所属空间 code，由路径决定"`
	ServiceAccountId uint64 `json:"-" description:"Service Account Id，由路径决定"`
	OIDCSubject      string `json:"oidc_subject" description:"OIDC JWT sub，例如 system:serviceaccount:ns:sa"`
	Description      string `json:"description,omitempty"`
	Enabled          *bool  `json:"enabled,omitempty" description:"默认启用"`
	CreatedBy        string `json:"-"`
}

func (r *CreateWorkloadIdentityBindingRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.OIDCSubject = strings.TrimSpace(r.OIDCSubject)
	r.Description = strings.TrimSpace(r.Description)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
}

func (r *CreateWorkloadIdentityBindingRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" || r.ServiceAccountId == 0 {
		return exception.NewBadRequest("namespace and service_account_id are required")
	}
	if r.OIDCSubject == "" {
		return exception.NewBadRequest("oidc_subject is required")
	}
	if len(r.OIDCSubject) > 255 {
		return exception.NewBadRequest("oidc_subject must be <= 255 bytes")
	}
	return nil
}

type QueryWorkloadIdentityBindingsRequest struct {
	Namespace        string `json:"-"`
	ServiceAccountId uint64 `json:"-"`
}

func (r *QueryWorkloadIdentityBindingsRequest) Validate() error {
	if r == nil || r.Namespace == "" || r.ServiceAccountId == 0 {
		return exception.NewBadRequest("namespace and service_account_id are required")
	}
	return nil
}

type DeleteWorkloadIdentityBindingRequest struct {
	Id               string `json:"-"`
	Namespace        string `json:"-"`
	ServiceAccountId uint64 `json:"-"`
}

func (r *DeleteWorkloadIdentityBindingRequest) Validate() error {
	if r == nil || r.Id == "" || r.Namespace == "" || r.ServiceAccountId == 0 {
		return exception.NewBadRequest("id, namespace and service_account_id are required")
	}
	return nil
}

type WorkloadIdentityBindingSet struct {
	Total int                        `json:"total"`
	Items []*WorkloadIdentityBinding `json:"items"`
}
