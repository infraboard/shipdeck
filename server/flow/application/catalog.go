package application

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogResponse 应用/服务字典（GET /application/catalog）。
type CatalogResponse struct {
	Criticalities  []*catalog.Option `json:"criticalities" description:"关键级枚举"`
	Statuses       []*catalog.Option `json:"statuses" description:"状态枚举"`
	SuiteLocations []*catalog.Option `json:"suite_locations" description:"套件位置种类。group=application|service；detail 含 critical 或 high 表示该关键级要标出空位置，含 agent 表示可选 Agent 环境"`
}

func DefaultCatalog() *CatalogResponse {
	return &CatalogResponse{
		Criticalities:  CriticalityOptions(),
		Statuses:       StatusOptions(),
		SuiteLocations: SuiteLocationOptions(),
	}
}

func SuiteLocationOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(SUITE_E2E, "端到端",
			catalog.Group("application"),
			catalog.Detail("critical"),
			catalog.Desc("跨服务的用户旅程。目录留空表示还没配；仓库根目录填 ."),
		),
		catalog.Opt(SUITE_INTEGRATION, "集成",
			catalog.Group("application"),
			catalog.Detail("critical"),
			catalog.Desc("多个服务一起测。可填本仓库子目录，或另一个仓库地址。"),
		),
		catalog.Opt(SUITE_LOADTEST, "压测",
			catalog.Group("application"),
			catalog.Detail("high agent"),
			catalog.Desc("容量与延迟。可指定和构建分开的 Agent 环境。"),
		),
		catalog.Opt(SUITE_SECURITY, "安全",
			catalog.Group("application"),
			catalog.Detail("high agent"),
			catalog.Desc("对着环境入口做安全扫描。构建期的代码扫描不在这里。"),
		),
		catalog.Opt(SUITE_UNIT_TEST, "单元测试",
			catalog.Group("service"),
			catalog.Desc("只告诉构建任务去哪找单测，不进入发版验证。"),
		),
		catalog.Opt(SUITE_FUNCTIONAL, "功能",
			catalog.Group("service"),
			catalog.Desc("这个服务的业务功能，可以带桩。"),
		),
		catalog.Opt(SUITE_API, "接口",
			catalog.Group("service"),
			catalog.Detail("critical"),
			catalog.Desc("这个服务自己的接口契约。"),
		),
	}
}

func StatusOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(STATUS_ACTIVE), "启用", catalog.Color("green")),
		catalog.Opt(string(STATUS_DISABLED), "停用", catalog.Color("gray")),
	}
}

// CriticalityOptions 选档指引（description 供表单旁注；与 artifact DESIGN §12.5.1.1 对齐）。
func CriticalityOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(CRITICALITY_CRITICAL), "核心",
			catalog.Desc("挂了会立刻伤及主业务/资金/合规，须尽快恢复。例：支付、统一账号、核心结算。"),
			catalog.Hint("不能付钱/登录/会资损或违规 → 选核心"),
			catalog.Color("red"),
		),
		catalog.Opt(string(CRITICALITY_HIGH), "高",
			catalog.Desc("重要业务能力，短时中断影响大，但可降级或短时忍受。例：有缓存的订单查询、推送、配置中心。"),
			catalog.Hint("伤核心体验且难降级 → 选高"),
			catalog.Color("orangered"),
		),
		catalog.Opt(string(CRITICALITY_MEDIUM), "中",
			catalog.Desc("常规业务或一般支撑能力；吃不准时的默认档。例：多数微服务、普通管理端 API。"),
			catalog.Hint("常规业务 / 吃不准 → 选中（默认）"),
			catalog.Color("arcoblue"),
		),
		catalog.Opt(string(CRITICALITY_LOW), "低",
			catalog.Desc("内部工具、实验、弱依赖；挂了对主路径影响很小。例：运维小工具、Demo。"),
			catalog.Hint("主要内部用、几乎无感 → 选低"),
			catalog.Color("gray"),
		),
	}
}
