package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&PermissionServiceImpl{})
}

var _ permission.Service = (*PermissionServiceImpl)(nil)

type PermissionServiceImpl struct {
	ioc.ObjectImpl
	log     *zerolog.Logger
	roleSvc role.Service
}

func (i *PermissionServiceImpl) Name() string { return permission.AppName }

// Priority 低于 role（role=10），确保内置角色先 Ensure。
func (i *PermissionServiceImpl) Priority() int { return 5 }

func (i *PermissionServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.roleSvc = role.GetService()

	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&permission.Permission{},
			&permission.RolePermission{},
		); err != nil {
			return err
		}
	}
	return i.ensureCatalog(context.Background())
}

func (i *PermissionServiceImpl) ensureCatalog(ctx context.Context) error {
	db := datasource.DBFromCtx(ctx)
	for _, spec := range permission.BuiltinPermissions() {
		if err := i.ensurePermission(db, spec); err != nil {
			return err
		}
	}
	return i.syncBuiltinRolePermissions(ctx, db)
}

func (i *PermissionServiceImpl) ensurePermission(db *gorm.DB, spec permission.Spec) error {
	ins := &permission.Permission{}
	err := db.Where("code = ?", spec.Code).First(ins).Error
	if err == nil {
		need := false
		if ins.Domain != spec.Domain {
			ins.Domain = spec.Domain
			need = true
		}
		if ins.Resource != spec.Resource {
			ins.Resource = spec.Resource
			need = true
		}
		if ins.Action != spec.Action {
			ins.Action = spec.Action
			need = true
		}
		if ins.AccessMode != spec.AccessMode {
			ins.AccessMode = spec.AccessMode
			need = true
		}
		if ins.Scope != spec.Scope {
			ins.Scope = spec.Scope
			need = true
		}
		if ins.DisplayName != spec.DisplayName {
			ins.DisplayName = spec.DisplayName
			need = true
		}
		if ins.Description != spec.Description {
			ins.Description = spec.Description
			need = true
		}
		if ins.Sensitive != spec.Sensitive {
			ins.Sensitive = spec.Sensitive
			need = true
		}
		risk := permission.ResolveAgentRisk(spec)
		if ins.AgentRisk != risk {
			ins.AgentRisk = risk
			need = true
		}
		if !ins.Enabled {
			ins.Enabled = true
			need = true
		}
		if !need {
			return nil
		}
		return db.Model(ins).Select(
			"domain", "resource", "action", "access_mode", "scope",
			"display_name", "description", "sensitive", "agent_risk", "enabled",
		).Updates(ins).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	ins = permission.NewPermission()
	ins.Code = spec.Code
	ins.Domain = spec.Domain
	ins.Resource = spec.Resource
	ins.Action = spec.Action
	ins.AccessMode = spec.AccessMode
	ins.Scope = spec.Scope
	ins.DisplayName = spec.DisplayName
	ins.Description = spec.Description
	ins.Sensitive = spec.Sensitive
	ins.AgentRisk = permission.ResolveAgentRisk(spec)
	return db.Create(ins).Error
}

func (i *PermissionServiceImpl) syncBuiltinRolePermissions(ctx context.Context, db *gorm.DB) error {
	for roleName, codes := range permission.BuiltinRolePermissions() {
		r, err := i.findRoleByName(ctx, roleName)
		if err != nil {
			i.log.Warn().Err(err).Str("role", roleName).Msg("skip builtin role permission sync")
			continue
		}
		if err := i.replaceLockedBindings(db, r.Id, codes); err != nil {
			return err
		}
	}
	return nil
}

func (i *PermissionServiceImpl) findRoleByName(ctx context.Context, name string) (*role.Role, error) {
	req := role.NewQueryRoleRequest()
	req.PageSize = 200
	set, err := i.roleSvc.QueryRole(ctx, req)
	if err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item.Name == name {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (i *PermissionServiceImpl) replaceLockedBindings(db *gorm.DB, roleId uint64, codes []string) error {
	want := map[string]struct{}{}
	for _, c := range codes {
		want[c] = struct{}{}
	}

	var existing []*permission.RolePermission
	if err := db.Where("role_id = ?", roleId).Find(&existing).Error; err != nil {
		return err
	}

	have := map[string]*permission.RolePermission{}
	for _, e := range existing {
		have[e.PermCode] = e
		if _, ok := want[e.PermCode]; !ok && e.Locked {
			if err := db.Delete(e).Error; err != nil {
				return err
			}
		}
	}

	for code := range want {
		if e, ok := have[code]; ok {
			if !e.Locked {
				if err := db.Model(e).Update("locked", true).Error; err != nil {
					return err
				}
			}
			continue
		}
		ins := permission.NewRolePermission(roleId, code, true)
		if err := db.Create(ins).Error; err != nil {
			return err
		}
	}
	return nil
}
