package deployunit

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// DeployUnitCatalog 部署单元模块字典。
type DeployUnitCatalog struct {
	Statuses          []*CatalogOption       `json:"statuses" description:"状态枚举"`
	Phases            []*CatalogOption       `json:"phases" description:"阶段枚举"`
	CapacityClasses   []*CatalogOption       `json:"capacity_classes,omitempty" description:"容量档位选项"`
	ReleaseShapes     []*CatalogOption       `json:"release_shapes,omitempty" description:"发布形态选项"`
	SlotRoles         []*CatalogOption       `json:"slot_roles,omitempty" description:"槽位角色选项"`
	TrafficProviders  []*CatalogOption       `json:"traffic_providers,omitempty" description:"流量组件选项"`
	LastReleaseOutcomes []*CatalogOption     `json:"last_release_outcomes,omitempty" description:"这次发布结果"`
	WorkloadHealths    []*CatalogOption     `json:"workload_healths,omitempty" description:"列表/摘要健康（由运行态推导，非 live 观测）"`
	// RollbackSupport value = "platform/kind"；kind 为 * 表示该平台全部已适配形态。未列入 = 尚未适配回滚。
	RollbackSupport   []*CatalogOption     `json:"rollback_support,omitempty" description:"已适配版本回滚的 platform/kind"`
	LifecycleTooltip  string                 `json:"lifecycle_tooltip,omitempty" description:"生命周期提示"`
	PhaseTooltip      string                 `json:"phase_tooltip,omitempty" description:"阶段提示文案"`
	ReleaseTooltip    string                 `json:"release_tooltip,omitempty" description:"发布提示"`
	Permissions       *DeployUnitPermissions `json:"permissions,omitempty" description:"权限码说明"`
}

type DeployUnitPermissions struct {
	// Manage 业务运维（biz_ops）或管理员可创建/编辑/删除部署单元及发起运维操作
	Manage bool `json:"manage" description:"Manage 业务运维（biz_ops）或管理员可创建/编辑/删除部署单元及发起运维操作"`
}

// DefaultDeployUnitCatalog 返回内置部署单元字典。
func DefaultDeployUnitCatalog() *DeployUnitCatalog {
	capacityClasses, releaseShapes, slotRoles, trafficProviders := releaseCatalogOptions()
	return &DeployUnitCatalog{
		Statuses:         []*CatalogOption{
			catalog.Opt(string(UNIT_STATUS_ACTIVE), "启用",
				catalog.Hint("管理态：允许运维与发布"),
				catalog.Color("green"),
				catalog.Detail("管理态。单元处于可运维范围：可编辑配置、发起快速部署。与运行态正交——启用并不代表集群侧已有健康工作负载。新建默认启用。可改为「停用」。"),
			),
			catalog.Opt(string(UNIT_STATUS_DISABLED), "停用",
				catalog.Hint("管理态：冻结，不建议再发布"),
				catalog.Color("gray"),
				catalog.Detail("管理态逻辑下线：配置与历史保留，通常不再纳入常规发布。启用→停用时常同步运行态为「已挂起」。不等于已删除，也不保证目标侧副本已销毁。可改回「启用」。"),
			),
			catalog.Opt(string(UNIT_STATUS_DELETING), "删除中",
				catalog.Hint("管理态：正在回收"),
				catalog.Color("orangered"),
				catalog.Detail("删除流程过渡态。平台清理关联配置/记录（及可能的目标侧资源）。勿再部署或编辑；完成后从列表移除。由删除操作自动进入。"),
			),
		},
		Phases: []*CatalogOption{
			catalog.Opt(string(PHASE_PENDING), "待部署",
				catalog.Hint("仅配置，尚未上线"),
				catalog.Color("gray"),
				catalog.Detail("创建后的默认运行态。部署单元只保存配置定义，尚未成功执行过快速部署。对齐「创建 ≠ 部署」：真正上线在发起部署之后。"),
			),
			catalog.Opt(string(PHASE_DEPLOYING), "部署中",
				catalog.Hint("滚动升级 / 首次发布进行中"),
				catalog.Color("arcoblue"),
				catalog.Detail("对应 Kubernetes Deployment 的 Progressing：新版本 ReplicaSet 创建中、旧 Pod 逐步替换。首次部署与常规升级均落此态。结束后进入「正常运行」或「降级/失败」。"),
			),
			catalog.Opt(string(PHASE_RUNNING), "正常运行",
				catalog.Hint("期望副本就绪，服务可用"),
				catalog.Color("green"),
				catalog.Detail("对应 Available / Healthy：ReadyReplicas 达到期望，工作负载稳定服务。这是稳态目标。发起新发布会进入「部署中」。"),
			),
			catalog.Opt(string(PHASE_ROLLING_BACK), "回滚中",
				catalog.Hint("正在回退到上一稳定版本"),
				catalog.Color("orangered"),
				catalog.Detail("主动或自动回滚进行中：流量/副本切回上一成功制品。类似 Deployment 回滚 Progressing。成功后通常回到「正常运行」；失败则可能「降级」或「失败」。"),
			),
			catalog.Opt(string(PHASE_PAUSED), "发布暂停",
				catalog.Hint("等待门禁 / 人工推进"),
				catalog.Color("gold"),
				catalog.Detail("蓝绿切流、金丝雀晋级、分批审批等门禁等待中。工作负载可能部分已更新。推进或取消后进入部署中/运行/失败等后续态。"),
			),
			catalog.Opt(string(PHASE_DEGRADED), "降级运行",
				catalog.Hint("仍可服务，但未达期望"),
				catalog.Color("orangered"),
				catalog.Detail("对应 Argo Degraded / Deployment 部分可用：仍有就绪副本承接流量，但 Ready < Desired，或新版本失败后旧版本兜底。需排查发布记录与实例健康，可继续发布修复或回滚。"),
			),
			catalog.Opt(string(PHASE_FAILED), "部署失败",
				catalog.Hint("基本不可用，需介入"),
				catalog.Color("red"),
				catalog.Detail("发布失败且几乎无可用副本（或观测为故障）。对应 ReplicaFailure / Failed。应查看部署记录与 Pipeline，重新部署或回滚；勿与「降级运行」混淆——后者仍有流量兜底。"),
			),
			catalog.Opt(string(PHASE_STOPPED), "已停止",
				catalog.Hint("副本为 0，工作负载对象仍在"),
				catalog.Color("gray"),
				catalog.Detail("K8s：Deployment 仍在，replicas=0（停服未删对象）。配置与历史保留，扩容或再次部署可回到「部署中/正常运行」。区别于「已释放」（Deployment 已删除）与「待部署」（从未上线）。"),
			),
			catalog.Opt(string(PHASE_RELEASED), "已释放",
				catalog.Hint("目标侧对象已删除，配置与记录仍保留"),
				catalog.Color("magenta"),
				catalog.Detail("K8s：Deployment 已不存在（或实例已全部回收）。部署单元配置、部署记录仍保留，便于审计与再次快速部署。不等于删除部署单元。再次发起部署后进入「部署中」。"),
			),
			catalog.Opt(string(PHASE_SUSPENDED), "已挂起",
				catalog.Hint("管理停用导致的运行挂起"),
				catalog.Color("gray"),
				catalog.Detail("通常由管理态「停用」触发：不再纳入常规发布与健康目标。恢复启用后，按实际副本/最近部署结果回到待部署、正常运行或降级等态。"),
			),
			catalog.Opt(string(PHASE_UNKNOWN), "未知",
				catalog.Hint("无法观测或未映射"),
				catalog.Color("gray"),
				catalog.Detail("同步/探活结果无法映射到统一运行态，或尚未采集。可刷新实例同步、查看 phase_message，或对照最近一次部署记录。"),
			),
		},
		LifecycleTooltip: "管理态：启用 ⇄ 停用；删除进入「删除中」。与运行态正交——启用只表示允许运维，不代表已健康上线。",
		PhaseTooltip:     "运行态（K8s）：待部署 → 部署中 → 正常运行；副本为 0 为已停止（Deployment 仍在）；Deployment 删除后为已释放（单元与记录保留）。创建默认待部署。",
		ReleaseTooltip:   "发布档案描述槽位角色（standard/validation、蓝绿/多槽等）；宏观流程可由 Pipeline 编排，切流/放量在发布会话内人工推进；半泳道详情会提示 lane_integrity。",
		CapacityClasses:  capacityClasses,
		ReleaseShapes:    releaseShapes,
		SlotRoles:        slotRoles,
		TrafficProviders: trafficProviders,
		WorkloadHealths: []*CatalogOption{
			catalog.Opt(string(WORKLOAD_HEALTH_HEALTHY), "健康",
				catalog.Color("green"),
				catalog.Hint("就绪达到期望"),
			),
			catalog.Opt(string(WORKLOAD_HEALTH_DEGRADED), "降级",
				catalog.Color("orangered"),
				catalog.Hint("仍可服务，但未达期望"),
			),
			catalog.Opt(string(WORKLOAD_HEALTH_FAILED), "失败",
				catalog.Color("red"),
				catalog.Hint("基本不可用"),
			),
			catalog.Opt(string(WORKLOAD_HEALTH_PROGRESSING), "发布中",
				catalog.Color("arcoblue"),
				catalog.Hint("滚动或门禁等待"),
			),
			catalog.Opt(string(WORKLOAD_HEALTH_ABSENT), "未在跑",
				catalog.Color("gray"),
				catalog.Hint("待部署、已停止、已释放或已挂起"),
			),
			catalog.Opt(string(WORKLOAD_HEALTH_UNKNOWN), "未知",
				catalog.Color("gray"),
			),
		},
		RollbackSupport: []*CatalogOption{
			catalog.Opt("k8s/deployment", "K8s Deployment",
				catalog.Hint("按目标快照滚动更新"),
			),
			catalog.Opt("k8s/statefulset", "K8s StatefulSet",
				catalog.Hint("有序滚动，不改 recreate"),
			),
			catalog.Opt("vm/*", "虚拟机（全部形态）",
				catalog.Hint("按目标包逐台推进"),
			),
		},
		LastReleaseOutcomes: []*CatalogOption{
			catalog.Opt(LAST_RELEASE_SUCCEEDED, "发布成功",
				catalog.Color("green"),
				catalog.Hint("最近一次发布会话已办结"),
			),
			catalog.Opt(LAST_RELEASE_FAILED, "发布失败",
				catalog.Color("red"),
				catalog.Hint("最近一次发布未成功"),
			),
			catalog.Opt(LAST_RELEASE_CANCELLED, "发布已取消",
				catalog.Color("orangered"),
			),
			catalog.Opt(LAST_RELEASE_IN_PROGRESS, "发布中",
				catalog.Color("arcoblue"),
			),
			catalog.Opt(LAST_RELEASE_ROLLED_BACK, "已回滚到基线",
				catalog.Color("orangered"),
				catalog.Hint("最近动作是按发版前基线回滚，不是正向发布成功"),
			),
		},
	}
}
