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
		SessionTooltip: "一次会话完成服务升级；直发/蓝绿分批/金丝雀/灰度/逐台，办结时新版本稳态接流。",
		SessionScope:   "作用域：服务 + 环境 + 泳道（直发可绑单单元）。",
		SessionTypes: []*CatalogOption{
			catalog.Opt(string(SESSION_DIRECT), "直发", catalog.Hint("1 单元；滚动完成升级"),
				catalog.Desc("单槽对外服务 rolling 升级至新版本")),
			catalog.Opt(string(SESSION_BLUE_GREEN), "蓝绿分批", catalog.Hint("2 集群 + 共用 LB，人控每批个数"),
				catalog.Desc("对侧先 +N 验活，通过后主版本 -N；异常则仅撤回本批新增")),
			catalog.Opt(string(SESSION_CANARY), "金丝雀", catalog.Hint("slot_a stable + slot_b canary"),
				catalog.Desc("slot_b 先升版→promote_weight 渐进→slot_a 升版→缩 slot_b")),
			catalog.Opt(string(SESSION_GRAY), "灰度发布", catalog.Hint("2 标准槽 A/B，灰度槽自动"),
				catalog.Desc("克隆主流量槽先验→A/B 升版→切流→缩旧；灰度槽随会话创建/释放")),
			catalog.Opt(string(SESSION_SEQUENTIAL), "逐台", catalog.Hint("1 个 VM 单元，机内逐台"),
				catalog.Desc("VM 实例组 sequential 策略")),
		},
		SessionStatuses: []*CatalogOption{
			catalog.Opt(string(SESSION_STATUS_OPEN), "进行中", catalog.Color("arcoblue"),
				catalog.Hint("部署或流量动作正在执行")),
			catalog.Opt(string(SESSION_STATUS_AWAITING_USER), "等待操作", catalog.Color("gold"),
				catalog.Hint("会话已开，放量尚未办结")),
			catalog.Opt(string(SESSION_STATUS_COMPLETED), "已办结", catalog.Color("green"),
				catalog.Hint("本服务在本环境已发完")),
			catalog.Opt(string(SESSION_STATUS_FAILED), "失败", catalog.Color("red"),
				catalog.Hint("发布失败，需看会话或补救")),
			catalog.Opt(string(SESSION_STATUS_CANCELLED), "已取消", catalog.Color("gray"),
				catalog.Hint("会话已取消，不算发完")),
		},
		SessionTypeGuides: DefaultSessionTypeGuides(),
		SessionActions: []*CatalogOption{
			catalog.Opt(string(ACTION_DEPLOY_ROLL), "部署/扩缩", catalog.Hint("产生 ServiceDeploy；可多次分批")),
			catalog.Opt(string(ACTION_DEPLOY_CONTINUE_BATCH), "下一批", catalog.Hint("sequential continue_batch")),
			catalog.Opt(string(ACTION_DEPLOY_CONFIG_ONLY), "仅配置", catalog.Hint("config_release_no")),
			catalog.Opt(string(ACTION_SWITCH_TRAFFIC), "切流", catalog.Hint("灰度离散切换；蓝绿分批可选收尾")),
			catalog.Opt(string(ACTION_PROMOTE_WEIGHT), "调权", catalog.Hint("金丝雀会话；0% 可回滚")),
			catalog.Opt(string(ACTION_APPLY_WHITELIST), "白名单", catalog.Hint("灰度发布")),
			catalog.Opt(string(ACTION_SYNC_GATEWAY_TAG), "同步网关染色", catalog.Hint("APISIX 注入 x-release-tag")),
			catalog.Opt(string(ACTION_ACK_VERIFY), "确认验证", catalog.Hint("人工闸门")),
			catalog.Opt(string(ACTION_COMPLETE), "办结", catalog.Hint("Pipeline 继续")),
		},
	}
}
