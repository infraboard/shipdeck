package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// DescribeSpaceQualityPolicy 读取空间 quality policy 及合并后的生效视图。
func (i *ServiceImpl) DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	system, err := i.ListQualityProfiles(ctx)
	if err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var row artifact.SpaceQualityPolicy
	err = db.Where("namespace = ?", nsCode).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		out := artifact.NewEmptySpaceQualityPolicy(nsCode)
		out.Normalize()
		i.attachSpaceQualityViews(out, system)
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	row.Normalize()
	row.Persisted = true
	i.attachSpaceQualityViews(&row, system)
	return &row, nil
}

// UpsertSpaceQualityPolicy 创建或更新空间 quality policy。
func (i *ServiceImpl) UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := ensureNamespaceExistsForQuality(ctx, in.Namespace); err != nil {
		return nil, err
	}

	system, err := i.ListQualityProfiles(ctx)
	if err != nil {
		return nil, err
	}

	// 常规 upsert 不允许客户端打开 allow_relax（避免越权改松）；保留字段供后续平台 API。
	allowRelax := false

	if in.Mode == artifact.SPACE_QUALITY_MODE_CUSTOM && !allowRelax {
		tmp := &artifact.SpaceQualityPolicy{Mode: in.Mode, Profiles: in.Profiles}
		tmp.Normalize()
		if err := artifact.ValidateProfilesNotLooserThan(system, tmp.Profiles); err != nil {
			return nil, err
		}
		in.Profiles = tmp.Profiles
	}

	db := datasource.DBFromCtx(ctx)
	var row artifact.SpaceQualityPolicy
	err = db.Where("namespace = ?", in.Namespace).First(&row).Error
	now := time.Now()
	creating := false
	if err == gorm.ErrRecordNotFound {
		creating = true
		row = *artifact.NewEmptySpaceQualityPolicy(in.Namespace)
		row.Id = artifact.NewSpaceQualityPolicyID()
		row.CreateAt = now
		row.CreateBy = in.UpdateBy
	} else if err != nil {
		return nil, err
	}

	row.Mode = in.Mode
	row.AllowRelax = allowRelax
	if in.Mode == artifact.SPACE_QUALITY_MODE_INHERIT {
		row.Profiles = []artifact.SpaceQualityProfileSpec{}
	} else {
		row.Profiles = in.Profiles
	}
	row.UpdateBy = in.UpdateBy
	row.UpdateAt = &now
	row.Normalize()

	if creating {
		if err := db.Create(&row).Error; err != nil {
			return nil, err
		}
	} else if err := db.Save(&row).Error; err != nil {
		return nil, err
	}

	recordSpaceQualityPolicyEvent(ctx, in.Namespace, in.UpdateBy, &row)
	row.Persisted = true
	i.attachSpaceQualityViews(&row, system)
	return &row, nil
}

func (i *ServiceImpl) attachSpaceQualityViews(p *artifact.SpaceQualityPolicy, system []*artifact.ArtifactQualityProfile) {
	if p == nil {
		return
	}
	p.SystemBaseline = system
	effective := make([]*artifact.ArtifactQualityProfile, 0, len(system))
	for _, sys := range system {
		effective = append(effective, artifact.ResolveSpaceQualityProfile(sys, p))
	}
	p.Effective = effective
	if p.Mode == artifact.SPACE_QUALITY_MODE_CUSTOM {
		p.OverrideCount = len(p.Profiles)
	} else {
		p.OverrideCount = 0
	}
}

// LoadSpaceQualityPolicy 读取空间 quality policy 原始记录；无记录返回 nil。
func (i *ServiceImpl) LoadSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error) {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return nil, nil
	}
	// 同一读请求内同一 namespace 只查一次 ✓（就绪核算逐格调用它 ✗）。
	cache := artifact.QualityReadCacheFromCtx(ctx)
	if cache != nil {
		if p, ok := cache.SpacePolicy(nsCode); ok {
			return p, nil
		}
	}
	db := datasource.DBFromCtx(ctx)
	var row artifact.SpaceQualityPolicy
	err := db.Where("namespace = ?", nsCode).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		if cache != nil {
			cache.PutSpacePolicy(nsCode, nil)
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	row.Normalize()
	row.Persisted = true
	if cache != nil {
		cache.PutSpacePolicy(nsCode, &row)
	}
	return &row, nil
}

func recordSpaceQualityPolicyEvent(ctx context.Context, nsCode, operator string, row *artifact.SpaceQualityPolicy) {
	if row == nil {
		return
	}
	msg := fmt.Sprintf("更新空间质量门禁 %s（%s）", nsCode, row.Mode)
	spec := event.NewEventSpec().
		SetNamespace(nsCode).
		SetType(event.TypeSpaceQualityPolicyUpdated).
		SetResourceKind(event.ResourceKindSpaceQualityPolicy).
		SetResourceName(nsCode).
		SetMessage(msg).
		SetOperator(strings.TrimSpace(operator))
	if ns := describeNSForQuality(ctx, nsCode); ns != nil {
		spec.SetLabel(event.LabelNamespaceID, strconv.FormatUint(ns.Id, 10))
	}
	event.Record(ctx, spec)
}

func describeNSForQuality(ctx context.Context, nsCode string) *namespace.Namespace {
	svc := namespace.GetService()
	if svc == nil {
		return nil
	}
	q := namespace.NewQueryNamespaceRequest()
	q.PageSize = 1
	q.PageNumber = 1
	q.AddCodes(nsCode)
	set, err := svc.QueryNamespace(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 {
		return nil
	}
	return set.Items[0]
}

func ensureNamespaceExistsForQuality(ctx context.Context, nsCode string) error {
	if describeNSForQuality(ctx, nsCode) == nil {
		return exception.NewNotFound("namespace %s not found", nsCode)
	}
	return nil
}
