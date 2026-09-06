package resource

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 枚举选项（与 pkg/catalog.Option 同源）。
type CatalogOption = catalog.Option

// ResourceCatalog 资源模块字典目录（静态定义，与 enum/status 同源）。
type ResourceCatalog struct {
	Vendors         []*CatalogOption `json:"vendors" description:"厂商选项"`
	Types           []*CatalogOption `json:"types" description:"类型枚举"`
	Categories      []*CatalogOption `json:"categories" description:"产品细分"`
	Phases          []*CatalogOption `json:"phases" description:"阶段枚举"`
	PhaseTooltip    string           `json:"phase_tooltip,omitempty" description:"阶段提示文案"`
	Restricts       []*CatalogOption `json:"restricts" description:"限制态"`
	ChargeTypes     []*CatalogOption `json:"charge_types" description:"计费类型"`
	RenewFlags      []*CatalogOption `json:"renew_flags" description:"续费策略"`
	Sources         []*CatalogOption `json:"sources" description:"来源枚举"`
	AllocModes      []*CatalogOption `json:"alloc_modes" description:"分配模式"`
	UsageModes      []*CatalogOption `json:"usage_modes" description:"用法枚举"`
	AddressScopes   []*CatalogOption `json:"address_scopes" description:"地址范围"`
	AddressFamilies []*CatalogOption `json:"address_families" description:"地址族"`
}

func opt(value, label string, desc ...string) *CatalogOption {
	if len(desc) > 0 {
		return catalog.Opt(value, label, catalog.Desc(desc[0]))
	}
	return catalog.Opt(value, label)
}

// DefaultResourceCatalog 返回内置资源字典（前后端共用此契约，避免双份维护）。
func DefaultResourceCatalog() *ResourceCatalog {
	return &ResourceCatalog{
		Vendors: []*CatalogOption{
			opt(string(VENDOR_TENCENT), "腾讯云"),
			opt(string(VENDOR_ALIYUN), "阿里云"),
			opt(string(VENDOR_HUAWEI), "华为云"),
			opt(string(VENDOR_AWS), "AWS"),
			opt(string(VENDOR_AZURE), "Azure"),
			opt(string(VENDOR_GCP), "GCP"),
			opt(string(VENDOR_IDC), "自建 IDC"),
			opt(string(VENDOR_OTHER), "其他"),
		},
		Types: []*CatalogOption{
			opt(string(TYPE_VM), "云主机", "含轻量 / CVM / ECS 等"),
			opt(string(TYPE_RDS), "云数据库"),
			opt(string(TYPE_REDIS), "缓存"),
			opt(string(TYPE_MONGODB), "MongoDB"),
			opt(string(TYPE_BUCKET), "对象存储"),
			opt(string(TYPE_DISK), "云硬盘"),
			opt(string(TYPE_LB), "负载均衡"),
			opt(string(TYPE_EIP), "弹性 IP"),
			opt(string(TYPE_DOMAIN), "域名"),
			opt(string(TYPE_DATABASE), "逻辑库"),
			opt(string(TYPE_OTHER), "其他"),
		},
		Categories: []*CatalogOption{
			opt(CATEGORY_LIGHTHOUSE, "轻量应用服务器"),
			opt(CATEGORY_CVM, "云服务器 CVM"),
			opt(CATEGORY_ECS, "云服务器 ECS"),
		},
		Phases: []*CatalogOption{
			catalog.Opt(string(PHASE_PENDING), "创建中",
				catalog.Hint("云侧正在创建实例"),
				catalog.Detail("实例已提交创建，规格与网络尚未就绪。一般会进入「开机中」或直接到「运行中」；创建失败则为「失败」。"),
			),
			catalog.Opt(string(PHASE_STARTING), "开机中",
				catalog.Hint("正在启动"),
				catalog.Detail("实例从关机/创建态启动中，尚未对外提供服务。完成后进入「运行中」。"),
			),
			catalog.Opt(string(PHASE_RUNNING), "运行中",
				catalog.Hint("正常服役"),
				catalog.Detail("实例已启动并可访问。关机、重启、销毁等操作会离开此态。"),
			),
			catalog.Opt(string(PHASE_STOPPING), "关机中",
				catalog.Hint("正在关机"),
				catalog.Detail("已发起关机，实例正在停止中。完成后进入「已关机」。"),
			),
			catalog.Opt(string(PHASE_STOPPED), "已关机",
				catalog.Hint("已停止，可再开机"),
				catalog.Detail("实例已停止，不计运行中负载。可开机回到「运行中」，或销毁进入「销毁中」。"),
			),
			catalog.Opt(string(PHASE_REBOOTING), "重启中",
				catalog.Hint("正在重启"),
				catalog.Detail("实例重启过程中短暂不可用，完成后回到「运行中」。"),
			),
			catalog.Opt(string(PHASE_FAILED), "失败",
				catalog.Hint("创建或启动失败"),
				catalog.Detail("创建/启动未成功。可查看资源「状态说明」中的云商原文；通常需在云侧排查后重建或重试。"),
			),
			catalog.Opt(string(PHASE_TERMINATING), "销毁中",
				catalog.Hint("正在销毁"),
				catalog.Detail("实例正在删除/回收，不可再作为运行目标。完成后标记为「已删除」。"),
			),
			catalog.Opt(string(PHASE_DELETED), "已删除",
				catalog.Hint("云侧已不存在"),
				catalog.Detail("云侧实例已删除；平台保留记录便于审计。同步时若云侧查无此实例也会落到此态。"),
			),
			catalog.Opt(string(PHASE_FREEZING), "冻结中",
				catalog.Hint("因欠费/管控被冻结"),
				catalog.Detail("实例因欠费、违规或管控被冻结，服务受限。解除原因后通常可恢复到「运行中」或「已关机」。"),
			),
			catalog.Opt(string(PHASE_RESCUE), "救援模式",
				catalog.Hint("排障专用模式"),
				catalog.Detail("处于救援/维护模式（含进入或退出过程），用于系统盘修复等排障，非正常业务服役态。"),
			),
			catalog.Opt(string(PHASE_UNKNOWN), "未知",
				catalog.Hint("未能映射的云侧状态"),
				catalog.Detail("同步得到的状态未能映射到统一运行态，或尚未采集到状态。可查看「状态说明」中的云商原文，并尝试重新同步。"),
			),
		},
		PhaseTooltip: "跨云统一运行态：创建中 → 开机中 → 运行中 ⇄ 已关机；重启/关机中为过渡态；失败、销毁、冻结、救援为特殊态。",
		Restricts: []*CatalogOption{
			opt(string(RESTRICT_NORMAL), "正常"),
			opt(string(RESTRICT_NETWORK_RESTRICT), "网络封禁"),
			opt(string(RESTRICT_UNKNOWN), "未知"),
		},
		ChargeTypes: []*CatalogOption{
			opt(string(CHARGE_PREPAID), "预付费"),
			opt(string(CHARGE_POSTPAID), "后付费"),
			opt(string(CHARGE_UNKNOWN), "未知"),
		},
		RenewFlags: []*CatalogOption{
			opt(string(RENEW_AUTO), "自动续费"),
			opt(string(RENEW_MANUAL), "手动续费"),
			opt(string(RENEW_NONE), "不续费"),
			opt(string(RENEW_UNKNOWN), "未知"),
		},
		Sources: []*CatalogOption{
			opt(string(SOURCE_SYNC), "同步"),
			opt(string(SOURCE_MANUAL), "手动"),
		},
		AllocModes: []*CatalogOption{
			opt(string(ALLOC_NONE), "未分配"),
			opt(string(ALLOC_AUTO), "自动"),
			opt(string(ALLOC_MANUAL), "手动"),
			opt(string(ALLOC_CONFLICT), "冲突"),
		},
		UsageModes: []*CatalogOption{
			opt(string(USAGE_SHARED), "公用"),
			opt(string(USAGE_EXCLUSIVE), "应用独占"),
		},
		AddressScopes: []*CatalogOption{
			opt(string(ADDRESS_PRIVATE), "内网"),
			opt(string(ADDRESS_PUBLIC), "公网"),
		},
		AddressFamilies: []*CatalogOption{
			opt(string(ADDRESS_IPV4), "IPv4"),
			opt(string(ADDRESS_IPV6), "IPv6"),
		},
	}
}

// LabelOf 在选项列表中查找展示名；未命中返回原值或 fallback。
func LabelOf(options []*CatalogOption, value, fallback string) string {
	return catalog.LabelOf(options, value, fallback)
}
