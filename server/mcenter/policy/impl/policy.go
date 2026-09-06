package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *PolicyServiceImpl) CreatePolicy(ctx context.Context, in *policy.CreatePolicyRequest) (*policy.Policy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	in.NormalizeRoleIds()
	in.NormalizeGrantType()
	if in.UserId == 0 || len(in.RoleIds) == 0 {
		return nil, exception.NewBadRequest("user_id and role_id/role_ids are required")
	}

	roles, err := i.loadRoles(ctx, in.RoleIds)
	if err != nil {
		return nil, err
	}
	if err := i.normalizeNamespace(ctx, roles, in); err != nil {
		return nil, err
	}
	if err := normalizeExpiredAt(in); err != nil {
		return nil, err
	}
	in.NormalizeGrantType()

	db := datasource.DBFromCtx(ctx)
	var first *policy.Policy
	for _, rid := range in.RoleIds {
		var count int64
		if err := db.Model(&policy.Policy{}).
			Where("user_id = ? AND namespace = ? AND role_id = ?", in.UserId, in.Namespace, rid).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict(
				"policy already exists for user %d role %d in namespace %s",
				in.UserId, rid, in.Namespace,
			)
		}
		ins := policy.NewPolicy()
		ins.CreatePolicyRequest = policy.CreatePolicyRequest{
			RoleId:    rid,
			RoleIds:   []uint64{rid},
			UserId:    in.UserId,
			Namespace: in.Namespace,
			Enabled:   in.Enabled,
			GrantType: in.GrantType,
			ExpiredAt: in.ExpiredAt,
			Source:    in.Source,
			RequestId: in.RequestId,
		}
		if err := db.Create(ins).Error; err != nil {
			return nil, err
		}
		ins.EnsureRoleIds()
		if first == nil {
			first = ins
		}
	}
	authz.InvalidateEffectiveAuthzCache()
	return first, nil
}

func (i *PolicyServiceImpl) QueryPolicy(ctx context.Context, in *policy.QueryPolicyRequest) (*types.Set[*policy.Policy], error) {
	set := types.New[*policy.Policy]()

	query := datasource.DBFromCtx(ctx).Model(&policy.Policy{})
	if len(in.UserIds) > 0 {
		query = query.Where("user_id IN ?", in.UserIds)
		if in.PageSize < uint64(len(in.UserIds)*10) {
			in.PageSize = uint64(len(in.UserIds) * 10)
		}
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if len(in.RoleIds) > 0 {
		query = query.Where("role_id IN ?", in.RoleIds)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order("created_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		item.EnsureRoleIds()
	}
	return set, nil
}

func (i *PolicyServiceImpl) DescribePolicy(ctx context.Context, in *policy.DescribePolicyRequest) (*policy.Policy, error) {
	ins := &policy.Policy{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.Id).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("policy %d not found", in.Id)
		}
		return nil, err
	}
	ins.EnsureRoleIds()
	return ins, nil
}

func (i *PolicyServiceImpl) UpdatePolicy(ctx context.Context, in *policy.UpdatePolicyRequest) (*policy.Policy, error) {
	descReq := policy.NewDescribePolicyRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribePolicy(ctx, descReq)
	if err != nil {
		return nil, err
	}

	in.NormalizeRoleIds()
	in.NormalizeGrantType()
	if len(in.RoleIds) == 0 && in.RoleId == 0 {
		return nil, exception.NewBadRequest("role_id is required")
	}
	if in.UserId == 0 {
		in.UserId = ins.UserId
	}
	if strings.TrimSpace(in.Namespace) == "" {
		in.Namespace = ins.Namespace
	}

	// 多角色：按用户×空间整体替换（兼容旧表单）
	if len(in.RoleIds) > 1 {
		return i.replaceUserNamespaceRoles(ctx, ins, &in.CreatePolicyRequest)
	}

	if in.RoleId == 0 {
		in.RoleId = in.RoleIds[0]
	}
	in.RoleIds = []uint64{in.RoleId}

	roles, err := i.loadRoles(ctx, in.RoleIds)
	if err != nil {
		return nil, err
	}
	if err := i.normalizeNamespace(ctx, roles, &in.CreatePolicyRequest); err != nil {
		return nil, err
	}
	if err := normalizeExpiredAt(&in.CreatePolicyRequest); err != nil {
		return nil, err
	}
	in.NormalizeGrantType()

	if in.UserId != ins.UserId || in.Namespace != ins.Namespace || in.RoleId != ins.RoleId {
		var count int64
		if err := datasource.DBFromCtx(ctx).Model(&policy.Policy{}).
			Where("user_id = ? AND namespace = ? AND role_id = ? AND id <> ?", in.UserId, in.Namespace, in.RoleId, in.Id).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict(
				"policy already exists for user %d role %d in namespace %s",
				in.UserId, in.RoleId, in.Namespace,
			)
		}
	}

	now := time.Now()
	ins.CreatePolicyRequest = in.CreatePolicyRequest
	ins.RoleId = in.RoleId
	ins.RoleIds = []uint64{in.RoleId}
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	ins.EnsureRoleIds()
	authz.InvalidateEffectiveAuthzCache()
	return ins, nil
}

// replaceUserNamespaceRoles 将用户在某空间的授权整体替换为目标角色集，返回代表行。
func (i *PolicyServiceImpl) replaceUserNamespaceRoles(
	ctx context.Context,
	anchor *policy.Policy,
	in *policy.CreatePolicyRequest,
) (*policy.Policy, error) {
	in.NormalizeRoleIds()
	roles, err := i.loadRoles(ctx, in.RoleIds)
	if err != nil {
		return nil, err
	}
	if err := i.normalizeNamespace(ctx, roles, in); err != nil {
		return nil, err
	}
	if err := normalizeExpiredAt(in); err != nil {
		return nil, err
	}
	in.NormalizeGrantType()

	db := datasource.DBFromCtx(ctx)
	var existing []*policy.Policy
	if err := db.Where("user_id = ? AND namespace = ?", in.UserId, in.Namespace).Find(&existing).Error; err != nil {
		return nil, err
	}
	have := map[uint64]*policy.Policy{}
	for _, p := range existing {
		p.EnsureRoleIds()
		have[p.RoleId] = p
	}
	want := map[uint64]struct{}{}
	for _, rid := range in.RoleIds {
		want[rid] = struct{}{}
	}

	var first *policy.Policy
	for _, rid := range in.RoleIds {
		if p, ok := have[rid]; ok {
			p.Enabled = in.Enabled
			p.ExpiredAt = in.ExpiredAt
			p.GrantType = in.GrantType
			p.RoleIds = []uint64{rid}
			p.RoleId = rid
			now := time.Now()
			p.UpdatedAt = &now
			if err := db.Save(p).Error; err != nil {
				return nil, err
			}
			if first == nil {
				first = p
			}
			continue
		}
		ins := policy.NewPolicy()
		ins.CreatePolicyRequest = policy.CreatePolicyRequest{
			RoleId:    rid,
			RoleIds:   []uint64{rid},
			UserId:    in.UserId,
			Namespace: in.Namespace,
			Enabled:   in.Enabled,
			GrantType: in.GrantType,
			ExpiredAt: in.ExpiredAt,
			Source:    in.Source,
			RequestId: in.RequestId,
		}
		if ins.Source == "" {
			ins.Source = policy.SourceManual
		}
		if err := db.Create(ins).Error; err != nil {
			return nil, err
		}
		ins.EnsureRoleIds()
		if first == nil {
			first = ins
		}
	}
	for rid, p := range have {
		if _, ok := want[rid]; ok {
			continue
		}
		if err := db.Delete(p).Error; err != nil {
			return nil, err
		}
	}
	authz.InvalidateEffectiveAuthzCache()
	if first == nil {
		return anchor, nil
	}
	return first, nil
}

func normalizeExpiredAt(in *policy.CreatePolicyRequest) error {
	if in.ExpiredAt == nil {
		return nil
	}
	t := in.ExpiredAt.UTC()
	in.ExpiredAt = &t
	return nil
}

func (i *PolicyServiceImpl) DeletePolicy(ctx context.Context, in *policy.DeletePolicyRequest) (*policy.Policy, error) {
	descReq := policy.NewDescribePolicyRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribePolicy(ctx, descReq)
	if err != nil {
		return nil, err
	}

	if err := datasource.DBFromCtx(ctx).
		Where("id = ?", in.Id).
		Delete(&policy.Policy{}).
		Error; err != nil {
		return nil, err
	}
	authz.InvalidateEffectiveAuthzCache()
	return ins, nil
}

func (i *PolicyServiceImpl) loadRoles(ctx context.Context, roleIds []uint64) ([]*role.Role, error) {
	req := role.NewQueryRoleRequest().AddRoleId(roleIds...)
	req.PageSize = uint64(len(roleIds))
	set, err := i.roleSvc.QueryRole(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(set.Items) != len(roleIds) {
		return nil, exception.NewBadRequest("one or more roles not found")
	}
	found := map[uint64]struct{}{}
	for _, item := range set.Items {
		found[item.Id] = struct{}{}
	}
	for _, id := range roleIds {
		if _, ok := found[id]; !ok {
			return nil, exception.NewBadRequest("role %d not found", id)
		}
	}
	return set.Items, nil
}

func (i *PolicyServiceImpl) normalizeNamespace(
	ctx context.Context,
	roles []*role.Role,
	in *policy.CreatePolicyRequest,
) error {
	if len(roles) == 0 {
		return exception.NewBadRequest("role_ids are required")
	}

	isGlobal := roles[0].IsGlobal()
	for _, r := range roles[1:] {
		if r.IsGlobal() != isGlobal {
			return exception.NewBadRequest("all roles in one policy must share the same scope")
		}
	}

	ns := strings.TrimSpace(in.Namespace)
	if isGlobal {
		in.Namespace = namespace.GLOBAL_NS_NAME
		return nil
	}

	if ns == "" || ns == namespace.GLOBAL_NS_NAME {
		return exception.NewBadRequest("namespace role requires a concrete namespace code")
	}

	var count int64
	if err := datasource.DBFromCtx(ctx).
		Model(&namespace.Namespace{}).
		Where("code = ?", ns).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return exception.NewBadRequest("namespace %s not found", ns)
	}

	in.Namespace = ns
	return nil
}
