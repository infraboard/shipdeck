package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"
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
	if strings.TrimSpace(req.Namespace) == "" {
		req.Namespace = namespace.DEFAULT_NS_NAME
	}
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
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
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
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

	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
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
