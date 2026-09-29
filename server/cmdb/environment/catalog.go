package environment

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// EnvironmentCatalog 环境模块字典（类型/用途/厂商/生命周期等）。
type EnvironmentCatalog struct {
	Types                 []*CatalogOption             `json:"types" description:"类型枚举"`
	VerifyAccountEnvTypes []*CatalogOption             `json:"verify_account_env_types" description:"回归账号可绑定的环境类型"`
	Purposes              []*CatalogOption             `json:"purposes" description:"purposes"`
	Providers             []*CatalogOption             `json:"providers" description:"提供方列表"`
	Statuses              []*CatalogOption             `json:"statuses" description:"状态枚举"`
	StatusTransitions     map[string][]string          `json:"status_transitions" description:"status transitions"`
	DeprecationPolicies   []*CatalogOption             `json:"deprecation_policies" description:"deprecation policies"`
	ResourceReleases      []*CatalogOption             `json:"resource_releases" description:"resource releases"`
	Visibilities          []*CatalogOption             `json:"visibilities" description:"可见性"`
	SodRoles              []*CatalogOption             `json:"sod_roles" description:"发版 SoD 可选空间角色"`
	GovernanceByType      map[string]*GovernancePreset `json:"governance_by_type" description:"按环境类型的治理默认值"`
	LifecycleTooltip      string                       `json:"lifecycle_tooltip,omitempty" description:"lifecycle tooltip"`
}

// GovernancePreset 某环境类型下的治理开关默认（创建 / 切换类型时套用）。
type GovernancePreset struct {
	IsProduction    bool   `json:"is_production"`
	RequireApproval bool   `json:"require_approval"`
	AllowDebug      bool   `json:"allow_debug"`
	LockProduction  bool   `json:"lock_production,omitempty" description:"生产级开关是否锁定为 true（prod/dr）"`
	Hint            string `json:"hint,omitempty" description:"表单旁提示"`
}

// GovernancePresetForType 返回类型对应的治理默认；未知类型按开发环境处理。
func GovernancePresetForType(t TYPE) *GovernancePreset {
	switch TYPE(strings.ToLower(strings.TrimSpace(string(t)))) {
	case TYPE_PROD:
		return &GovernancePreset{
			IsProduction: true, RequireApproval: true, AllowDebug: false, LockProduction: true,
			Hint: "生产：强制生产级，默认需审批、关闭调试",
		}
	case TYPE_DR:
		return &GovernancePreset{
			IsProduction: true, RequireApproval: true, AllowDebug: false, LockProduction: true,
			Hint: "灾备：按生产级治理，默认需审批、关闭调试",
		}
	case TYPE_PRE:
		return &GovernancePreset{
			IsProduction: true, RequireApproval: true, AllowDebug: false,
			Hint: "预发：准生产治理，默认生产级、需审批、关闭调试",
		}
	case TYPE_STAGING:
		return &GovernancePreset{
			IsProduction: false, RequireApproval: false, AllowDebug: true,
			Hint: "集成：非生产，默认免审批、可调试",
		}
	case TYPE_TEST:
		return &GovernancePreset{
			IsProduction: false, RequireApproval: false, AllowDebug: true,
			Hint: "测试：非生产，默认免审批、可调试",
		}
	default: // TYPE_DEV 及其他
		return &GovernancePreset{
			IsProduction: false, RequireApproval: false, AllowDebug: true,
			Hint: "开发：非生产，默认免审批、可调试",
		}
	}
}

func defaultGovernanceByType() map[string]*GovernancePreset {
	out := make(map[string]*GovernancePreset, 6)
	for _, t := range []TYPE{TYPE_DEV, TYPE_TEST, TYPE_STAGING, TYPE_PRE, TYPE_PROD, TYPE_DR} {
		out[string(t)] = GovernancePresetForType(t)
	}
	return out
}

// DefaultEnvironmentCatalog 返回内置环境字典。
func DefaultEnvironmentCatalog() *EnvironmentCatalog {
	transitions := make(map[string][]string, len(AllowedStatusTransitions))
	for from, tos := range AllowedStatusTransitions {
		next := make([]string, 0, len(tos))
		for _, t := range tos {
			next = append(next, string(t))
		}
		transitions[string(from)] = next
	}

	return &EnvironmentCatalog{
		Types: []*CatalogOption{
			catalog.Opt(string(TYPE_DEV), "开发"),
			catalog.Opt(string(TYPE_TEST), "测试"),
			catalog.Opt(string(TYPE_STAGING), "集成"),
			catalog.Opt(string(TYPE_PRE), "预发"),
			catalog.Opt(string(TYPE_PROD), "生产"),
			catalog.Opt(string(TYPE_DR), "灾备"),
		},
		VerifyAccountEnvTypes: []*CatalogOption{
			catalog.Opt(string(TYPE_TEST), "测试"),
			catalog.Opt(string(TYPE_PRE), "预发"),
			catalog.Opt(string(TYPE_PROD), "生产"),
		},
		// Purposes：group 对齐 type；空 group 表示各类型通用
		Purposes: []*CatalogOption{
			catalog.Opt(string(PURPOSE_GENERAL), "通用",
				catalog.Hint("未细分用途"),
				catalog.Group(""),
			),
			catalog.Opt(string(PURPOSE_FEATURE), "特性开发",
				catalog.Hint("日常特性联调"),
				catalog.Group(string(TYPE_DEV)),
			),
			catalog.Opt(string(PURPOSE_SANDBOX), "沙箱实验",
				catalog.Hint("可随时重建的实验环境"),
				catalog.Group(string(TYPE_DEV)),
			),
			catalog.Opt(string(PURPOSE_BUSINESS), "业务测试",
				catalog.Hint("功能与业务回归验证"),
				catalog.Group(string(TYPE_TEST)),
			),
			catalog.Opt(string(PURPOSE_LOADTEST), "压测",
				catalog.Hint("性能与容量压测，建议与业务测试隔离"),
				catalog.Group(string(TYPE_TEST)),
			),
			catalog.Opt(string(PURPOSE_INTEGRATION), "联调集成",
				catalog.Hint("多服务联调 / 集成验证"),
				catalog.Group(string(TYPE_STAGING)),
			),
			catalog.Opt(string(PURPOSE_UAT), "验收",
				catalog.Hint("业务方验收 / UAT"),
				catalog.Group(string(TYPE_PRE)),
			),
			catalog.Opt(string(PURPOSE_CANARY), "灰度",
				catalog.Hint("小流量灰度发布"),
				catalog.Group(string(TYPE_PROD)),
			),
			catalog.Opt(string(PURPOSE_ONLINE), "正式在线",
				catalog.Hint("正式对外流量"),
				catalog.Group(string(TYPE_PROD)),
			),
			catalog.Opt(string(PURPOSE_STANDBY), "灾备待命",
				catalog.Hint("灾备切换待命"),
				catalog.Group(string(TYPE_DR)),
			),
		},
		Providers: []*CatalogOption{
			catalog.Opt(string(PROVIDER_IDC), "自建 IDC"),
			catalog.Opt(string(PROVIDER_ALIYUN), "阿里云"),
			catalog.Opt(string(PROVIDER_TENCENT), "腾讯云"),
			catalog.Opt(string(PROVIDER_HUAWEI), "华为云"),
			catalog.Opt(string(PROVIDER_AWS), "AWS"),
			catalog.Opt(string(PROVIDER_AZURE), "Azure"),
			catalog.Opt(string(PROVIDER_GCP), "GCP"),
			catalog.Opt(string(PROVIDER_KUBERNETES), "Kubernetes"),
			catalog.Opt(string(PROVIDER_OTHER), "其他"),
		},
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_SETUP), "筹备中",
				catalog.Hint("准备中，不可正式部署"),
				catalog.Detail("创建后的默认状态。正在完成集群、网络、凭证、准入等准备，环境尚未正式服役。不可选为正式部署目标；准备完成后切到「可用」。若中途放弃，可切到「已关闭」再回收资源。"),
			),
			catalog.Opt(string(STATUS_ACTIVE), "可用",
				catalog.Hint("正常服役，可部署"),
				catalog.Detail("正式服役状态。可正常选择并执行部署/发布。需要下线时不可直接关闭，须先进入「即将关闭」做迁移公告与过渡。"),
			),
			catalog.Opt(string(STATUS_SUNSETTING), "即将关闭",
				catalog.Hint("过渡期，须公告迁移"),
				catalog.Detail("计划退役的过渡期。须填写 Markdown 关闭公告、建议迁移环境（及计划关闭时间）。用户选择该环境时会看到公告。资源尚未释放；仍可按策略部署或禁止新建。确认退役后进入「已关闭」。可取消退役回到「可用」。"),
			),
			catalog.Opt(string(STATUS_RETIRED), "已关闭",
				catalog.Hint("禁止部署，资源默认仍在"),
				catalog.Detail("逻辑下线：禁止一切正式部署，但底层资源默认仍保留，便于搬迁、排障或误关挽回。不等于资源已销毁。回收完成后将释放状态设为「已释放/平台不托管」，再归档。可回到「即将关闭」做挽回（不直接回可用）。"),
			),
			catalog.Opt(string(STATUS_ARCHIVED), "已归档",
				catalog.Hint("只读终点，资源已回收"),
				catalog.Detail("生命周期终点：只读保留元数据与历史，不可部署、不可回退状态。进入前必须确认资源已释放或平台不再托管。一般仅用于审计与追溯。"),
			),
		},
		StatusTransitions: transitions,
		DeprecationPolicies: []*CatalogOption{
			catalog.Opt(string(DEPRECATION_WARN), "仅提示（仍可部署）"),
			catalog.Opt(string(DEPRECATION_BLOCK_NEW), "禁止新建部署"),
			catalog.Opt(string(DEPRECATION_BLOCK_ALL), "禁止一切部署"),
		},
		ResourceReleases: []*CatalogOption{
			catalog.Opt(string(RELEASE_NONE), "未释放"),
			catalog.Opt(string(RELEASE_PENDING), "回收中"),
			catalog.Opt(string(RELEASE_RELEASED), "已释放"),
			catalog.Opt(string(RELEASE_EXTERNAL), "平台不托管"),
		},
		Visibilities: []*CatalogOption{
			catalog.Opt(string(VISIBILITY_PUBLIC), "公共"),
			catalog.Opt(string(VISIBILITY_PRIVATE), "私有"),
		},
		SodRoles: []*CatalogOption{
			catalog.Opt(role.ROLE_NS_ADMIN, "空间管理员"),
			catalog.Opt(role.ROLE_BIZ_DEV, "业务开发"),
			catalog.Opt(role.ROLE_BIZ_OPS, "业务运维"),
			catalog.Opt(role.ROLE_BIZ_TEST, "业务测试"),
			catalog.Opt(role.ROLE_MEMBER, "空间成员"),
		},
		GovernanceByType: defaultGovernanceByType(),
		LifecycleTooltip: "生产周期：筹备中 → 可用 → 即将关闭 → 已关闭 → 已归档；不可跳步。新建默认筹备中，完成准备后再切可用",
	}
}
