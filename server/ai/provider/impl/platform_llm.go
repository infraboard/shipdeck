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
)

const providerCatalogCacheTTL = 15 * time.Second

type providerCatalogCacheEntry struct {
	items []*provider.LLMProvider
	exp   time.Time
}

func (i *ProviderServiceImpl) bootstrapLLMConfig() provider.LLMConfig {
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

func (i *ProviderServiceImpl) invalidateProviderCatalogCache() {
	if i.providerCatalogCacheMu == nil {
		i.providerCatalogCacheMu = &sync.Mutex{}
	}
	i.providerCatalogCacheMu.Lock()
	i.providerCatalogCache = nil
	i.providerCatalogCacheMu.Unlock()
	i.invalidatePlatformLLMCache()
}

func (i *ProviderServiceImpl) invalidatePlatformLLMCache() {
	if i.platformLLMCacheMu == nil {
		i.platformLLMCacheMu = &sync.Mutex{}
	}
	i.platformLLMCacheMu.Lock()
	i.platformEffCache = nil
	i.platformLLMCacheMu.Unlock()
}

func (i *ProviderServiceImpl) listProvidersCached(ctx context.Context) ([]*provider.LLMProvider, error) {
	if i.providerCatalogCacheMu == nil {
		i.providerCatalogCacheMu = &sync.Mutex{}
	}
	i.providerCatalogCacheMu.Lock()
	defer i.providerCatalogCacheMu.Unlock()
	if i.providerCatalogCache != nil && time.Now().Before(i.providerCatalogCache.exp) {
		return i.providerCatalogCache.items, nil
	}
	db := datasource.DB()
	if db == nil {
		return nil, nil
	}
	var rows []provider.LLMProvider
	if err := db.WithContext(ctx).Order("is_default DESC, update_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]*provider.LLMProvider, 0, len(rows))
	for idx := range rows {
		cp := rows[idx]
		items = append(items, &cp)
	}
	i.providerCatalogCache = &providerCatalogCacheEntry{items: items, exp: time.Now().Add(providerCatalogCacheTTL)}
	return items, nil
}

func (i *ProviderServiceImpl) findDefaultProvider(ctx context.Context) (*provider.LLMProvider, error) {
	items, err := i.listProvidersCached(ctx)
	if err != nil {
		return nil, err
	}
	var fallback *provider.LLMProvider
	for _, p := range items {
		if p == nil {
			continue
		}
		if p.IsDefault {
			return p, nil
		}
		if fallback == nil {
			fallback = p
		}
	}
	return nil, nil
}

func (i *ProviderServiceImpl) findProviderByID(ctx context.Context, id string) (*provider.LLMProvider, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	items, err := i.listProvidersCached(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range items {
		if p != nil && p.Id == id {
			return p, nil
		}
	}
	db := datasource.DB()
	if db == nil {
		return nil, nil
	}
	var row provider.LLMProvider
	err = db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	cp := row
	return &cp, nil
}

func (i *ProviderServiceImpl) migrateLegacyPlatformLLM(ctx context.Context) {
	db := datasource.DB()
	if db == nil {
		return
	}
	var n int64
	if err := db.WithContext(ctx).Model(&provider.LLMProvider{}).Count(&n).Error; err != nil || n > 0 {
		return
	}
	var legacy provider.PlatformLLM
	err := db.WithContext(ctx).Where("id = ?", provider.PlatformLLMID).First(&legacy).Error
	if err != nil || !legacy.HasAnyOverride() {
		return
	}
	p := provider.LegacyToProvider(i.bootstrapLLMConfig(), &legacy, legacy.UpdateBy)
	if err := db.WithContext(ctx).Create(p).Error; err != nil {
		if i.log != nil {
			i.log.Warn().Err(err).Msg("migrate legacy platform llm failed")
		}
		return
	}
	_ = db.WithContext(ctx).Where("id = ?", provider.PlatformLLMID).Delete(&provider.PlatformLLM{}).Error
	i.invalidateProviderCatalogCache()
	if i.log != nil {
		i.log.Info().Str("provider_id", p.Id).Msg("migrated legacy platform llm into catalog")
	}
}

// PlatformLLMConfig 默认 Provider（绝对）或启动配置。
func (i *ProviderServiceImpl) PlatformLLMConfig() provider.LLMConfig {
	if i.platformLLMCacheMu == nil {
		i.platformLLMCacheMu = &sync.Mutex{}
	}
	i.platformLLMCacheMu.Lock()
	if i.platformEffCache != nil && time.Now().Before(i.platformEffCache.exp) {
		cfg := i.platformEffCache.cfg
		i.platformLLMCacheMu.Unlock()
		return cfg
	}
	i.platformLLMCacheMu.Unlock()

	boot := i.bootstrapLLMConfig()
	ctx := context.Background()
	i.migrateLegacyPlatformLLM(ctx)
	def, err := i.findDefaultProvider(ctx)
	cfg := boot
	if err == nil && def != nil {
		cfg = def.ToLLMConfig()
	}
	i.platformLLMCacheMu.Lock()
	i.platformEffCache = &platformEffCacheEntry{cfg: cfg, exp: time.Now().Add(providerCatalogCacheTTL)}
	i.platformLLMCacheMu.Unlock()
	return cfg
}

func (i *ProviderServiceImpl) GetCatalog(ctx context.Context) (*provider.Catalog, error) {
	_ = ctx
	return provider.BuildCatalog(), nil
}

func (i *ProviderServiceImpl) ListLLMProviders(ctx context.Context) ([]*provider.LLMProvider, error) {
	i.migrateLegacyPlatformLLM(ctx)
	items, err := i.listProvidersCached(ctx)
	if err != nil {
		return nil, exception.NewInternalServerError("list providers: %s", err.Error())
	}
	return items, nil
}

func (i *ProviderServiceImpl) GetLLMProvider(ctx context.Context, id string) (*provider.LLMProvider, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	p, err := i.findProviderByID(ctx, id)
	if err != nil {
		return nil, exception.NewInternalServerError("get provider: %s", err.Error())
	}
	if p == nil {
		return nil, exception.NewNotFound("provider %s not found", id)
	}
	return p, nil
}

func (i *ProviderServiceImpl) validateProviderConfig(enabled bool, baseURL string) error {
	if enabled && strings.TrimSpace(baseURL) == "" {
		return exception.NewBadRequest("enabled 时须配置 base_url")
	}
	return nil
}

func (i *ProviderServiceImpl) validateFallback(fb string) error {
	fb = strings.ToLower(strings.TrimSpace(fb))
	if fb != "" && fb != provider.FallbackRules && fb != provider.FallbackError {
		return exception.NewBadRequest("fallback must be rules|error")
	}
	return nil
}

func (i *ProviderServiceImpl) CreateLLMProvider(ctx context.Context, in *provider.CreateLLMProviderRequest) (*provider.LLMProvider, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Name == "" {
		return nil, exception.NewBadRequest("name is required")
	}
	if err := i.validateFallback(in.Fallback); err != nil {
		return nil, err
	}
	p := provider.NewLLMProviderFromCreate(in)
	if err := i.validateProviderConfig(p.Enabled, p.BaseURL); err != nil {
		return nil, err
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&provider.LLMProvider{}).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			p.IsDefault = true
		}
		if p.IsDefault {
			if err := tx.Model(&provider.LLMProvider{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(p).Error
	})
	if err != nil {
		return nil, exception.NewInternalServerError("create provider: %s", err.Error())
	}
	i.invalidateProviderCatalogCache()
	return p, nil
}

func (i *ProviderServiceImpl) UpdateLLMProvider(ctx context.Context, in *provider.UpdateLLMProviderRequest) (*provider.LLMProvider, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	if in.Name == "" {
		return nil, exception.NewBadRequest("name is required")
	}
	if err := i.validateFallback(in.Fallback); err != nil {
		return nil, err
	}
	existing, err := i.GetLLMProvider(ctx, in.Id)
	if err != nil {
		return nil, err
	}
	enabled := existing.Enabled
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if err := i.validateProviderConfig(enabled, in.BaseURL); err != nil {
		return nil, err
	}
	fb := provider.FallbackRules
	if in.Fallback == provider.FallbackError {
		fb = provider.FallbackError
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	updates := map[string]any{
		"name":              in.Name,
		"description":       in.Description,
		"enabled":           enabled,
		"base_url":          in.BaseURL,
		"api_key_secret_id": in.APIKeySecretID,
		"model":             in.Model,
		"fallback":          fb,
		"update_by":         in.UpdateBy,
		"update_at":         time.Now().Unix(),
	}
	if err := db.WithContext(ctx).Model(&provider.LLMProvider{}).Where("id = ?", in.Id).Updates(updates).Error; err != nil {
		return nil, exception.NewInternalServerError("update provider: %s", err.Error())
	}
	i.invalidateProviderCatalogCache()
	return i.GetLLMProvider(ctx, in.Id)
}

func (i *ProviderServiceImpl) DeleteLLMProvider(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return exception.NewBadRequest("id is required")
	}
	existing, err := i.GetLLMProvider(ctx, id)
	if err != nil {
		return err
	}
	db := datasource.DB()
	if db == nil {
		return exception.NewInternalServerError("datasource unavailable")
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&provider.LLMProvider{}).Error; err != nil {
			return err
		}
		if existing.IsDefault {
			var next provider.LLMProvider
			if err := tx.Order("update_at DESC").First(&next).Error; err == nil {
				return tx.Model(&provider.LLMProvider{}).Where("id = ?", next.Id).Update("is_default", true).Error
			} else if err != gorm.ErrRecordNotFound {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return exception.NewInternalServerError("delete provider: %s", err.Error())
	}
	i.invalidateProviderCatalogCache()
	return nil
}

func (i *ProviderServiceImpl) SetDefaultLLMProvider(ctx context.Context, id string) (*provider.LLMProvider, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	if _, err := i.GetLLMProvider(ctx, id); err != nil {
		return nil, err
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&provider.LLMProvider{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&provider.LLMProvider{}).Where("id = ?", id).Updates(map[string]any{
			"is_default": true,
			"update_at":  time.Now().Unix(),
		}).Error
	})
	if err != nil {
		return nil, exception.NewInternalServerError("set default provider: %s", err.Error())
	}
	i.invalidateProviderCatalogCache()
	return i.GetLLMProvider(ctx, id)
}

func (i *ProviderServiceImpl) GetPlatformLLM(ctx context.Context) (*provider.PlatformLLMView, error) {
	i.migrateLegacyPlatformLLM(ctx)
	boot := i.bootstrapLLMConfig()
	items, err := i.listProvidersCached(ctx)
	if err != nil {
		return nil, exception.NewInternalServerError("list providers: %s", err.Error())
	}
	view := &provider.PlatformLLMView{
		Bootstrap: boot,
		Effective: boot,
		Source:    "bootstrap",
		Providers: make([]provider.LLMProvider, 0, len(items)),
	}
	opts := make([]provider.LLMProviderOption, 0, len(items))
	for _, p := range items {
		if p == nil {
			continue
		}
		view.Providers = append(view.Providers, *p)
		opts = append(opts, p.AsOption())
		if p.IsDefault {
			view.DefaultProviderID = p.Id
			view.Effective = p.ToLLMConfig()
			view.Source = "catalog"
		}
	}
	view.ProviderOptions = opts
	if view.DefaultProviderID == "" && len(items) > 0 && items[0] != nil {
		// 无标记默认时仍用启动配置；列表仅展示
	}
	return view, nil
}

// PutPlatformLLM 兼容旧单表单：写入默认 Provider（无则创建）。
func (i *ProviderServiceImpl) PutPlatformLLM(ctx context.Context, in *provider.PutPlatformLLMRequest) (*provider.PlatformLLMView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Fallback != nil {
		if err := i.validateFallback(*in.Fallback); err != nil {
			return nil, err
		}
	}
	boot := i.bootstrapLLMConfig()
	enabled := boot.Enabled
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	base := boot.BaseURL
	if in.BaseURL != nil {
		base = *in.BaseURL
	}
	model := boot.Model
	if in.Model != nil {
		model = *in.Model
	}
	secret := boot.APIKeySecretID
	if in.APIKeySecretID != nil {
		secret = *in.APIKeySecretID
	}
	fb := boot.Fallback
	if in.Fallback != nil {
		fb = *in.Fallback
	}
	if err := i.validateProviderConfig(enabled, base); err != nil {
		return nil, err
	}
	name := in.Name
	if name == "" {
		name = "全站默认"
	}
	def, _ := i.findDefaultProvider(ctx)
	en := enabled
	if def != nil {
		_, err := i.UpdateLLMProvider(ctx, &provider.UpdateLLMProviderRequest{
			Id:             def.Id,
			Name:           name,
			Enabled:        &en,
			BaseURL:        base,
			APIKeySecretID: secret,
			Model:          model,
			Fallback:       fb,
			UpdateBy:       in.UpdateBy,
		})
		if err != nil {
			return nil, err
		}
		if !def.IsDefault {
			_, _ = i.SetDefaultLLMProvider(ctx, def.Id)
		}
	} else {
		_, err := i.CreateLLMProvider(ctx, &provider.CreateLLMProviderRequest{
			Name:           name,
			Enabled:        &en,
			IsDefault:      true,
			BaseURL:        base,
			APIKeySecretID: secret,
			Model:          model,
			Fallback:       fb,
			CreateBy:       in.UpdateBy,
		})
		if err != nil {
			return nil, err
		}
	}
	return i.GetPlatformLLM(ctx)
}

func (i *ProviderServiceImpl) DeletePlatformLLM(ctx context.Context) error {
	def, err := i.findDefaultProvider(ctx)
	if err != nil {
		return exception.NewInternalServerError("load default: %s", err.Error())
	}
	if def == nil {
		return nil
	}
	return i.DeleteLLMProvider(ctx, def.Id)
}
