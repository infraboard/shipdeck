package impl

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/ai/provider"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const spaceLLMCacheTTL = 30 * time.Second

type spaceLLMCacheEntry struct {
	row *provider.SpaceLLM
	exp time.Time
}

func (i *ProviderServiceImpl) loadSpaceLLM(ctx context.Context, namespace string) (*provider.SpaceLLM, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" || namespace == "_" {
		return nil, nil
	}
	if i.spaceLLMCache == nil {
		i.spaceLLMCache = &sync.Map{}
	}
	if v, ok := i.spaceLLMCache.Load(namespace); ok {
		e := v.(spaceLLMCacheEntry)
		if time.Now().Before(e.exp) {
			return e.row, nil
		}
	}
	db := datasource.DB()
	if db == nil {
		return nil, nil
	}
	var row provider.SpaceLLM
	err := db.WithContext(ctx).Where("namespace = ?", namespace).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			i.spaceLLMCache.Store(namespace, spaceLLMCacheEntry{row: nil, exp: time.Now().Add(spaceLLMCacheTTL)})
			return nil, nil
		}
		return nil, err
	}
	cp := row
	i.spaceLLMCache.Store(namespace, spaceLLMCacheEntry{row: &cp, exp: time.Now().Add(spaceLLMCacheTTL)})
	return &cp, nil
}

func (i *ProviderServiceImpl) invalidateSpaceLLMCache(namespace string) {
	if i.spaceLLMCache == nil {
		return
	}
	i.spaceLLMCache.Delete(strings.TrimSpace(namespace))
}

func (i *ProviderServiceImpl) resolveSpaceLLMConfig(ctx context.Context, plat provider.LLMConfig, ov *provider.SpaceLLM) (provider.LLMConfig, string) {
	if ov == nil {
		return plat, provider.SpaceLLMModePlatformDefault
	}
	mode := ov.ResolvedMode()
	switch mode {
	case provider.SpaceLLMModeProviderRef:
		p, err := i.findProviderByID(ctx, ov.ProviderID)
		if err != nil || p == nil {
			return plat, provider.SpaceLLMModePlatformDefault
		}
		return p.ToLLMConfig(), provider.SpaceLLMModeProviderRef
	case provider.SpaceLLMModeCustom:
		return provider.MergeLLMConfig(plat, ov), provider.SpaceLLMModeCustom
	default:
		return plat, provider.SpaceLLMModePlatformDefault
	}
}

func (i *ProviderServiceImpl) LLMConfigFor(ctx context.Context, namespace string) provider.LLMConfig {
	plat := i.PlatformLLMConfig()
	ov, err := i.loadSpaceLLM(ctx, namespace)
	if err != nil || ov == nil {
		return plat
	}
	cfg, _ := i.resolveSpaceLLMConfig(ctx, plat, ov)
	return cfg
}

func (i *ProviderServiceImpl) EnabledFor(ctx context.Context, namespace string) bool {
	return i.LLMConfigFor(ctx, namespace).Enabled
}

func (i *ProviderServiceImpl) FallbackModeFor(ctx context.Context, namespace string) string {
	f := strings.ToLower(strings.TrimSpace(i.LLMConfigFor(ctx, namespace).Fallback))
	if f == provider.FallbackError {
		return provider.FallbackError
	}
	return provider.FallbackRules
}

func (i *ProviderServiceImpl) providerOptions(ctx context.Context) []provider.LLMProviderOption {
	items, err := i.listProvidersCached(ctx)
	if err != nil {
		return nil
	}
	out := make([]provider.LLMProviderOption, 0, len(items))
	for _, p := range items {
		if p == nil {
			continue
		}
		out = append(out, p.AsOption())
	}
	return out
}

func (i *ProviderServiceImpl) GetSpaceLLM(ctx context.Context, namespace string) (*provider.SpaceLLMView, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	plat := i.PlatformLLMConfig()
	ov, err := i.loadSpaceLLM(ctx, namespace)
	if err != nil {
		return nil, exception.NewInternalServerError("load space llm: %s", err.Error())
	}
	eff, mode := i.resolveSpaceLLMConfig(ctx, plat, ov)
	view := &provider.SpaceLLMView{
		Namespace: namespace,
		Mode:      mode,
		Platform:  plat,
		Effective: eff,
		Source:    mode,
		Providers: i.providerOptions(ctx),
	}
	if mode == provider.SpaceLLMModePlatformDefault {
		view.Source = "platform"
	}
	if ov != nil && ov.HasAnyOverride() {
		view.Override = ov
		view.ProviderID = strings.TrimSpace(ov.ProviderID)
		if mode == provider.SpaceLLMModeCustom {
			view.Source = "custom"
		}
	}
	return view, nil
}

func (i *ProviderServiceImpl) PutSpaceLLM(ctx context.Context, in *provider.PutSpaceLLMRequest) (*provider.SpaceLLMView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if in.Mode == "" {
		return nil, exception.NewBadRequest("mode must be platform_default|provider_ref|custom")
	}
	if in.Fallback != nil {
		f := *in.Fallback
		if f != "" && f != provider.FallbackRules && f != provider.FallbackError {
			return nil, exception.NewBadRequest("fallback must be rules|error")
		}
	}
	if in.Mode == provider.SpaceLLMModePlatformDefault {
		if err := i.DeleteSpaceLLM(ctx, in.Namespace); err != nil {
			return nil, err
		}
		return i.GetSpaceLLM(ctx, in.Namespace)
	}
	if in.Mode == provider.SpaceLLMModeProviderRef {
		if in.ProviderID == "" {
			return nil, exception.NewBadRequest("provider_id is required when mode=provider_ref")
		}
		p, err := i.findProviderByID(ctx, in.ProviderID)
		if err != nil {
			return nil, exception.NewInternalServerError("load provider: %s", err.Error())
		}
		if p == nil {
			return nil, exception.NewBadRequest("provider_id not found")
		}
		if !p.Enabled {
			return nil, exception.NewBadRequest("所选 Provider 已禁用")
		}
		if p.Enabled && strings.TrimSpace(p.BaseURL) == "" {
			return nil, exception.NewBadRequest("所选 Provider 缺少 base_url")
		}
	}
	row := provider.NewSpaceLLMFromPut(in)
	plat := i.PlatformLLMConfig()
	eff, _ := i.resolveSpaceLLMConfig(ctx, plat, row)
	if in.Mode == provider.SpaceLLMModeCustom {
		eff = provider.MergeLLMConfig(plat, row)
	}
	if eff.Enabled && strings.TrimSpace(eff.BaseURL) == "" {
		return nil, exception.NewBadRequest("enabled 时须配置 base_url（空间自定义或平台默认）")
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "namespace"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"mode", "provider_id", "enabled", "base_url", "api_key_secret_id", "model", "fallback", "update_at", "update_by",
		}),
	}).Create(row).Error
	if err != nil {
		return nil, exception.NewInternalServerError("upsert space llm: %s", err.Error())
	}
	i.invalidateSpaceLLMCache(in.Namespace)
	return i.GetSpaceLLM(ctx, in.Namespace)
}

func (i *ProviderServiceImpl) DeleteSpaceLLM(ctx context.Context, namespace string) error {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	db := datasource.DB()
	if db == nil {
		return exception.NewInternalServerError("datasource unavailable")
	}
	if err := db.WithContext(ctx).Where("namespace = ?", namespace).Delete(&provider.SpaceLLM{}).Error; err != nil {
		return exception.NewInternalServerError("delete space llm: %s", err.Error())
	}
	i.invalidateSpaceLLMCache(namespace)
	return nil
}
