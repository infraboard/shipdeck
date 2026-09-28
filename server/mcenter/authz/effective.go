package authz

import (
	"context"
	"slices"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// EffectiveAuthz 当前空间下的有效角色与能力。
type EffectiveAuthz struct {
	Namespace   string          `json:"namespace" description:"所属空间 code"`
	SubjectType string          `json:"subject_type" description:"subject type"`
	Roles       []string        `json:"roles" description:"角色列表"`
	RoleIds     []uint64        `json:"role_ids" description:"role Id 列表"`
	RoleDetails []RoleBrief     `json:"role_details" description:"role details"`
	Permissions []string        `json:"permissions" description:"权限提示"`
	UIActions   map[string]bool `json:"ui_actions" description:"ui actions"`
	MenuTree    []*MenuSystem   `json:"menu_tree" description:"menu tree"`
	IsAdmin     bool            `json:"is_admin" description:"is admin"`
	// IsNamespaceOwner 当前用户是否为该空间负责人（Owner）
	IsNamespaceOwner bool `json:"is_namespace_owner" description:"IsNamespaceOwner 当前用户是否为该空间负责人（Owner）"`
	// CanReviewAccess 可否审批本空间权限申请（超管 / 负责人 / review / member_manage）
	CanReviewAccess bool `json:"can_review_access" description:"CanReviewAccess 可否审批本空间权限申请（超管 / 负责人 / review / member_manage）"`
	// CanCreateAccessRequest 可否提交权限申请
	CanCreateAccessRequest bool `json:"can_create_access_request" description:"CanCreateAccessRequest 可否提交权限申请"`
}

// RoleBrief 角色可读信息（供「我的权限」等产品面展示）。
type RoleBrief struct {
	Id          uint64     `json:"id" description:"资源 Id"`
	Name        string     `json:"name" description:"名称"`
	DisplayName string     `json:"display_name" description:"展示名称"`
	Description string     `json:"description,omitempty" description:"描述"`
	Scope       string     `json:"scope,omitempty" description:"作用域"`
	GrantType   string     `json:"grant_type,omitempty" description:"grant type"`
	ExpiredAt   *time.Time `json:"expired_at,omitempty" description:"expired at"`
	Source      string     `json:"source,omitempty" description:"来源"`
}

// ResolveEffectiveAuthz 解析用户在指定空间的有效授权。
func ResolveEffectiveAuthz(ctx context.Context, tk *token.Token, ns string) (*EffectiveAuthz, error) {
	out := &EffectiveAuthz{
		Namespace:   ns,
		SubjectType: "user",
		Roles:       []string{},
		RoleIds:     []uint64{},
		RoleDetails: []RoleBrief{},
		Permissions: []string{},
		UIActions:   map[string]bool{},
	}
	if tk == nil {
		return out, nil
	}
	out.IsAdmin = tk.IsAdmin
	if ns == "" {
		ns = tk.CurrentNamespace()
		out.Namespace = ns
	}

	policies, err := policy.GetService().QueryPolicy(ctx, policy.NewQueryPolicyRequest().
		AddUserId(tk.UserId).
		SetEnabled(true))
	if err != nil {
		return nil, err
	}

	roleIds := make([]uint64, 0)
	for _, p := range policies.Items {
		if !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		if p.Namespace != namespace.GLOBAL_NS_NAME && p.Namespace != ns {
			continue
		}
		if p.RoleId > 0 {
			roleIds = append(roleIds, p.RoleId)
		}
	}
	if len(roleIds) == 0 && !tk.IsAdmin {
		out.UIActions = BuildUIActions(out.Permissions)
		fillAccessFlags(ctx, out, tk, ns)
		out.MenuTree = BuildMenuTree(out.UIActions)
		return out, nil
	}

	var roles []*role.Role
	if len(roleIds) > 0 {
		set, err := role.GetService().QueryRole(ctx, role.NewQueryRoleRequest().AddRoleId(roleIds...))
		if err != nil {
			return nil, err
		}
		roles = set.Items
	}

	effectiveRoleIds := make([]uint64, 0, len(roles))
	roleNames := make([]string, 0, len(roles))
	roleDetails := make([]RoleBrief, 0, len(roles))
	for _, r := range roles {
		if !r.IsEnabled() {
			continue
		}
		if r.IsNamespaceScope() && !hasNamespacePolicy(policies.Items, r.Id, ns) {
			continue
		}
		effectiveRoleIds = append(effectiveRoleIds, r.Id)
		roleNames = append(roleNames, r.Name)
		dn := r.DisplayName
		if dn == "" {
			dn = r.Name
		}
		brief := RoleBrief{
			Id:          r.Id,
			Name:        r.Name,
			DisplayName: dn,
			Description: r.Description,
			Scope:       r.Scope,
		}
		if p := pickPolicyForRole(policies.Items, r.Id, ns); p != nil {
			brief.GrantType = p.GrantType
			brief.ExpiredAt = p.ExpiredAt
			brief.Source = p.Source
			if brief.GrantType == "" {
				if p.ExpiredAt != nil {
					brief.GrantType = policy.GrantTemporary
				} else {
					brief.GrantType = policy.GrantPermanent
				}
			}
		}
		roleDetails = append(roleDetails, brief)
	}
	out.RoleIds = effectiveRoleIds
	out.Roles = roleNames
	out.RoleDetails = roleDetails

	if tk.IsAdmin {
		out.Permissions = []string{permission.PermAll}
		if !slices.Contains(out.Roles, role.ROLE_ADMIN) {
			out.Roles = append(out.Roles, role.ROLE_ADMIN)
			out.RoleDetails = append(out.RoleDetails, RoleBrief{
				Name:        role.ROLE_ADMIN,
				DisplayName: "系统管理员",
				Description: "全局超级管理员",
				Scope:       role.SCOPE_GLOBAL,
			})
		}
		out.UIActions = BuildUIActions(out.Permissions)
		fillAccessFlags(ctx, out, tk, ns)
		out.MenuTree = BuildMenuTree(out.UIActions)
		return out, nil
	}

	perms, err := permission.GetService().ListPermissionsByRoleIDs(ctx, effectiveRoleIds)
	if err != nil {
		return nil, err
	}
	out.Permissions = perms
	applyAgentDebugExtras(out)
	// 持有 * 或显式 admin 角色 → 视为超管（与 users.is_admin 对齐）
	if HasPermission(perms, permission.PermAll) || slices.Contains(roleNames, role.ROLE_ADMIN) {
		out.IsAdmin = true
		out.Permissions = []string{permission.PermAll}
		if !slices.Contains(out.Roles, role.ROLE_ADMIN) {
			out.Roles = append(out.Roles, role.ROLE_ADMIN)
			out.RoleDetails = append(out.RoleDetails, RoleBrief{
				Name:        role.ROLE_ADMIN,
				DisplayName: "系统管理员",
				Description: "全局超级管理员",
				Scope:       role.SCOPE_GLOBAL,
			})
		}
	}
	out.UIActions = BuildUIActions(out.Permissions)
	fillAccessFlags(ctx, out, tk, ns)
	out.MenuTree = BuildMenuTree(out.UIActions)
	return out, nil
}

// HasPermission 判断能力是否命中（含 * 通配）。
func HasPermission(perms []string, required string) bool {
	if required == "" {
		return true
	}
	for _, p := range perms {
		if p == permission.PermAll || p == required {
			return true
		}
	}
	return false
}

// fillAccessFlags 填充申请/审批产品面标志（与 AccessRequest API 审批人规则对齐）。
func fillAccessFlags(ctx context.Context, out *EffectiveAuthz, tk *token.Token, ns string) {
	if out == nil || tk == nil {
		return
	}
	out.CanCreateAccessRequest = out.IsAdmin || HasPermission(out.Permissions, permission.PermMcenterAccessRequestCreate)
	out.CanReviewAccess = out.IsAdmin
	out.IsNamespaceOwner = false
	if ns != "" && !out.CanReviewAccess {
		q := namespace.NewQueryNamespaceRequest()
		q.PageSize = 50
		q.OwnerUserId = tk.UserId
		if set, err := namespace.GetService().QueryNamespace(ctx, q); err == nil {
			for _, item := range set.Items {
				if item != nil && item.Code == ns {
					out.IsNamespaceOwner = true
					out.CanReviewAccess = true
					break
				}
			}
		}
	}
	if !out.CanReviewAccess {
		if HasPermission(out.Permissions, permission.PermMcenterAccessRequestReview) ||
			HasPermission(out.Permissions, permission.PermMcenterNamespaceMemberManage) {
			out.CanReviewAccess = true
		}
	}
	if out.UIActions == nil {
		out.UIActions = map[string]bool{}
	}
	// 负责人无 review 能力码时也要看到申请收件箱入口
	if out.CanReviewAccess || out.CanCreateAccessRequest {
		out.UIActions["ui.authz:access_request"] = true
	}
}

// pickPolicyForRole 选取当前空间下该角色的有效 Policy（优先本空间，其次全局）。
func pickPolicyForRole(items []*policy.Policy, roleId uint64, ns string) *policy.Policy {
	var nsHit, globalHit *policy.Policy
	for _, p := range items {
		if p == nil || !p.IsEffective() || p.RoleId != roleId {
			continue
		}
		if p.Namespace == ns {
			nsHit = p
		} else if p.Namespace == namespace.GLOBAL_NS_NAME {
			globalHit = p
		}
	}
	if nsHit != nil {
		return nsHit
	}
	return globalHit
}

// IsEffectiveAdmin 有效超管：会话 is_admin，或持有 admin 角色 / *。
// API Key 永不视为超管（与中间件 CheckPerm 旁路规则一致）。
func IsEffectiveAdmin(ctx context.Context, tk *token.Token) bool {
	if tk == nil || tk.IsAPIToken() {
		return false
	}
	if tk.IsAdmin {
		return true
	}
	eff, err := ResolveEffectiveAuthzCached(ctx, tk, tk.CurrentNamespace())
	if err != nil || eff == nil {
		return false
	}
	return eff.IsAdmin
}
