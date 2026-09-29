package resource

// VENDOR 云厂商（与 environment.PROVIDER 语义对齐，便于跨模块过滤）。
type VENDOR string

func (v VENDOR) String() string { return string(v) }

const (
	VENDOR_ALIYUN  VENDOR = "aliyun"  // 阿里云
	VENDOR_TENCENT VENDOR = "tencent" // 腾讯云
	VENDOR_HUAWEI  VENDOR = "huawei"  // 华为云
	VENDOR_AWS     VENDOR = "aws"     // Amazon Web Services
	VENDOR_AZURE   VENDOR = "azure"   // Microsoft Azure
	VENDOR_GCP     VENDOR = "gcp"     // Google Cloud
	VENDOR_IDC     VENDOR = "idc"     // 自建机房 / IDC
	VENDOR_OTHER   VENDOR = "other"   // 其他
)

// TYPE 跨云统一资源类（不是云产品名；产品细分用 Category）。
type TYPE string

func (t TYPE) String() string { return string(t) }

const (
	TYPE_VM       TYPE = "vm"       // 云主机 / 轻量 / 虚拟机
	TYPE_RDS      TYPE = "rds"      // 云数据库（关系型实例）
	TYPE_REDIS    TYPE = "redis"    // Redis / 缓存
	TYPE_MONGODB  TYPE = "mongodb"  // MongoDB
	TYPE_BUCKET   TYPE = "bucket"   // 对象存储桶
	TYPE_DISK     TYPE = "disk"     // 云硬盘
	TYPE_LB       TYPE = "lb"       // 负载均衡
	TYPE_EIP      TYPE = "eip"      // 弹性公网 IP
	TYPE_DOMAIN   TYPE = "domain"   // 域名
	TYPE_DATABASE TYPE = "database" // 逻辑库等子资源（可选登记）
	TYPE_OTHER    TYPE = "other"    // 其他
)

// 常见 category（产品细分字符串，允许扩展；不为此建类型树）。
const (
	CATEGORY_LIGHTHOUSE     = "lighthouse"      // 腾讯轻量应用服务器
	CATEGORY_CVM            = "cvm"             // 腾讯云 CVM
	CATEGORY_ECS            = "ecs"             // 阿里云 / 华为云等 ECS
	CATEGORY_TENCENT_DOMAIN = "tencent_domain"  // 腾讯云已购域名（Domain 产品）
)

// SOURCE 录入来源。
type SOURCE string

func (s SOURCE) String() string { return string(s) }

const (
	SOURCE_SYNC   SOURCE = "sync"   // 资源同步 Job（主流）
	SOURCE_MANUAL SOURCE = "manual" // 手动录入（兜底）
)

// ADDRESS_SCOPE 地址网络范围（内网 / 公网）。
type ADDRESS_SCOPE string

func (s ADDRESS_SCOPE) String() string { return string(s) }

const (
	ADDRESS_PRIVATE ADDRESS_SCOPE = "private" // 内网
	ADDRESS_PUBLIC  ADDRESS_SCOPE = "public"  // 公网
)

// ADDRESS_FAMILY 地址族（便于按 IPv4 / IPv6 筛选与扩展）。
type ADDRESS_FAMILY string

func (f ADDRESS_FAMILY) String() string { return string(f) }

const (
	ADDRESS_IPV4 ADDRESS_FAMILY = "ipv4" // IPv4
	ADDRESS_IPV6 ADDRESS_FAMILY = "ipv6" // IPv6
)

// PHASE / RESTRICT / CHARGE_TYPE / RENEW_FLAG 见 status.go（跨云统一状态抽象）。

// ALLOC_MODE 空间分配模式（一资源最多归属一个空间）。
type ALLOC_MODE string

func (m ALLOC_MODE) String() string { return string(m) }

const (
	ALLOC_NONE     ALLOC_MODE = "none"     // 未分配（留在环境池）
	ALLOC_AUTO     ALLOC_MODE = "auto"     // 自动分配（标准标签或 SyncPolicy）
	ALLOC_MANUAL   ALLOC_MODE = "manual"   // 手动分配（同步不得覆盖）
	ALLOC_CONFLICT ALLOC_MODE = "conflict" // 多空间候选冲突，待人工
)

// USAGE_MODE 空间内二次分配用法。
type USAGE_MODE string

func (m USAGE_MODE) String() string { return string(m) }

const (
	USAGE_SHARED    USAGE_MODE = "shared"    // 空间内公用
	USAGE_EXCLUSIVE USAGE_MODE = "exclusive" // 应用独占
)

// 分配相关标准标签键（写入 Spec.Labels）。
const (
	LABEL_NAMESPACE = "namespace" // 标准归属空间编码（自动分配最高优先）
	LABEL_APP       = "app"       // 应用独占时的名称镜像（可选）
)
