package impl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ProviderServiceImpl{
		TimeoutSec:  60,
		MaxTokens:   2048,
		Temperature: 0.2,
		Fallback:    provider.FallbackRules,
		Model:       "gpt-4o-mini",
	})
}

var _ provider.Service = (*ProviderServiceImpl)(nil)

// ProviderServiceImpl OpenAI 兼容出口；默认 Enabled=false。
type ProviderServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	EnableLLM bool `json:"enabled" toml:"enabled" yaml:"enabled" env:"AI_PROVIDER_ENABLED"`
	BaseURL   string `json:"base_url" toml:"base_url" yaml:"base_url" env:"AI_PROVIDER_BASE_URL"`
	// APIKeySecretID 生产推荐：经 Secret AccessPolicy 取密（resource_kind=assistant）。
	APIKeySecretID string `json:"api_key_secret_id" toml:"api_key_secret_id" yaml:"api_key_secret_id" env:"AI_PROVIDER_API_KEY_SECRET_ID"`
	// APIKey 仅本地联调；有 Secret Id 时忽略。禁止把明文 Key 写入持久化配置入库。
	APIKey      string  `json:"-" toml:"api_key" yaml:"api_key" env:"AI_PROVIDER_API_KEY"`
	Model       string  `json:"model" toml:"model" yaml:"model" env:"AI_PROVIDER_MODEL"`
	TimeoutSec  int     `json:"timeout_sec" toml:"timeout_sec" yaml:"timeout_sec" env:"AI_PROVIDER_TIMEOUT_SEC"`
	MaxTokens   int     `json:"max_tokens" toml:"max_tokens" yaml:"max_tokens" env:"AI_PROVIDER_MAX_TOKENS"`
	Temperature float32 `json:"temperature" toml:"temperature" yaml:"temperature" env:"AI_PROVIDER_TEMPERATURE"`
	Fallback    string  `json:"fallback" toml:"fallback" yaml:"fallback" env:"AI_PROVIDER_FALLBACK"`
	// SpaceRPM 每空间每分钟 LLM 调用上限；0=不限。
	SpaceRPM int `json:"space_rpm" toml:"space_rpm" yaml:"space_rpm" env:"AI_PROVIDER_SPACE_RPM"`
	// SpaceDailyTokens 每空间每日 token 上限（UTC 日）；0=不限。
	SpaceDailyTokens int `json:"space_daily_tokens" toml:"space_daily_tokens" yaml:"space_daily_tokens" env:"AI_PROVIDER_SPACE_DAILY_TOKENS"`
	// MaxInflightPerSpace 每空间并发 LLM 上限；0=不限（建议 2～5）。
	MaxInflightPerSpace int `json:"max_inflight_per_space" toml:"max_inflight_per_space" yaml:"max_inflight_per_space" env:"AI_PROVIDER_MAX_INFLIGHT_SPACE"`
	// MaxInflightPerUser 每用户并发 LLM 上限；0=不限。
	MaxInflightPerUser int `json:"max_inflight_per_user" toml:"max_inflight_per_user" yaml:"max_inflight_per_user" env:"AI_PROVIDER_MAX_INFLIGHT_USER"`
	// QuotaBackend memory（默认）| redis（多副本共享计数，用平台 [redis]）。
	QuotaBackend string `json:"quota_backend" toml:"quota_backend" yaml:"quota_backend" env:"AI_PROVIDER_QUOTA_BACKEND"`

	http            *http.Client
	quota           llmQuota
	spaceQuotaCache *sync.Map
	spaceLLMCache   *sync.Map

	providerCatalogCacheMu *sync.Mutex
	providerCatalogCache   *providerCatalogCacheEntry
	platformLLMCacheMu     *sync.Mutex
	platformEffCache       *platformEffCacheEntry
}

type platformEffCacheEntry struct {
	cfg provider.LLMConfig
	exp time.Time
}

func (i *ProviderServiceImpl) Name() string { return provider.APP_NAME }

func (i *ProviderServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if i.TimeoutSec <= 0 {
		i.TimeoutSec = 60
	}
	if i.MaxTokens <= 0 {
		i.MaxTokens = 2048
	}
	i.http = &http.Client{Timeout: time.Duration(i.TimeoutSec) * time.Second}
	if i.MaxInflightPerSpace < 0 {
		i.MaxInflightPerSpace = 0
	}
	if i.MaxInflightPerUser < 0 {
		i.MaxInflightPerUser = 0
	}
	i.QuotaBackend = normalizeQuotaBackend(i.QuotaBackend)
	i.spaceQuotaCache = &sync.Map{}
	i.spaceLLMCache = &sync.Map{}
	i.providerCatalogCacheMu = &sync.Mutex{}
	i.platformLLMCacheMu = &sync.Mutex{}
	if datasource.Get() != nil && datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&provider.SpaceQuota{},
			&provider.SpaceLLM{},
			&provider.PlatformLLM{},
			&provider.LLMProvider{},
		); err != nil {
			i.log.Error().Msgf("auto migrate ai_provider space tables: %s", err)
			return err
		}
	}
	i.quota = i.buildQuota()
	i.log.Info().
		Bool("enabled", i.EnableLLM).
		Str("model", i.Model).
		Str("fallback", i.FallbackMode()).
		Bool("has_secret_id", strings.TrimSpace(i.APIKeySecretID) != "").
		Int("space_rpm", i.SpaceRPM).
		Int("space_daily_tokens", i.SpaceDailyTokens).
		Str("quota_backend", i.QuotaBackend).
		Msg("ai provider init")
	return nil
}

func (i *ProviderServiceImpl) buildQuota() llmQuota {
	pol := i.QuotaPolicy()
	if normalizeQuotaBackend(i.QuotaBackend) != quotaBackendRedis {
		return newMemoryQuota(pol)
	}
	rdb := tryRedisClient()
	if rdb == nil {
		if i.log != nil {
			i.log.Warn().Msg("ai quota_backend=redis but client nil; fallback memory")
		}
		return newMemoryQuota(pol)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		if i.log != nil {
			i.log.Warn().Err(err).Msg("ai quota_backend=redis ping failed; fallback memory")
		}
		return newMemoryQuota(pol)
	}
	return newRedisQuota(rdb, pol)
}

func (i *ProviderServiceImpl) Enabled() bool { return i != nil && i.EnableLLM }

func (i *ProviderServiceImpl) QuotaPolicy() provider.QuotaPolicy {
	if i == nil {
		return provider.QuotaPolicy{}
	}
	return provider.QuotaPolicy{
		SpaceRPM:            i.SpaceRPM,
		SpaceDailyTokens:    i.SpaceDailyTokens,
		MaxInflightPerSpace: i.MaxInflightPerSpace,
		MaxInflightPerUser:  i.MaxInflightPerUser,
		Backend:             normalizeQuotaBackend(i.QuotaBackend),
	}
}

func (i *ProviderServiceImpl) BeginLLMCall(ctx context.Context, namespace, subjectID string, estimateTokens int) (func(int), error) {
	if i == nil || i.quota == nil {
		return func(int) {}, nil
	}
	pol := i.QuotaPolicyFor(ctx, namespace)
	return i.quota.begin(ctx, namespace, subjectID, estimateTokens, pol)
}

func (i *ProviderServiceImpl) FallbackMode() string {
	if i == nil {
		return provider.FallbackRules
	}
	f := strings.ToLower(strings.TrimSpace(i.Fallback))
	if f == provider.FallbackError {
		return provider.FallbackError
	}
	return provider.FallbackRules
}

func (i *ProviderServiceImpl) Complete(ctx context.Context, in *provider.CompleteRequest) (*provider.CompleteResult, error) {
	if in == nil || strings.TrimSpace(in.User) == "" {
		return nil, fmt.Errorf("complete user message is required")
	}
	cfg := i.LLMConfigFor(ctx, in.Namespace)
	if !cfg.Enabled {
		return nil, provider.ErrDisabled
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("ai provider base_url is empty")
	}
	if !strings.HasSuffix(base, "/v1") {
		base += "/v1"
	}
	url := base + "/chat/completions"

	apiKey, err := i.resolveAPIKey(ctx, cfg.APIKeySecretID)
	if err != nil {
		return nil, err
	}

	maxTok := in.MaxTokens
	if maxTok <= 0 {
		maxTok = i.MaxTokens
	}
	temp := in.Temperature
	if temp == 0 {
		temp = i.Temperature
	}
	model := cfg.Model
	if model == "" {
		model = i.Model
	}
	msgs := []map[string]string{}
	if s := strings.TrimSpace(in.System); s != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": s})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": in.User})
	body, err := json.Marshal(map[string]any{
		"model":       model,
		"messages":    msgs,
		"max_tokens":  maxTok,
		"temperature": temp,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := i.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ai provider http %d: %s", resp.StatusCode, truncate(string(raw), 400))
	}
	var parsed struct {
		Model   string `json:"model"`
		Usage   struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	content := ""
	if len(parsed.Choices) > 0 {
		content = strings.TrimSpace(parsed.Choices[0].Message.Content)
	}
	if content == "" {
		return nil, fmt.Errorf("ai provider empty completion")
	}
	outModel := parsed.Model
	if outModel == "" {
		outModel = model
	}
	return &provider.CompleteResult{
		Content:    content,
		Model:      outModel,
		TokensUsed: parsed.Usage.TotalTokens,
	}, nil
}

func (i *ProviderServiceImpl) resolveAPIKey(ctx context.Context, secretID string) (string, error) {
	sid := strings.TrimSpace(secretID)
	if sid == "" {
		sid = strings.TrimSpace(i.APIKeySecretID)
	}
	if sid != "" {
		req := secret.NewGetSecretForResourceRequest(sid, secret.RESOURCE_ASSISTANT, "ai_provider", "ai_provider")
		req.ExpectedDomain = secret.DOMAIN_OPS
		req.AllowCrossDomain = true // 平台 LLM 钥可能落在 delivery 空间
		sec, err := secret.GetService().GetSecretForResource(ctx, req)
		if err != nil {
			return "", fmt.Errorf("resolve api_key_secret_id: %w", err)
		}
		if sec == nil || strings.TrimSpace(sec.SecretValue) == "" {
			return "", fmt.Errorf("api_key_secret_id %s 无明文值", sid)
		}
		return strings.TrimSpace(sec.SecretValue), nil
	}
	if k := strings.TrimSpace(i.APIKey); k != "" {
		return k, nil
	}
	return "", nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
