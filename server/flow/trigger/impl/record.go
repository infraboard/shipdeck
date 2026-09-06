package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *TriggerServiceImpl) DescribeTriggerRecord(ctx context.Context, req *trigger.DescribeTriggerRecordRequest) (*trigger.TriggerRecord, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, exception.NewBadRequest("id required")
	}
	ins := &trigger.TriggerRecord{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", req.Id)
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("trigger record %s not found", req.Id)
		}
		return nil, err
	}
	ins.InitDefaults()
	if req.WithRefsValue() {
		i.hydrateTriggerRecord(ctx, ins)
	}
	return ins, nil
}

func (i *TriggerServiceImpl) QueryTriggerRecord(ctx context.Context, req *trigger.QueryTriggerRecordRequest) (*types.Set[*trigger.TriggerRecord], error) {
	if req == nil {
		req = trigger.NewQueryTriggerRecordRequest()
	}
	set := types.New[*trigger.TriggerRecord]()
	query := datasource.DBFromCtx(ctx).Model(&trigger.TriggerRecord{})
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query = query.Where("namespace = ?", ns)
	if pid := strings.TrimSpace(req.PolicyId); pid != "" {
		query = query.Where("match_policy_id = ?", pid)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.EventProvider != "" {
		query = query.Where("event_provider = ?", req.EventProvider)
	}
	if app := strings.TrimSpace(req.AppId); app != "" {
		query = query.Where("app_id = ?", app)
	}
	if req.TriggerType != "" {
		query = query.Where("trigger_type = ?", req.TriggerType)
	}
	query = query.Order("trigger_at DESC")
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
			if req.WithRefs {
				i.hydrateTriggerRecord(ctx, item)
			}
		}
	}
	return set, nil
}

func (i *TriggerServiceImpl) hydrateTriggerRecord(ctx context.Context, rec *trigger.TriggerRecord) {
	if rec == nil {
		return
	}
	db := datasource.DBFromCtx(ctx)
	if pid := strings.TrimSpace(rec.MatchPolicyId); pid != "" && rec.MatchPolicyRef == nil {
		pol := &trigger.Policy{}
		if err := db.Where("id = ?", pid).First(pol).Error; err == nil {
			pol.InitDefaults()
			rec.MatchPolicyRef = pol
		}
	}
	tplID := strings.TrimSpace(rec.PipelineTemplateID)
	if tplID == "" && rec.MatchPolicyRef != nil {
		tplID = strings.TrimSpace(rec.MatchPolicyRef.PipelineTemplateID)
	}
	if tplID != "" && rec.PipelineTemplateRef == nil {
		tpl, err := template.GetService().DescribeTemplate(ctx, &template.DescribeTemplateRequest{
			Id:        tplID,
			Namespace: rec.Namespace,
		})
		if err == nil && tpl != nil {
			rec.PipelineTemplateRef = &trigger.TriggerRecordTemplateRef{
				ID:          tpl.ID,
				Name:        tpl.Name,
				Description: tpl.Description,
			}
		}
	}
	if tid := strings.TrimSpace(rec.PipelineTaskId); tid != "" && rec.PipelineTaskRef == nil {
		pt, err := pipeline.GetService().DescribePipelineTask(ctx, pipeline.NewDescribePipelineTask(tid))
		if err == nil && pt != nil {
			pt = pt.InitEmbeddedFields()
			rec.PipelineTaskRef = &trigger.TriggerRecordPipelineTaskRef{
				ID:          pt.Id,
				Description: strings.TrimSpace(pt.Description),
				Status:      string(pt.Status),
			}
		}
	}
}

func recordTriggerPolicyEvent(ctx context.Context, typ, message string, pol *trigger.Policy, operator string) {
	if pol == nil {
		return
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(pol.Namespace).
		SetType(typ).
		SetResourceKind(event.ResourceKindTriggerPolicy).
		SetResourceName(pol.Name).
		SetMessage(message).
		SetOperator(operator).
		SetLabel(event.LabelTriggerPolicyID, pol.ID).
		SetLabel(event.LabelTemplateID, pol.PipelineTemplateID))
}

func recordTriggerRecordEvent(ctx context.Context, typ, message string, rec *trigger.TriggerRecord) {
	if rec == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(rec.Namespace).
		SetType(typ).
		SetResourceKind(event.ResourceKindTriggerRecord).
		SetResourceName(rec.Name).
		SetMessage(message).
		SetOperator(rec.TriggerUser).
		SetLabel(event.LabelTriggerRecordID, rec.ID).
		SetLabel(event.LabelTriggerPolicyID, rec.MatchPolicyId).
		SetLabel(event.LabelTemplateID, rec.PipelineTemplateID).
		SetLabel(event.LabelPipelineTaskID, rec.PipelineTaskId).
		SetLabel(event.LabelApplicationID, rec.AppId)
	if rec.Status == trigger.TRIGGER_RECORD_STATUS_FAILED || rec.Status == trigger.TRIGGER_RECORD_STATUS_UNMATCHED {
		spec.SetDetail(rec.Message)
	}
	event.Record(ctx, spec)
}
