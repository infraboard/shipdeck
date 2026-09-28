package instanceops

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// Catalog 实例运维字典（动作、实例状态等）。
type Catalog struct {
	InstanceStatuses []*catalog.Option `json:"instance_statuses" description:"实例状态"`
	UnitActions      []*catalog.Option `json:"unit_actions" description:"单元动作"`
	InstanceActions  []*catalog.Option `json:"instance_actions" description:"实例动作"`
}

func DefaultCatalog() Catalog {
	return Catalog{
		InstanceStatuses: []*catalog.Option{
			catalog.Opt("pending", "等待中", catalog.Color("gray")),
			catalog.Opt("starting", "启动中", catalog.Color("arcoblue")),
			catalog.Opt("running", "运行中", catalog.Color("green")),
			catalog.Opt("unhealthy", "不健康", catalog.Color("orangered")),
			catalog.Opt("stopping", "停止中", catalog.Color("gold")),
			catalog.Opt("stopped", "已停止", catalog.Color("gray")),
			catalog.Opt("failed", "失败", catalog.Color("red")),
			catalog.Opt("terminating", "终止中", catalog.Color("orangered")),
			catalog.Opt("unknown", "未知", catalog.Color("gray")),
		},
		UnitActions: []*catalog.Option{
			catalog.Opt(string(ActionRestart), "重启",
				catalog.Hint("滚动重启工作负载"),
				catalog.Detail("K8s：更新 Deployment restartedAt 触发滚动重启。")),
			catalog.Opt(string(ActionStop), "停止",
				catalog.Hint("副本缩容至 0"),
				catalog.Detail("K8s：Deployment replicas=0，保留对象与部署单元记录。")),
			catalog.Opt(string(ActionScale), "调整副本",
				catalog.Hint("改期望副本并滚动，不开发版单"),
				catalog.Detail("K8s：Scale Deployment，并写回单元期望副本。不换制品。缩到 0 请用「停止」。")),
			catalog.Opt(string(ActionRelease), "释放",
				catalog.Hint("删除目标侧工作负载"),
				catalog.Detail("删除集群 Deployment/实例，部署单元与部署记录保留，运行态标记为「已释放」。")),
			catalog.Opt(string(ActionDelete), "删除单元",
				catalog.Hint("已释放或从未部署时可删"),
				catalog.Detail("须先执行「释放」使运行态为「已释放」，且目标侧无工作负载与实例后，方可删除部署单元。从未部署的「待部署」单元可直接删除。")),
		},
		InstanceActions: []*catalog.Option{
			catalog.Opt(string(ActionRestart), "重启",
				catalog.Hint("删除 Pod 由控制器重建")),
			catalog.Opt(string(ActionStop), "停止",
				catalog.Hint("删除 Pod")),
			catalog.Opt(string(ActionLogs), "日志",
				catalog.Hint("xterm 实时日志")),
			catalog.Opt(string(ActionExec), "终端",
				catalog.Hint("xterm 登录容器")),
		},
	}
}
