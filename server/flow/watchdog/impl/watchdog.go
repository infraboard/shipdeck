package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/watchdog"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&WatchdogServiceImpl{
		Cron:                   "@every 1m",
		ScheduleTimeoutSeconds: 60,
		OfflineGraceSeconds:    120,
		ReconcilePipelineBatch: 50,
		MaxWaitSeconds:         7 * 24 * 3600,
		AuditTimeoutSeconds:    0,
	})
}

var _ watchdog.Service = (*WatchdogServiceImpl)(nil)

type WatchdogServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	Cron                   string `json:"cron" toml:"cron" yaml:"cron" env:"FLOW_WATCHDOG_CRON" description:"Cron 表达式"`
	ScheduleTimeoutSeconds int    `json:"schedule_timeout_seconds" toml:"schedule_timeout_seconds" yaml:"schedule_timeout_seconds" env:"FLOW_WATCHDOG_SCHEDULE_TIMEOUT"`
	OfflineGraceSeconds    int    `json:"offline_grace_seconds" toml:"offline_grace_seconds" yaml:"offline_grace_seconds" env:"FLOW_WATCHDOG_OFFLINE_GRACE"`
	ReconcilePipelineBatch int    `json:"reconcile_pipeline_batch" toml:"reconcile_pipeline_batch" yaml:"reconcile_pipeline_batch" env:"FLOW_WATCHDOG_RECONCILE_BATCH"`
	// MaxWaitSeconds 等待中步骤最长停留（默认 7 天）；任务 StatusExtras.max_wait_sec 可覆盖
	MaxWaitSeconds int `json:"max_wait_seconds" toml:"max_wait_seconds" yaml:"max_wait_seconds" env:"FLOW_STATEFUL_MAX_WAIT_DURATION" description:"MaxWaitSeconds 等待中步骤最长停留（默认 7 天）；任务 StatusExtras.max_wait_sec 可覆盖"`
	// AuditTimeoutSeconds 待审核平台默认超时；0=不超时（仅任务级 audit_timeout_sec 生效）
	AuditTimeoutSeconds int `json:"audit_timeout_seconds" toml:"audit_timeout_seconds" yaml:"audit_timeout_seconds" env:"FLOW_STATEFUL_AUDIT_TIMEOUT" description:"AuditTimeoutSeconds 待审核平台默认超时；0=不超时（仅任务级 audit_timeout_sec 生效）"`
	// EscalationRatio 等待/审核超时前告警阈值（elapsed/limit）；0.8=剩余 20% 时告警一次
	EscalationRatio float64 `json:"escalation_ratio" toml:"escalation_ratio" yaml:"escalation_ratio" env:"FLOW_STATEFUL_ESCALATION_RATIO" description:"EscalationRatio 等待/审核超时前告警阈值（elapsed/limit）；0.8=剩余 20% 时告警一次"`
}

func (i *WatchdogServiceImpl) Name() string {
	return watchdog.AppName
}

func (i *WatchdogServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if i.Cron == "" {
		i.Cron = "@every 1m"
	}
	if i.ScheduleTimeoutSeconds <= 0 {
		i.ScheduleTimeoutSeconds = 60
	}
	if i.OfflineGraceSeconds <= 0 {
		i.OfflineGraceSeconds = 120
	}
	if i.ReconcilePipelineBatch <= 0 {
		i.ReconcilePipelineBatch = 50
	}
	if i.MaxWaitSeconds <= 0 {
		i.MaxWaitSeconds = 7 * 24 * 3600
	}
	mcron.Get().AddFunc(i.Cron, func() {
		if err := i.RunOnce(context.Background()); err != nil {
			i.log.Error().Err(err).Msg("flow watchdog tick failed")
		}
	})
	i.log.Info().Str("cron", i.Cron).Msg("flow watchdog registered")
	return nil
}

func (i *WatchdogServiceImpl) RunOnce(ctx context.Context) error {
	if err := task.GetService().CheckScheduleTimeout(ctx, i.ScheduleTimeoutSeconds); err != nil {
		i.log.Warn().Err(err).Msg("CheckScheduleTimeout failed")
	}
	if n, err := task.GetService().ReclaimOrphanRunningTasks(ctx); err != nil {
		i.log.Warn().Err(err).Msg("ReclaimOrphanRunningTasks failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("reclaimed orphan running tasks")
	}
	if n, err := task.GetService().CheckExecutionTimeout(ctx); err != nil {
		i.log.Warn().Err(err).Msg("CheckExecutionTimeout failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("execution timeout tasks failed")
	}
	if n, err := task.GetService().ReconcileOfflineAgentTasks(ctx, i.OfflineGraceSeconds); err != nil {
		i.log.Warn().Err(err).Msg("ReconcileOfflineAgentTasks failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("offline agent tasks failed")
	}
	if n, err := pipeline.GetService().ReconcileStuckPipelines(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("ReconcileStuckPipelines failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("reconciled stuck pipelines")
	}
	if n, err := pipeline.GetService().FailTimedOutPipelines(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("FailTimedOutPipelines failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("timed out pipelines failed")
	}
	if n, err := pipeline.GetService().FailAdmissionWaitTimeouts(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("FailAdmissionWaitTimeouts failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("admission wait timeouts failed")
	}
	if n, err := pipeline.GetService().FailStuckMaterializing(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("FailStuckMaterializing failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("stuck materializing failed")
	}
	if n, err := pipeline.GetService().WarnLongAdmissionHolders(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("WarnLongAdmissionHolders failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("long admission holders warned")
	}
	if n, err := pipeline.GetService().KickOrphanAdmissionWaits(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("KickOrphanAdmissionWaits failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("orphan admission waits kicked")
	}
	if near, err := pipeline.GetService().ListNamespacesNearAdmissionCap(ctx, 20); err != nil {
		i.log.Warn().Err(err).Msg("ListNamespacesNearAdmissionCap failed")
	} else {
		for _, stats := range near {
			if stats == nil || !stats.WaitingNearCap {
				continue
			}
			i.log.Warn().
				Str("namespace", stats.Namespace).
				Int64("waiting_depth", stats.WaitingDepth).
				Int("cap", stats.MaxWaitingPerNamespace).
				Msg("admission waiting near namespace cap")
		}
	}
	if n, err := task.GetService().WakeDeferredTasks(ctx, 50); err != nil {
		i.log.Warn().Err(err).Msg("WakeDeferredTasks failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("woke deferred tasks")
	}
	ratio := i.EscalationRatio
	if ratio <= 0 || ratio >= 1 {
		ratio = 0.8
	}
	if n, err := task.GetService().EscalateParkedApproachingTimeouts(ctx, i.MaxWaitSeconds, i.AuditTimeoutSeconds, 50, ratio); err != nil {
		i.log.Warn().Err(err).Msg("EscalateParkedApproachingTimeouts failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("parked escalation notified")
	}
	if n, err := pipeline.GetService().EscalateApproachingTimeouts(ctx, i.ReconcilePipelineBatch, ratio); err != nil {
		i.log.Warn().Err(err).Msg("EscalateApproachingTimeouts failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("pipeline timeout escalation notified")
	}
	if n, err := task.GetService().FailParkedTimeouts(ctx, i.MaxWaitSeconds, i.AuditTimeoutSeconds, 50); err != nil {
		i.log.Warn().Err(err).Msg("FailParkedTimeouts failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("parked tasks timed out")
	}
	if n, err := task.GetService().FailQueueTimeouts(ctx, 50); err != nil {
		i.log.Warn().Err(err).Msg("FailQueueTimeouts failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("capacity wait timed out")
	}
	if n, err := task.GetService().ResumeExpiredEnvPauses(ctx, 50); err != nil {
		i.log.Warn().Err(err).Msg("ResumeExpiredEnvPauses failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("expired env pauses woken")
	}
	if n, err := task.GetService().ReapCancelDeadlines(ctx, 50); err != nil {
		i.log.Warn().Err(err).Msg("ReapCancelDeadlines failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("cancel deadlines reaped")
	}
	if _, err := agent.GetService().RepairOccupancyAll(ctx); err != nil {
		i.log.Warn().Err(err).Msg("RepairOccupancyAll failed")
	}
	// 兜底回收（修复 Dump/看门狗 → 释放槽位）之后必须**主动唤队** ✓：
	// 否则等待中的任务拿不到这次"空位"，只能等 queue_deadline（1h ✗）——A37 的真实体感 ✗。
	if n, err := task.GetService().ReindexStrandedQueuedTasks(ctx, i.ReconcilePipelineBatch); err != nil {
		i.log.Warn().Err(err).Msg("ReindexStrandedQueuedTasks failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("stranded queued tasks reindexed")
	}
	if n, err := task.GetService().DrainWaitQueues(ctx, 50); err != nil {
		i.log.Warn().Err(err).Msg("DrainWaitQueues failed")
	} else if n > 0 {
		i.log.Info().Int("count", n).Msg("wait queues drained")
	}
	return nil
}
