package secret

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// SecretCatalog 密钥模块字典。
type SecretCatalog struct {
	Domains              []*CatalogOption `json:"domains" description:"domains"`
	Kinds                []*CatalogOption `json:"kinds" description:"形态枚举"`
	SecurityLevels       []*CatalogOption `json:"security_levels" description:"security levels"`
	AccessModes          []*CatalogOption `json:"access_modes" description:"access modes"`
	ShareModes           []*CatalogOption `json:"share_modes" description:"共享模式枚举"`
	ResourceKinds        []*CatalogOption `json:"resource_kinds" description:"资源种类枚举"`
	StorageEngines       []*CatalogOption `json:"storage_engines" description:"storage engines"`
	RotationModes        []*CatalogOption `json:"rotation_modes" description:"rotation modes"`
	VersionStatuses      []*CatalogOption `json:"version_statuses" description:"version statuses"`
	Statuses             []*CatalogOption `json:"statuses" description:"状态枚举"`
	LifecycleExpiryStates []*CatalogOption `json:"lifecycle_expiry_states" description:"到期状态"`
	NotifyChannels       []*CatalogOption `json:"notify_channels" description:"通知通道"`
	NotifyEventTypes     []*CatalogOption `json:"notify_event_types" description:"通知事件类型"`
	// DefaultEngine 新建 Secret 默认存储引擎（受进程配置影响）
	DefaultEngine string `json:"default_engine" description:"新建默认存储引擎"`
	// VaultConfigured 是否已配置 Vault
	VaultConfigured bool `json:"vault_configured" description:"是否已配置 Vault"`
	// VaultHealthy 最近一次 health 探测是否成功（未启用时为 false）
	VaultHealthy bool `json:"vault_healthy" description:"Vault 是否健康"`
	// VaultAddress 脱敏后的地址（host:port）
	VaultAddress string `json:"vault_address,omitempty" description:"Vault 地址（仅 host:port）"`
}

// CatalogOptions 动态 catalog 选项。
type CatalogOptions struct {
	DefaultEngine   STORAGE_ENGINE
	VaultConfigured bool
	VaultEnabled    bool // Registry 已注册 vault 后端时为 true
	VaultHealthy    bool
	VaultAddress    string
}

// DefaultSecretCatalog 返回内置 Secret 字典。
func DefaultSecretCatalog(opts ...CatalogOptions) *SecretCatalog {
	opt := CatalogOptions{DefaultEngine: STORAGE_APPLICATION}
	if len(opts) > 0 {
		opt = opts[0]
		if opt.DefaultEngine == "" {
			opt.DefaultEngine = STORAGE_APPLICATION
		}
	}
	vaultOpt := catalog.Opt(string(STORAGE_VAULT), "HashiCorp Vault",
		catalog.Desc("密文存外部 Vault KV；需进程配置 [secret.storage.vault]"), catalog.Disabled(true))
	if opt.VaultEnabled {
		desc := "密文存外部 Vault KV v2；版本与回滚走 Vault 真源"
		if opt.VaultAddress != "" {
			desc += "（" + opt.VaultAddress + "）"
		}
		if !opt.VaultHealthy {
			vaultOpt = catalog.Opt(string(STORAGE_VAULT), "HashiCorp Vault（当前不可达）",
				catalog.Desc(desc+"；进程启动探测失败，读写可能失败"))
		} else {
			vaultOpt = catalog.Opt(string(STORAGE_VAULT), "HashiCorp Vault",
				catalog.Desc(desc))
		}
	} else if opt.VaultConfigured {
		vaultOpt = catalog.Opt(string(STORAGE_VAULT), "HashiCorp Vault（未就绪）",
			catalog.Desc("已声明配置但未注册成功，请检查 address / 认证"), catalog.Disabled(true))
	}

	return &SecretCatalog{
		DefaultEngine:   string(NormalizeStorageEngine(opt.DefaultEngine)),
		VaultConfigured: opt.VaultConfigured,
		VaultHealthy:    opt.VaultEnabled && opt.VaultHealthy,
		VaultAddress:    opt.VaultAddress,
		Domains: []*CatalogOption{
			catalog.Opt(string(DOMAIN_DELIVERY), "研发交付",
				catalog.Desc("供 Job / 流水线参数引用；入口在研发交付「凭证管理」。")),
			catalog.Opt(string(DOMAIN_OPS), "运维部署",
				catalog.Desc("供应用配置、公共设施、环境云账号等引用；入口在运维部署「密钥管理」。")),
		},
		Kinds: []*CatalogOption{
			catalog.Opt(KindGeneral, "通用",
				catalog.Desc("未归类或一次性敏感配置；无法判断用途时选此项。")),
			catalog.Opt(KindCloudAccount, "云商账号",
				catalog.Desc("云厂商 AK/SK、STS/角色凭证等。环境「运行平台」可关联此类 Secret；账号 ID 等明文放元数据。")),
			catalog.Opt(KindKubeconfig, "Kubernetes 凭证",
				catalog.Desc("kubeconfig、ServiceAccount Token 等集群访问凭证；通常挂在 kubernetes 公共设施上引用。")),
			catalog.Opt(KindToken, "Token / PAT",
				catalog.Desc("API Token、Personal Access Token、Webhook 签名密钥等短凭证。")),
			catalog.Opt(KindPassword, "密码",
				catalog.Desc("登录密码、基础认证密码等；用户名可放元数据。")),
			catalog.Opt(KindDatabase, "数据库",
				catalog.Desc("MySQL / PostgreSQL / Redis 等数据库账号；用户名、主机、库名放元数据，仅密码放密钥值。")),
			catalog.Opt(KindCertificate, "证书",
				catalog.Desc("TLS/SSL 证书、私钥、CA 等证书材料（整段 PEM 或密钥包）。")),
			catalog.Opt(KindOther, "其他",
				catalog.Desc("不属于以上分类的专用凭证；建议在描述里写清用途。")),
			catalog.Opt(KindReference, "跨空间引用",
				catalog.Desc("一级指针：本地不存密文，指向已显式授权本空间的目标 Secret；不可再引用引用类型。")),
		},
		SecurityLevels: []*CatalogOption{
			catalog.Opt(string(SECURITY_L1), "L1 一般",
				catalog.Hint("开发/调试、非敏感配置"),
				catalog.Desc("敏感度最低。适用于开发调试配置、示例密钥、可随时轮换且泄露影响面小的材料。"),
				catalog.Color("gray")),
			catalog.Opt(string(SECURITY_L2), "L2 内部",
				catalog.Hint("非生产业务凭证"),
				catalog.Desc("仅限组织内部使用。适用于测试/预发等非生产环境业务凭证，泄露可能影响内部系统但通常不直接冲击生产。"),
				catalog.Color("arcoblue")),
			catalog.Opt(string(SECURITY_L3), "L3 机密",
				catalog.Hint("生产业务凭证、普通云子账号"),
				catalog.Desc("生产级敏感。适用于生产业务密钥、普通云子账号/RAM 用户凭证等；需控制可见范围与变更审计。"),
				catalog.Color("orangered")),
			catalog.Opt(string(SECURITY_L4), "L4 绝密",
				catalog.Hint("云主账号/根凭证、生产集群管理凭证"),
				catalog.Desc("最高敏感。适用于云主账号/根凭证、生产集群管理员凭证等；严格最小化授权，泄露可导致全局失控。"),
				catalog.Color("red")),
		},
		AccessModes: []*CatalogOption{
			catalog.Opt(string(ACCESS_OPEN), "开放",
				catalog.Desc("仅 L1 可用；同空间任意资源可取明文")),
			catalog.Opt(string(ACCESS_ALLOWLIST), "白名单",
				catalog.Desc("L2+ 必须；仅命中规则的资源可取明文")),
		},
		ShareModes: []*CatalogOption{
			catalog.Opt(string(SHARE_NONE), "不共享",
				catalog.Desc("不允许其它空间创建对本 Secret 的引用")),
			catalog.Opt(string(SHARE_ALLOWLIST), "授权空间",
				catalog.Desc("仅列出的空间可创建一级指针引用；取明文仍受引用方本空间访问策略约束")),
		},
		ResourceKinds: []*CatalogOption{
			catalog.Opt(string(RESOURCE_JOB), "Job"),
			catalog.Opt(string(RESOURCE_FACILITY), "公共设施"),
			catalog.Opt(string(RESOURCE_ENVIRONMENT), "环境"),
			catalog.Opt(string(RESOURCE_APPLICATION), "应用"),
			catalog.Opt(string(RESOURCE_PIPELINE), "流水线"),
			catalog.Opt(string(RESOURCE_SERVICE_ACCOUNT), "服务账号"),
			catalog.Opt(string(RESOURCE_DEPLOY_UNIT), "部署单元"),
			catalog.Opt(string(RESOURCE_ASSISTANT), "AI 助手"),
		},
		StorageEngines: []*CatalogOption{
			catalog.Opt(string(STORAGE_APPLICATION), "应用内加密（数据库存储）",
				catalog.Desc("使用平台密钥加密后写入数据库")),
			vaultOpt,
			catalog.Opt(string(STORAGE_KMS), "云 KMS（预留）",
				catalog.Desc("密文由云厂商 KMS 托管，尚未对接"), catalog.Disabled(true)),
		},
		RotationModes: []*CatalogOption{
			catalog.Opt(string(ROTATION_MANUAL), "手动"),
			catalog.Opt(string(ROTATION_AUTOMATIC), "自动（Job + 定时调度）"),
		},
		VersionStatuses: []*CatalogOption{
			catalog.Opt(string(VERSION_CURRENT), "当前"),
			catalog.Opt(string(VERSION_PREVIOUS), "上一版"),
			catalog.Opt(string(VERSION_RETIRED), "已退役"),
		},
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_ACTIVE), "启用"),
			catalog.Opt(string(STATUS_PENDING), "待补值", catalog.Desc("占位 Secret，无密文，不可被取用")),
			catalog.Opt(string(STATUS_INACTIVE), "停用"),
		},
		LifecycleExpiryStates: []*CatalogOption{
			catalog.Opt(ExpiryStateNone, "无到期"),
			catalog.Opt(ExpiryStateOK, "有效期内"),
			catalog.Opt(ExpiryStateRemind, "临期"),
			catalog.Opt(ExpiryStateOverdue, "已过期"),
		},
		NotifyChannels: []*CatalogOption{
			catalog.Opt(NotifyChannelInApp, "站内通知"),
			catalog.Opt(NotifyChannelWebhook, "Webhook"),
		},
		NotifyEventTypes: []*CatalogOption{
			catalog.Opt(NotifyEventExpiryRemind, "临期提醒"),
			catalog.Opt(NotifyEventExpiryOverdue, "逾期提醒"),
			catalog.Opt(NotifyEventExpiryEscalated, "逾期升级"),
			catalog.Opt(NotifyEventPendingStale, "待补值滞留"),
			catalog.Opt(NotifyEventRefTargetRemind, "引用目标临期"),
			catalog.Opt(NotifyEventRefTargetOverdue, "引用目标逾期"),
			catalog.Opt(NotifyEventRotationUpcoming, "自动轮转预告"),
			catalog.Opt(NotifyEventRotationSucceeded, "轮转成功"),
			catalog.Opt(NotifyEventRotationFailed, "轮转失败"),
			catalog.Opt(NotifyEventRotationIncomplete, "轮转空转"),
			catalog.Opt(NotifyEventCreated, "密钥创建"),
			catalog.Opt(NotifyEventValueChanged, "密文变更"),
			catalog.Opt(NotifyEventDeleted, "密钥删除"),
			catalog.Opt(NotifyEventInactive, "密钥停用"),
			catalog.Opt(NotifyEventReactivated, "密钥启用"),
		},
	}
}
