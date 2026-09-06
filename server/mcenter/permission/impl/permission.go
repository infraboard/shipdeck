package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"slices"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *PermissionServiceImpl) QueryPermission(ctx context.Context, in *permission.QueryPermissionRequest) (*types.Set[*permission.Permission], error) {
	set := types.New[*permission.Permission]()
	query := datasource.DBFromCtx(ctx).Model(&permission.Permission{}).Where("enabled = ?", true)
	if d := strings.TrimSpace(in.Domain); d != "" {
		query = query.Where("domain = ?", d)
	}
	if s := strings.TrimSpace(in.Scope); s != "" {
		query = query.Where("scope = ?", s)
	}
	if len(in.Codes) > 0 {
		query = query.Where("code IN ?", in.Codes)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("domain asc, resource asc, action asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	return set, err
}

func (i *PermissionServiceImpl) DescribePermission(ctx context.Context, in *permission.DescribePermissionRequest) (*permission.Permission, error) {
	ins := &permission.Permission{}
	db := datasource.DBFromCtx(ctx)
	var err error
	if code := strings.TrimSpace(in.Code); code != "" {
		err = db.Where("code = ?", code).First(ins).Error
	} else {
		err = db.Where("id = ?", in.Id).First(ins).Error
	}
	if err == gorm.ErrRecordNotFound {
		return nil, exception.NewNotFound("permission not found")
	}
	return ins, err
}

func (i *PermissionServiceImpl) ListRolePermissions(ctx context.Context, in *permission.ListRolePermissionsRequest) ([]string, error) {
	if in.RoleId == 0 {
		return nil, exception.NewBadRequest("role_id is required")
	}
	var rows []*permission.RolePermission
	if err := datasource.DBFromCtx(ctx).
		Where("role_id = ?", in.RoleId).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.PermCode)
	}
	slices.Sort(out)
	return out, nil
}

func (i *PermissionServiceImpl) SetRolePermissions(ctx context.Context, in *permission.SetRolePermissionsRequest) error {
	if in.RoleId == 0 {
		return exception.NewBadRequest("role_id is required")
	}
	rReq := role.NewDescribeRoleRequest()
	rReq.SetId(in.RoleId)
	r, err := i.roleSvc.DescribeRole(ctx, rReq)
	if err != nil {
		return err
	}
	if role.IsBuiltinRoleName(r.Name) {
		return exception.NewBadRequest("builtin role permissions are managed by system ensure")
	}

	codes := normalizeCodes(in.PermCodes)
	if slices.Contains(codes, permission.PermAll) {
		return exception.NewBadRequest("custom role cannot bind wildcard permission")
	}
	for _, code := range codes {
		p, err := i.DescribePermission(ctx, &permission.DescribePermissionRequest{Code: code})
		if err != nil {
			return exception.NewBadRequest("unknown permission %s", code)
		}
		if p.Sensitive {
			return exception.NewBadRequest("sensitive permission %s cannot be assigned to custom role", code)
		}
		if r.IsNamespaceScope() && p.Scope != permission.SCOPE_NAMESPACE {
			return exception.NewBadRequest("namespace role cannot bind global permission %s", code)
		}
		if r.IsGlobal() && p.Scope == permission.SCOPE_NAMESPACE {
			return exception.NewBadRequest("global role cannot bind namespace permission %s", code)
		}
	}

	db := datasource.DBFromCtx(ctx)
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ? AND locked = ?", in.RoleId, false).
			Delete(&permission.RolePermission{}).Error; err != nil {
			return err
		}
		var locked []*permission.RolePermission
		if err := tx.Where("role_id = ? AND locked = ?", in.RoleId, true).Find(&locked).Error; err != nil {
			return err
		}
		lockedSet := map[string]struct{}{}
		for _, l := range locked {
			lockedSet[l.PermCode] = struct{}{}
		}
		now := time.Now()
		for _, code := range codes {
			if _, ok := lockedSet[code]; ok {
				continue
			}
			ins := permission.NewRolePermission(in.RoleId, code, false)
			ins.UpdatedAt = &now
			if err := tx.Create(ins).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	authz.InvalidateEffectiveAuthzCache()
	return nil
}

func (i *PermissionServiceImpl) ListPermissionsByRoleIDs(ctx context.Context, roleIds []uint64) ([]string, error) {
	if len(roleIds) == 0 {
		return []string{}, nil
	}
	uniq := map[uint64]struct{}{}
	ids := make([]uint64, 0, len(roleIds))
	for _, id := range roleIds {
		if id == 0 {
			continue
		}
		if _, ok := uniq[id]; ok {
			continue
		}
		uniq[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return []string{}, nil
	}

	var rows []*permission.RolePermission
	if err := datasource.DBFromCtx(ctx).
		Where("role_id IN ?", ids).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	outSet := map[string]struct{}{}
	for _, r := range rows {
		outSet[r.PermCode] = struct{}{}
	}
	out := make([]string, 0, len(outSet))
	for c := range outSet {
		out = append(out, c)
	}
	slices.Sort(out)
	return out, nil
}

func normalizeCodes(codes []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}
