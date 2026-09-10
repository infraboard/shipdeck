package permission

import (
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// ApplyHint 缺权引导（PermAction / 申请预填）。
type ApplyHint struct {
	PermCode  string `json:"perm_code" description:"perm code"`
	Label     string `json:"label" description:"标签文案"`
	Reason    string `json:"reason" description:"原因"`
	ApplyRole string `json:"apply_role" description:"apply role"`
}

// PermissionCatalog 能力/角色展示字典（GET /permission/catalog）。
// 权威源：BuiltinPermissions + role.BuiltinRoles；前端禁止再维护 PERM_APPLY_HINTS / ROLE_DISPLAY。
type PermissionCatalog struct {
	Domains      []*CatalogOption `json:"domains" description:"domains"`
	Actions      []*CatalogOption `json:"actions" description:"actions"`
	ApplyHints   []*ApplyHint     `json:"apply_hints" description:"apply hints"`
	BuiltinRoles []*CatalogOption `json:"builtin_roles" description:"builtin roles"`
	// Permissions 全量能力展示（含无 apply 引导的只读项）
	Permissions []*CatalogOption `json:"permissions" description:"Permissions 全量能力展示（含无 apply 引导的只读项）"`
}

// DefaultPermissionCatalog 返回权限模块字典。
func DefaultPermissionCatalog() *PermissionCatalog {
	out := &PermissionCatalog{
		Domains: []*CatalogOption{
			catalog.Opt("flow", "研发交付"),
			catalog.Opt("mdeploy", "运维部署"),
			catalog.Opt("cmdb", "资产中心"),
			catalog.Opt("mcenter", "平台与空间"),
			catalog.Opt("ui", "界面入口"),
			catalog.Opt("*", "全部"),
		},
		Actions: []*CatalogOption{
			catalog.Opt("read", "查看"),
			catalog.Opt("write", "写入"),
			catalog.Opt("manage", "管理"),
			catalog.Opt("run", "运行"),
			catalog.Opt("execute", "执行"),
			catalog.Opt("create", "创建"),
			catalog.Opt("review", "审批"),
			catalog.Opt("member_manage", "成员管理"),
			catalog.Opt("me", "本人"),
			catalog.Opt("view", "可见"),
		},
		ApplyHints:   make([]*ApplyHint, 0),
		Permissions:  make([]*CatalogOption, 0),
		BuiltinRoles: make([]*CatalogOption, 0),
	}
	for _, s := range BuiltinPermissions() {
		risk := ResolveAgentRisk(s)
		out.Permissions = append(out.Permissions, catalog.Opt(s.Code, s.DisplayName,
			catalog.Desc(s.Description),
			catalog.Group(s.Domain),
			catalog.Hint(s.Action),
			catalog.Detail(risk),
			catalog.Color(risk),
		))
		if s.ApplyRole == "" {
			continue
		}
		reason := s.ApplyReason
		if reason == "" {
			reason = "需要" + s.DisplayName
		}
		out.ApplyHints = append(out.ApplyHints, &ApplyHint{
			PermCode:  s.Code,
			Label:     s.DisplayName,
			Reason:    reason,
			ApplyRole: s.ApplyRole,
		})
	}
	for _, br := range role.BuiltinRoles() {
		out.BuiltinRoles = append(out.BuiltinRoles, catalog.Opt(br.Name, br.DisplayName,
			catalog.Desc(br.Description),
			catalog.Group(br.Scope),
		))
	}
	return out
}
