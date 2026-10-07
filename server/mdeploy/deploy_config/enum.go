package deployconfig

// BLOCK_KIND 配置块类型
type BLOCK_KIND string

func (k BLOCK_KIND) String() string { return string(k) }

const (
	BLOCK_KIND_ENV  BLOCK_KIND = "env"
	BLOCK_KIND_FILE BLOCK_KIND = "file"
)

// VISIBILITY 可见性
type VISIBILITY string

func (v VISIBILITY) String() string { return string(v) }

const (
	VISIBILITY_PRIVATE VISIBILITY = "private"
	VISIBILITY_PUBLIC  VISIBILITY = "public"
)

// SHARE_SCOPE 公共块共享范围（同环境内）
type SHARE_SCOPE string

func (s SHARE_SCOPE) String() string { return string(s) }

const (
	SHARE_SCOPE_NAMESPACE SHARE_SCOPE = "namespace"
	SHARE_SCOPE_SERVICES  SHARE_SCOPE = "services"
)

// WRITE_MODE 公共块写权限
type WRITE_MODE string

func (m WRITE_MODE) String() string { return string(m) }

const (
	WRITE_MODE_OPEN        WRITE_MODE = "open"
	WRITE_MODE_MAINTAINERS WRITE_MODE = "maintainers"
)

// FILE_FORMAT 文件格式
type FILE_FORMAT string

func (f FILE_FORMAT) String() string { return string(f) }

const (
	FILE_FORMAT_TEXT       FILE_FORMAT = "text"
	FILE_FORMAT_JSON       FILE_FORMAT = "json"
	FILE_FORMAT_YAML       FILE_FORMAT = "yaml"
	FILE_FORMAT_PROPERTIES FILE_FORMAT = "properties"
	FILE_FORMAT_TOML       FILE_FORMAT = "toml"
	FILE_FORMAT_XML        FILE_FORMAT = "xml"
	FILE_FORMAT_NGINX      FILE_FORMAT = "nginx"
	// FILE_FORMAT_LUA Lua 源码（APISIX/OpenResty 插件、nginx lua 块 ✓）。
	//
	// 为什么必须是**一等格式**而不是 text ✗：APISIX 的插件就是 lua 源码 ✓，
	// 标成 text 会让编辑器既不高亮也不校验 ✓（真实场景：shipdeck-admit/dye 两个插件 ✓）。
	FILE_FORMAT_LUA   FILE_FORMAT = "lua"
	FILE_FORMAT_OTHER FILE_FORMAT = "other"
)

// MOUNT_MERGE_MODE 同挂载路径多文件块合并策略（按 sort_order 依次处理）
type MOUNT_MERGE_MODE string

func (m MOUNT_MERGE_MODE) String() string { return string(m) }

const (
	MOUNT_MERGE_MODE_MERGE     MOUNT_MERGE_MODE = "merge"
	MOUNT_MERGE_MODE_OVERWRITE MOUNT_MERGE_MODE = "overwrite"
)

func NormalizeMountMergeMode(m MOUNT_MERGE_MODE) MOUNT_MERGE_MODE {
	switch m {
	case MOUNT_MERGE_MODE_MERGE, MOUNT_MERGE_MODE_OVERWRITE:
		return m
	default:
		return ""
	}
}

// VALUE_MODE env 条目取值模式
type VALUE_MODE string

func (m VALUE_MODE) String() string { return string(m) }

const (
	VALUE_MODE_PLAIN  VALUE_MODE = "plain"
	VALUE_MODE_SECRET VALUE_MODE = "secret"
)

// BLOCK_STATUS 配置块状态
type BLOCK_STATUS string

func (s BLOCK_STATUS) String() string { return string(s) }

const (
	BLOCK_STATUS_ACTIVE   BLOCK_STATUS = "active"
	BLOCK_STATUS_DISABLED BLOCK_STATUS = "disabled"
)

// RELEASE_STATUS 单元配置组合发布状态
type RELEASE_STATUS string

func (s RELEASE_STATUS) String() string { return string(s) }

const (
	RELEASE_STATUS_DRAFT     RELEASE_STATUS = "draft"
	RELEASE_STATUS_PUBLISHED RELEASE_STATUS = "published"
)

// RELEASE_SOURCE 组合发布来源
type RELEASE_SOURCE string

func (s RELEASE_SOURCE) String() string { return string(s) }

const (
	RELEASE_SOURCE_PUBLISH    RELEASE_SOURCE = "publish"
	RELEASE_SOURCE_ROLLBACK   RELEASE_SOURCE = "rollback"
	RELEASE_SOURCE_DEPLOY_PIN RELEASE_SOURCE = "deploy_pin"
)

// ROLLOUT_STATUS 发布上线态徽标
type ROLLOUT_STATUS string

func (s ROLLOUT_STATUS) String() string { return string(s) }

const (
	ROLLOUT_PENDING_DEPLOY   ROLLOUT_STATUS = "pending_deploy"
	ROLLOUT_LIVE             ROLLOUT_STATUS = "live"
	ROLLOUT_SUPERSEDED       ROLLOUT_STATUS = "superseded"
	ROLLOUT_CURRENT_NOT_LIVE ROLLOUT_STATUS = "current_not_live"
)

// POLICY_SCOPE ConfigPolicy 作用域
type POLICY_SCOPE string

func (s POLICY_SCOPE) String() string { return string(s) }

const (
	POLICY_SCOPE_ENVIRONMENT POLICY_SCOPE = "environment"
	POLICY_SCOPE_ENV_TYPE    POLICY_SCOPE = "env_type"
)

// ---- 遗留 Provider 包编译桩（主路径已废弃，仅供 provider/ 残留文件）----

type CONFIG_PROVIDER string

func (p CONFIG_PROVIDER) String() string { return string(p) }

const (
	PROVIDER_NATIVE        CONFIG_PROVIDER = "native"
	PROVIDER_K8S_CONFIGMAP CONFIG_PROVIDER = "k8s_configmap"
	PROVIDER_K8S_SECRET    CONFIG_PROVIDER = "k8s_secret"
	PROVIDER_APOLLO        CONFIG_PROVIDER = "apollo"
	PROVIDER_NACOS         CONFIG_PROVIDER = "nacos"
	PROVIDER_VAULT         CONFIG_PROVIDER = "vault"
)

type CONFIG_SYNC_MODE string

const (
	SYNC_NATIVE_MATERIALIZE CONFIG_SYNC_MODE = "native_materialize"
	SYNC_K8S_OBJECT         CONFIG_SYNC_MODE = "k8s_object"
	SYNC_BOOTSTRAP          CONFIG_SYNC_MODE = "bootstrap"
	SYNC_INJECT_REF         CONFIG_SYNC_MODE = "inject_ref"
	SYNC_MATERIALIZE        CONFIG_SYNC_MODE = "materialize"
)

// ConfigProviderBinding 遗留类型（provider 适配器签名依赖）
type ConfigProviderBinding struct {
	Provider CONFIG_PROVIDER   `json:"provider"`
	Enabled  bool              `json:"enabled" description:"是否启用"`
	SyncMode CONFIG_SYNC_MODE  `json:"sync_mode"`
	Options  map[string]string `json:"options,omitempty"`
}
