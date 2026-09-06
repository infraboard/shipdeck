package authz

import (
	"context"
	"sort"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// AuthzOverview 个人授权总览：跨空间，仅展示，不作鉴权依据。
// 全局角色 + 各空间角色共同构成当前用户的完整角色画像。
type AuthzOverview struct {
	IsAdmin                 bool                  `json:"is_admin" description:"is admin"`
	GlobalRoles             []OverviewRoleBinding `json:"global_roles" description:"global roles"`
	Namespaces              []OverviewNamespace   `json:"namespaces" description:"namespaces"`
	GlobalRoleCount         int                   `json:"global_role_count" description:"global role count"`
	NamespaceCount          int                   `json:"namespace_count" description:"namespace count"`
	NamespaceRoleBindingCount int                 `json:"namespace_role_binding_count" description:"namespace role binding count"`
	// CurrentNamespace 当前工作空间（便于前端默认高亮）
	CurrentNamespace string `json:"current_namespace,omitempty" description:"CurrentNamespace 当前工作空间（便于前端默认高亮）"`
}

// OverviewRoleBinding 一条有效角色绑定（含授权元数据）。
type OverviewRoleBinding struct {
	PolicyId    uint64     `json:"policy_id,omitempty" description:"policy id（Id）"`
	RoleId      uint64     `json:"role_id" description:"role Id"`
	Name        string     `json:"name" description:"名称"`
	DisplayName string     `json:"display_name" description:"展示名称"`
	Description string     `json:"description,omitempty" description:"描述"`
	Scope       string     `json:"scope,omitempty" description:"作用域"`
	Namespace   string     `json:"namespace" description:"所属空间 code"`
	GrantType   string     `json:"grant_type,omitempty" description:"grant type"`
	ExpiredAt   *time.Time `json:"expired_at,omitempty" description:"expired at"`
	Source      string     `json:"source,omitempty" description:"来源"`
}

// OverviewNamespace 某一空间下的角色集合。
type OverviewNamespace struct {
	Code  string                 `json:"code" description:"结果码"`
	Name  string                 `json:"name" description:"名称"`
	Roles []OverviewRoleBinding  `json:"roles" description:"角色列表"`
}

// ResolveAuthzOverview 汇总用户全部有效 Policy：全局 + 按空间分组。
// 与 ResolveEffectiveAuthz 不同：不按当前空间裁剪，也不展开 permissions/menu_tree。
func ResolveAuthzOverview(ctx context.Context, tk *token.Token) (*AuthzOverview, error) {
	out := &AuthzOverview{
		GlobalRoles: []OverviewRoleBinding{},
		Namespaces:  []OverviewNamespace{},
	}
	if tk == nil {
		return out, nil
	}
	out.IsAdmin = tk.IsAdmin
	out.CurrentNamespace = tk.CurrentNamespace()

	pq := policy.NewQueryPolicyRequest().AddUserId(tk.UserId).SetEnabled(true)
	pq.PageSize = 500
	policies, err := policy.GetService().QueryPolicy(ctx, pq)
	if err != nil {
		return nil, err
	}

	roleIDs := make([]uint64, 0)
	for _, p := range policies.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		if p.RoleId > 0 {
			roleIDs = append(roleIDs, p.RoleId)
		}
	}
	roleMap := map[uint64]*role.Role{}
	if len(roleIDs) > 0 {
		set, err := role.GetService().QueryRole(ctx, role.NewQueryRoleRequest().AddRoleId(roleIDs...))
		if err != nil {
			return nil, err
		}
		for _, r := range set.Items {
			if r != nil && r.IsEnabled() {
				roleMap[r.Id] = r
			}
		}
	}

	nsCodes := make([]string, 0)
	nsRoleMap := map[string][]OverviewRoleBinding{}
	for _, p := range policies.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		r := roleMap[p.RoleId]
		if r == nil {
			continue
		}
		bind := overviewBindingFrom(p, r)
		if p.IsGlobalNamespace() {
			out.GlobalRoles = append(out.GlobalRoles, bind)
			continue
		}
		ns := p.Namespace
		if _, ok := nsRoleMap[ns]; !ok {
			nsCodes = append(nsCodes, ns)
		}
		nsRoleMap[ns] = append(nsRoleMap[ns], bind)
	}

	sort.Slice(out.GlobalRoles, func(i, j int) bool {
		return out.GlobalRoles[i].Name < out.GlobalRoles[j].Name
	})

	nsNameMap := loadNamespaceNames(ctx, nsCodes)
	sort.Strings(nsCodes)
	for _, code := range nsCodes {
		roles := nsRoleMap[code]
		sort.Slice(roles, func(i, j int) bool {
			return roles[i].Name < roles[j].Name
		})
		name := nsNameMap[code]
		if name == "" {
			name = code
		}
		out.Namespaces = append(out.Namespaces, OverviewNamespace{
			Code:  code,
			Name:  name,
			Roles: roles,
		})
		out.NamespaceRoleBindingCount += len(roles)
	}

	out.GlobalRoleCount = len(out.GlobalRoles)
	out.NamespaceCount = len(out.Namespaces)

	if out.IsAdmin || hasAdminRoleBinding(out.GlobalRoles) {
		out.IsAdmin = true
		if !hasAdminRoleBinding(out.GlobalRoles) {
			out.GlobalRoles = append([]OverviewRoleBinding{{
				Name:        role.ROLE_ADMIN,
				DisplayName: "系统管理员",
				Description: "全局超级管理员",
				Scope:       role.SCOPE_GLOBAL,
				Namespace:   namespace.GLOBAL_NS_NAME,
				GrantType:   policy.GrantPermanent,
				Source:      policy.SourceSystem,
			}}, out.GlobalRoles...)
			out.GlobalRoleCount = len(out.GlobalRoles)
		}
	}
	return out, nil
}

func overviewBindingFrom(p *policy.Policy, r *role.Role) OverviewRoleBinding {
	dn := r.DisplayName
	if dn == "" {
		dn = r.Name
	}
	ns := p.Namespace
	if p.IsGlobalNamespace() {
		ns = namespace.GLOBAL_NS_NAME
	}
	gt := p.GrantType
	if gt == "" {
		if p.ExpiredAt != nil {
			gt = policy.GrantTemporary
		} else {
			gt = policy.GrantPermanent
		}
	}
	return OverviewRoleBinding{
		PolicyId:    p.Id,
		RoleId:      r.Id,
		Name:        r.Name,
		DisplayName: dn,
		Description: r.Description,
		Scope:       r.Scope,
		Namespace:   ns,
		GrantType:   gt,
		ExpiredAt:   p.ExpiredAt,
		Source:      p.Source,
	}
}

func hasAdminRoleBinding(items []OverviewRoleBinding) bool {
	for _, b := range items {
		if b.Name == role.ROLE_ADMIN {
			return true
		}
	}
	return false
}

func loadNamespaceNames(ctx context.Context, codes []string) map[string]string {
	out := map[string]string{}
	if len(codes) == 0 {
		return out
	}
	q := namespace.NewQueryNamespaceRequest()
	q.AddCodes(codes...)
	q.PageSize = uint64(len(codes))
	if q.PageSize < 1 {
		q.PageSize = 20
	}
	if q.PageSize > 500 {
		q.PageSize = 500
	}
	set, err := namespace.GetService().QueryNamespace(ctx, q)
	if err != nil || set == nil {
		return out
	}
	for _, ns := range set.Items {
		if ns == nil {
			continue
		}
		name := ns.Name
		if name == "" {
			name = ns.Code
		}
		out[ns.Code] = name
	}
	return out
}
