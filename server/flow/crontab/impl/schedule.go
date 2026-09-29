package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *CrontabServiceImpl) CreateSchedule(ctx context.Context, req *crontab.CreateScheduleRequest) (*crontab.Schedule, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	crontab.ApplyScheduleSpecBoolDefaultsForCreate(&req.ScheduleSpec)
	normalizeResourceSyncSchedule(req)
	if strings.TrimSpace(req.Namespace) == "" {
		req.Namespace = namespace.DEFAULT_NS_NAME
	}
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	if err := validateTriggerPolicyTargetService(ctx, req.Namespace, req.TargetType, req.Target); err != nil {
		return nil, err
	}

	next, err := crontab.ResolveNextTriggeredAt(&req.ScheduleSpec, time.Now())
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	ins := crontab.NewSchedule(req)
	ins.NextTriggeredAt = next

	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeCronScheduleCreated).
		SetResourceKind(event.ResourceKindCronSchedule).
		SetResourceName(ins.Name).
		SetMessage("创建定时调度").
		SetLabel(event.LabelCronScheduleID, ins.ID))

	return ins, nil
}

func (i *CrontabServiceImpl) UpdateSchedule(ctx context.Context, req *crontab.UpdateScheduleRequest) (*crontab.Schedule, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	crontab.ApplyScheduleSpecBoolDefaultsForCreate(&req.ScheduleSpec)
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	ins, err := i.DescribeSchedule(ctx, crontab.NewDescribeScheduleRequest(req.ID))
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(ins.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	if err := validateTriggerPolicyTargetService(ctx, ns, req.TargetType, req.Target); err != nil {
		return nil, err
	}

	ins.ScheduleSpec = req.ScheduleSpec
	if ins.Target == nil {
		ins.Target = map[string]any{}
	}
	now := time.Now()
	ins.UpdateAt = &now

	next, err := crontab.ResolveNextTriggeredAt(&ins.ScheduleSpec, now)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins.NextTriggeredAt = next

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.ID).Save(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeCronScheduleUpdated).
		SetResourceKind(event.ResourceKindCronSchedule).
		SetResourceName(ins.Name).
		SetMessage("更新定时调度").
		SetLabel(event.LabelCronScheduleID, ins.ID))

	return ins, nil
}

func (i *CrontabServiceImpl) DeleteSchedule(ctx context.Context, req *crontab.DeleteScheduleRequest) error {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return exception.NewBadRequest("id is required")
	}
	ins, err := i.DescribeSchedule(ctx, &crontab.DescribeScheduleRequest{ID: req.ID, Namespace: req.Namespace})
	if err != nil {
		return err
	}
	if err := requireOwnedSchedule(ins, req.Namespace); err != nil {
		return err
	}

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := datasource.WithTransactionCtx(ctx, tx)
		if err := datasource.DBFromCtx(txCtx).Where("schedule_id = ?", ins.ID).Delete(&crontab.CronRecord{}).Error; err != nil {
			return err
		}
		return datasource.DBFromCtx(txCtx).Where("id = ?", ins.ID).Delete(&crontab.Schedule{}).Error
	})
	if err != nil {
		return err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeCronScheduleDeleted).
		SetResourceKind(event.ResourceKindCronSchedule).
		SetResourceName(ins.Name).
		SetMessage("删除定时调度").
		SetLabel(event.LabelCronScheduleID, ins.ID))
	return nil
}

func (i *CrontabServiceImpl) DescribeSchedule(ctx context.Context, req *crontab.DescribeScheduleRequest) (*crontab.Schedule, error) {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	ins := &crontab.Schedule{}
	query := datasource.DBFromCtx(ctx).Model(&crontab.Schedule{}).Where("id = ?", strings.TrimSpace(req.ID))
	query = applyScheduleNamespaceScope(query, req.Namespace)
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("schedule %s not found", req.ID)
		}
		return nil, err
	}
	return ins, nil
}

func (i *CrontabServiceImpl) QuerySchedule(ctx context.Context, req *crontab.QueryScheduleRequest) (*types.Set[*crontab.Schedule], error) {
	if req == nil {
		req = crontab.NewQueryScheduleRequest()
	}
	set := types.New[*crontab.Schedule]()
	query := datasource.DBFromCtx(ctx).Model(&crontab.Schedule{})

	query = applyScheduleNamespaceScope(query, req.Namespace)
	if kw := strings.TrimSpace(req.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}
	if req.Enabled != nil {
		query = query.Where("enabled = ?", *req.Enabled)
	}
	if req.TargetType != "" {
		query = query.Where("target_type = ?", req.TargetType)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").
		Offset(int(req.ComputeOffset())).
		Limit(int(req.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

// normalizeResourceSyncSchedule：资源同步定时任务归属系统空间（与 Job 同层），公开可见。
func normalizeResourceSyncSchedule(req *crontab.CreateScheduleRequest) {
	if req == nil {
		return
	}
	purpose := ""
	if req.Labels != nil {
		purpose = strings.TrimSpace(req.Labels["purpose"])
	}
	if purpose != environment.JobLabelPurposeSync {
		return
	}
	req.Namespace = namespace.SYSTEM_NS_CODE
	if req.IsPublic == nil || !*req.IsPublic {
		t := true
		req.IsPublic = &t
	}
	if req.Labels == nil {
		req.Labels = map[string]string{}
	}
	req.Labels["purpose"] = environment.JobLabelPurposeSync
}

// applyScheduleNamespaceScope：本空间 + 公开调度（与 Job is_public 同构）。
func applyScheduleNamespaceScope(query *gorm.DB, ns string) *gorm.DB {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return query
	}
	if ns == namespace.DEFAULT_NS_NAME {
		return query.Where(
			"((namespace = ? OR namespace = '' OR namespace IS NULL) OR is_public = ?)",
			ns, true,
		)
	}
	return query.Where("(namespace = ? OR is_public = ?)", ns, true)
}

func requireOwnedSchedule(ins *crontab.Schedule, viewerNS string) error {
	if ins == nil {
		return exception.NewNotFound("schedule not found")
	}
	owner := strings.TrimSpace(ins.Namespace)
	if owner == "" {
		owner = namespace.DEFAULT_NS_NAME
	}
	viewer := strings.TrimSpace(viewerNS)
	if viewer == "" || owner == viewer {
		return nil
	}
	return exception.NewPermissionDeny("仅归属空间 %s 可删除该定时任务", owner)
}

// validateTriggerPolicyTargetService：策略绑多个服务时 Cron target 必须带 service_id。
func validateTriggerPolicyTargetService(ctx context.Context, ns string, targetType crontab.TARGET_TYPE, raw map[string]any) error {
	if targetType != crontab.TARGET_TYPE_TRIGGER_POLICY {
		return nil
	}
	parsed, err := crontab.ParseTarget(targetType, raw)
	if err != nil {
		return exception.NewBadRequest("%s", err.Error())
	}
	tgt, ok := parsed.(*crontab.TriggerPolicyTarget)
	if !ok || tgt == nil {
		return nil
	}
	pol, err := trigger.GetService().DescribePolicy(ctx, &trigger.DescribePolicyRequest{
		Id:        strings.TrimSpace(tgt.PolicyId),
		Namespace: ns,
	})
	if err != nil {
		return exception.NewBadRequest("trigger policy: %s", err.Error())
	}
	svcIDs := trigger.NormalizedPolicyServiceIDs(pol.ServiceIds)
	if len(svcIDs) == 0 {
		return exception.NewBadRequest("trigger policy has no service_ids")
	}
	sid := strings.TrimSpace(tgt.ServiceId)
	if sid == "" {
		if len(svcIDs) == 1 {
			return nil
		}
		return exception.NewBadRequest("target.service_id required: policy binds %d services", len(svcIDs))
	}
	for _, id := range svcIDs {
		if id == sid {
			return nil
		}
	}
	return exception.NewBadRequest("target.service_id %s not in policy.service_ids", sid)
}
