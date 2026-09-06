package impl

import (
	"context"
	"fmt"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *CrontabServiceImpl) TickDueSchedules(ctx context.Context) error {
	ttl := time.Duration(i.TickLockTTLSeconds) * time.Second
	lk := lockNew(lockKeyTick, ttl)
	if err := lk.TryLock(ctx); err != nil {
		i.log.Debug().Err(err).Msg("tick lock not obtained, skip")
		return nil
	}
	defer func() { _ = lk.UnLock(ctx) }()

	now := time.Now().UTC()
	var due []*crontab.Schedule
	err := datasource.DBFromCtx(ctx).
		Where("enabled = ? AND next_triggered_at IS NOT NULL AND next_triggered_at <= ?", true, now).
		Order("next_triggered_at asc").
		Limit(i.TickBatch).
		Find(&due).Error
	if err != nil {
		return err
	}
	if len(due) == 0 {
		return nil
	}

	i.log.Info().Int("count", len(due)).Msg("found due cron schedules")
	for _, s := range due {
		if err := i.claimAndEnqueueCron(ctx, s, now); err != nil {
			i.log.Error().Err(err).Str("schedule_id", s.ID).Msg("claim and enqueue failed")
		}
	}
	return nil
}

func (i *CrontabServiceImpl) ManualTrigger(ctx context.Context, req *crontab.ManualTriggerRequest) (*crontab.CronRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.DescribeSchedule(ctx, &crontab.DescribeScheduleRequest{
		ID:        req.ScheduleId,
		Namespace: req.Namespace,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	_ = datasource.DBFromCtx(ctx).Model(&crontab.Schedule{}).
		Where("id = ?", ins.ID).
		Update("last_triggered_at", now).Error
	ins.LastTriggeredAt = &now

	rec, err := i.enqueueOne(ctx, ins, crontab.TRIGGER_SOURCE_MANUAL, req.TriggerUser, false)
	if err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeCronScheduleTriggered).
		SetResourceKind(event.ResourceKindCronSchedule).
		SetResourceName(ins.Name).
		SetMessage("手动触发定时调度").
		SetOperator(req.TriggerUser).
		SetLabel(event.LabelCronScheduleID, ins.ID).
		SetLabel("trigger_source", string(crontab.TRIGGER_SOURCE_MANUAL)))

	return rec, nil
}

func (i *CrontabServiceImpl) claimAndEnqueueCron(ctx context.Context, s *crontab.Schedule, now time.Time) error {
	planned := s.NextTriggeredAt
	if planned == nil {
		return nil
	}
	mplan, err := crontab.ResolveMisfirePlan(&s.ScheduleSpec, planned, now)
	if err != nil {
		return err
	}

	res := datasource.DBFromCtx(ctx).Model(&crontab.Schedule{}).
		Where("id = ? AND enabled = ? AND next_triggered_at = ?", s.ID, true, *planned).
		Updates(map[string]any{
			"last_triggered_at": now,
			"next_triggered_at": mplan.Next,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		i.log.Debug().Str("schedule_id", s.ID).Msg("optimistic claim lost")
		return nil
	}
	s.LastTriggeredAt = &now
	s.NextTriggeredAt = mplan.Next

	for n := 0; n < mplan.FireCount; n++ {
		truncated := mplan.Truncated && n == mplan.FireCount-1
		if _, err := i.enqueueOne(ctx, s, crontab.TRIGGER_SOURCE_CRON, "cron", truncated); err != nil {
			i.log.Error().Err(err).Str("schedule_id", s.ID).Int("fire", n+1).Msg("enqueue fire failed")
		}
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(s.Namespace).
		SetType(event.TypeCronScheduleTriggered).
		SetResourceKind(event.ResourceKindCronSchedule).
		SetResourceName(s.Name).
		SetMessage(fmt.Sprintf("定时触发 x%d", mplan.FireCount)).
		SetLabel(event.LabelCronScheduleID, s.ID).
		SetLabel("trigger_source", string(crontab.TRIGGER_SOURCE_CRON)))

	return nil
}

func (i *CrontabServiceImpl) enqueueOne(ctx context.Context, s *crontab.Schedule, source crontab.TRIGGER_SOURCE, user string, truncated bool) (*crontab.CronRecord, error) {
	crontab.NormalizeSchedulePolicies(&s.ScheduleSpec)

	if s.OverlapPolicy == crontab.OVERLAP_FORBID {
		var cnt int64
		_ = datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).
			Where("schedule_id = ? AND status = ?", s.ID, crontab.RECORD_STATUS_RECEIVED).
			Count(&cnt).Error
		if cnt > 0 {
			rec := crontab.NewCronRecord(s, source, user)
			rec.Status = crontab.RECORD_STATUS_SKIPPED
			rec.Message = "skipped by overlap_policy=forbid (in-flight received exists)"
			if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
				return nil, err
			}
			return rec, nil
		}
	}

	rec := crontab.NewCronRecord(s, source, user)
	if truncated {
		rec.Message = "misfire fire_all truncated by max_catch_up"
	}
	if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
		return nil, err
	}

	job := execJob{schedule: cloneSchedule(s), record: rec}
	select {
	case i.execCh <- job:
	default:
		rec.Status = crontab.RECORD_STATUS_FAILED
		rec.Message = "exec queue full"
		_ = datasource.DBFromCtx(ctx).Save(rec).Error
		i.log.Warn().Str("schedule_id", s.ID).Str("record_id", rec.ID).Msg("exec queue full")
	}
	return rec, nil
}

func cloneSchedule(s *crontab.Schedule) *crontab.Schedule {
	if s == nil {
		return nil
	}
	cp := *s
	if s.Target != nil {
		cp.Target = map[string]any{}
		for k, v := range s.Target {
			cp.Target[k] = v
		}
	}
	if s.Labels != nil {
		cp.Labels = map[string]string{}
		for k, v := range s.Labels {
			cp.Labels[k] = v
		}
	}
	return &cp
}
