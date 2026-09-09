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

const spaceQuotaCacheTTL = 30 * time.Second

type spaceQuotaCacheEntry struct {
	row *provider.SpaceQuota // nil = 无覆盖
	exp time.Time
}

func (i *ProviderServiceImpl) loadSpaceQuota(ctx context.Context, namespace string) (*provider.SpaceQuota, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" || namespace == "_" {
		return nil, nil
	}
	if i.spaceQuotaCache == nil {
		i.spaceQuotaCache = &sync.Map{}
	}
	if v, ok := i.spaceQuotaCache.Load(namespace); ok {
		e := v.(spaceQuotaCacheEntry)
		if time.Now().Before(e.exp) {
			return e.row, nil
		}
	}
	db := datasource.DB()
	if db == nil {
		return nil, nil
	}
	var row provider.SpaceQuota
	err := db.WithContext(ctx).Where("namespace = ?", namespace).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			i.spaceQuotaCache.Store(namespace, spaceQuotaCacheEntry{row: nil, exp: time.Now().Add(spaceQuotaCacheTTL)})
			return nil, nil
		}
		return nil, err
	}
	cp := row
	i.spaceQuotaCache.Store(namespace, spaceQuotaCacheEntry{row: &cp, exp: time.Now().Add(spaceQuotaCacheTTL)})
	return &cp, nil
}

func (i *ProviderServiceImpl) invalidateSpaceQuotaCache(namespace string) {
	if i.spaceQuotaCache == nil {
		return
	}
	i.spaceQuotaCache.Delete(strings.TrimSpace(namespace))
}

func (i *ProviderServiceImpl) QuotaPolicyFor(ctx context.Context, namespace string) provider.QuotaPolicy {
	plat := i.QuotaPolicy()
	ov, err := i.loadSpaceQuota(ctx, namespace)
	if err != nil || ov == nil {
		return plat
	}
	return provider.MergeQuotaPolicy(plat, ov)
}

func (i *ProviderServiceImpl) GetSpaceQuota(ctx context.Context, namespace string) (*provider.SpaceQuotaView, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	plat := i.QuotaPolicy()
	ov, err := i.loadSpaceQuota(ctx, namespace)
	if err != nil {
		return nil, exception.NewInternalServerError("load space quota: %s", err.Error())
	}
	view := &provider.SpaceQuotaView{
		Namespace: namespace,
		Platform:  plat,
		Effective: provider.MergeQuotaPolicy(plat, ov),
		Source:    "platform",
	}
	if ov != nil && ov.HasAnyOverride() {
		view.Override = ov
		view.Source = "override"
	}
	return view, nil
}

func (i *ProviderServiceImpl) PutSpaceQuota(ctx context.Context, in *provider.PutSpaceQuotaRequest) (*provider.SpaceQuotaView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	row := provider.NewSpaceQuotaFromPut(in)
	if !row.HasAnyOverride() {
		if err := i.DeleteSpaceQuota(ctx, in.Namespace); err != nil {
			return nil, err
		}
		return i.GetSpaceQuota(ctx, in.Namespace)
	}
	db := datasource.DB()
	if db == nil {
		return nil, exception.NewInternalServerError("datasource unavailable")
	}
	err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "namespace"}},
		DoUpdates: clause.AssignmentColumns([]string{"space_rpm", "space_daily_tokens", "max_inflight_per_space", "max_inflight_per_user", "update_at", "update_by"}),
	}).Create(row).Error
	if err != nil {
		return nil, exception.NewInternalServerError("upsert space quota: %s", err.Error())
	}
	i.invalidateSpaceQuotaCache(in.Namespace)
	return i.GetSpaceQuota(ctx, in.Namespace)
}

func (i *ProviderServiceImpl) DeleteSpaceQuota(ctx context.Context, namespace string) error {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	db := datasource.DB()
	if db == nil {
		return exception.NewInternalServerError("datasource unavailable")
	}
	if err := db.WithContext(ctx).Where("namespace = ?", namespace).Delete(&provider.SpaceQuota{}).Error; err != nil {
		return exception.NewInternalServerError("delete space quota: %s", err.Error())
	}
	i.invalidateSpaceQuotaCache(namespace)
	return nil
}
