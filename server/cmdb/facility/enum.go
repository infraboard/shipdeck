package facility

// KIND 公共设施类型
type KIND string

func (k KIND) String() string { return string(k) }

const (
	KIND_DNS          KIND = "dns"
	KIND_JUMP_SERVER  KIND = "jump_server"
	KIND_MONITOR      KIND = "monitor"
	KIND_REGISTRY     KIND = "registry"
	KIND_LOG          KIND = "log"
	KIND_ARTIFACT     KIND = "artifact"
	KIND_CI           KIND = "ci"
	KIND_SECRET_STORE KIND = "secret_store"
	// KIND_KUBERNETES 运行面 K8s（一套环境可挂多套同构集群）
	KIND_KUBERNETES KIND = "kubernetes"
	// KIND_GATEWAY 流量面入口（默认每环境一套公共 APISIX；可加空间独占）
	KIND_GATEWAY KIND = "gateway"
	// KIND_SERVICE_REGISTRY 服务注册 / 发现（Nacos / Consul / Eureka）
	KIND_SERVICE_REGISTRY KIND = "service_registry"
	// KIND_OBJECT_STORAGE 环境对象存储（MinIO / S3 兼容）；CI 报告等 blob，非镜像
	KIND_OBJECT_STORAGE KIND = "object_storage"
	// 可选公共中间件（不计入建设完整度）
	KIND_DATABASE KIND = "database"
	KIND_CACHE    KIND = "cache"
	KIND_MQ       KIND = "mq"
	// KIND_AGENT 集群内任务执行者（每环境一个，由系统组件安装自动登记）。
	//
	// 它**不是**手工登记的普通设施：地址由组件安装推导（集群内 Service），
	// 凭证直接引用组件声明的密钥（见 system_component.CredentialSecretName ✓），
	// 平台也**无需入向到达它**（agent 主动外拨回连 ✓）⇒ 不参与探活。
	KIND_AGENT KIND = "agent"
	KIND_OTHER KIND = "other"
)

// STATUS 设施自身可用性（≠ 环境生命周期）
type STATUS string

func (s STATUS) String() string { return string(s) }

const (
	STATUS_ACTIVE      STATUS = "active"
	STATUS_MAINTENANCE STATUS = "maintenance"
	STATUS_DEPRECATED  STATUS = "deprecated"
)

// CRITICALITY 对业务影响程度
type CRITICALITY string

func (c CRITICALITY) String() string { return string(c) }

const (
	CRITICALITY_LOW      CRITICALITY = "low"
	CRITICALITY_MEDIUM   CRITICALITY = "medium"
	CRITICALITY_HIGH     CRITICALITY = "high"
	CRITICALITY_CRITICAL CRITICALITY = "critical"
)

// PROTOCOL 接入协议
type PROTOCOL string

func (p PROTOCOL) String() string { return string(p) }

const (
	PROTOCOL_HTTPS PROTOCOL = "https"
	PROTOCOL_HTTP  PROTOCOL = "http"
	PROTOCOL_SSH   PROTOCOL = "ssh"
	PROTOCOL_TCP   PROTOCOL = "tcp"
	PROTOCOL_UDP   PROTOCOL = "udp"
	PROTOCOL_GRPC  PROTOCOL = "grpc"
	PROTOCOL_OTHER PROTOCOL = "other"
)

// NETWORK_ZONE 网络分区
type NETWORK_ZONE string

func (z NETWORK_ZONE) String() string { return string(z) }

const (
	ZONE_DMZ        NETWORK_ZONE = "dmz"
	ZONE_INTRANET   NETWORK_ZONE = "intranet"
	ZONE_MANAGEMENT NETWORK_ZONE = "management"
	ZONE_OTHER      NETWORK_ZONE = "other"
)

// AUTH_TYPE 认证方式
type AUTH_TYPE string

func (a AUTH_TYPE) String() string { return string(a) }

const (
	AUTH_NONE     AUTH_TYPE = "none"
	AUTH_PASSWORD AUTH_TYPE = "password"
	AUTH_TOKEN    AUTH_TYPE = "token"
	AUTH_CERT     AUTH_TYPE = "cert"
	AUTH_SSO      AUTH_TYPE = "sso"
	AUTH_OTHER    AUTH_TYPE = "other"
)

// ACCESS_LEVEL 访问级别
type ACCESS_LEVEL string

func (a ACCESS_LEVEL) String() string { return string(a) }

const (
	ACCESS_PUBLIC_READ   ACCESS_LEVEL = "public_read"
	ACCESS_AUTHENTICATED ACCESS_LEVEL = "authenticated"
	ACCESS_ADMIN_ONLY    ACCESS_LEVEL = "admin_only"
)

// INJECT_VALUE_FROM 部署注入取值来源
type INJECT_VALUE_FROM string

func (v INJECT_VALUE_FROM) String() string { return string(v) }

const (
	INJECT_FROM_ADDRESS     INJECT_VALUE_FROM = "address"
	INJECT_FROM_HOST        INJECT_VALUE_FROM = "host"
	INJECT_FROM_CONSOLE_URL INJECT_VALUE_FROM = "console_url"
	INJECT_FROM_CUSTOM      INJECT_VALUE_FROM = "custom"
)

// SHARE_MODE 网关设施的公共 / 空间独占（其它 kind 可空）。
type SHARE_MODE string

func (s SHARE_MODE) String() string { return string(s) }

const (
	// SHARE_SHARED 环境公共入口；未钉 gateway_facility_ref 且恰好 1 套时可自动 Pick。
	SHARE_SHARED SHARE_MODE = "shared"
	// SHARE_NAMESPACE 登记空间独占；绑定 Facility.Namespace，必须显式钉 gateway_facility_ref。
	SHARE_NAMESPACE SHARE_MODE = "namespace"
	// SHARE_DEDICATED 历史别名（应用独占）；读写时归一为 SHARE_NAMESPACE。
	SHARE_DEDICATED SHARE_MODE = "dedicated"
)

// ProviderAPISIX 网关引擎（写入 Facility.provider）。
const ProviderAPISIX = "apisix"

// 服务注册中心 provider（写入 Facility.provider，kind=service_registry）。
const (
	ProviderNacos  = "nacos"
	ProviderConsul = "consul"
	ProviderEureka = "eureka"
)
