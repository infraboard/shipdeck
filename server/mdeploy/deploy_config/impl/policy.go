package impl

import (
	"context"
	"strings"
	"time"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployConfigServiceImpl) EnsureConfigPolicy(ctx context.Context, in *deployconfig.EnsureConfigPolicyRequest) (*deployconfig.ConfigPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	existing := &deployconfig.ConfigPolicy{}
	err := datasource.DBFromCtx(ctx).
		Where("scope = ? AND scope_ref = ?", in.Scope, in.ScopeRef).
		First(existing).Error
	if err == nil {
		existing.CreateConfigPolicySpec = in.CreateConfigPolicySpec
		now := time.Now()
		existing.UpdateAt = &now
		existing.UpdateBy = in.CreateBy
		if err := datasource.DBFromCtx(ctx).Where("id = ?", existing.Id).Save(existing).Error; err != nil {
			return nil, err
		}
		return existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	ins := deployconfig.NewConfigPolicy(in.CreateConfigPolicySpec)
	ins.CreateBy = in.CreateBy
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) UpdateConfigPolicy(ctx context.Context, in *deployconfig.UpdateConfigPolicyRequest) (*deployconfig.ConfigPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins := &deployconfig.ConfigPolicy{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.PolicyId).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config policy %s not found", in.PolicyId)
		}
		return nil, err
	}
	ins.CreateConfigPolicySpec = in.CreateConfigPolicySpec
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) DeleteConfigPolicy(ctx context.Context, in *deployconfig.DeleteConfigPolicyRequest) (*deployconfig.ConfigPolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins := &deployconfig.ConfigPolicy{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.PolicyId).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config policy %s not found", in.PolicyId)
		}
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deployconfig.ConfigPolicy{}).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) QueryConfigPolicy(ctx context.Context, in *deployconfig.QueryConfigPolicyRequest) (*types.Set[*deployconfig.ConfigPolicy], error) {
	if in == nil {
		in = deployconfig.NewQueryConfigPolicyRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryConfigPolicyRequest().PageRequest
	}
	set := types.New[*deployconfig.ConfigPolicy]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigPolicy{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if in.Scope != "" {
		query = query.Where("scope = ?", in.Scope)
	}
	if v := strings.TrimSpace(in.ScopeRef); v != "" {
		query = query.Where("scope_ref = ?", v)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *DeployConfigServiceImpl) DescribeEffectiveConfigPolicy(ctx context.Context, in *deployconfig.DescribeEffectiveConfigPolicyRequest) (*deployconfig.ConfigPolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return i.resolveEffectivePolicy(ctx, in.EnvironmentId, in.Namespace)
}
