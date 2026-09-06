package permission

import (
	"context"
	"github.com/infraboard/shipdeck/server/common"
	"slices"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const AppName = "permission"

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	QueryPermission(context.Context, *QueryPermissionRequest) (*types.Set[*Permission], error)
	DescribePermission(context.Context, *DescribePermissionRequest) (*Permission, error)

	ListRolePermissions(context.Context, *ListRolePermissionsRequest) ([]string, error)
	SetRolePermissions(context.Context, *SetRolePermissionsRequest) error
	// ListPermissionsByRoleIDs 展开角色能力（含去重）；含 * 时原样返回。
	ListPermissionsByRoleIDs(context.Context, []uint64) ([]string, error)
}

func NewQueryPermissionRequest() *QueryPermissionRequest {
	return &QueryPermissionRequest{
		PageRequest: request.NewDefaultPageRequest(),
	}
}

type QueryPermissionRequest struct {
	*request.PageRequest
	Domain string `json:"domain" form:"domain"`
	Scope  string `json:"scope" form:"scope" description:"作用域"`
	Codes  []string `json:"codes" form:"codes"`
}

func (r *QueryPermissionRequest) AddCode(codes ...string) *QueryPermissionRequest {
	for _, c := range codes {
		if c != "" && !slices.Contains(r.Codes, c) {
			r.Codes = append(r.Codes, c)
		}
	}
	return r
}

type DescribePermissionRequest struct {
	common.GetRequest
	Code string `json:"code" form:"code" description:"结果码"`
}

func NewListRolePermissionsRequest(roleId uint64) *ListRolePermissionsRequest {
	return &ListRolePermissionsRequest{RoleId: roleId}
}

type ListRolePermissionsRequest struct {
	RoleId uint64 `json:"role_id" description:"role Id"`
}

func NewSetRolePermissionsRequest(roleId uint64, codes []string) *SetRolePermissionsRequest {
	return &SetRolePermissionsRequest{RoleId: roleId, PermCodes: codes}
}

type SetRolePermissionsRequest struct {
	RoleId    uint64   `json:"role_id" description:"role Id"`
	PermCodes []string `json:"perm_codes"`
}
