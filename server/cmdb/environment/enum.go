package environment

import "strings"

// TYPE 环境类型（生命周期阶段）
type TYPE string

func (t TYPE) String() string { return string(t) }

const (
	TYPE_DEV     TYPE = "dev"     // 开发
	TYPE_TEST    TYPE = "test"    // 测试
	TYPE_STAGING TYPE = "staging" // 集成 / 预发前
	TYPE_PRE     TYPE = "pre"     // 预发 / UAT
	TYPE_PROD    TYPE = "prod"    // 生产
	TYPE_DR      TYPE = "dr"      // 灾备
)

// PURPOSE 环境用途（类型下的细分；如测试 → 业务测试 / 压测）
type PURPOSE string

func (p PURPOSE) String() string { return string(p) }

const (
	PURPOSE_GENERAL     PURPOSE = "general"     // 通用（未细分）
	PURPOSE_FEATURE     PURPOSE = "feature"     // 特性开发（dev）
	PURPOSE_SANDBOX     PURPOSE = "sandbox"     // 沙箱实验（dev）
	PURPOSE_BUSINESS    PURPOSE = "business"    // 业务测试（test）
	PURPOSE_LOADTEST    PURPOSE = "loadtest"    // 压测（test）
	PURPOSE_INTEGRATION PURPOSE = "integration" // 联调集成（staging）
	PURPOSE_UAT         PURPOSE = "uat"         // 验收（pre）
	PURPOSE_CANARY      PURPOSE = "canary"      // 灰度（prod）
	PURPOSE_ONLINE      PURPOSE = "online"      // 正式在线（prod）
	PURPOSE_STANDBY     PURPOSE = "standby"     // 灾备待命（dr）
)

// NormalizePurpose 空值归一为 general。
func NormalizePurpose(v PURPOSE) PURPOSE {
	p := PURPOSE(strings.ToLower(strings.TrimSpace(string(v))))
	if p == "" {
		return PURPOSE_GENERAL
	}
	return p
}

// PROVIDER 基础设施供应商 / 运行平台
type PROVIDER string

func (p PROVIDER) String() string { return string(p) }

const (
	PROVIDER_IDC        PROVIDER = "idc"        // 自建机房
	PROVIDER_ALIYUN     PROVIDER = "aliyun"     // 阿里云
	PROVIDER_TENCENT    PROVIDER = "tencent"    // 腾讯云
	PROVIDER_HUAWEI     PROVIDER = "huawei"     // 华为云
	PROVIDER_AWS        PROVIDER = "aws"        // AWS
	PROVIDER_AZURE      PROVIDER = "azure"      // Azure
	PROVIDER_GCP        PROVIDER = "gcp"        // Google Cloud
	PROVIDER_KUBERNETES PROVIDER = "kubernetes" // 自建 / 托管 K8s
	PROVIDER_OTHER      PROVIDER = "other"      // 其他
)

// STATUS 环境生命周期状态（详见 LIFECYCLE.md）
// setup → active → sunsetting → retired → archived
type STATUS string

func (s STATUS) String() string { return string(s) }

const (
	STATUS_SETUP      STATUS = "setup"      // 筹备中：公共设施准备，尚未正式服役
	STATUS_ACTIVE     STATUS = "active"     // 可用：正常服役
	STATUS_SUNSETTING STATUS = "sunsetting" // 即将关闭：过渡期，公告迁移，资源未释放
	STATUS_RETIRED    STATUS = "retired"    // 已关闭：禁止部署，资源默认仍保留
	STATUS_ARCHIVED   STATUS = "archived"   // 已归档：只读历史，资源已释放或不托管
)

// DEPRECATION_POLICY 即将关闭（sunsetting）时的部署策略
type DEPRECATION_POLICY string

func (p DEPRECATION_POLICY) String() string { return string(p) }

const (
	DEPRECATION_WARN      DEPRECATION_POLICY = "warn"      // 仅提示，仍允许部署
	DEPRECATION_BLOCK_NEW DEPRECATION_POLICY = "block_new" // 禁止新建部署
	DEPRECATION_BLOCK_ALL DEPRECATION_POLICY = "block_all" // 禁止一切部署
)

// RESOURCE_RELEASE 资源释放状态（与 lifecycle 配合；retired 默认未释放）
type RESOURCE_RELEASE string

func (r RESOURCE_RELEASE) String() string { return string(r) }

const (
	RELEASE_NONE     RESOURCE_RELEASE = "none"     // 未释放
	RELEASE_PENDING  RESOURCE_RELEASE = "pending"  // 回收中
	RELEASE_RELEASED RESOURCE_RELEASE = "released" // 已释放
	RELEASE_EXTERNAL RESOURCE_RELEASE = "external" // 平台不托管 / 外部已处置
)

// VISIBILITY 环境可见性
type VISIBILITY string

func (v VISIBILITY) String() string { return string(v) }

const (
	VISIBILITY_PUBLIC  VISIBILITY = "public"  // 公共：所有空间均可使用
	VISIBILITY_PRIVATE VISIBILITY = "private" // 私有：仅 VisibleNamespaces 可用
)
