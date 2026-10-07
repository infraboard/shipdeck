package authz

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
)

// UIActionSpec UI 动作 → 所需能力码（代码目录；一期不落库）。
type UIActionSpec struct {
	Code         string // 如 ui.settings:role
	RequiredPerm string // 判定用业务/UI 能力码
	DisplayName  string
	Group        string // 菜单分组：settings / profile / flow / cmdb / mdeploy
	Menu         bool   // true=侧栏/顶栏菜单项；false=仅按钮级（如运行流水线）
}

// UIActionCatalog 菜单/按钮可见性目录（与 AUTHZ_DESIGN ui_actions 对齐）。
func UIActionCatalog() []UIActionSpec {
	return []UIActionSpec{
		{Code: permission.PermUISettingsView, RequiredPerm: permission.PermUISettingsView, DisplayName: "系统设置（顶栏）", Group: "settings", Menu: true},
		{Code: permission.PermUIAuthzMe, RequiredPerm: permission.PermUIAuthzMe, DisplayName: "我的权限", Group: "profile", Menu: true},
		{Code: "ui.pipeline:run", RequiredPerm: permission.PermFlowPipelineRun, DisplayName: "运行流水线", Group: "flow", Menu: false},

		// 设置 / 个人
		{Code: "ui.settings:user", RequiredPerm: permission.PermMcenterUserManage, DisplayName: "用户管理", Group: "settings", Menu: true},
		{Code: "ui.settings:role", RequiredPerm: permission.PermMcenterRoleManage, DisplayName: "角色管理", Group: "settings", Menu: true},
		{Code: "ui.settings:policy", RequiredPerm: permission.PermMcenterPolicyManage, DisplayName: "授权管理", Group: "settings", Menu: true},
		{Code: "ui.authz:access_request", RequiredPerm: permission.PermMcenterAccessRequestCreate, DisplayName: "我的申请", Group: "profile", Menu: true},
		{Code: "ui.settings:deploy_control", RequiredPerm: permission.PermMdeployDeployWrite, DisplayName: "发布管控", Group: "settings", Menu: true},
		{Code: "ui.settings:sysconfig", RequiredPerm: permission.PermMcenterSysconfigManage, DisplayName: "系统配置", Group: "settings", Menu: true},
		// 系统事件挂在设置台：须平台配置类能力，避免「仅有 flow.event:read」的普通成员误开设置顶栏
		{Code: "ui.settings:event", RequiredPerm: permission.PermMcenterSysconfigManage, DisplayName: "系统事件", Group: "settings", Menu: true},
		{Code: "ui.profile:token", RequiredPerm: permission.PermMcenterTokenCredentialManage, DisplayName: "访问令牌", Group: "profile", Menu: true},

		// 资产中心
		{Code: "ui.cmdb:env", RequiredPerm: permission.PermCmdbEnvRead, DisplayName: "环境管理", Group: "cmdb", Menu: true},
		{Code: "ui.cmdb:facility", RequiredPerm: permission.PermCmdbFacilityRead, DisplayName: "公共设施", Group: "cmdb", Menu: true},
		{Code: "ui.cmdb:resource", RequiredPerm: permission.PermCmdbResourceRead, DisplayName: "资源检索", Group: "cmdb", Menu: true},
		{Code: "ui.cmdb:domain", RequiredPerm: permission.PermCmdbDomainRead, DisplayName: "域名管理", Group: "cmdb", Menu: true},
		{Code: "ui.mdeploy:gateway", RequiredPerm: permission.PermMdeployGatewayRead, DisplayName: "网关管理", Group: "cmdb", Menu: true},

		// 研发交付
		{Code: "ui.flow:application", RequiredPerm: permission.PermFlowApplicationRead, DisplayName: "应用管理", Group: "flow", Menu: true},
		{Code: "ui.flow:artifact", RequiredPerm: permission.PermFlowArtifactRead, DisplayName: "应用制品", Group: "flow", Menu: true},
		{Code: "ui.flow:pipeline", RequiredPerm: permission.PermFlowPipelineRead, DisplayName: "流水线", Group: "flow", Menu: true},
		{Code: "ui.flow:task", RequiredPerm: permission.PermFlowTaskRead, DisplayName: "任务执行", Group: "flow", Menu: true},
		{Code: "ui.flow:event", RequiredPerm: permission.PermFlowEventRead, DisplayName: "操作记录", Group: "flow", Menu: true},
		{Code: "ui.flow:job", RequiredPerm: permission.PermFlowJobRead, DisplayName: "插件市场", Group: "flow", Menu: true},
		{Code: "ui.flow:template", RequiredPerm: permission.PermFlowTemplateRead, DisplayName: "流水线模板", Group: "flow", Menu: true},
		{Code: "ui.flow:secret", RequiredPerm: permission.PermFlowSecretRead, DisplayName: "凭证管理", Group: "flow", Menu: true},
		{Code: "ui.flow:crontab", RequiredPerm: permission.PermFlowCrontabRead, DisplayName: "定时任务", Group: "flow", Menu: true},
		{Code: "ui.flow:trigger", RequiredPerm: permission.PermFlowTriggerRead, DisplayName: "Webhook 触发", Group: "flow", Menu: true},
		{Code: "ui.flow:agent", RequiredPerm: permission.PermFlowAgentRead, DisplayName: "Agent 管理", Group: "flow", Menu: true},

		// 运维部署
		{Code: "ui.mdeploy:deploy", RequiredPerm: permission.PermMdeployDeployRead, DisplayName: "服务部署", Group: "mdeploy", Menu: true},
		{Code: "ui.mdeploy:release", RequiredPerm: permission.PermMdeployReleaseRead, DisplayName: "发布", Group: "mdeploy", Menu: true},
		{Code: "ui.mdeploy:config", RequiredPerm: permission.PermMdeployDeployRead, DisplayName: "公共配置", Group: "mdeploy", Menu: true},
	}
}

// VisibleMenuItem 角色能力投影出的可见菜单（只读预览用）。
type VisibleMenuItem struct {
	Code        string `json:"code" description:"结果码"`
	DisplayName string `json:"display_name" description:"展示名称"`
	Group       string `json:"group" description:"分组"`
	GroupLabel  string `json:"group_label" description:"group label"`
}

// UIPreview 能力码 → UI 投影结果。
type UIPreview struct {
	UIActions    map[string]bool   `json:"ui_actions" description:"ui actions"`
	VisibleMenus []VisibleMenuItem `json:"visible_menus" description:"visible menus"`
	MenuTree     []*MenuSystem     `json:"menu_tree" description:"menu tree"`
}

var uiMenuGroupLabels = map[string]string{
	"settings": "系统设置",
	"profile":  "个人中心",
	"flow":     "研发交付",
	"cmdb":     "资产中心",
	"mdeploy":  "运维部署",
}

// PreviewUI 由能力码推算 ui_actions、扁平可见菜单与导航树（与侧栏同源）。
func PreviewUI(perms []string) *UIPreview {
	actions := BuildUIActions(perms)
	menus := make([]VisibleMenuItem, 0, 16)
	for _, a := range UIActionCatalog() {
		if !a.Menu || !actions[a.Code] {
			continue
		}
		menus = append(menus, VisibleMenuItem{
			Code:        a.Code,
			DisplayName: a.DisplayName,
			Group:       a.Group,
			GroupLabel:  uiMenuGroupLabels[a.Group],
		})
	}
	return &UIPreview{
		UIActions:    actions,
		VisibleMenus: menus,
		MenuTree:     BuildMenuTree(actions),
	}
}

// BuildUIActions 按有效 permissions 展开 UI 动作布尔表。
func BuildUIActions(perms []string) map[string]bool {
	out := make(map[string]bool, len(UIActionCatalog()))
	for _, a := range UIActionCatalog() {
		out[a.Code] = HasPermission(perms, a.RequiredPerm)
	}
	// 权限申请页：创建或审批任一即可见（挂在个人中心，勿用 ui.settings 前缀以免误开设置顶栏）
	if HasPermission(perms, permission.PermMcenterAccessRequestReview) {
		out["ui.authz:access_request"] = true
	}
	// 设置顶栏：任一设置子动作或显式 ui.settings:view
	if out[permission.PermUISettingsView] {
		return out
	}
	for code, ok := range out {
		if ok && strings.HasPrefix(code, "ui.settings:") {
			out[permission.PermUISettingsView] = true
			break
		}
	}
	return out
}
