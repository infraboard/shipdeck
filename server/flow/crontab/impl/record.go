package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/crontab"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *CrontabServiceImpl) DescribeCronRecord(ctx context.Context, req *crontab.DescribeCronRecordRequest) (*crontab.CronRecord, error) {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	ins := &crontab.CronRecord{}
	query := datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).Where("id = ?", strings.TrimSpace(req.ID))
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("cron record %s not found", req.ID)
		}
		return nil, err
	}
	return ins, nil
}

func (i *CrontabServiceImpl) QueryCronRecord(ctx context.Context, req *crontab.QueryCronRecordRequest) (*types.Set[*crontab.CronRecord], error) {
	if req == nil {
		req = crontab.NewQueryCronRecordRequest()
	}
	set := types.New[*crontab.CronRecord]()
	query := datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{})

	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if id := strings.TrimSpace(req.ScheduleId); id != "" {
		query = query.Where("schedule_id = ?", id)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.TriggerSource != "" {
		query = query.Where("trigger_source = ?", req.TriggerSource)
	}
	if req.TargetType != "" {
		query = query.Where("target_type = ?", req.TargetType)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("triggered_at desc").
		Offset(int(req.ComputeOffset())).
		Limit(int(req.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *CrontabServiceImpl) saveCronRecord(ctx context.Context, rec *crontab.CronRecord) error {
	return datasource.DBFromCtx(ctx).Save(rec).Error
}
