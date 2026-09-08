package secret

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "secret"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	CreateSecret(ctx context.Context, req *CreateSecretSpec) (*Secret, error)
	UpdateSecret(ctx context.Context, req *UpdateSecretRequest) (*Secret, error)
	DeleteSecret(ctx context.Context, req *DeleteSecretRequest) (*Secret, error)
	// GetSecret 管理端查询，始终脱敏；WithValue 将被忽略
	GetSecret(ctx context.Context, req *GetSecretRequest) (*Secret, error)
	QuerySecret(ctx context.Context, req *QuerySecretRequest) (*types.Set[*Secret], error)
	// GetSecretForResource 带资源上下文取密（可明文），强制 AccessPolicy
	GetSecretForResource(ctx context.Context, req *GetSecretForResourceRequest) (*Secret, error)
	// GetSecretForResourceByName 按空间内 secret_name 取密（可明文），强制 AccessPolicy
	GetSecretForResourceByName(ctx context.Context, req *GetSecretForResourceByNameRequest) (*Secret, error)
	ListVersions(ctx context.Context, req *ListVersionsRequest) (*types.Set[*SecretVersionView], error)
	GetVersion(ctx context.Context, req *GetVersionRequest) (*SecretVersionView, error)
	RollbackVersion(ctx context.Context, req *RollbackVersionRequest) (*Secret, error)

	// UpdateRotationPolicy 独立更新轮转绑定配置（不改密钥值 / 访问 / 存储）
	UpdateRotationPolicy(ctx context.Context, req *UpdateRotationPolicyRequest) (*Secret, error)
	// UpdateAccessPolicy 独立更新访问策略（不改密钥值 / 轮转 / 存储）
	UpdateAccessPolicy(ctx context.Context, req *UpdateAccessPolicyRequest) (*Secret, error)
	// UpdateSharePolicy 独立更新跨空间引用授权（不改密钥值 / 访问 / 轮转）
	UpdateSharePolicy(ctx context.Context, req *UpdateSharePolicyRequest) (*Secret, error)
	// UpdateOwners 独立更新负责人 / 维护人
	UpdateOwners(ctx context.Context, req *UpdateOwnersRequest) (*Secret, error)
	// UpdateLifecyclePolicy 独立更新生命周期与通知策略
	UpdateLifecyclePolicy(ctx context.Context, req *UpdateLifecyclePolicyRequest) (*Secret, error)
	// ScanLifecycleNotifications 扫描临期/逾期并投递通知（可挂平台定时）
	ScanLifecycleNotifications(ctx context.Context) (*LifecycleScanResult, error)
	// ListNotifyInbox 当前用户站内 Secret 通知
	ListNotifyInbox(ctx context.Context, req *ListNotifyInboxRequest) (*types.Set[*NotifyInbox], error)
	// MarkNotifyInboxRead 标记站内通知已读（空 ids 表示全部未读）
	MarkNotifyInboxRead(ctx context.Context, req *MarkNotifyInboxReadRequest) error
	// PreviewNotify 渲染「若现在提醒」文案（可带草稿策略）
	PreviewNotify(ctx context.Context, req *PreviewNotifyRequest) (*NotifyPreview, error)
	// TestNotify 向当前策略通道发送一条测试通知（不依赖临期状态）
	TestNotify(ctx context.Context, req *TestNotifyRequest) (*TestNotifyResult, error)
	// LifecycleStats 生命周期与通知投递指标摘要
	LifecycleStats(ctx context.Context, req *LifecycleStatsRequest) (*LifecycleStats, error)
	// QueryShareableSecrets 查询已授权给指定空间的可引用目标（创建引用类型时用）
	QueryShareableSecrets(ctx context.Context, req *QueryShareableSecretsRequest) (*types.Set[*Secret], error)
	// MigrateSecretDomain 显式纠错产品域（UpdateSecret 故意忽略 domain；见 DESIGN）
	MigrateSecretDomain(ctx context.Context, req *MigrateSecretDomainRequest) (*Secret, error)
	// MigrateStorage 显式迁仓（application ↔ vault）；见 STORAGE_BACKEND_DESIGN §10
	MigrateStorage(ctx context.Context, req *MigrateStorageRequest) (*Secret, error)
	// ProvisionPlatformCI 业务空间幂等开通托管平台 CI 引用（见 PLATFORM_SCOPE_DESIGN §6）
	ProvisionPlatformCI(ctx context.Context, req *ProvisionPlatformCIRequest) (*ProvisionPlatformCIResult, error)
	// DescribePlatformCIStatus 查询本空间平台 CI 约定名是否已开通
	DescribePlatformCIStatus(ctx context.Context, req *DescribePlatformCIStatusRequest) (*PlatformCIStatus, error)
	// PeekSecretSecurityLevel 仅读安全等级（不解密文）；引用类型看目标等级。未找到返回 ("", nil)
	PeekSecretSecurityLevel(ctx context.Context, namespace, secretName string) (SECURITY_LEVEL, error)

	// 轮转运行时
	MintRotationToken(ctx context.Context, req *MintRotationTokenRequest) (*MintRotationTokenResult, error)
	GetRotationContext(ctx context.Context, tokenPlain string) (*RotationContext, error)
	RotateWithToken(ctx context.Context, req *RotateWithTokenRequest) (*RotateWithTokenResult, error)
	RevokeRotationTokenByTask(ctx context.Context, taskID string) error
	// RevokeActiveRotationTokensBySecret 吊销某 Secret 下未消费未吊销的 token（删除/解绑时）
	RevokeActiveRotationTokensBySecret(ctx context.Context, secretID string) error
	HandleRotationTaskFinished(ctx context.Context, taskID string, status string, message string) error
	TriggerRotationNow(ctx context.Context, req *TriggerRotationNowRequest) (*TriggerRotationNowResult, error)

	// SecretCatalog 字典（含 default_engine / vault 可用性）
	SecretCatalog() *SecretCatalog
	// StorageStatus 存储引擎就绪状态；refresh=true 时对 Vault 再 Ping 一次
	StorageStatus(ctx context.Context, refresh bool) *StorageStatus
}

// StorageStatus 进程级存储后端状态（无凭证）。
type StorageStatus struct {
	DefaultEngine   string     `json:"default_engine" description:"新建默认引擎"`
	Engines         []string   `json:"engines" description:"已注册引擎"`
	VaultConfigured bool       `json:"vault_configured" description:"是否已配置 Vault"`
	VaultEnabled    bool       `json:"vault_enabled" description:"是否已注册 vault 后端"`
	VaultHealthy    bool       `json:"vault_healthy" description:"最近一次 health 是否成功"`
	VaultAddress    string     `json:"vault_address,omitempty" description:"Vault 地址（仅 host:port）"`
	VaultCheckedAt  *time.Time `json:"vault_checked_at,omitempty" description:"最近探测时间"`
	VaultMessage    string     `json:"vault_message,omitempty" description:"不健康时的说明"`
}

func NewUpdateSecretRequest() *UpdateSecretRequest {
	return &UpdateSecretRequest{UpdateSecretSpec: *NewUpdateSecretSpec()}
}

type UpdateSecretRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	UpdateBy string `json:"-"`
	// Status 可选：设为 active 时须有非空密文（启用）
	Status STATUS `json:"status,omitempty" description:"Status 可选：设为 active 时须有非空密文（启用）"`
	UpdateSecretSpec
}

func (r *UpdateSecretRequest) Validate() error {
	if err := r.UpdateSecretSpec.ApplyRequestSealed(); err != nil {
		return err
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	return r.UpdateSecretSpec.Validate()
}

func NewDeleteSecretRequest(secretId string) *DeleteSecretRequest {
	return &DeleteSecretRequest{SecretId: secretId}
}

type DeleteSecretRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	Operator string `json:"-"`
}

func (r *DeleteSecretRequest) Validate() error { return validator.Validate(r) }

func NewGetSecretRequest(secretId string) *GetSecretRequest {
	return &GetSecretRequest{SecretId: secretId}
}

type GetSecretRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	// Deprecated: 管理端永不返回明文
	WithValue bool `json:"with_value" description:"Deprecated: 管理端永不返回明文"`
}

func (r *GetSecretRequest) Validate() error { return validator.Validate(r) }

func NewGetSecretForResourceRequest(secretId string, kind RESOURCE_KIND, id, name string) *GetSecretForResourceRequest {
	return &GetSecretForResourceRequest{
		SecretId:     secretId,
		ResourceKind: kind,
		ResourceId:   id,
		ResourceName: name,
		WithValue:    true,
	}
}

type GetSecretForResourceRequest struct {
	SecretId     string        `json:"secret_id" validate:"required" description:"secret Id"`
	ResourceKind RESOURCE_KIND `json:"resource_kind" validate:"required"`
	ResourceId   string        `json:"resource_id" description:"resource Id"`
	ResourceName string        `json:"resource_name"`
	WithValue    bool          `json:"with_value"`
	// ExpectedDomain 取密域硬边界；空表示不校验域。
	ExpectedDomain DOMAIN `json:"expected_domain,omitempty" description:"期望产品域 delivery|ops；空=不校验"`
	// AllowCrossDomain 显式允许跨域（默认 false）。
	AllowCrossDomain bool `json:"allow_cross_domain,omitempty" description:"是否允许跨域取密"`
}

func (r *GetSecretForResourceRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.SecretId) == "" {
		return exception.NewBadRequest("secret_id is required")
	}
	if !IsValidResourceKind(r.ResourceKind) {
		return exception.NewBadRequest("resource_kind 无效")
	}
	return nil
}

// GetSecretForResourceByNameRequest 按名称取密（Job/配置 SecretRef 展开）。
type GetSecretForResourceByNameRequest struct {
	Namespace    string        `json:"namespace" description:"所属空间 code"`
	SecretName   string        `json:"secret_name" validate:"required"`
	ResourceKind RESOURCE_KIND `json:"resource_kind" validate:"required"`
	ResourceId   string        `json:"resource_id" description:"resource Id"`
	ResourceName string        `json:"resource_name"`
	// ResourceNameAliases 额外可匹配白名单的名称（如 Job 展示名）。
	ResourceNameAliases []string `json:"resource_name_aliases,omitempty" description:"ResourceNameAliases 额外可匹配白名单的名称（如 Job 展示名）"`
	WithValue           bool     `json:"with_value"`
	ExpectedDomain      DOMAIN   `json:"expected_domain,omitempty" description:"期望产品域 delivery|ops；空=不校验"`
	AllowCrossDomain    bool     `json:"allow_cross_domain,omitempty" description:"是否允许跨域取密"`
}

func (r *GetSecretForResourceByNameRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.SecretName) == "" {
		return exception.NewBadRequest("secret_name is required")
	}
	if !IsValidResourceKind(r.ResourceKind) {
		return exception.NewBadRequest("resource_kind 无效")
	}
	return nil
}

func NewQuerySecretRequest() *QuerySecretRequest {
	return &QuerySecretRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QuerySecretRequest struct {
	*request.PageRequest
	Namespace     string         `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords      string         `json:"keywords" form:"keywords" description:"关键词"`
	LabelKind     string         `json:"label_kind" form:"label_kind"`
	SecurityLevel SECURITY_LEVEL `json:"security_level" form:"security_level"`
	Domain        DOMAIN         `json:"domain" form:"domain"`
	// ExpiryState none|ok|remind|overdue；服务端按投影过滤（内存分页）
	ExpiryState string `json:"expiry_state" form:"expiry_state" description:"到期状态过滤"`
	// LastRotationStatus succeeded|failed|incomplete；按 rotation_policy 过滤
	LastRotationStatus string `json:"last_rotation_status" form:"last_rotation_status" description:"最近轮转状态过滤"`
}

func NewListVersionsRequest(secretId string) *ListVersionsRequest {
	return &ListVersionsRequest{SecretId: secretId, PageRequest: request.NewDefaultPageRequest()}
}

type ListVersionsRequest struct {
	*request.PageRequest
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
}

func (r *ListVersionsRequest) Validate() error { return validator.Validate(r) }

func NewGetVersionRequest(secretId string, version int) *GetVersionRequest {
	return &GetVersionRequest{SecretId: secretId, Version: version}
}

type GetVersionRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	Version  int    `json:"version" validate:"required" description:"版本"`
}

func (r *GetVersionRequest) Validate() error { return validator.Validate(r) }

func NewRollbackVersionRequest(secretId string, version int) *RollbackVersionRequest {
	return &RollbackVersionRequest{SecretId: secretId, Version: version}
}

type RollbackVersionRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	Version  int    `json:"version" validate:"required" description:"版本"`
	Operator string `json:"-"`
	Note     string `json:"note" description:"备注"`
}

func (r *RollbackVersionRequest) Validate() error { return validator.Validate(r) }

// --- 轮转运行时请求/响应 ---

type MintRotationTokenRequest struct {
	SecretId            string
	ScheduleId          string
	CronRecordId        string
	TaskId              string
	TimeoutSecond       int64
	DeleteOldCredential bool
}

type MintRotationTokenResult struct {
	TokenId   string
	Token     string
	ExpiresAt time.Time
	Inject    map[string]string
}

type RotationContext struct {
	SecretId      string            `json:"secret_id" description:"secret Id"`
	SecretName    string            `json:"secret_name" description:"secret name"`
	Namespace     string            `json:"namespace" description:"所属空间 code"`
	SecretKind    string            `json:"secret_kind,omitempty" description:"secret kind"`
	SecurityLevel string            `json:"security_level,omitempty" description:"security level"`
	Labels        map[string]string `json:"labels,omitempty" description:"标签"`
	Metadata      map[string]string `json:"metadata,omitempty" description:"metadata"`
	ExpiresAt     time.Time         `json:"expires_at" description:"expires 时间"`
	TokenId       string            `json:"token_id" description:"token Id"`
}

type RotateWithTokenRequest struct {
	Token       string `json:"-"`
	SecretValue string `json:"secret_value" description:"secret value"`
}

type RotateWithTokenResult struct {
	SecretId       string `json:"secret_id" description:"secret Id"`
	SecretName     string `json:"secret_name" description:"secret name"`
	CurrentVersion int    `json:"current_version" description:"current version"`
	AlreadyRotated bool   `json:"already_rotated,omitempty" description:"already rotated"`
	Message        string `json:"message,omitempty" description:"说明信息"`
}

type TriggerRotationNowRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	Operator string `json:"-"`
}

func (r *TriggerRotationNowRequest) Validate() error { return validator.Validate(r) }

type TriggerRotationNowResult struct {
	ScheduleId string `json:"schedule_id" description:"schedule Id"`
	RecordId   string `json:"record_id,omitempty" description:"record id（Id）"`
	Message    string `json:"message,omitempty" description:"说明信息"`
}

// UpdateRotationPolicyRequest 仅更新轮转绑定；可观测字段由运行时维护，请求中会被忽略。
type UpdateRotationPolicyRequest struct {
	SecretId string `json:"secret_id" validate:"required" description:"secret Id"`
	Operator string `json:"-"`
	// Mode / JobId / ScheduleId / Note / DeleteOldCredential
	Mode                ROTATION_MODE `json:"mode" description:"mode"`
	JobId               string        `json:"job_id,omitempty" description:"job id（Id）"`
	ScheduleId          string        `json:"schedule_id,omitempty" description:"schedule id（Id）"`
	Note                string        `json:"note,omitempty" description:"备注"`
	DeleteOldCredential bool          `json:"delete_old_credential,omitempty" description:"delete old credential"`
}

func (r *UpdateRotationPolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	pol := RotationPolicy{
		Mode:                r.Mode,
		JobId:               r.JobId,
		ScheduleId:          r.ScheduleId,
		Note:                r.Note,
		DeleteOldCredential: r.DeleteOldCredential,
	}
	pol.Normalize()
	r.Mode = pol.Mode
	r.JobId = pol.JobId
	r.ScheduleId = pol.ScheduleId
	r.Note = pol.Note
	r.DeleteOldCredential = pol.DeleteOldCredential
	if pol.Mode == ROTATION_AUTOMATIC {
		if pol.JobId == "" || pol.ScheduleId == "" {
			return exception.NewBadRequest("automatic 轮转必须同时配置 job_id 与 schedule_id")
		}
	}
	return nil
}

func (r *UpdateRotationPolicyRequest) ToPolicy(prev RotationPolicy) RotationPolicy {
	out := prev
	out.Mode = r.Mode
	out.JobId = r.JobId
	out.ScheduleId = r.ScheduleId
	out.Note = r.Note
	out.DeleteOldCredential = r.DeleteOldCredential
	out.Normalize()
	// 可观测字段保留
	out.LastRotatedAt = prev.LastRotatedAt
	out.LastRotationStatus = prev.LastRotationStatus
	out.LastRotationTaskId = prev.LastRotationTaskId
	out.LastRotationResult = prev.LastRotationResult
	return out
}

// UpdateAccessPolicyRequest 仅更新访问策略。
type UpdateAccessPolicyRequest struct {
	SecretId     string       `json:"secret_id" validate:"required" description:"secret Id"`
	Operator     string       `json:"-"`
	AccessPolicy AccessPolicy `json:"access_policy" description:"access policy"`
}

func (r *UpdateAccessPolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	r.AccessPolicy.Normalize()
	return nil
}

// UpdateSharePolicyRequest 仅更新跨空间引用授权。
type UpdateSharePolicyRequest struct {
	SecretId    string      `json:"secret_id" validate:"required" description:"secret Id"`
	Operator    string      `json:"-"`
	SharePolicy SharePolicy `json:"share_policy" description:"share policy"`
}

func (r *UpdateSharePolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	r.SharePolicy.Normalize()
	return nil
}

// UpdateOwnersRequest 仅更新负责人 / 维护人。
type UpdateOwnersRequest struct {
	SecretId        string   `json:"secret_id" validate:"required" description:"secret Id"`
	Operator        string   `json:"-"`
	OwnerUser       string   `json:"owner_user" validate:"required" description:"负责人"`
	MaintainerUsers []string `json:"maintainer_users" description:"维护人列表"`
}

func (r *UpdateOwnersRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.OwnerUser = strings.TrimSpace(r.OwnerUser)
	r.MaintainerUsers = NormalizeOwnerUserList(r.MaintainerUsers)
	if r.OwnerUser == "" {
		return exception.NewBadRequest("owner_user 必填")
	}
	return validator.Validate(r)
}

// UpdateLifecyclePolicyRequest 仅更新生命周期 / 通知。
type UpdateLifecyclePolicyRequest struct {
	SecretId        string          `json:"secret_id" validate:"required" description:"secret Id"`
	Operator        string          `json:"-"`
	LifecyclePolicy LifecyclePolicy `json:"lifecycle_policy" description:"lifecycle policy"`
}

func (r *UpdateLifecyclePolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	r.LifecyclePolicy.Normalize()
	return validateWebhookURL(r.LifecyclePolicy.Notify.WebhookURL)
}

// LifecycleScanResult 扫描结果摘要。
type LifecycleScanResult struct {
	Scanned int `json:"scanned" description:"扫描 Secret 数"`
	Sent    int `json:"sent" description:"新发送通知数"`
	Skipped int `json:"skipped" description:"去重跳过数"`
}

// LifecycleStatsRequest 生命周期指标查询。
type LifecycleStatsRequest struct {
	Domain    DOMAIN `json:"domain" form:"domain" description:"产品域过滤"`
	Namespace string `json:"namespace" form:"namespace" description:"空间过滤"`
}

func NewLifecycleStatsRequest() *LifecycleStatsRequest {
	return &LifecycleStatsRequest{}
}

// LifecycleStats 临期/逾期/轮转异常/通知投递摘要。
type LifecycleStats struct {
	Total                 int       `json:"total" description:"Secret 总数"`
	Active                int       `json:"active"`
	Pending               int       `json:"pending"`
	PendingStale          int       `json:"pending_stale" description:"pending 已超滞留阈值"`
	Inactive              int       `json:"inactive"`
	ExpiryNone            int       `json:"expiry_none"`
	ExpiryOK              int       `json:"expiry_ok"`
	ExpiryRemind          int       `json:"expiry_remind"`
	ExpiryOverdue         int       `json:"expiry_overdue"`
	RotationAbnormal      int       `json:"rotation_abnormal" description:"最近轮转失败或空转"`
	NotifySent7d          int64     `json:"notify_sent_7d" description:"近 7 日通知账本条数"`
	NotifyChannelError7d  int64     `json:"notify_channel_error_7d" description:"近 7 日含通道错误的账本条数"`
	NotifyDeliveryOKRate7d float64  `json:"notify_delivery_ok_rate_7d" description:"近 7 日无通道错误占比"`
	GeneratedAt           time.Time `json:"generated_at"`
}

// ListNotifyInboxRequest 站内通知列表。
type ListNotifyInboxRequest struct {
	*request.PageRequest
	UserName string `json:"user_name" description:"用户名；空则由 API 层填当前用户"`
	UnreadOnly bool `json:"unread_only" description:"仅未读"`
}

func NewListNotifyInboxRequest() *ListNotifyInboxRequest {
	return &ListNotifyInboxRequest{PageRequest: request.NewDefaultPageRequest()}
}

// MarkNotifyInboxReadRequest 标记已读。
type MarkNotifyInboxReadRequest struct {
	UserName string   `json:"user_name" description:"用户名；API 层填当前用户"`
	Ids      []string `json:"ids,omitempty" description:"通知 id；空则标记该用户全部未读"`
}

func NewMarkNotifyInboxReadRequest() *MarkNotifyInboxReadRequest {
	return &MarkNotifyInboxReadRequest{}
}

// PreviewNotifyRequest 通知文案预览；可覆盖草稿 lifecycle / owners。
type PreviewNotifyRequest struct {
	SecretId string `json:"secret_id"`
	// LifecyclePolicy 非空则按草稿渲染（不落库）。
	LifecyclePolicy *LifecyclePolicy `json:"lifecycle_policy,omitempty"`
	OwnerUser       string           `json:"owner_user,omitempty"`
	MaintainerUsers []string         `json:"maintainer_users,omitempty"`
}

func (r *PreviewNotifyRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.SecretId) == "" {
		return fmt.Errorf("secret_id is required")
	}
	return nil
}

// TestNotifyRequest 测通道。
type TestNotifyRequest struct {
	SecretId string `json:"secret_id"`
	Operator string `json:"operator,omitempty"`
}

func (r *TestNotifyRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.SecretId) == "" {
		return fmt.Errorf("secret_id is required")
	}
	return nil
}

// TestNotifyResult 测通道结果。
type TestNotifyResult struct {
	Sent          bool              `json:"sent" description:"是否新写入账本并投递"`
	EventType     string            `json:"event_type"`
	Title         string            `json:"title"`
	Body          string            `json:"body"`
	ChannelStatus map[string]string `json:"channel_status,omitempty"`
}

// QueryShareableSecretsRequest 列出已授权给 ForNamespace 的目标 Secret。
type QueryShareableSecretsRequest struct {
	*request.PageRequest
	ForNamespace string `json:"for_namespace" form:"for_namespace"`
	Keywords     string `json:"keywords" form:"keywords" description:"关键词"`
	LabelKind    string `json:"label_kind" form:"label_kind"`
	Domain       DOMAIN `json:"domain" form:"domain"`
}

func NewQueryShareableSecretsRequest() *QueryShareableSecretsRequest {
	return &QueryShareableSecretsRequest{PageRequest: request.NewDefaultPageRequest()}
}

// MigrateSecretDomainRequest 显式迁移产品域（交付 ↔ 运维）。
type MigrateSecretDomainRequest struct {
	SecretId     string `json:"secret_id" validate:"required" description:"secret Id"`
	TargetDomain DOMAIN `json:"target_domain" validate:"required" description:"目标域 delivery|ops"`
	// Confirm 必须为 true，防止误点
	Confirm  bool   `json:"confirm" description:"确认迁移"`
	Operator string `json:"-"`
}

func (r *MigrateSecretDomainRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.SecretId) == "" {
		return exception.NewBadRequest("secret_id is required")
	}
	if !r.Confirm {
		return exception.NewBadRequest("请确认迁移：confirm=true")
	}
	d := NormalizeDomain(r.TargetDomain)
	if !IsValidDomain(d) {
		return exception.NewBadRequest("target_domain 无效，可选: delivery / ops")
	}
	r.TargetDomain = d
	return nil
}

// ProvisionPlatformCIRequest 业务空间开通托管平台 CI 引用。
type ProvisionPlatformCIRequest struct {
	Namespace string `json:"namespace,omitempty" description:"目标空间；API 层默认当前空间"`
	Domain    DOMAIN `json:"domain,omitempty" description:"产品域 delivery|ops；默认 delivery"`
	Operator  string `json:"-"`
}

func (r *ProvisionPlatformCIRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Domain = NormalizeDomain(r.Domain)
	if r.Domain == "" {
		r.Domain = DOMAIN_DELIVERY
	}
	if !IsValidDomain(r.Domain) {
		return exception.NewBadRequest("domain 无效，可选: delivery / ops")
	}
	return nil
}

// ProvisionPlatformCIResult 开通结果（幂等摘要）。
type ProvisionPlatformCIResult struct {
	Created []string                     `json:"created" description:"新创建的约定名"`
	Skipped []string                     `json:"skipped" description:"已存在或冲突跳过"`
	Missing []string                     `json:"missing" description:"无可引用目标"`
	Failed  []ProvisionPlatformCIFailure `json:"failed" description:"失败项"`
	Upgraded []string                    `json:"upgraded,omitempty" description:"已有引用补打托管标签"`
}

// ProvisionPlatformCIFailure 单项失败。
type ProvisionPlatformCIFailure struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// DescribePlatformCIStatusRequest 查询平台 CI 开通状态。
type DescribePlatformCIStatusRequest struct {
	Namespace string `json:"namespace,omitempty"`
	Domain    DOMAIN `json:"domain,omitempty" form:"domain"`
}

func (r *DescribePlatformCIStatusRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Domain = NormalizeDomain(r.Domain)
	if r.Domain == "" {
		r.Domain = DOMAIN_DELIVERY
	}
	if !IsValidDomain(r.Domain) {
		return exception.NewBadRequest("domain 无效，可选: delivery / ops")
	}
	return nil
}

// MigrateStorageRequest 显式迁移存储引擎（application ↔ vault）。
type MigrateStorageRequest struct {
	SecretId     string         `json:"secret_id" validate:"required" description:"secret Id"`
	TargetEngine STORAGE_ENGINE `json:"target_engine" validate:"required" description:"目标引擎 application|vault"`
	// Confirm 必须为 true，防止误点
	Confirm bool `json:"confirm" description:"确认迁仓"`
	// DestroySource 迁仓成功后销毁源引擎数据（application：清空版本表密文列；vault：Delete path）。默认 false。
	DestroySource bool   `json:"destroy_source,omitempty" description:"是否销毁源引擎数据"`
	Operator      string `json:"-"`
}

func (r *MigrateStorageRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.SecretId) == "" {
		return exception.NewBadRequest("secret_id is required")
	}
	if !r.Confirm {
		return exception.NewBadRequest("请确认迁仓：confirm=true")
	}
	e := NormalizeStorageEngine(r.TargetEngine)
	switch e {
	case STORAGE_APPLICATION, STORAGE_VAULT:
		r.TargetEngine = e
	case STORAGE_KMS:
		return exception.NewBadRequest("存储引擎 kms 尚未对接")
	default:
		return exception.NewBadRequest("target_engine 无效，可选: application / vault")
	}
	return nil
}

// ResolveSecretRequest OpenAPI 取密（经 AccessPolicy；支持 MLE 密封）。
type ResolveSecretRequest struct {
	SecretId     string        `json:"-" description:"path secret id"`
	ResourceKind RESOURCE_KIND `json:"resource_kind,omitempty" description:"默认 service_account（API Key）"`
	ResourceId   string        `json:"resource_id,omitempty" description:"默认当前 Token 的 user_id"`
	ResourceName string        `json:"resource_name,omitempty" description:"可选资源名"`
	ExpectedDomain DOMAIN      `json:"expected_domain,omitempty" description:"期望域 delivery|ops；空=不校验"`
	AllowCrossDomain bool      `json:"allow_cross_domain,omitempty" description:"是否允许跨域"`
}

// ResolveSecretResponse 取密响应；密封时 secret_value 为空。
type ResolveSecretResponse struct {
	Id           string `json:"id" description:"secret Id"`
	SecretName   string `json:"secret_name" description:"名称"`
	Domain       string `json:"domain" description:"产品域"`
	SecretKind   string `json:"secret_kind" description:"用途类型"`
	SecretValue  string `json:"secret_value,omitempty" description:"明文；密封时为空"`
	ValueSealed  *SealedField `json:"value_sealed,omitempty" description:"JWE 密封字段"`
	ValueJWS     string       `json:"value_jws,omitempty" description:"可选：平台对 JWE 的 JWS（Accept-Signed: jws）"`
	Seal         *SealInfo    `json:"seal,omitempty" description:"密封算法元信息"`
}

// SealedField 与 token/encryption.SealedValue JSON 对齐。
type SealedField struct {
	Kid string `json:"kid" description:"kid"`
	JWE string `json:"jwe" description:"JWE Compact"`
}

// SealInfo 密封算法。
type SealInfo struct {
	Alg    string `json:"alg" description:"JWE alg"`
	Enc    string `json:"enc" description:"JWE enc"`
	SigAlg string `json:"sig_alg,omitempty" description:"JWS alg（若有 value_jws）"`
}

