package impl

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/exception"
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
			if errors.Is(err, lock.ErrNotObtained) {
				w.log.Debug().Msg("storage purge already running")
				return
			}
			w.log.Error().Err(err).Msg("storage purge failed")
		}
	})
	w.log.Info().Str("purge_cron", cronExpr).Msg("storage purge worker registered")
	return nil
}

const maxPurgeRounds = 400

// StartPurge 手动清理：拿到锁后在后台按批删到没有过期数据，请求本身马上返回。
func StartPurge(operator string) error {
	lk, ttl, err := obtainPurgeLock(context.Background())
	if err != nil {
		if errors.Is(err, lock.ErrNotObtained) {
			return exception.NewConflict("已有清理在进行，请稍后再试")
		}
		return err
	}
	go func() {
		defer func() { _ = lk.UnLock(context.Background()) }()
		runPurge(context.Background(), operator, lk, ttl)
	}()
	return nil
}

// PurgeOnce 定时任务入口：持锁后连续分批，直到这一轮没有可删数据。
func PurgeOnce(ctx context.Context, operator string) (*storagegrade.PurgeResult, error) {
	lk, ttl, err := obtainPurgeLock(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = lk.UnLock(ctx) }()
	return runPurge(ctx, operator, lk, ttl), nil
}

func obtainPurgeLock(ctx context.Context) (lock.Lock, time.Duration, error) {
	w, _ := ioc.Controller().Get("storage_purge_worker").(*StoragePurgeWorker)
	ttl := 600 * time.Second
	if w != nil && w.PurgeLockTTLSeconds > 0 {
		ttl = time.Duration(w.PurgeLockTTLSeconds) * time.Second
	}
	lk := lock.L().New("storage:purge", ttl)
	if err := lk.TryLock(ctx); err != nil {
		return nil, 0, err
	}
	return lk, ttl, nil
}

func runPurge(ctx context.Context, operator string, lk lock.Lock, ttl time.Duration) *storagegrade.PurgeResult {
	recordPurgeMessage(ctx, operator, "已开始按保留策略清理", nil)
	acc := &storagegrade.PurgeResult{StartedAt: time.Now().UTC()}
	w, _ := ioc.Controller().Get("storage_purge_worker").(*StoragePurgeWorker)
	for round := 0; round < maxPurgeRounds; round++ {
		if lk != nil {
			_ = lk.Refresh(ctx, ttl)
		}
		res := storagegrade.ExecutePurge(ctx)
		mergePurge(acc, res)
		if res == nil || res.TotalDeleted == 0 {
			break
		}
		if w != nil && w.log != nil {
			w.log.Info().Int("round", round+1).Int64("deleted", res.TotalDeleted).Msg("storage purge batch")
		}
	}
	acc.FinishedAt = time.Now().UTC()
	if w != nil && w.log != nil {
		w.log.Info().Int64("total_deleted", acc.TotalDeleted).Msg("storage purge finished")
	}
	recordPurgeEvent(ctx, operator, acc)
	return acc
}

func mergePurge(dst, src *storagegrade.PurgeResult) {
	if dst == nil || src == nil {
		return
	}
	dst.TotalDeleted += src.TotalDeleted
	for _, d := range src.Details {
		merged := false
		for i := range dst.Details {
			if dst.Details[i].Kind == d.Kind && dst.Details[i].Priority == d.Priority {
				dst.Details[i].Deleted += d.Deleted
				if d.Error != "" {
					dst.Details[i].Error = d.Error
				}
				merged = true
				break
			}
		}
		if !merged {
			dst.Details = append(dst.Details, d)
		}
	}
}

func recordPurgeEvent(ctx context.Context, operator string, res *storagegrade.PurgeResult) {
	if res == nil {
		return
	}
	detailBytes, _ := json.Marshal(res)
	recordPurgeMessage(ctx, operator, res.SummaryMessage(), detailBytes)
}

func recordPurgeMessage(ctx context.Context, operator, message string, detail []byte) {
	if operator == "" {
		operator = "system"
	}
	spec := event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeStoragePurged).
		SetResourceKind(event.ResourceKindStorageRetention).
		SetResourceName("storage_retention").
		SetMessage(message).
		SetOperator(operator).
		SetStoragePriority(event.StoragePriorityPermanent).
		SetLabel("trigger", operator)
	if len(detail) > 0 {
		spec.SetDetail(string(detail))
	}
	event.Record(ctx, spec)
}
