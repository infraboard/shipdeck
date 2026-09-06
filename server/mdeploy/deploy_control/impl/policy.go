package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployControlServiceImpl) EnsureDeployPolicy(ctx context.Context, in *deploycontrol.EnsureDeployPolicyRequest) (*deploycontrol.DeployPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	var existing deploycontrol.DeployPolicy
	err := datasource.DBFromCtx(ctx).
		Where("scope_type = ? AND scope_ref = ?", in.ScopeType, in.ScopeRef).
		First(&existing).Error
	if err == nil {
		existing.CreateDeployPolicySpec = in.CreateDeployPolicySpec
		now := time.Now()
		existing.UpdateAt = &now
		if err := datasource.DBFromCtx(ctx).Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	ins := deploycontrol.NewDeployPolicy(in.CreateDeployPolicySpec)
	ins.CreateBy = in.CreateBy
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) UpdateDeployPolicy(ctx context.Context, in *deploycontrol.UpdateDeployPolicyRequest) (*deploycontrol.DeployPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeDeployPolicy(ctx, &deploycontrol.DescribeDeployPolicyRequest{PolicyId: in.PolicyId})
	if err != nil {
		return nil, err
	}
	ins.CreateDeployPolicySpec = in.CreateDeployPolicySpec
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) QueryDeployPolicy(ctx context.Context, in *deploycontrol.QueryDeployPolicyRequest) (*types.Set[*deploycontrol.DeployPolicy], error) {
	if in == nil {
		in = deploycontrol.NewQueryDeployPolicyRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deploycontrol.NewQueryDeployPolicyRequest().PageRequest
	}
	set := types.New[*deploycontrol.DeployPolicy]()
	query := datasource.DBFromCtx(ctx).Model(&deploycontrol.DeployPolicy{})
	if in.ScopeType != "" {
		query = query.Where("scope_type = ?", in.ScopeType)
	}
	if ref := strings.TrimSpace(in.ScopeRef); ref != "" {
		query = query.Where("scope_ref = ?", ref)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("scope_ref LIKE ? OR remark LIKE ?", like, like)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("create_at DESC").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	return set, err
}

func (i *DeployControlServiceImpl) DescribeDeployPolicy(ctx context.Context, in *deploycontrol.DescribeDeployPolicyRequest) (*deploycontrol.DeployPolicy, error) {
	if in == nil || strings.TrimSpace(in.PolicyId) == "" {
		return nil, exception.NewBadRequest("policy_id is required")
	}
	ins := &deploycontrol.DeployPolicy{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(in.PolicyId)).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("deploy policy %s not found", in.PolicyId)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) DescribeEffectivePolicy(ctx context.Context, in *deploycontrol.DescribeEffectivePolicyRequest) (*deploycontrol.DeployPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	return i.resolveEffectivePolicy(ctx, in.EnvironmentId, in.Namespace)
}

func (i *DeployControlServiceImpl) DeleteDeployPolicy(ctx context.Context, in *deploycontrol.DeleteDeployPolicyRequest) (*deploycontrol.DeployPolicy, error) {
	if in == nil || strings.TrimSpace(in.PolicyId) == "" {
		return nil, exception.NewBadRequest("policy_id is required")
	}
	ins, err := i.DescribeDeployPolicy(ctx, &deploycontrol.DescribeDeployPolicyRequest{PolicyId: in.PolicyId})
	if err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deploycontrol.DeployPolicy{}).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) resolveEffectivePolicy(ctx context.Context, environmentId, namespace string) (*deploycontrol.DeployPolicy, error) {
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentId))
	if err != nil {
		return nil, exception.NewBadRequest("environment: %s", err)
	}
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = strings.TrimSpace(env.Namespace)
	}

	candidates := []struct {
		scopeType deploycontrol.SCOPE_TYPE
		scopeRef  string
	}{
		{deploycontrol.SCOPE_ENVIRONMENT, env.Id},
		{deploycontrol.SCOPE_ENV_TYPE, string(env.Type)},
		{deploycontrol.SCOPE_NAMESPACE, ns},
		{deploycontrol.SCOPE_GLOBAL, ""},
	}

	for _, c := range candidates {
		if c.scopeType != deploycontrol.SCOPE_GLOBAL && strings.TrimSpace(c.scopeRef) == "" {
			continue
		}
		var p deploycontrol.DeployPolicy
		q := datasource.DBFromCtx(ctx).Where("enabled = ? AND scope_type = ?", true, c.scopeType)
		if c.scopeType == deploycontrol.SCOPE_GLOBAL {
			q = q.Where("(scope_ref = ? OR scope_ref IS NULL OR scope_ref = '')", "")
		} else {
			q = q.Where("scope_ref = ?", c.scopeRef)
		}
		err := q.First(&p).Error
		if err == nil {
			return &p, nil
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	return i.defaultPolicyFromEnv(env), nil
}

func (i *DeployControlServiceImpl) defaultPolicyFromEnv(env *environment.Environment) *deploycontrol.DeployPolicy {
	spec := deploycontrol.CreateDeployPolicySpec{
		ScopeType:                deploycontrol.SCOPE_ENVIRONMENT,
		ScopeRef:                 env.Id,
		Enabled:                  true,
		Timezone:                 deploycontrol.DefaultTimezone,
		DirectDeploy:             deploycontrol.DIRECT_DEPLOY_ALLOW,
		AllowedStrategies:        []string{},
		RequirePublishedConfig:   false,
		BreakglassEnabled:        false,
		BreakglassReasonRequired: true,
		Remark:                   "derived from environment defaults (not persisted)",
	}
	if env.IsProduction || env.Type == environment.TYPE_PROD || env.Type == environment.TYPE_DR {
		spec.DirectDeploy = deploycontrol.DIRECT_DEPLOY_DENY
		spec.RequirePublishedConfig = true
		spec.BreakglassEnabled = true
		spec.BreakglassReasonRequired = true
	}
	p := deploycontrol.NewDeployPolicy(spec)
	p.Id = "" // 派生策略无持久化 ID
	return p
}
