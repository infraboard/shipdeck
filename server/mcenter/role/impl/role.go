package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// 创建角色
func (i *RoleServiceImpl) CreateRole(ctx context.Context, in *role.CreateRoleRequest) (*role.Role, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, exception.NewBadRequest("name is required")
	}
	if in.Scope != role.SCOPE_GLOBAL && in.Scope != role.SCOPE_NAMESPACE {
		return nil, exception.NewBadRequest("scope must be global or namespace")
	}
	if in.Labels == nil {
		in.Labels = map[string]string{}
	}
	if in.Extras == nil {
		in.Extras = map[string]string{}
	}

	ins := role.NewRole()
	ins.CreateRoleRequest = *in

	if err := datasource.DBFromCtx(ctx).
		Create(ins).
		Error; err != nil {
		return nil, err
	}
	return ins, nil
}

// 列表查询
func (i *RoleServiceImpl) QueryRole(ctx context.Context, in *role.QueryRoleRequest) (*types.Set[*role.Role], error) {
	set := types.New[*role.Role]()

	query := datasource.DBFromCtx(ctx).Model(&role.Role{})
	if len(in.RoleIds) > 0 {
		query = query.Where("id IN ?", in.RoleIds)
		in.PageSize = uint64(len(in.RoleIds))
	}
	if in.Scope != "" {
		query = query.Where("scope = ?", in.Scope)
	}

	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	err = query.
		Order("created_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	return set, nil
}

// 详情查询
func (i *RoleServiceImpl) DescribeRole(ctx context.Context, in *role.DescribeRoleRequest) (*role.Role, error) {
	query := datasource.DBFromCtx(ctx)

	ins := &role.Role{}
	if err := query.Where("id = ?", in.Id).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("role %d not found", in.Id)
		}
		return nil, err
	}

	return ins, nil
}

// 更新角色（仅可编辑字段，name/scope 不可改）
func (i *RoleServiceImpl) UpdateRole(ctx context.Context, in *role.UpdateRoleRequest) (*role.Role, error) {
	if in.Id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DisplayName) == "" {
		return nil, exception.NewBadRequest("display_name is required")
	}
	if in.Labels == nil {
		in.Labels = map[string]string{}
	}
	if in.Extras == nil {
		in.Extras = map[string]string{}
	}

	descReq := role.NewDescribeRoleRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribeRole(ctx, descReq)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	ins.UpdateRoleSpec = in.UpdateRoleSpec
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	authz.InvalidateEffectiveAuthzCache()
	return ins, nil
}

// 删除角色
func (i *RoleServiceImpl) DeleteRole(ctx context.Context, in *role.DeleteRoleRequest) (*role.Role, error) {
	descReq := role.NewDescribeRoleRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribeRole(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if role.IsBuiltinRoleName(ins.Name) {
		return nil, exception.NewBadRequest("builtin role %s cannot be deleted", ins.Name)
	}

	if err := datasource.DBFromCtx(ctx).
		Where("id = ?", in.Id).
		Delete(&role.Role{}).
		Error; err != nil {
		return nil, err
	}
	authz.InvalidateEffectiveAuthzCache()
	return ins, nil
}
