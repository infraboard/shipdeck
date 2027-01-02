package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// EnsureQualityProfiles 幂等生成并回填四档系统质量档位。
func (i *ServiceImpl) EnsureQualityProfiles(ctx context.Context) error {
	db := datasource.DBFromCtx(ctx)
	for _, p := range artifact.DefaultQualityProfiles() {
		var n int64
		if err := db.Model(&artifact.ArtifactQualityProfile{}).
			Where("criticality = ?", p.Criticality).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			if err := db.Create(p).Error; err != nil {
				return err
			}
			continue
		}
		// 已有档位：仅回填缺失的 min_diff_rate（不覆盖用户已设阈值）
		if err := i.backfillMinDiffRate(ctx, p); err != nil {
			return err
		}
	}
	return nil
}

// backfillMinDiffRate 对 critical/high 的 coverage 规则，在 MinDiffRate 为空时写入默认值。
func (i *ServiceImpl) backfillMinDiffRate(ctx context.Context, def *artifact.ArtifactQualityProfile) error {
	if def == nil {
		return nil
	}
	var want *float64
	for _, r := range def.Rules {
		if r.Kind == artifact.EVIDENCE_COVERAGE && r.MinDiffRate != nil {
			want = r.MinDiffRate
			break
		}
	}
	if want == nil {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	var p artifact.ArtifactQualityProfile
	if err := db.Where("criticality = ?", def.Criticality).First(&p).Error; err != nil {
		return err
	}
	changed := false
	for i := range p.Rules {
		if p.Rules[i].Kind != artifact.EVIDENCE_COVERAGE {
			continue
		}
		if p.Rules[i].MinDiffRate == nil {
			v := *want
			p.Rules[i].MinDiffRate = &v
			changed = true
		}
	}
	if !changed {
		return nil
	}
	now := time.Now()
	p.UpdateAt = &now
	return db.Where("id = ?", p.Id).Save(&p).Error
}

// ensureQualityProfilesOnce 在请求级缓存存在时只跑一次（档位种子/回填是幂等的 ✓）。
func (i *ServiceImpl) ensureQualityProfilesOnce(ctx context.Context) error {
	cache := artifact.QualityReadCacheFromCtx(ctx)
	if cache != nil && cache.ProfilesEnsured() {
		return nil
	}
	if err := i.EnsureQualityProfiles(ctx); err != nil {
		return err
	}
	if cache != nil {
		cache.MarkProfilesEnsured()
	}
	return nil
}

// ListQualityProfiles 列出系统质量门禁档位。
func (i *ServiceImpl) ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error) {
	if err := i.ensureQualityProfilesOnce(ctx); err != nil {
		return nil, err
	}
	var items []*artifact.ArtifactQualityProfile
	order := []string{
		artifact.ProfileCriticalityCritical,
		artifact.ProfileCriticalityHigh,
		artifact.ProfileCriticalityMedium,
		artifact.ProfileCriticalityLow,
	}
	db := datasource.DBFromCtx(ctx)
	for _, c := range order {
		var p artifact.ArtifactQualityProfile
		if err := db.Where("criticality = ?", c).First(&p).Error; err != nil {
			continue
		}
		cp := p
		items = append(items, &cp)
	}
	return items, nil
}

// GetQualityProfile 按服务关键级读取质量档位。
func (i *ServiceImpl) GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error) {
	criticality = strings.ToLower(strings.TrimSpace(criticality))
	if !artifact.ValidProfileCriticality(criticality) {
		return nil, exception.NewBadRequest("invalid criticality: %s", criticality)
	}
	// 同一读请求内同一档位只查一次 ✓（就绪核算按「服务 × 环境」逐格调用它 ✗）。
	cache := artifact.QualityReadCacheFromCtx(ctx)
	if cache != nil {
		if p, ok := cache.Profile(criticality); ok {
			return p, nil
		}
	}
	if err := i.ensureQualityProfilesOnce(ctx); err != nil {
		return nil, err
	}
	p := &artifact.ArtifactQualityProfile{}
	if err := datasource.DBFromCtx(ctx).Where("criticality = ?", criticality).First(p).Error; err != nil {
		return nil, exception.NewNotFound("quality profile %s not found", criticality)
	}
	if cache != nil {
		cache.PutProfile(p)
	}
	return p, nil
}

// UpdateQualityProfile 更新质量档位阈值。
func (i *ServiceImpl) UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	p, err := i.GetQualityProfile(ctx, in.Criticality)
	if err != nil {
		return nil, err
	}
	if in.Name != "" {
		p.Name = in.Name
	}
	if in.Enabled != nil {
		p.Enabled = *in.Enabled
	}
	if in.Rules != nil {
		p.Rules = in.Rules
	}
	now := time.Now()
	p.UpdateAt = &now
	p.UpdateBy = in.UpdateBy
	if err := datasource.DBFromCtx(ctx).Where("id = ?", p.Id).Save(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}
