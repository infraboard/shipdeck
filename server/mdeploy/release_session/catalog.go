package releasesession

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type CatalogOption = catalog.Option

type ReleaseSessionCatalog struct {
	SessionTypes      []*CatalogOption    `json:"session_types" description:"会话类型"`
	SessionStatuses   []*CatalogOption    `json:"session_statuses" description:"会话状态"`
	SessionActions    []*CatalogOption    `json:"session_actions" description:"会话动作"`
	SessionTypeGuides []*SessionTypeGuide `json:"session_type_guides,omitempty" description:"会话类型指引"`
	SessionTooltip    string              `json:"session_tooltip,omitempty" description:"会话提示"`
	SessionScope      string              `json:"session_scope,omitempty" description:"会话范围选项"`
}

func DefaultReleaseSessionCatalog() *ReleaseSessionCatalog {
	return &ReleaseSessionCatalog{
		SessionTooltip: "一次发布完成服务升级；正式方式为直发、灰度滚动、金丝雀、蓝绿分批或逐台。注意区分：「灰度滚动」（slot_rollout）是正式方式、部署最终状态；「灰度白名单验证」是发布阶段里的临时验证槽（可能回收），两者不是一回事。",
		SessionScope:   "作用域：服务 + 环境 + 泳道（直发可绑单单元）。",
		SessionTypes: []*CatalogOption{
			catalog.Opt(string(SESSION_DIRECT), "直发", catalog.Hint("1 单元；滚动完成升级"),
				catalog.Desc("单槽对外服务 rolling 升级至新版本")),
			catalog.Opt(string(SESSION_BLUE_GREEN), "蓝绿分批", catalog.Hint("2 集群 + 共用 LB，人控每批个数"),
				catalog.Desc("对侧先 +N 验活，通过后主版本 -N；异常则仅撤回本批新增")),
			catalog.Opt(string(SESSION_SLOT_ROLLOUT), "灰度滚动", catalog.Hint("A/B 对等双槽，另一槽上完整新版本，权重放量到 100%"),
				catalog.Desc("正式方式：A/B 对等双槽交替（slot_a/slot_b）。另一槽上完整新版本，权重 0%→100% 后收掉旧槽（部署最终状态）")),
			catalog.Opt(string(SESSION_CANARY), "金丝雀", catalog.Hint("stable 主版本池 + canary 验证槽"),
				catalog.Desc("正式方式：canary 槽小流量抽检 → stable 主版本池升版 → 权重回 0%")),
			catalog.Opt(string(SESSION_GRAY), "灰度白名单验证", catalog.Disabled(true),
				catalog.Hint("由发版策略的会话阶段打开，不能单独新建"),
				catalog.Desc("发布阶段：白名单打在临时验证槽，不切主流量、可能回收")),
			catalog.Opt(string(SESSION_SEQUENTIAL), "逐台", catalog.Hint("1 个 VM 单元，机内逐台"),
				catalog.Desc("VM 实例组 sequential 策略")),
		},
		SessionStatuses: []*CatalogOption{
			catalog.Opt(string(SESSION_STATUS_OPEN), "进行中", catalog.Color("arcoblue"),
				catalog.Hint("部署或流量动作正在执行")),
			catalog.Opt(string(SESSION_STATUS_AWAITING_USER), "等待操作", catalog.Color("gold"),
				catalog.Hint("本场已开，等待你确认验证或标发布成功")),
			catalog.Opt(string(SESSION_STATUS_COMPLETED), "已成功", catalog.Color("green"),
				catalog.Hint("正向已办结，可回滚到开场基线（未被后续发布覆盖时）")),
			catalog.Opt(string(SESSION_STATUS_ROLLING_BACK), "回滚中", catalog.Color("orangered"),
				catalog.Hint("办结后回滚进行中")),
			catalog.Opt(string(SESSION_STATUS_ROLLED_BACK), "已回滚", catalog.Color("gray"),
				catalog.Hint("本场已回到开场基线")),
			catalog.Opt(string(SESSION_STATUS_ROLLBACK_FAILED), "回滚失败", catalog.Color("red"),
				catalog.Hint("办结后回滚未完成，可重试")),
			catalog.Opt(string(SESSION_STATUS_FAILED), "发布失败", catalog.Color("red"),
				catalog.Hint("本场未成功，需看会话或补救")),
			catalog.Opt(string(SESSION_STATUS_CANCELLED), "已取消", catalog.Color("gray"),
				catalog.Hint("本场已取消，不算发布成功")),
		},
		SessionTypeGuides: DefaultSessionTypeGuides(),
		SessionActions: []*CatalogOption{
			catalog.Opt(string(ACTION_DEPLOY_ROLL), "部署", catalog.Hint("首次落地本场制品；产生 ServiceDeploy")),
			catalog.Opt(string(ACTION_DEPLOY_SCALE), "副本调整", catalog.Hint("蓝绿 +N/-N：只改副本、不换镜像")),
			catalog.Opt(string(ACTION_DEPLOY_CONTINUE_BATCH), "继续下一批",
				catalog.Hint("仅分批/逐台：把下一组实例升到新版本")),
			catalog.Opt(string(ACTION_DEPLOY_CONFIG_ONLY), "仅配置", catalog.Hint("config_release_no")),
			catalog.Opt(string(ACTION_SWITCH_TRAFFIC), "切流", catalog.Hint("蓝绿分批 / 灰度白名单验证的逃生纠偏。灰度白名单验证阶段不切主流量")),
			catalog.Opt(string(ACTION_PROMOTE_WEIGHT), "调权", catalog.Hint("金丝雀小流量抽检 / 灰度滚动 A/B 放量到 100%；0% 收回或回滚")),
			catalog.Opt(string(ACTION_APPLY_WHITELIST), "白名单", catalog.Hint("灰度白名单验证阶段")),
			catalog.Opt(string(ACTION_SYNC_GATEWAY_TAG), "同步网关染色",
				catalog.Hint("已停用。命中白名单规则后才盖 x-release-tag"),
				catalog.Disabled(true)),
			catalog.Opt(string(ACTION_SYNC_CAPACITY_WEIGHTS), "同步副本权重", catalog.Hint("蓝绿：按 Ready 占比重写网关权重")),
			catalog.Opt(string(ACTION_SYNC_UNIT_RUNTIME), "同步运行态", catalog.Hint("从集群拉 Ready/Desired，再按 Ready 同步权重；手动兜底")),
			catalog.Opt(string(ACTION_SYNC_LIVE), "同步现场",
				catalog.Hint("统一同步：子部署进度 + 单元 Ready/Desired（蓝绿含权重）。会话页自动轮询走此动作")),
			catalog.Opt(string(ACTION_ACK_VERIFY), "确认验证", catalog.Hint("人工闸门")),
			catalog.Opt(string(ACTION_COMPLETE), "发布成功", catalog.Hint("结束本场；关联流水线继续")),
		},
	}
}
