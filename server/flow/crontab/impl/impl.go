package impl

import (
	"context"
	"sync"

	"github.com/infraboard/shipdeck/server/flow/crontab"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&CrontabServiceImpl{
		TickCron:                   "@every 1m",
		TickBatch:                  100,
		TickLockTTLSeconds:         120,
		PurgeCron:                  "@every 6h",
		PurgeBatch:                 5000,
		ReaperCron:                 "@every 1m",
		ReceivedTimeoutMinutes:     10,
		ExecWorkers:                8,
		ExecQueue:                  64,
		HistoryRetentionDays:       30,
		HistoryRetentionMax:        500,
		HistoryKeepFailedMax:       20,
		HistoryFailedPriority:      string(crontab.HISTORY_FAILED_PREFER_PURGE),
	})
}

var _ crontab.Service = (*CrontabServiceImpl)(nil)

type execJob struct {
	schedule *crontab.Schedule
	record   *crontab.CronRecord
}

type CrontabServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	TickCron               string `json:"tick_cron" toml:"tick_cron" yaml:"tick_cron" env:"CRONTAB_TICK_CRON"`
	TickBatch              int    `json:"tick_batch" toml:"tick_batch" yaml:"tick_batch" env:"CRONTAB_TICK_BATCH"`
	TickLockTTLSeconds     int    `json:"tick_lock_ttl_seconds" toml:"tick_lock_ttl_seconds" yaml:"tick_lock_ttl_seconds" env:"CRONTAB_TICK_LOCK_TTL"`
	PurgeCron              string `json:"purge_cron" toml:"purge_cron" yaml:"purge_cron" env:"CRONTAB_PURGE_CRON"`
	PurgeBatch             int    `json:"purge_batch" toml:"purge_batch" yaml:"purge_batch" env:"CRONTAB_PURGE_BATCH"`
	ReaperCron             string `json:"reaper_cron" toml:"reaper_cron" yaml:"reaper_cron" env:"CRONTAB_REAPER_CRON"`
	ReceivedTimeoutMinutes int    `json:"received_timeout_minutes" toml:"received_timeout_minutes" yaml:"received_timeout_minutes" env:"CRONTAB_RECEIVED_TIMEOUT_MINUTES"`
	ExecWorkers            int    `json:"exec_workers" toml:"exec_workers" yaml:"exec_workers" env:"CRONTAB_EXEC_WORKERS"`
	ExecQueue              int    `json:"exec_queue" toml:"exec_queue" yaml:"exec_queue" env:"CRONTAB_EXEC_QUEUE"`

	HistoryRetentionDays  int    `json:"history_retention_days" toml:"history_retention_days" yaml:"history_retention_days" env:"CRONTAB_HISTORY_RETENTION_DAYS"`
	HistoryRetentionMax   int    `json:"history_retention_max" toml:"history_retention_max" yaml:"history_retention_max" env:"CRONTAB_HISTORY_RETENTION_MAX"`
	HistoryKeepFailedMax  int    `json:"history_keep_failed_max" toml:"history_keep_failed_max" yaml:"history_keep_failed_max" env:"CRONTAB_HISTORY_KEEP_FAILED_MAX"`
	HistoryFailedPriority string `json:"history_failed_priority" toml:"history_failed_priority" yaml:"history_failed_priority" env:"CRONTAB_HISTORY_FAILED_PRIORITY" description:"失败历史优先级"`

	execCh   chan execJob
	execOnce sync.Once
}

func (i *CrontabServiceImpl) Name() string {
	return crontab.APP_NAME
}

func (i *CrontabServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.applyDefaults()

	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&crontab.Schedule{}, &crontab.CronRecord{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate error")
			return err
		}
	}

	i.startExecPool()

	registerCronRecordCleanable()

	mcron.Get().AddFunc(i.TickCron, func() {
		ctx := context.Background()
		if err := i.TickDueSchedules(ctx); err != nil {
			i.log.Error().Err(err).Msg("tick due schedules failed")
		}
	})
	mcron.Get().AddFunc(i.PurgeCron, func() {
		if err := i.PurgeHistory(context.Background()); err != nil {
			i.log.Error().Err(err).Msg("purge history failed")
		}
	})
	mcron.Get().AddFunc(i.ReaperCron, func() {
		if err := i.ReapStuckReceived(context.Background()); err != nil {
			i.log.Error().Err(err).Msg("reap stuck received failed")
		}
	})

	i.log.Info().
		Str("tick_cron", i.TickCron).
		Str("purge_cron", i.PurgeCron).
		Str("reaper_cron", i.ReaperCron).
		Int("exec_workers", i.ExecWorkers).
		Msg("crontab workers registered")
	return nil
}

func (i *CrontabServiceImpl) applyDefaults() {
	if i.TickCron == "" {
		i.TickCron = "@every 1m"
	}
	if i.TickBatch <= 0 {
		i.TickBatch = 100
	}
	if i.TickLockTTLSeconds <= 0 {
		i.TickLockTTLSeconds = 120
	}
	if i.PurgeCron == "" {
		i.PurgeCron = "@every 6h"
	}
	if i.PurgeBatch <= 0 {
		i.PurgeBatch = 5000
	}
	if i.ReaperCron == "" {
		i.ReaperCron = "@every 1m"
	}
	if i.ReceivedTimeoutMinutes <= 0 {
		i.ReceivedTimeoutMinutes = 10
	}
	if i.ExecWorkers <= 0 {
		i.ExecWorkers = 8
	}
	if i.ExecQueue <= 0 {
		i.ExecQueue = 64
	}
	if i.HistoryRetentionDays == 0 {
		i.HistoryRetentionDays = 30
	}
	if i.HistoryRetentionMax == 0 {
		i.HistoryRetentionMax = 500
	}
	if i.HistoryKeepFailedMax == 0 {
		i.HistoryKeepFailedMax = 20
	}
	if i.HistoryFailedPriority == "" {
		i.HistoryFailedPriority = string(crontab.HISTORY_FAILED_PREFER_PURGE)
	}
}

func (i *CrontabServiceImpl) historyDefaults() crontab.HistoryDefaults {
	return crontab.HistoryDefaults{
		RetentionDays:  i.HistoryRetentionDays,
		RetentionMax:   i.HistoryRetentionMax,
		KeepFailedMax:  i.HistoryKeepFailedMax,
		FailedPriority: crontab.HISTORY_FAILED_PRIORITY(i.HistoryFailedPriority),
	}
}

const (
	lockKeyTick   = "crontab:tick"
	lockKeyPurge  = "crontab:purge"
	lockKeyReaper = "crontab:reaper"
)
