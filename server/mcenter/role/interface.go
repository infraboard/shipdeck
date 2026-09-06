package role

import (
	"context"
	"github.com/infraboard/shipdeck/server/common"
	"slices"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "role"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	// 创建角色
	CreateRole(context.Context, *CreateRoleRequest) (*Role, error)
	// 列表查询
	QueryRole(context.Context, *QueryRoleRequest) (*types.Set[*Role], error)
	// 详情查询
	DescribeRole(context.Context, *DescribeRoleRequest) (*Role, error)
	// 更新角色
	UpdateRole(context.Context, *UpdateRoleRequest) (*Role, error)
	// 删除角色
	DeleteRole(context.Context, *DeleteRoleRequest) (*Role, error)
}

func NewQueryRoleRequest() *QueryRoleRequest {
	return &QueryRoleRequest{
		PageRequest: request.NewDefaultPageRequest(),
		RoleIds:     []uint64{},
	}
}

type QueryRoleRequest struct {
	*request.PageRequest
	WithMenuPermission bool     `json:"with_menu_permission" form:"with_menu_permission"`
	WithApiPermission  bool     `json:"with_api_permission" form:"with_api_permission"`
	RoleIds            []uint64 `json:"role_ids" form:"role_ids" description:"role Id 列表"`
	// Scope 筛选：global / namespace
	Scope string `json:"scope" form:"scope" description:"Scope 筛选：global / namespace"`
}

func (r *QueryRoleRequest) AddRoleId(roleIds ...uint64) *QueryRoleRequest {
	for _, rid := range roleIds {
		if !slices.Contains(r.RoleIds, rid) {
			r.RoleIds = append(r.RoleIds, rid)
		}
	}
	return r
}

func NewDescribeRoleRequest() *DescribeRoleRequest {
	return &DescribeRoleRequest{}
}

type DescribeRoleRequest struct {
	common.GetRequest
}

func NewUpdateRoleRequest() *UpdateRoleRequest {
	return &UpdateRoleRequest{
		UpdateRoleSpec: *NewUpdateRoleSpec(),
	}
}

// UpdateRoleRequest 仅更新可编辑字段，不包含 name/scope
type UpdateRoleRequest struct {
	common.GetRequest
	UpdateRoleSpec
}

func (r *UpdateRoleRequest) Validate() error {
	return r.UpdateRoleSpec.Validate()
}

func NewDeleteRoleRequest() *DeleteRoleRequest {
	return &DeleteRoleRequest{}
}

type DeleteRoleRequest struct {
	common.GetRequest
}
