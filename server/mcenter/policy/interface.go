package policy

import (
	"context"
	"github.com/infraboard/shipdeck/server/common"
	"slices"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "policy"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	CreatePolicy(context.Context, *CreatePolicyRequest) (*Policy, error)
	QueryPolicy(context.Context, *QueryPolicyRequest) (*types.Set[*Policy], error)
	DescribePolicy(context.Context, *DescribePolicyRequest) (*Policy, error)
	UpdatePolicy(context.Context, *UpdatePolicyRequest) (*Policy, error)
	DeletePolicy(context.Context, *DeletePolicyRequest) (*Policy, error)
}

func NewQueryPolicyRequest() *QueryPolicyRequest {
	return &QueryPolicyRequest{
		PageRequest: request.NewDefaultPageRequest(),
		RoleIds:     []uint64{},
		UserIds:     []uint64{},
	}
}

type QueryPolicyRequest struct {
	*request.PageRequest
	RoleIds   []uint64 `json:"role_ids" form:"role_ids" description:"role Id 列表"`
	UserIds   []uint64 `json:"user_ids" form:"user_ids" description:"user Id 列表"`
	Namespace string   `json:"namespace" form:"namespace" description:"所属空间 code"`
	Enabled   *bool    `json:"enabled" form:"enabled" description:"是否启用"`
	WithRole  bool     `json:"with_role" form:"with_role"`
	WithUser  bool     `json:"with_user" form:"with_user"`
}

func (r *QueryPolicyRequest) AddRoleId(roleIds ...uint64) *QueryPolicyRequest {
	for _, id := range roleIds {
		if !slices.Contains(r.RoleIds, id) {
			r.RoleIds = append(r.RoleIds, id)
		}
	}
	return r
}

func (r *QueryPolicyRequest) AddUserId(userIds ...uint64) *QueryPolicyRequest {
	for _, id := range userIds {
		if !slices.Contains(r.UserIds, id) {
			r.UserIds = append(r.UserIds, id)
		}
	}
	return r
}

func (r *QueryPolicyRequest) SetEnabled(enabled bool) *QueryPolicyRequest {
	r.Enabled = &enabled
	return r
}

func NewDescribePolicyRequest() *DescribePolicyRequest {
	return &DescribePolicyRequest{}
}

type DescribePolicyRequest struct {
	common.GetRequest
}

type UpdatePolicyRequest struct {
	common.GetRequest
	CreatePolicyRequest
}

func NewDeletePolicyRequest() *DeletePolicyRequest {
	return &DeletePolicyRequest{}
}

type DeletePolicyRequest struct {
	common.GetRequest
}
