package facility

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// CatalogOption 与 pkg/catalog.Option 同源。
type CatalogOption = catalog.Option

// KindGroup 设施类型分组（推荐项计入建设完整度）。
type KindGroup struct {
	Key     string           `json:"key" description:"键"`
	Label   string           `json:"label" description:"标签文案"`
	Hint    string           `json:"hint,omitempty" description:"提示"`
	Options []*CatalogOption `json:"options" description:"选项"`
}

// FacilityCatalog 公共设施字典。
type FacilityCatalog struct {
	KindGroups       []*KindGroup     `json:"kind_groups" description:"kind groups"`
	Kinds            []*CatalogOption `json:"kinds" description:"形态枚举"`
	RecommendedKinds []string         `json:"recommended_kinds" description:"recommended kinds"`
	OptionalKinds    []string         `json:"optional_kinds" description:"optional kinds"`
	Statuses         []*CatalogOption `json:"statuses" description:"状态枚举"`
	Criticalities    []*CatalogOption `json:"criticalities" description:"关键级枚举"`
	Protocols        []*CatalogOption `json:"protocols" description:"protocols"`
	NetworkZones     []*CatalogOption `json:"network_zones" description:"network zones"`
	AuthTypes        []*CatalogOption `json:"auth_types" description:"auth types"`
	AccessLevels     []*CatalogOption `json:"access_levels" description:"access levels"`
	InjectFrom       []*CatalogOption `json:"inject_from" description:"inject from"`
}

// DefaultFacilityCatalog 返回内置设施字典。
func DefaultFacilityCatalog() *FacilityCatalog {
	recommended := []*CatalogOption{
		catalog.Opt(string(KIND_KUBERNETES), "Kubernetes", catalog.Group("recommended"),
			catalog.Desc("环境级集群；一套环境可挂多套，生产建议 ≥2 套同构")),
		catalog.Opt(string(KIND_GATEWAY), "流量网关", catalog.Group("recommended"),
			catalog.Desc("环境南北向入口；实现默认 APISIX")),
		catalog.Opt(string(KIND_SERVICE_REGISTRY), "服务注册中心", catalog.Group("recommended"),
			catalog.Desc("Nacos / Consul / Eureka；应用自选，平台部署时注入连接与染色 tag")),
		catalog.Opt(string(KIND_DNS), "DNS", catalog.Group("recommended"),
			catalog.Desc("权威 DNS / DNSPod API 接入点；Zone 与解析规则由资源中心「域名管理」纳管")),
		catalog.Opt(string(KIND_JUMP_SERVER), "跳板机", catalog.Group("recommended"),
			catalog.Desc("运维登录跳板 / 堡垒入口")),
		catalog.Opt(string(KIND_MONITOR), "监控面板", catalog.Group("recommended"),
			catalog.Desc("Grafana / 云监控等观测入口")),
		catalog.Opt(string(KIND_REGISTRY), "镜像仓库", catalog.Group("recommended"),
			catalog.Desc("Harbor 等环境共享镜像仓库")),
		catalog.Opt(string(KIND_LOG), "日志平台", catalog.Group("recommended"),
			catalog.Desc("集中日志检索与留存入口")),
		catalog.Opt(string(KIND_SECRET_STORE), "密钥托管", catalog.Group("recommended"),
			catalog.Desc("Vault / KMS 等密钥与证书托管")),
	}
	optional := []*CatalogOption{
		catalog.Opt(string(KIND_DATABASE), "数据库", catalog.Group("optional"),
			catalog.Desc("仅登记环境公共库，非业务库")),
		catalog.Opt(string(KIND_CACHE), "缓存 (Redis)", catalog.Group("optional"),
			catalog.Desc("环境共享缓存入口")),
		catalog.Opt(string(KIND_MQ), "消息队列", catalog.Group("optional"),
			catalog.Desc("环境共享 MQ 入口")),
		catalog.Opt(string(KIND_ARTIFACT), "制品库", catalog.Group("optional"),
			catalog.Desc("Nexus / Artifactory 等包仓库产品；不要把 MinIO 登记到这里")),
		catalog.Opt(string(KIND_OBJECT_STORAGE), "环境对象存储", catalog.Group("optional"),
			catalog.Desc("MinIO / S3 / OSS / COS：CI 报告、静态站与包分发；镜像仍用「镜像仓库」")),
		catalog.Opt(string(KIND_CI), "CI/CD", catalog.Group("optional"),
			catalog.Desc("环境关联的流水线 / 构建平台")),
	}
	other := []*CatalogOption{
		catalog.Opt(string(KIND_OTHER), "其他", catalog.Group("other"),
			catalog.Desc("未归类的环境级公共设施")),
	}
	// 平台托管：由系统组件安装**自动登记**，不建议手工新建
	//（agent 的地址/凭证都来自组件安装，手工登记会与安装流程漂移 ✗）。
	platform := []*CatalogOption{
		catalog.Opt(string(KIND_AGENT), "集群代理", catalog.Group("platform"),
			catalog.Desc("集群内任务执行者（shipdeck-agent）；由系统组件安装自动登记，每环境一个")),
	}

	groups := []*KindGroup{
		{Key: "recommended", Label: "推荐公共设施", Hint: "计入建设完整度", Options: recommended},
		{Key: "optional", Label: "可选公共设施", Hint: "不计入完整度；业务自建勿登记", Options: optional},
		{Key: "platform", Label: "平台托管", Hint: "由系统组件安装自动登记", Options: platform},
		{Key: "other", Label: "其他", Options: other},
	}

	kinds := make([]*CatalogOption, 0, len(recommended)+len(optional)+len(platform)+len(other))
	kinds = append(kinds, recommended...)
	kinds = append(kinds, optional...)
	kinds = append(kinds, platform...)
	kinds = append(kinds, other...)

	recKeys := make([]string, 0, len(recommended))
	for _, o := range recommended {
		recKeys = append(recKeys, o.Value)
	}
	optKeys := make([]string, 0, len(optional))
	for _, o := range optional {
		optKeys = append(optKeys, o.Value)
	}

	return &FacilityCatalog{
		KindGroups:       groups,
		Kinds:            kinds,
		RecommendedKinds: recKeys,
		OptionalKinds:    optKeys,
		Statuses: []*CatalogOption{
			catalog.Opt(string(STATUS_ACTIVE), "可用"),
			catalog.Opt(string(STATUS_MAINTENANCE), "维护中"),
			catalog.Opt(string(STATUS_DEPRECATED), "已废弃"),
		},
		Criticalities: []*CatalogOption{
			catalog.Opt(string(CRITICALITY_LOW), "低"),
			catalog.Opt(string(CRITICALITY_MEDIUM), "中"),
			catalog.Opt(string(CRITICALITY_HIGH), "高"),
			catalog.Opt(string(CRITICALITY_CRITICAL), "关键"),
		},
		Protocols: []*CatalogOption{
			catalog.Opt(string(PROTOCOL_HTTPS), "HTTPS"),
			catalog.Opt(string(PROTOCOL_HTTP), "HTTP"),
			catalog.Opt(string(PROTOCOL_SSH), "SSH"),
			catalog.Opt(string(PROTOCOL_TCP), "TCP"),
			catalog.Opt(string(PROTOCOL_UDP), "UDP"),
			catalog.Opt(string(PROTOCOL_GRPC), "gRPC"),
			catalog.Opt(string(PROTOCOL_OTHER), "其他"),
		},
		NetworkZones: []*CatalogOption{
			catalog.Opt(string(ZONE_DMZ), "DMZ"),
			catalog.Opt(string(ZONE_INTRANET), "内网"),
			catalog.Opt(string(ZONE_MANAGEMENT), "管理网"),
			catalog.Opt(string(ZONE_OTHER), "其他"),
		},
		AuthTypes: []*CatalogOption{
			catalog.Opt(string(AUTH_NONE), "无"),
			catalog.Opt(string(AUTH_PASSWORD), "密码"),
			catalog.Opt(string(AUTH_TOKEN), "Token"),
			catalog.Opt(string(AUTH_CERT), "证书"),
			catalog.Opt(string(AUTH_SSO), "SSO"),
			catalog.Opt(string(AUTH_OTHER), "其他"),
		},
		AccessLevels: []*CatalogOption{
			catalog.Opt(string(ACCESS_PUBLIC_READ), "公开只读"),
			catalog.Opt(string(ACCESS_AUTHENTICATED), "需登录"),
			catalog.Opt(string(ACCESS_ADMIN_ONLY), "仅管理员"),
		},
		InjectFrom: []*CatalogOption{
			catalog.Opt(string(INJECT_FROM_ADDRESS), "接入地址"),
			catalog.Opt(string(INJECT_FROM_HOST), "主机"),
			catalog.Opt(string(INJECT_FROM_CONSOLE_URL), "控制台 URL"),
			catalog.Opt(string(INJECT_FROM_CUSTOM), "自定义值"),
		},
	}
}
