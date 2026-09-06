package authz

import (
	"context"
	"slices"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// UserHasAnyRole 判断用户是否拥有任一指定角色（管理员恒为 true）。
// 空间角色须来自当前空间的有效授权；全局角色在任意空间生效。
//
// 仅用于 API 层资源级校验（或存量待上移代码）；业务 impl 不要调用。
func UserHasAnyRole(ctx context.Context, tk *token.Token, roleNames ...string) (bool, error) {
	if tk == nil || len(roleNames) == 0 {
		return false, nil
	}
	if IsEffectiveAdmin(ctx, tk) {
		return true, nil
	}
	currentNs := tk.CurrentNamespace()

	policies, err := policy.GetService().QueryPolicy(ctx, policy.NewQueryPolicyRequest().
		AddUserId(tk.UserId).
		SetEnabled(true))
	if err != nil {
		return false, err
	}
	if len(policies.Items) == 0 {
		return false, nil
	}

	roleIds := make([]uint64, 0, len(policies.Items))
	for _, p := range policies.Items {
		if !p.IsEffective() {
			continue
		}
		if p.Namespace == namespace.GLOBAL_NS_NAME || p.Namespace == currentNs {
			roleIds = append(roleIds, p.RoleIds...)
		}
	}
	if len(roleIds) == 0 {
		return false, nil
	}

	roles, err := role.GetService().QueryRole(ctx, role.NewQueryRoleRequest().AddRoleId(roleIds...))
	if err != nil {
		return false, err
	}
	for _, r := range roles.Items {
		if !r.IsEnabled() || !slices.Contains(roleNames, r.Name) {
			continue
		}
		if r.IsNamespaceScope() {
			if hasNamespacePolicy(policies.Items, r.Id, currentNs) {
				return true, nil
			}
			continue
		}
		return true, nil
	}
	return false, nil
}

// UserHasRoleFromCtx 从 context 取 token 后判断角色。
func UserHasRoleFromCtx(ctx context.Context, roleNames ...string) (bool, error) {
	tk := token.GetTokenFromCtx(ctx)
	return UserHasAnyRole(ctx, tk, roleNames...)
}

func hasNamespacePolicy(items []*policy.Policy, roleId uint64, ns string) bool {
	for _, p := range items {
		if p.Namespace == ns && p.IsEffective() && p.HasRole(roleId) {
			return true
		}
	}
	return false
}
