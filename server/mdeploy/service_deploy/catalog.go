package servicedeploy

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type ServiceDeployCatalog struct {
	Intents          []*catalog.Option `json:"intents" description:"部署意图"`
	Statuses         []*catalog.Option `json:"statuses" description:"部署记录状态（分组：forward / rollback）"`
	DeploySources    []*catalog.Option `json:"deploy_sources" description:"部署来源"`
	RollbackBlockers []*catalog.Option `json:"rollback_blockers" description:"回滚阻断码"`
}

func DefaultServiceDeployCatalog() *ServiceDeployCatalog {
	return &ServiceDeployCatalog{
		Intents: []*catalog.Option{
			catalog.Opt(string(DEPLOY_INTENT_FORWARD), "版本升级", catalog.Group("forward")),
			catalog.Opt(string(DEPLOY_INTENT_ROLLBACK), "版本回滚", catalog.Group("rollback")),
		},
		Statuses: []*catalog.Option{
			catalog.Opt(string(DEPLOY_STATUS_PENDING), "待升级", catalog.Group("forward"), catalog.Color("gray")),
			catalog.Opt(string(DEPLOY_STATUS_RUNNING), "升级中", catalog.Group("forward"), catalog.Color("arcoblue")),
			catalog.Opt(string(DEPLOY_STATUS_PAUSED), "升级暂停", catalog.Group("forward"), catalog.Color("gold")),
			catalog.Opt(string(DEPLOY_STATUS_SUCCESS), "升级成功", catalog.Group("forward"), catalog.Color("green")),
			catalog.Opt(string(DEPLOY_STATUS_FAILED), "升级失败", catalog.Group("forward"), catalog.Color("red")),
			catalog.Opt(string(DEPLOY_STATUS_CANCELLED), "升级已取消", catalog.Group("forward"), catalog.Color("gray")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLBACK_PENDING), "待回滚", catalog.Group("rollback"), catalog.Color("gray")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLING_BACK), "回滚中", catalog.Group("rollback"), catalog.Color("arcoblue")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLBACK_PAUSED), "回滚暂停", catalog.Group("rollback"), catalog.Color("gold")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLBACK_SUCCESS), "回滚成功", catalog.Group("rollback"), catalog.Color("orangered")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLBACK_FAILED), "回滚失败", catalog.Group("rollback"), catalog.Color("red")),
			catalog.Opt(string(DEPLOY_STATUS_ROLLBACK_CANCELLED), "回滚已取消", catalog.Group("rollback"), catalog.Color("gray")),
		},
		DeploySources: []*catalog.Option{
			catalog.Opt("direct", "直发"),
			catalog.Opt("blueprint", "蓝图"),
			catalog.Opt("application_release", "发版单"),
			catalog.Opt("breakglass", "紧急上线"),
			catalog.Opt("operate", "运行面维护"),
			catalog.Opt("rollback", "版本回滚"),
		},
		RollbackBlockers: []*catalog.Option{
			catalog.Opt("no_diff", "制品与配置与目标相同，这不是版本回滚"),
			catalog.Opt("in_flight", "已有进行中的升级或回滚"),
			catalog.Opt("active_session", "请先办结或取消发布会话"),
			catalog.Opt("window", "当前不在变更窗口内"),
			catalog.Opt("unsupported", "该形态尚未适配回滚"),
			catalog.Opt("no_permission", "没有回滚权限"),
			catalog.Opt("no_target", "没有可回的版本"),
			catalog.Opt("snapshot_missing", "该记录没有钉住的制品 digest，不能作为回滚目标"),
			catalog.Opt("artifact_unavailable", "目标制品已不可拉取"),
		},
	}
}
