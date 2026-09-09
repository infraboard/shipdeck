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

func (i *ProviderServiceImpl) PlatformLLMConfig() provider.LLMConfig {
	if i == nil {
		return provider.LLMConfig{Fallback: provider.FallbackRules}
	}
	return provider.LLMConfig{
		Enabled:        i.EnableLLM,
		BaseURL:        strings.TrimSpace(i.BaseURL),
		APIKeySecretID: strings.TrimSpace(i.APIKeySecretID),
		Model:          strings.TrimSpace(i.Model),
		Fallback:       i.FallbackMode(),
	}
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

func (i *ProviderServiceImpl) LLMConfigFor(ctx context.Context, namespace string) provider.LLMConfig {
	plat := i.PlatformLLMConfig()
	ov, err := i.loadSpaceLLM(ctx, namespace)
	if err != nil || ov == nil {
		return plat
	}
	return provider.MergeLLMConfig(plat, ov)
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
	view := &provider.SpaceLLMView{
		Namespace: namespace,
		Platform:  plat,
		Effective: provider.MergeLLMConfig(plat, ov),
		Source:    "platform",
	}
	if ov != nil && ov.HasAnyOverride() {
		view.Override = ov
		view.Source = "override"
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
	if in.Fallback != nil {
		f := *in.Fallback
		if f != "" && f != provider.FallbackRules && f != provider.FallbackError {
			return nil, exception.NewBadRequest("fallback must be rules|error")
		}
	}
	row := provider.NewSpaceLLMFromPut(in)
	// 设计：空间启用时须有 base_url（覆盖或平台）
	eff := provider.MergeLLMConfig(i.PlatformLLMConfig(), row)
	if eff.Enabled && strings.TrimSpace(eff.BaseURL) == "" {
		return nil, exception.NewBadRequest("enabled 时须配置 base_url（空间覆盖或平台默认）")
	}
	if !row.HasAnyOverride() {
		if err := i.DeleteSpaceLLM(ctx, in.Namespace); err != nil {
			return nil, err
		}
		return i.GetSpaceLLM(ctx, in.Namespace)
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "namespace"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"enabled", "base_url", "api_key_secret_id", "model", "fallback", "update_at", "update_by",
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
