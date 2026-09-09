package secret

import "strings"

type STATUS string

func (s STATUS) String() string { return string(s) }

const (
	STATUS_ACTIVE   STATUS = "active"
	STATUS_INACTIVE STATUS = "inactive"
	STATUS_PENDING  STATUS = "pending" // 待补值占位：允许空密文，不可被取用
)

// DOMAIN 产品目录归属（双入口拆分；与 secret_kind / AccessPolicy 正交）。
type DOMAIN string

func (d DOMAIN) String() string { return string(d) }

const (
	DOMAIN_DELIVERY DOMAIN = "delivery" // 研发交付：Job / 流水线
	DOMAIN_OPS      DOMAIN = "ops"      // 运维部署：配置 / 设施 / 环境
)

func NormalizeDomain(d DOMAIN) DOMAIN {
	v := DOMAIN(strings.ToLower(strings.TrimSpace(string(d))))
	switch v {
	case "", DOMAIN_DELIVERY:
		return DOMAIN_DELIVERY
	case DOMAIN_OPS:
		return DOMAIN_OPS
	default:
		return v
	}
}

func IsValidDomain(d DOMAIN) bool {
	switch NormalizeDomain(d) {
	case DOMAIN_DELIVERY, DOMAIN_OPS:
		return true
	default:
		return false
	}
}

const (
	LabelKeyKind = "kind"

	KindGeneral      = "general"
	KindCloudAccount = "cloud_account"
	KindKubeconfig   = "kubeconfig"
	KindToken        = "token"
	KindPassword     = "password"
	KindDatabase     = "database"
	KindCertificate  = "certificate"
	KindOther        = "other"
	KindReference    = "reference" // 跨空间引用（一级指针，无本地密文）
)

func NormalizeKind(kind string) string {
	v := strings.ToLower(strings.TrimSpace(kind))
	switch v {
	case "", KindGeneral:
		return KindGeneral
	case KindCloudAccount, KindKubeconfig, KindToken, KindPassword, KindDatabase, KindCertificate, KindOther, KindReference:
		return v
	default:
		return v
	}
}

func IsValidKind(kind string) bool {
	switch NormalizeKind(kind) {
	case KindGeneral, KindCloudAccount, KindKubeconfig, KindToken, KindPassword, KindDatabase, KindCertificate, KindOther, KindReference:
		return true
	default:
		return false
	}
}

// IsReferenceKind 是否为跨空间引用（一级指针）。
func IsReferenceKind(kind string) bool {
	return NormalizeKind(kind) == KindReference
}

type SECURITY_LEVEL string

func (s SECURITY_LEVEL) String() string { return string(s) }

const (
	SECURITY_L1 SECURITY_LEVEL = "l1"
	SECURITY_L2 SECURITY_LEVEL = "l2"
	SECURITY_L3 SECURITY_LEVEL = "l3"
	SECURITY_L4 SECURITY_LEVEL = "l4"
)

func NormalizeSecurityLevel(level SECURITY_LEVEL) SECURITY_LEVEL {
	v := SECURITY_LEVEL(strings.ToLower(strings.TrimSpace(string(level))))
	switch v {
	case "", SECURITY_L1:
		return SECURITY_L1
	case SECURITY_L2, SECURITY_L3, SECURITY_L4:
		return v
	default:
		return v
	}
}

func IsValidSecurityLevel(level SECURITY_LEVEL) bool {
	switch NormalizeSecurityLevel(level) {
	case SECURITY_L1, SECURITY_L2, SECURITY_L3, SECURITY_L4:
		return true
	default:
		return false
	}
}

// DeniesPlatformRunner 是否因安全等级禁止「使用平台 CI Runner」（S2：L3+/L4）。
func DeniesPlatformRunner(level SECURITY_LEVEL) bool {
	switch NormalizeSecurityLevel(level) {
	case SECURITY_L3, SECURITY_L4:
		return true
	default:
		return false
	}
}

type ACCESS_MODE string

const (
	ACCESS_OPEN      ACCESS_MODE = "open"
	ACCESS_ALLOWLIST ACCESS_MODE = "allowlist"
)

func NormalizeAccessMode(m ACCESS_MODE) ACCESS_MODE {
	v := ACCESS_MODE(strings.ToLower(strings.TrimSpace(string(m))))
	switch v {
	case "", ACCESS_OPEN:
		return ACCESS_OPEN
	case ACCESS_ALLOWLIST:
		return v
	default:
		return v
	}
}

type SHARE_MODE string

const (
	SHARE_NONE      SHARE_MODE = "none"
	SHARE_ALLOWLIST SHARE_MODE = "allowlist"
)

func NormalizeShareMode(m SHARE_MODE) SHARE_MODE {
	v := SHARE_MODE(strings.ToLower(strings.TrimSpace(string(m))))
	switch v {
	case "", SHARE_NONE:
		return SHARE_NONE
	case SHARE_ALLOWLIST:
		return v
	default:
		return v
	}
}

type RESOURCE_KIND string

const (
	RESOURCE_JOB              RESOURCE_KIND = "job"
	RESOURCE_FACILITY         RESOURCE_KIND = "facility"
	RESOURCE_ENVIRONMENT      RESOURCE_KIND = "environment"
	RESOURCE_APPLICATION      RESOURCE_KIND = "application"
	RESOURCE_PIPELINE         RESOURCE_KIND = "pipeline"
	RESOURCE_SERVICE_ACCOUNT  RESOURCE_KIND = "service_account"
	RESOURCE_DEPLOY_UNIT      RESOURCE_KIND = "deploy_unit"
	RESOURCE_ASSISTANT        RESOURCE_KIND = "assistant" // 页内 AI Provider 取密
)

func NormalizeResourceKind(k RESOURCE_KIND) RESOURCE_KIND {
	return RESOURCE_KIND(strings.ToLower(strings.TrimSpace(string(k))))
}

func IsValidResourceKind(k RESOURCE_KIND) bool {
	switch NormalizeResourceKind(k) {
	case RESOURCE_JOB, RESOURCE_FACILITY, RESOURCE_ENVIRONMENT, RESOURCE_APPLICATION,
		RESOURCE_PIPELINE, RESOURCE_SERVICE_ACCOUNT, RESOURCE_DEPLOY_UNIT, RESOURCE_ASSISTANT:
		return true
	default:
		return false
	}
}

type STORAGE_ENGINE string

const (
	STORAGE_APPLICATION STORAGE_ENGINE = "application"
	STORAGE_VAULT       STORAGE_ENGINE = "vault"
	STORAGE_KMS         STORAGE_ENGINE = "kms"
)

func NormalizeStorageEngine(e STORAGE_ENGINE) STORAGE_ENGINE {
	v := STORAGE_ENGINE(strings.ToLower(strings.TrimSpace(string(e))))
	if v == "" {
		return STORAGE_APPLICATION
	}
	return v
}

type ROTATION_MODE string

const (
	ROTATION_MANUAL    ROTATION_MODE = "manual"
	ROTATION_AUTOMATIC ROTATION_MODE = "automatic"
)

func NormalizeRotationMode(m ROTATION_MODE) ROTATION_MODE {
	v := ROTATION_MODE(strings.ToLower(strings.TrimSpace(string(m))))
	switch v {
	case "", ROTATION_MANUAL:
		return ROTATION_MANUAL
	case ROTATION_AUTOMATIC:
		return v
	default:
		return v
	}
}

type VERSION_STATUS string

const (
	VERSION_CURRENT  VERSION_STATUS = "current"
	VERSION_PREVIOUS VERSION_STATUS = "previous"
	VERSION_RETIRED  VERSION_STATUS = "retired"
)

const (
	LabelSecretID   = "secret_id"
	LabelSecretName = "secret_name"
	LabelPurpose    = "purpose"
	PurposeRotation = "secret_rotation"
)
