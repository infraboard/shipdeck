package token

import "github.com/infraboard/mcube/v2/exception"

const (
	ACCESS_TOKEN_HEADER_NAME          = "Authorization"
	ACCESS_TOKEN_COOKIE_NAME          = "access_token"
	ACCESS_TOKEN_RESPONSE_HEADER_NAME = "X-OAUTH-TOKEN"
	REFRESH_TOKEN_HEADER_NAME         = "X-REFRUSH-TOKEN"
)

// 自定义非导出类型，避免外部包直接实例化
type tokenContextKey struct{}

var (
	CTX_TOKEN_KEY = tokenContextKey{}
)

var (
	CookieNotFound = exception.NewUnauthorized("cookie %s not found", ACCESS_TOKEN_COOKIE_NAME)
)

type SOURCE int

const (
	// 未知
	SOURCE_UNKNOWN SOURCE = iota
	// Web
	SOURCE_WEB
	// IOS
	SOURCE_IOS
	// ANDROID
	SOURCE_ANDROID
	// PC
	SOURCE_PC
	// API 调用（PAT / API Token）
	SOURCE_API SOURCE = 10
)

// 个人凭证类型（写入 Token.Extras["kind"]）
const (
	CREDENTIAL_KIND_PAT           = "pat"            // 个人访问令牌（有过期）
	CREDENTIAL_KIND_API_TOKEN     = "api_token"      // API Key（仅 Service Account，长期）
	CREDENTIAL_KIND_RUNTIME_TOKEN = "runtime_token"  // Pipeline 短时票（不进 API Key 列表）
	EXTRA_CREDENTIAL_KIND         = "kind"
	EXTRA_CREDENTIAL_NAME         = "name"
	EXTRA_SCOPES                  = "scopes" // 逗号分隔能力码
	// 可选联动交付 Secret（API Key → mflow_secrets）；见 CREDENTIAL_SYNC_DESIGN.md
	EXTRA_LINKED_SECRET_ID       = "linked_secret_id"
	EXTRA_LINKED_SECRET_NAME     = "linked_secret_name"
	EXTRA_LINKED_OPS_SECRET_ID   = "linked_ops_secret_id"
	EXTRA_LINKED_OPS_SECRET_NAME = "linked_ops_secret_name"
	// EXTRA_AUDIT_READS 自 SA Extras 同步：API Key 对 OpenAPI 读请求也记审计（W2）。
	EXTRA_AUDIT_READS = "audit_reads"
)

type LOCK_TYPE int

const (
	// 用户退出登录
	LOCK_TYPE_REVOLK LOCK_TYPE = iota
	// 刷新Token过期, 回话中断
	LOCK_TYPE_TOKEN_EXPIRED
	// 异地登陆
	LOCK_TYPE_OTHER_PLACE_LOGGED_IN
	// 异常Ip登陆
	LOCK_TYPE_OTHER_IP_LOGGED_IN
)

type DESCRIBE_BY int

const (
	DESCRIBE_BY_ACCESS_TOKEN DESCRIBE_BY = iota
)
