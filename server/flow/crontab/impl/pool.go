package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *CrontabServiceImpl) startExecPool() {
	i.execOnce.Do(func() {
		i.execCh = make(chan execJob, i.ExecQueue)
		for n := 0; n < i.ExecWorkers; n++ {
			go i.execWorkerLoop()
		}
		i.log.Info().Int("workers", i.ExecWorkers).Int("queue", i.ExecQueue).Msg("crontab exec pool started")
	})
}

func (i *CrontabServiceImpl) execWorkerLoop() {
	for job := range i.execCh {
		ctx := context.Background()
		i.executeAndFinalize(ctx, job.schedule, job.record)
	}
}

// ReapStuckReceived 回收超时仍为 received 的触发记录。
func (i *CrontabServiceImpl) ReapStuckReceived(ctx context.Context) error {
	ttl := 2 * time.Minute
	lk := lockNew(lockKeyReaper, ttl)
	if err := lk.TryLock(ctx); err != nil {
		i.log.Debug().Err(err).Msg("reaper lock not obtained, skip")
		return nil
	}
	defer func() { _ = lk.UnLock(ctx) }()

	cutoff := time.Now().UTC().Add(-time.Duration(i.ReceivedTimeoutMinutes) * time.Minute)
	res := datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).
		Where("status = ? AND triggered_at < ?", crontab.RECORD_STATUS_RECEIVED, cutoff).
		Updates(map[string]any{
			"status":  crontab.RECORD_STATUS_FAILED,
			"message": "exec timeout or instance lost",
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		i.log.Info().Int64("count", res.RowsAffected).Msg("reaped stuck received cron records")
	}
	return nil
}
