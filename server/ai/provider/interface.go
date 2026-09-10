package provider

import (
	"context"
	"errors"

	"github.com/infraboard/mcube/v2/ioc"
)

// APP_NAME IoC 名（内部客户端，无独立 HTTP）。
const APP_NAME = "ai_provider"

// ErrDisabled 未启用上游模型（P0 默认）；调用方应 fallback 规则引擎。
var ErrDisabled = errors.New("ai provider disabled")

// FallbackRules / FallbackError 失败策略（设计 L4）。
const (
	FallbackRules = "rules"
	FallbackError = "error"
)

// GetService 获取 LLM 出口。未注册时 panic，调用方请用 TryService。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// TryService 未挂载时返回 nil。
func TryService() Service {
	defer func() { _ = recover() }()
	v := ioc.Controller().Get(APP_NAME)
	if v == nil {
		return nil
	}
	s, _ := v.(Service)
	return s
}

// CompleteRequest OpenAI 兼容对话输入（已脱敏内容，禁止含 Secret）。
type CompleteRequest struct {
	// Namespace 用于合并空间 LLM 覆盖（§7.3）；空则仅平台配置。
	Namespace   string  `json:"namespace,omitempty"`
	System      string  `json:"system,omitempty"`
	User        string  `json:"user"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
	Temperature float32 `json:"temperature,omitempty"`
}

// CompleteResult 上游返回。
type CompleteResult struct {
	Content    string `json:"content"`
	Model      string `json:"model"`
	TokensUsed int    `json:"tokens_used,omitempty" description:"上游 usage.total_tokens；无则 0"`
}

// QuotaPolicy 空间页内 LLM 配额（设计 §7.7）；0 表示该项不限额。
type QuotaPolicy struct {
	SpaceRPM            int    `json:"space_rpm"`
	SpaceDailyTokens    int    `json:"space_daily_tokens"`
	MaxInflightPerSpace int    `json:"max_inflight_per_space"`
	MaxInflightPerUser  int    `json:"max_inflight_per_user"`
	Backend             string `json:"backend,omitempty" description:"memory|redis"`
}

// ErrQuotaExceeded 空间/用户配额耗尽；助手应 fallback=rules 并提示。
var ErrQuotaExceeded = errors.New("ai space quota exceeded")

// Service OpenAI 兼容 chat/completions 出口。
type Service interface {
	Enabled() bool
	// EnabledFor 合并空间覆盖后是否启用 LLM。
	EnabledFor(ctx context.Context, namespace string) bool
	FallbackMode() string
	// FallbackModeFor 合并空间覆盖后的 fallback。
	FallbackModeFor(ctx context.Context, namespace string) string
	// PlatformLLMConfig 平台生效出口 = 默认 Provider 或启动配置（不含 Secret 明文）。
	PlatformLLMConfig() LLMConfig
	GetCatalog(ctx context.Context) (*Catalog, error)
	GetPlatformLLM(ctx context.Context) (*PlatformLLMView, error)
	PutPlatformLLM(ctx context.Context, in *PutPlatformLLMRequest) (*PlatformLLMView, error)
	DeletePlatformLLM(ctx context.Context) error
	ListLLMProviders(ctx context.Context) ([]*LLMProvider, error)
	GetLLMProvider(ctx context.Context, id string) (*LLMProvider, error)
	CreateLLMProvider(ctx context.Context, in *CreateLLMProviderRequest) (*LLMProvider, error)
	UpdateLLMProvider(ctx context.Context, in *UpdateLLMProviderRequest) (*LLMProvider, error)
	DeleteLLMProvider(ctx context.Context, id string) error
	SetDefaultLLMProvider(ctx context.Context, id string) (*LLMProvider, error)
	// LLMConfigFor 合并空间选用后的生效出口配置。
	LLMConfigFor(ctx context.Context, namespace string) LLMConfig
	GetSpaceLLM(ctx context.Context, namespace string) (*SpaceLLMView, error)
	PutSpaceLLM(ctx context.Context, in *PutSpaceLLMRequest) (*SpaceLLMView, error)
	DeleteSpaceLLM(ctx context.Context, namespace string) error
	QuotaPolicy() QuotaPolicy
	QuotaPolicyFor(ctx context.Context, namespace string) QuotaPolicy
	GetSpaceQuota(ctx context.Context, namespace string) (*SpaceQuotaView, error)
	PutSpaceQuota(ctx context.Context, in *PutSpaceQuotaRequest) (*SpaceQuotaView, error)
	DeleteSpaceQuota(ctx context.Context, namespace string) error
	BeginLLMCall(ctx context.Context, namespace, subjectID string, estimateTokens int) (release func(usedTokens int), err error)
	Complete(ctx context.Context, in *CompleteRequest) (*CompleteResult, error)
}
