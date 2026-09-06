package application

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogResponse 应用/服务字典（GET /application/catalog）。
type CatalogResponse struct {
	Criticalities []*catalog.Option `json:"criticalities" description:"关键级枚举"`
	Statuses       []*catalog.Option `json:"statuses" description:"状态枚举"`
}

func DefaultCatalog() *CatalogResponse {
	return &CatalogResponse{
		Criticalities: CriticalityOptions(),
		Statuses:       StatusOptions(),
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
