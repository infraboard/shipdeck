package impl

import (
	"context"
	"sort"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/lock"
)

func lockNew(key string, ttl time.Duration) lock.Lock {
	return lock.L().New(key, ttl)
}

// PurgeHistory 按 Schedule 历史策略清理 CronRecord。
func (i *CrontabServiceImpl) PurgeHistory(ctx context.Context) error {
	ttl := 10 * time.Minute
	lk := lockNew(lockKeyPurge, ttl)
	if err := lk.TryLock(ctx); err != nil {
		i.log.Debug().Err(err).Msg("purge lock not obtained, skip")
		return nil
	}
	defer func() { _ = lk.UnLock(ctx) }()

	var schedules []*crontab.Schedule
	if err := datasource.DBFromCtx(ctx).Select("id", "history_retention_days", "history_retention_max", "history_failed_priority", "history_keep_failed_max").
		Find(&schedules).Error; err != nil {
		return err
	}

	global := i.historyDefaults()
	var totalDeleted int64
	for _, s := range schedules {
		n, err := i.purgeScheduleHistory(ctx, s, global)
		if err != nil {
			i.log.Error().Err(err).Str("schedule_id", s.ID).Msg("purge schedule history failed")
			continue
		}
		totalDeleted += n
	}
	if totalDeleted > 0 {
		i.log.Info().Int64("deleted", totalDeleted).Msg("cron history purge done")
	}
	return nil
}

func (i *CrontabServiceImpl) purgeScheduleHistory(ctx context.Context, s *crontab.Schedule, global crontab.HistoryDefaults) (int64, error) {
	eh := crontab.ResolveEffectiveHistory(&s.ScheduleSpec, global)
	if eh.RetentionDays == -1 && eh.RetentionMax == -1 {
		return 0, nil
	}

	var rows []*crontab.CronRecord
	if err := datasource.DBFromCtx(ctx).
		Where("schedule_id = ? AND status <> ?", s.ID, crontab.RECORD_STATUS_RECEIVED).
		Order("triggered_at desc").
		Find(&rows).Error; err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}

	now := time.Now().UTC()
	var cutoff *time.Time
	if eh.RetentionDays != -1 {
		t := now.Add(-time.Duration(eh.RetentionDays) * 24 * time.Hour)
		cutoff = &t
	}

	candidate := map[string]*crontab.CronRecord{}
	for idx, r := range rows {
		byCount := eh.RetentionMax != -1 && idx >= eh.RetentionMax
		byTime := cutoff != nil && r.TriggeredAt.Before(*cutoff)
		if byCount || byTime {
			candidate[r.ID] = r
		}
	}
	if len(candidate) == 0 {
		return 0, nil
	}

	// keep_failed_max>0：最近 N 条 failed 移出候选；-1/0：不特殊保护
	if eh.KeepFailedMax > 0 {
		kept := 0
		for _, r := range rows {
			if r.Status != crontab.RECORD_STATUS_FAILED {
				continue
			}
			if _, ok := candidate[r.ID]; !ok {
				continue
			}
			delete(candidate, r.ID)
			kept++
			if kept >= eh.KeepFailedMax {
				break
			}
		}
	}

	if len(candidate) == 0 {
		return 0, nil
	}

	list := make([]*crontab.CronRecord, 0, len(candidate))
	for _, r := range candidate {
		list = append(list, r)
	}

	switch eh.FailedPriority {
	case crontab.HISTORY_FAILED_PREFER_PURGE:
		sort.SliceStable(list, func(a, b int) bool {
			pa, pb := purgePriority(list[a].Status), purgePriority(list[b].Status)
			if pa != pb {
				return pa < pb
			}
			return list[a].TriggeredAt.Before(list[b].TriggeredAt)
		})
	default: // protect：按时间从旧到新
		sort.SliceStable(list, func(a, b int) bool {
			return list[a].TriggeredAt.Before(list[b].TriggeredAt)
		})
	}

	batch := i.PurgeBatch
	if batch <= 0 {
		batch = 5000
	}
	if len(list) > batch {
		list = list[:batch]
	}
	ids := make([]string, 0, len(list))
	for _, r := range list {
		ids = append(ids, r.ID)
	}
	res := datasource.DBFromCtx(ctx).Where("id IN ? AND status <> ?", ids, crontab.RECORD_STATUS_RECEIVED).
		Delete(&crontab.CronRecord{})
	return res.RowsAffected, res.Error
}

// purgePriority 越小越先删：failed/skipped 优先于 success。
func purgePriority(st crontab.RECORD_STATUS) int {
	switch st {
	case crontab.RECORD_STATUS_FAILED, crontab.RECORD_STATUS_SKIPPED:
		return 0
	default:
		return 1
	}
}
