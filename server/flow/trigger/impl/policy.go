package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *TriggerServiceImpl) CreatePolicy(ctx context.Context, req *trigger.CreatePolicyRequest) (*trigger.Policy, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        req.PipelineTemplateID,
		Namespace: req.Namespace,
	}); err != nil {
		return nil, exception.NewBadRequest("pipeline_template_id: %s", err)
	}
	ins := &trigger.Policy{
		ID:            uuid.NewString(),
		Creator:       strings.TrimSpace(req.Creator),
		Namespace:     req.Namespace,
		EventProvider: req.EventProvider,
		PolicySpec:    req.PolicySpec,
	}
	ins.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *TriggerServiceImpl) UpdatePolicy(ctx context.Context, req *trigger.UpdatePolicyRequest) (*trigger.Policy, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request required")
	}
	old, err := i.DescribePolicy(ctx, &trigger.DescribePolicyRequest{Id: req.Id, Namespace: req.Namespace})
	if err != nil {
		return nil, err
	}
	trigger.MergePolicySpecBoolsFromStored(&req.PolicySpec, &old.PolicySpec)
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        req.PipelineTemplateID,
		Namespace: req.Namespace,
	}); err != nil {
		return nil, exception.NewBadRequest("pipeline_template_id: %s", err)
	}
	old.EventProvider = req.EventProvider
	old.PolicySpec = req.PolicySpec
	old.Namespace = req.Namespace
	old.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Save(old).Error; err != nil {
		return nil, err
	}
	return old, nil
}

func (i *TriggerServiceImpl) DeletePolicy(ctx context.Context, req *trigger.DeletePolicyRequest) error {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	query := datasource.DBFromCtx(ctx).Where("id = ?", req.Id)
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	res := query.Delete(&trigger.Policy{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("policy %s not found", req.Id)
	}
	return nil
}

func (i *TriggerServiceImpl) DescribePolicy(ctx context.Context, req *trigger.DescribePolicyRequest) (*trigger.Policy, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, exception.NewBadRequest("id required")
	}
	ins := &trigger.Policy{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", req.Id)
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("policy %s not found", req.Id)
		}
		return nil, err
	}
	ins.InitDefaults()
	if req.WithTemplate && ins.PipelineTemplateID != "" {
		tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
			Id:        ins.PipelineTemplateID,
			Namespace: ins.Namespace,
		})
		if err == nil && tpl != nil {
			ins.PipelineTemplateRef = &trigger.PolicyPipelineTemplateRef{
				ID:          tpl.ID,
				Name:        tpl.Name,
				Description: tpl.Description,
			}
		}
	}
	return ins, nil
}

func (i *TriggerServiceImpl) QueryPolicy(ctx context.Context, req *trigger.QueryPolicyRequest) (*types.Set[*trigger.Policy], error) {
	if req == nil {
		req = trigger.NewQueryPolicyRequest()
	}
	set := types.New[*trigger.Policy]()
	query := datasource.DBFromCtx(ctx).Model(&trigger.Policy{})
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query = query.Where("namespace = ?", ns)
	if kw := strings.TrimSpace(req.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}
	if req.EventProvider != "" {
		query = query.Where("event_provider = ?", req.EventProvider)
	}
	if tid := strings.TrimSpace(req.PipelineTemplateID); tid != "" {
		query = query.Where("pipeline_template_id = ?", tid)
	}
	if req.Enabled != nil {
		query = query.Where("enabled = ?", *req.Enabled)
	}
	query = query.Order("create_at DESC")
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if req.PageRequest != nil {
		query = query.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item != nil {
			item.InitDefaults()
		}
	}
	return set, nil
}
