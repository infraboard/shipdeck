package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&RoleServiceImpl{})
}

var _ role.Service = (*RoleServiceImpl)(nil)

type RoleServiceImpl struct {
	ioc.ObjectImpl
}

func (i *RoleServiceImpl) Init() error {
	if datasource.Get().AutoMigrate {
		err := datasource.DB().AutoMigrate(&role.Role{})
		if err != nil {
			return err
		}
	}
	return i.ensureBuiltinRoles(context.Background())
}

func (i *RoleServiceImpl) Name() string {
	return role.AppName
}

// Priority 高于 permission（5），保证内置角色先落库。
func (i *RoleServiceImpl) Priority() int { return 10 }

func (i *RoleServiceImpl) ensureBuiltinRoles(ctx context.Context) error {
	db := datasource.DBFromCtx(ctx)
	// 历史编码 g_ops → platform_ops
	if err := db.Model(&role.Role{}).
		Where("name = ?", "g_ops").
		Update("name", role.ROLE_PLATFORM_OPS).Error; err != nil {
		return err
	}
	for _, spec := range role.BuiltinRoles() {
		if err := i.ensureBuiltinRole(ctx, db, spec); err != nil {
			return err
		}
	}
	return nil
}

func (i *RoleServiceImpl) ensureBuiltinRole(ctx context.Context, db *gorm.DB, spec role.BuiltinRoleSpec) error {
	ins := &role.Role{}
	err := db.Where("name = ?", spec.Name).First(ins).Error
	if err == nil {
		needSave := false
		if ins.DisplayName != spec.DisplayName {
			ins.DisplayName = spec.DisplayName
			needSave = true
		}
		if ins.Description != spec.Description {
			ins.Description = spec.Description
			needSave = true
		}
		if ins.Scope != spec.Scope {
			ins.Scope = spec.Scope
			needSave = true
		}
		if ins.Labels == nil {
			ins.Labels = map[string]string{}
		}
		if ins.Labels[role.LabelBuiltin] != "true" {
			ins.Labels[role.LabelBuiltin] = "true"
			needSave = true
		}
		if !needSave {
			return nil
		}
		return db.Model(ins).Select("display_name", "description", "scope", "labels").Updates(ins).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	req := role.NewCreateRoleRequest()
	req.Name = spec.Name
	req.Scope = spec.Scope
	req.DisplayName = spec.DisplayName
	req.Description = spec.Description
	req.Labels = map[string]string{role.LabelBuiltin: "true"}
	_, err = i.CreateRole(ctx, req)
	return err
}
