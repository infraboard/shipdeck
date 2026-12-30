package serviceaccount

import (
	"context"

	"github.com/infraboard/shipdeck/server/mcenter/token/usage"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const AppName = "service_account"

// ExtraAgentClient 写入 User.Extras：项目智能体目标客户端（cursor|copilot|codex|claude|other）。
const ExtraAgentClient = "agent_client"

// ExtraAuditReads 写入 User.Extras：W2「读也记审计」（默认关；开后该 SA 的 API Key 对 OpenAPI 读请求也落 api.audit）。
const ExtraAuditReads = "audit_reads"

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	Create(context.Context, *CreateRequest) (*View, error)
	Query(context.Context, *QueryRequest) (*types.Set[*View], error)
	Describe(context.Context, *DescribeRequest) (*View, error)
	Update(context.Context, *UpdateRequest) (*View, error)
	Delete(context.Context, *DeleteRequest) (*View, error)
	CreateAPIKey(context.Context, *CreateAPIKeyRequest) (*APIKeyCreated, error)
	QueryAPIKeys(context.Context, *QueryAPIKeyRequest) (*types.Set[*APIKeyView], error)
	DescribeAPIKey(context.Context, *DescribeAPIKeyRequest) (*APIKeyView, error)
	GetAPIKeyUsage(context.Context, *DescribeAPIKeyRequest) (*usage.UsageView, error)
	UpdateAPIKey(context.Context, *UpdateAPIKeyRequest) (*APIKeyView, error)
	RevokeAPIKey(context.Context, *RevokeAPIKeyRequest) error
	RotateAPIKey(context.Context, *RotateAPIKeyRequest) (*APIKeyCreated, error)
	IssueRuntimeToken(context.Context, *IssueRuntimeTokenRequest) (*APIKeyCreated, error)
	ExchangeWorkloadToken(context.Context, *ExchangeWorkloadTokenRequest) (*APIKeyCreated, error)
	CreateWorkloadIdentityBinding(context.Context, *CreateWorkloadIdentityBindingRequest) (*WorkloadIdentityBinding, error)
	QueryWorkloadIdentityBindings(context.Context, *QueryWorkloadIdentityBindingsRequest) (*WorkloadIdentityBindingSet, error)
	DeleteWorkloadIdentityBinding(context.Context, *DeleteWorkloadIdentityBindingRequest) error
	// API Key 应用层加密（MLE）
	GetAPIKeyEncryption(context.Context, *DescribeAPIKeyRequest) (*APIKeyEncryptionView, error)
	PutAPIKeyEncryption(context.Context, *PutAPIKeyEncryptionRequest) (*APIKeyEncryptionView, error)
	DeleteAPIKeyEncryption(context.Context, *DescribeAPIKeyRequest) error
	RotateAPIKeyEncryption(context.Context, *PutAPIKeyEncryptionRequest) (*APIKeyEncryptionView, error)
	TestAPIKeyEncryption(context.Context, *TestAPIKeyEncryptionRequest) (*TestAPIKeyEncryptionResult, error)
}

type CreateRequest struct {
	Namespace   string   `json:"namespace" description:"所属空间 code"`
	Name        string   `json:"name" description:"名称"`
	DisplayName string   `json:"display_name" description:"展示名称"`
	Description string   `json:"description" description:"描述"`
	RoleIds     []uint64 `json:"role_ids" description:"role Id 列表"`
	// AgentClient 可选；项目智能体目标客户端，写入 User.Extras[agent_client]。
	AgentClient string `json:"agent_client,omitempty" description:"目标客户端 cursor|copilot|codex|claude|other"`
	// AuditReads 可选；开启后该 SA 的 API Key 读请求也记操作审计（W2，默认 false）。
	AuditReads bool   `json:"audit_reads,omitempty" description:"读也记审计"`
	CreateBy   uint64 `json:"-"`
}

type UpdateRequest struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	Namespace   string `json:"namespace" description:"所属空间 code"`
	DisplayName string `json:"display_name" description:"展示名称"`
	Description string `json:"description" description:"描述"`
	Enabled     *bool  `json:"enabled" description:"是否启用"` // maps to !Locked
	// RoleIds 非 nil 时整体替换本空间绑定角色（至少 1 个）；nil 表示不改角色。
	RoleIds *[]uint64 `json:"role_ids,omitempty" description:"替换绑定的角色 Id 列表；省略则不改"`
	// AgentClient 非 nil 时更新目标客户端；传空字符串可清除。
	AgentClient *string `json:"agent_client,omitempty" description:"目标客户端；空串清除"`
	// AuditReads 非 nil 时更新「读也记审计」；同步到该 SA 现有 API Key extras。
	AuditReads *bool `json:"audit_reads,omitempty" description:"读也记审计"`
}

type DeleteRequest struct {
	Id        uint64 `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
}

type DescribeRequest struct {
	Id        uint64 `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
}

type QueryRequest struct {
	*request.PageRequest
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func NewQueryRequest() *QueryRequest {
	return &QueryRequest{PageRequest: request.NewDefaultPageRequest()}
}

type View struct {
	Id               uint64    `json:"id" description:"资源 Id"`
	UserName         string    `json:"user_name" description:"user name"`
	DisplayName      string    `json:"display_name" description:"展示名称"`
	Description      string    `json:"description" description:"描述"`
	PrimaryNamespace string    `json:"primary_namespace" description:"primary namespace"`
	Enabled          bool      `json:"enabled" description:"是否启用"`
	RoleIds          []uint64  `json:"role_ids" description:"role Id 列表"`
	Roles            []RoleRef `json:"roles,omitempty" description:"已绑定角色摘要（id/name/display_name）"`
	ApiKeyCount      int64     `json:"api_key_count" description:"有效 API Key 数量（含未吊销）"`
	CreatedAt        string    `json:"created_at,omitempty" description:"created at"`
	// AgentClient 目标客户端（User.Extras[agent_client]）；空表示未指定。
	AgentClient string `json:"agent_client,omitempty" description:"目标客户端"`
	// AuditReads 是否对 OpenAPI 读请求也记审计（User.Extras[audit_reads]）。
	AuditReads bool `json:"audit_reads,omitempty" description:"读也记审计"`
}

// RoleRef SA 列表/详情用角色摘要，避免前端再靠名称启发式猜用途。
type RoleRef struct {
	Id          uint64 `json:"id" description:"角色 Id"`
	Name        string `json:"name" description:"角色标识"`
	DisplayName string `json:"display_name,omitempty" description:"展示名称"`
}

type CreateAPIKeyRequest struct {
	ServiceAccountId uint64   `json:"service_account_id" description:"service account Id"`
	Namespace        string   `json:"namespace" description:"所属空间 code"`
	Name             string   `json:"name" description:"名称"`
	Scopes           []string `json:"scopes" description:"范围枚举"`
	// ExpireTTLSecond 可选；0 或不传表示永不过期，最长 365 天。
	ExpireTTLSecond int64 `json:"expire_ttl_second" description:"ExpireTTLSecond 可选；0 或不传表示永不过期，最长 365 天"`
	// SyncToSecret 可选：将明文加密同步为 delivery Secret（默认 false；须 SyncAck）
	SyncToSecret bool `json:"sync_to_secret,omitempty" description:"同步为交付密钥"`
	// SyncAck 风险确认；SyncToSecret=true 时必须 true
	SyncAck bool `json:"sync_ack,omitempty" description:"同步交付密钥风险确认"`
	// SyncToOpsSecret 可选：同步为 ops 运维密钥（独立开关；须 SyncOpsAck）
	SyncToOpsSecret bool `json:"sync_to_ops_secret,omitempty" description:"同步为运维密钥"`
	// SyncOpsAck 风险确认；SyncToOpsSecret=true 时必须 true
	SyncOpsAck bool   `json:"sync_ops_ack,omitempty" description:"同步运维密钥风险确认"`
	OperatorId uint64 `json:"-"`
}

type QueryAPIKeyRequest struct {
	*request.PageRequest
	ServiceAccountId uint64 `json:"service_account_id" description:"service account Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
}

type RevokeAPIKeyRequest struct {
	ServiceAccountId uint64 `json:"service_account_id" description:"service account Id"`
	CredentialId     uint64 `json:"credential_id" description:"credential Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
	OperatorId       uint64 `json:"-"`
}

type DescribeAPIKeyRequest struct {
	ServiceAccountId uint64 `json:"service_account_id" description:"service account Id"`
	CredentialId     uint64 `json:"credential_id" description:"credential Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
}

// UpdateAPIKeyRequest 调整已签发 API Key 的能力（不改明文、不过期策略）。
type UpdateAPIKeyRequest struct {
	ServiceAccountId uint64   `json:"service_account_id" description:"service account Id"`
	CredentialId     uint64   `json:"credential_id" description:"credential Id"`
	Namespace        string   `json:"namespace" description:"所属空间 code"`
	Scopes           []string `json:"scopes" description:"新 scopes（非空，须 ⊆ SA 角色能力）"`
	// Name 可选；非空时更新显示名。
	Name       string `json:"name,omitempty" description:"可选新名称"`
	OperatorId uint64 `json:"-"`
}

type RotateAPIKeyRequest struct {
	ServiceAccountId uint64 `json:"service_account_id" description:"service account Id"`
	CredentialId     uint64 `json:"credential_id" description:"credential Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
	OperatorId       uint64 `json:"-"`
}

// IssueRuntimeTokenRequest 签发短时 Runtime Token（替代向 Agent 注入长期 API Key）。
type IssueRuntimeTokenRequest struct {
	ServiceAccountId uint64   `json:"service_account_id" description:"service account Id"`
	Namespace        string   `json:"namespace" description:"所属空间 code"`
	Scopes           []string `json:"scopes,omitempty" description:"可选缩小 scopes；空则使用 SA 有效能力交集由调用方传入"`
	// TTLSecond 默认 1800，最长 3600。
	TTLSecond  int64  `json:"ttl_second,omitempty" description:"有效秒数，默认 1800，最长 3600"`
	OperatorId uint64 `json:"-"`
}

type APIKeyView struct {
	Id                uint64   `json:"id" description:"资源 Id"`
	Name              string   `json:"name" description:"名称"`
	AccessTokenMasked string   `json:"access_token_masked" description:"access token masked"`
	Scopes            []string `json:"scopes" description:"范围枚举"`
	IssueAt           string   `json:"issue_at" description:"issue 时间"`
	// ExpiredAt 空表示永不过期
	ExpiredAt string `json:"expired_at,omitempty" description:"ExpiredAt 空表示永不过期"`
	// Expired 是否已过期（未吊销但超过 expired_at）
	Expired          bool   `json:"expired" description:"Expired 是否已过期（未吊销但超过 expired_at）"`
	Locked           bool   `json:"locked" description:"locked"`
	LinkedSecretId   string `json:"linked_secret_id,omitempty" description:"联动交付 Secret Id"`
	LinkedSecretName string `json:"linked_secret_name,omitempty" description:"联动交付 Secret 名称"`
	// LinkedOpsSecretId 联动运维 Secret
	LinkedOpsSecretId   string `json:"linked_ops_secret_id,omitempty" description:"联动运维 Secret Id"`
	LinkedOpsSecretName string `json:"linked_ops_secret_name,omitempty" description:"联动运维 Secret 名称"`
	// LastUsedAt 最近使用时间（RFC3339；Redis∪DB 较新）
	LastUsedAt string `json:"last_used_at,omitempty" description:"最近使用时间"`
	// FirstUsedAt 首次使用时间
	FirstUsedAt string `json:"first_used_at,omitempty" description:"首次使用时间"`
	// UsageStatus never_used|active|stale
	UsageStatus string `json:"usage_status,omitempty" description:"用量卫生：never_used|active|stale"`
	// Encryption 应用层加密（MLE）摘要
	Encryption *APIKeyEncryptionView `json:"encryption,omitempty" description:"应用层加密配置摘要"`
}

// APIKeyEncryptionView API Key MLE 配置视图。
type APIKeyEncryptionView struct {
	Enabled      bool   `json:"enabled" description:"是否启用"`
	Kid          string `json:"kid,omitempty" description:"当前 kid"`
	Alg          string `json:"alg,omitempty" description:"alg"`
	Enc          string `json:"enc,omitempty" description:"enc"`
	Fingerprint  string `json:"fingerprint,omitempty" description:"公钥指纹"`
	RegisteredAt string `json:"registered_at,omitempty" description:"注册时间"`
	RotatedAt    string `json:"rotated_at,omitempty" description:"最近轮换"`
	Status       string `json:"status" description:"none|active|revoked"`
	ForcedSeal   bool   `json:"forced_seal" description:"强制密封敏感读"`
	PublicJWK    string `json:"public_jwk,omitempty" description:"公钥 JWK JSON"`
}

// PutAPIKeyEncryptionRequest 注册或更新加密公钥。
type PutAPIKeyEncryptionRequest struct {
	ServiceAccountId     uint64 `json:"service_account_id" description:"service account Id"`
	CredentialId         uint64 `json:"credential_id" description:"credential Id"`
	Namespace            string `json:"namespace" description:"所属空间 code"`
	PublicJWK            string `json:"public_jwk" description:"RSA 公钥 JWK JSON"`
	ForceSealedSensitive bool   `json:"force_sealed_sensitive" description:"强制敏感读密封"`
	AckPrivateKeyOffline bool   `json:"ack_private_key_offline" description:"确认私钥仅客户端保存"`
	OperatorId           uint64 `json:"-"`
}

// TestAPIKeyEncryptionRequest 联调密封。
type TestAPIKeyEncryptionRequest struct {
	ServiceAccountId uint64 `json:"service_account_id" description:"service account Id"`
	CredentialId     uint64 `json:"credential_id" description:"credential Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
	Plaintext        string `json:"plaintext" description:"测试明文，默认自动生成"`
}

// TestAPIKeyEncryptionResult :test 响应。
type TestAPIKeyEncryptionResult struct {
	Kid       string `json:"kid" description:"kid"`
	JWE       string `json:"jwe" description:"JWE Compact"`
	Alg       string `json:"alg" description:"alg"`
	Enc       string `json:"enc" description:"enc"`
	Plaintext string `json:"plaintext" description:"用于客户端校验的原文（仅 test）"`
}

type APIKeyCreated struct {
	*APIKeyView
	AccessToken         string `json:"access_token" description:"访问令牌"`
	LinkedSecretWarning string `json:"linked_secret_warning,omitempty" description:"同步 Secret 失败时的告警（Key 已生效）"`
}

// APIKeyScopeOptions 创建 API Key 时的产品化选项（含说明、开放接口、场景预设）。
type APIKeyScopeOptions struct {
	ServiceAccount *View                `json:"service_account" description:"service account"`
	Namespace      string               `json:"namespace" description:"所属空间 code"`
	Items          []*APIKeyScopeOption `json:"items" description:"列表项"`
	Presets        []*APIKeyScopePreset `json:"presets" description:"预置列表"`
	Usage          *APIKeyUsageGuide    `json:"usage" description:"usage"`
}

type APIKeyScopeOption struct {
	Code              string                `json:"code" description:"结果码"`
	DisplayName       string                `json:"display_name" description:"展示名称"`
	Description       string                `json:"description" description:"描述"`
	Domain            string                `json:"domain" description:"domain"`
	DomainLabel       string                `json:"domain_label" description:"domain label"`
	Action            string                `json:"action" description:"动作"`
	AccessMode        string                `json:"access_mode" description:"access mode"`
	Sensitive         bool                  `json:"sensitive" description:"sensitive"`
	HasOpenAPI        bool                  `json:"has_open_api" description:"has open api"`
	OpenEndpointCount int                   `json:"open_endpoint_count" description:"open endpoint count"`
	OpenEndpoints     []*APIKeyOpenEndpoint `json:"open_endpoints" description:"open endpoints"`
}

type APIKeyOpenEndpoint struct {
	Method       string `json:"method" description:"方法"`
	Path         string `json:"path" description:"路径"`
	Description  string `json:"description" description:"描述"`
	Resource     string `json:"resource,omitempty" description:"resource"`
	FunctionName string `json:"function_name,omitempty" description:"function name"`
	// Tag OpenAPI tag（Scalar 锚点 #tag/{tag}/...）
	Tag string `json:"tag,omitempty" description:"Tag OpenAPI tag（Scalar 锚点 #tag/{tag}/...）"`
	// DocURL 指向 Scalar 文档锚点：#tag/{tag}/{operationId}
	DocURL string `json:"doc_url,omitempty" description:"DocURL 指向 Scalar 文档锚点：#tag/{tag}/{operationId}"`
}

type APIKeyScopePreset struct {
	Key         string   `json:"key" description:"键"`
	Label       string   `json:"label" description:"标签文案"`
	Description string   `json:"description" description:"描述"`
	Scopes      []string `json:"scopes" description:"范围枚举"`
}

type APIKeyUsageGuide struct {
	AuthHeader  string   `json:"auth_header" description:"auth header"`
	Notes       []string `json:"notes" description:"notes"`
	CurlExample string   `json:"curl_example" description:"curl example"`
	// ApiDocUI Redoc HTML，如 /api/devops-server/v1/apidoc/ui.html
	ApiDocUI string `json:"api_doc_ui,omitempty" description:"ApiDocUI Redoc HTML，如 /api/devops-server/v1/apidoc/ui.html"`
	// ApiDocJSON Swagger 2.0 swagger.json
	ApiDocJSON string `json:"api_doc_json,omitempty" description:"api doc json"`
	// ApiDocOpenAPI OpenAPI 3.0 openapi.json
	ApiDocOpenAPI string `json:"api_doc_openapi,omitempty" description:"api doc openapi"`
	// ApiDocTryIt Swagger UI 试调页
	ApiDocTryIt string `json:"api_doc_try_it,omitempty" description:"ApiDocTryIt Swagger UI 试调页"`
}
