package authz

// MenuNode 导航节点（与前端 app.js system_menu key 对齐；权威可见性由服务端裁剪）。
type MenuNode struct {
	Key      string      `json:"key" description:"键"`
	Title    string      `json:"title" description:"标题"`
	Icon     string      `json:"icon,omitempty" description:"图标"`
	Perm     string      `json:"perm,omitempty" description:"perm"` // 空=登录可见；非空须 ui_actions[perm]
	Children []*MenuNode `json:"children,omitempty" description:"子节点"`
}

// MenuSystem 顶栏系统 + 侧栏树。
type MenuSystem struct {
	Key              string      `json:"key" description:"键"`
	Title            string      `json:"title" description:"标题"`
	NeedNamespace    bool        `json:"need_namespace,omitempty" description:"need namespace"`
	HiddenFromTopNav bool        `json:"hidden_from_top_nav,omitempty" description:"hidden from top nav"`
	AlwaysVisible    bool        `json:"always_visible,omitempty" description:"always visible"` // 无能力门闩时也保留（工作台/项目）
	Menus            []*MenuNode `json:"menus" description:"菜单"`
}

// MenuCatalog 平台导航目录（权威结构/标题/图标/perm）。
// 前端 web/src/stores/app.js 仅保留同 key 回退树与测试/安全等占位域；改菜单优先改此处。
func MenuCatalog() []*MenuSystem {
	return []*MenuSystem{
		{
			Key: "DashBoard", Title: "工作台", AlwaysVisible: true, Menus: []*MenuNode{},
		},
		{
			Key: "ProjectSystem", Title: "项目管理", AlwaysVisible: true,
			Menus: []*MenuNode{
				{Key: "ProjectList", Title: "项目空间", Icon: "IconFolder"},
			},
		},
		{
			Key: "ResourceSystem", Title: "资产中心",
			Menus: []*MenuNode{
				{Key: "ResourceSearch", Title: "资源检索", Icon: "IconSearch", Perm: "ui.cmdb:resource"},
				{Key: "EnvManage", Title: "环境管理", Icon: "IconLocation", Perm: "ui.cmdb:env"},
				{Key: "FacilityList", Title: "公共设施", Icon: "IconCommon", Perm: "ui.cmdb:facility"},
				{Key: "DomainZoneList", Title: "域名管理", Icon: "IconLink", Perm: "ui.cmdb:domain"},
				{Key: "GatewayList", Title: "网关管理", Icon: "IconCloud", Perm: "ui.mdeploy:gateway"},
			},
		},
		{
			Key: "DevelopSystem", Title: "研发交付", NeedNamespace: true,
			Menus: []*MenuNode{
				{
					Key: "ReleasePlan", Title: "发版计划", Icon: "IconTags",
					Children: []*MenuNode{
						{Key: "AppList", Title: "应用管理", Icon: "IconApps", Perm: "ui.flow:application"},
						{Key: "ApplicationReleaseList", Title: "应用发布", Icon: "IconLayers", Perm: "ui.mdeploy:release"},
						{Key: "AppArtifactList", Title: "应用制品", Icon: "IconArchive", Perm: "ui.flow:artifact"},
					},
				},
				{
					Key: "RuntimeCenter", Title: "运行中心", Icon: "IconSend",
					Children: []*MenuNode{
						{Key: "PipelineTaskList", Title: "流水线运行", Icon: "IconBranch", Perm: "ui.flow:pipeline"},
						{Key: "TaskList", Title: "任务执行", Icon: "IconSend", Perm: "ui.flow:task"},
						{Key: "OperationLogList", Title: "操作记录", Icon: "IconStamp", Perm: "ui.flow:event"},
					},
				},
				{
					Key: "OrchestrationConfig", Title: "编排配置", Icon: "IconSettings",
					Children: []*MenuNode{
						{Key: "JobList", Title: "插件市场", Icon: "IconCode", Perm: "ui.flow:job"},
						{Key: "PipelineManage", Title: "流水线模板", Icon: "IconBranch", Perm: "ui.flow:template"},
						{Key: "SecretList", Title: "凭证管理", Icon: "IconSafe", Perm: "ui.flow:secret"},
					},
				},
				{
					Key: "AutoTrigger", Title: "自动触发", Icon: "IconClockCircle",
					Children: []*MenuNode{
						{Key: "CronScheduleList", Title: "定时任务", Icon: "IconClockCircle", Perm: "ui.flow:crontab"},
						{Key: "TriggerPolicyList", Title: "Webhook 触发", Icon: "IconThunderbolt", Perm: "ui.flow:trigger"},
					},
				},
				{
					Key: "PlatformCapability", Title: "平台能力", Icon: "IconRobot",
					Children: []*MenuNode{
						{Key: "AgentList", Title: "Agent 管理", Icon: "IconRobot", Perm: "ui.flow:agent"},
						{Key: "AgentGatewayBoard", Title: "Agent 接入看板", Icon: "IconDashboard", Perm: "ui.flow:agent"},
					},
				},
			},
		},
		{
			Key: "OpsSystem", Title: "运维部署", NeedNamespace: true,
			Menus: []*MenuNode{
				{Key: "DeployManage", Title: "服务部署", Icon: "IconLayers", Perm: "ui.mdeploy:deploy"},
				{Key: "ReleaseProgramList", Title: "全链路发布", Icon: "IconShareExternal", Perm: "ui.mdeploy:release"},
				{Key: "ReleaseSessionList", Title: "发布会话", Icon: "IconBranch", Perm: "ui.mdeploy:release"},
				{Key: "ExecutionApprovalList", Title: "执行审批", Icon: "IconSafe", Perm: "ui.mdeploy:release"},
				{Key: "ConfigBlockManage", Title: "公共配置", Icon: "IconStorage", Perm: "ui.mdeploy:config"},
				{Key: "OpsSecretList", Title: "密钥管理", Icon: "IconSafe", Perm: "ui.flow:secret"},
			},
		},
		{
			Key: "SettingsSystem", Title: "系统设置",
			Menus: []*MenuNode{
				{Key: "UserList", Title: "用户管理", Icon: "IconUser", Perm: "ui.settings:user"},
				{Key: "RoleList", Title: "角色管理", Icon: "IconUserGroup", Perm: "ui.settings:role"},
				{Key: "PolicyList", Title: "授权管理", Icon: "IconSafe", Perm: "ui.settings:policy"},
				{Key: "DeployControl", Title: "发布管控", Icon: "IconSafe", Perm: "ui.settings:deploy_control"},
				{Key: "StorageRetention", Title: "数据保留", Icon: "IconStorage", Perm: "ui.settings:sysconfig"},
				{Key: "ArtifactQualityProfiles", Title: "质量门禁", Icon: "IconSafe", Perm: "ui.settings:sysconfig"},
				{Key: "PlatformAiProvider", Title: "模型接入", Icon: "IconRobot", Perm: "ui.settings:sysconfig"},
				{Key: "PlatformAiBaseline", Title: "作业规范", Icon: "IconBook", Perm: "ui.settings:sysconfig"},
				{Key: "SystemEventList", Title: "系统事件", Icon: "IconStamp", Perm: "ui.settings:event"},
			},
		},
		{
			Key: "ProfileSystem", Title: "个人中心", HiddenFromTopNav: true, AlwaysVisible: true,
			Menus: []*MenuNode{
				// 个人面菜单不受当前工作空间裁剪：登录即可见（访问令牌仍需凭证能力）
				{Key: "ProfilePage", Title: "个人信息", Icon: "IconUser"},
				{Key: "MyAuthzPage", Title: "我的权限", Icon: "IconSafe"},
				{Key: "AccessRequestList", Title: "我的申请", Icon: "IconNotification"},
				{Key: "MyFavorites", Title: "我的收藏", Icon: "IconStar"},
				{Key: "AccessTokenPage", Title: "访问令牌", Icon: "IconSafe"},
			},
		},
	}
}

// BuildMenuTree 按 ui_actions 裁剪导航树（空 perm 视为可见）。
func BuildMenuTree(uiActions map[string]bool) []*MenuSystem {
	if uiActions == nil {
		uiActions = map[string]bool{}
	}
	out := make([]*MenuSystem, 0, len(MenuCatalog()))
	for _, sys := range MenuCatalog() {
		menus := pruneMenuNodes(sys.Menus, uiActions)
		if !sys.AlwaysVisible && len(menus) == 0 && len(sys.Menus) > 0 {
			continue
		}
		out = append(out, &MenuSystem{
			Key:              sys.Key,
			Title:            sys.Title,
			NeedNamespace:    sys.NeedNamespace,
			HiddenFromTopNav: sys.HiddenFromTopNav,
			AlwaysVisible:    sys.AlwaysVisible,
			Menus:            menus,
		})
	}
	return out
}

func pruneMenuNodes(nodes []*MenuNode, uiActions map[string]bool) []*MenuNode {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]*MenuNode, 0, len(nodes))
	for _, n := range nodes {
		if n == nil {
			continue
		}
		children := pruneMenuNodes(n.Children, uiActions)
		visible := false
		if len(n.Children) > 0 {
			visible = len(children) > 0
		} else if n.Perm == "" {
			visible = true
		} else {
			visible = uiActions[n.Perm]
		}
		if !visible {
			continue
		}
		cp := &MenuNode{
			Key:      n.Key,
			Title:    n.Title,
			Icon:     n.Icon,
			Perm:     n.Perm,
			Children: children,
		}
		out = append(out, cp)
	}
	return out
}
