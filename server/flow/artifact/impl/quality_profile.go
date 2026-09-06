package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ArtifactServiceImpl) ensureQualityProfiles(ctx context.Context) error {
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
		}
	}
	return nil
}

func (i *ArtifactServiceImpl) ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error) {
	if err := i.ensureQualityProfiles(ctx); err != nil {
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

func (i *ArtifactServiceImpl) GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error) {
	criticality = strings.ToLower(strings.TrimSpace(criticality))
	if !artifact.ValidProfileCriticality(criticality) {
		return nil, exception.NewBadRequest("invalid criticality: %s", criticality)
	}
	if err := i.ensureQualityProfiles(ctx); err != nil {
		return nil, err
	}
	p := &artifact.ArtifactQualityProfile{}
	if err := datasource.DBFromCtx(ctx).Where("criticality = ?", criticality).First(p).Error; err != nil {
		return nil, exception.NewNotFound("quality profile %s not found", criticality)
	}
	return p, nil
}

func (i *ArtifactServiceImpl) UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error) {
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
