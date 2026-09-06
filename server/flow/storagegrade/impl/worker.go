package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/lock"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&StoragePurgeWorker{})
}

// StoragePurgeWorker 全局按存储等级异步批量清理。
type StoragePurgeWorker struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	PurgeCron           string `json:"purge_cron" toml:"purge_cron" yaml:"purge_cron" env:"STORAGE_PURGE_CRON"`
	PurgeLockTTLSeconds int    `json:"purge_lock_ttl_seconds" toml:"purge_lock_ttl_seconds" yaml:"purge_lock_ttl_seconds" env:"STORAGE_PURGE_LOCK_TTL"`
}

func (w *StoragePurgeWorker) Name() string {
	return "storage_purge_worker"
}

func (w *StoragePurgeWorker) Init() error {
	w.log = log.Sub(w.Name())
	if w.PurgeLockTTLSeconds <= 0 {
		w.PurgeLockTTLSeconds = 600
	}
	cronExpr := w.PurgeCron
	if cronExpr == "" {
		cronExpr = storagegrade.DefaultRetentionConfig().PurgeCron
	}
	mcron.Get().AddFunc(cronExpr, func() {
		if _, err := PurgeOnce(context.Background(), "cron"); err != nil {
			w.log.Error().Err(err).Msg("storage purge failed")
		}
	})
	w.log.Info().Str("purge_cron", cronExpr).Msg("storage purge worker registered")
	return nil
}

// PurgeOnce 持锁执行一轮清理并写入审计事件（供定时任务与手动触发共用）。
func PurgeOnce(ctx context.Context, operator string) (*storagegrade.PurgeResult, error) {
	w, _ := ioc.Controller().Get("storage_purge_worker").(*StoragePurgeWorker)
	ttl := 600 * time.Second
	if w != nil && w.PurgeLockTTLSeconds > 0 {
		ttl = time.Duration(w.PurgeLockTTLSeconds) * time.Second
	}
	lk := lock.L().New("storage:purge", ttl)
	if err := lk.TryLock(ctx); err != nil {
		return nil, fmt.Errorf("清理任务正在执行或未获得锁: %w", err)
	}
	defer func() { _ = lk.UnLock(ctx) }()

	res := storagegrade.ExecutePurge(ctx)
	if w != nil && w.log != nil {
		if res.TotalDeleted > 0 {
			w.log.Info().Int64("total_deleted", res.TotalDeleted).Msg("storage purge round done")
		} else {
			w.log.Debug().Msg("storage purge round done, nothing deleted")
		}
	}
	recordPurgeEvent(ctx, operator, res)
	return res, nil
}

func recordPurgeEvent(ctx context.Context, operator string, res *storagegrade.PurgeResult) {
	if res == nil {
		return
	}
	if operator == "" {
		operator = "system"
	}
	detailBytes, _ := json.Marshal(res)
	spec := event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeStoragePurged).
		SetResourceKind(event.ResourceKindStorageRetention).
		SetResourceName("storage_retention").
		SetMessage(res.SummaryMessage()).
		SetDetail(string(detailBytes)).
		SetOperator(operator).
		SetStoragePriority(event.StoragePriorityPermanent).
		SetLabel("trigger", operator).
		SetLabel("total_deleted", fmt.Sprintf("%d", res.TotalDeleted))
	event.Record(ctx, spec)
}
