package accessrequest

import (
	"github.com/infraboard/shipdeck/server/common"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCancelled = "cancelled"
)

func NewAccessRequest() *AccessRequest {
	return &AccessRequest{
		ResourceMeta: *common.NewResourceMeta(),
	}
}

// AccessRequest 权限申请单：申请空间内某角色（临时/永久）。
type AccessRequest struct {
	common.ResourceMeta
	CreateAccessRequest
	Status         string     `json:"status" gorm:"column:status;type:varchar(32);index;default:pending" description:"状态"`
	ReviewerId     uint64     `json:"reviewer_id" gorm:"column:reviewer_id;index" description:"reviewer Id"`
	ReviewedAt     *time.Time `json:"reviewed_at" gorm:"column:reviewed_at" description:"reviewed 时间"`
	ReviewComment  string     `json:"review_comment" gorm:"column:review_comment;type:text" description:"review comment"`
	ResultPolicyId uint64     `json:"result_policy_id" gorm:"column:result_policy_id" description:"result policy Id"`
}

func (a *AccessRequest) TableName() string { return "access_requests" }

func (a *AccessRequest) String() string { return pretty.ToJSON(a) }

type CreateAccessRequest struct {
	ApplicantId  uint64     `json:"applicant_id" gorm:"column:applicant_id;index;not null" description:"applicant Id"`
	Namespace    string     `json:"namespace" gorm:"column:namespace;type:varchar(64);index;not null" description:"所属空间 code"`
	TargetRoleId uint64     `json:"target_role_id" gorm:"column:target_role_id;index;not null" description:"target role Id"`
	GrantType    string     `json:"grant_type" gorm:"column:grant_type;type:varchar(32);default:permanent" description:"grant type"`
	ExpiredAt    *time.Time `json:"expired_at" gorm:"column:expired_at" description:"expired 时间"`
	Reason       string     `json:"reason" gorm:"column:reason;type:text" description:"原因"`
}

func NewCreateAccessRequest() *CreateAccessRequest {
	return &CreateAccessRequest{
		GrantType: policy.GrantPermanent,
	}
}

func (c *CreateAccessRequest) Validate() error {
	return validator.Validate(c)
}

type ReviewAccessRequest struct {
	common.GetRequest
	Comment string `json:"comment"`
}

type CancelAccessRequest struct {
	common.GetRequest
}
