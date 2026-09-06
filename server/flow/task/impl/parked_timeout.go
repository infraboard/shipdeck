package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

const (
	defaultMaxWaitSeconds = 7 * 24 * 3600 // 7 天
)

// FailParkedTimeouts 扫描等待中/待审核超时并标失败（或推进流水线）。
func (i *TaskServiceImpl) FailParkedTimeouts(ctx context.Context, maxWaitSec, auditTimeoutSec, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	failed := 0
	n, err := i.failWaitingTimeouts(ctx, maxWaitSec, batch)
	failed += n
	if err != nil {
		return failed, err
	}
	n, err = i.failAuditTimeouts(ctx, auditTimeoutSec, batch)
	failed += n
	return failed, err
}

func (i *TaskServiceImpl) failWaitingTimeouts(ctx context.Context, defaultMaxWaitSec, batch int) (int, error) {
	if defaultMaxWaitSec <= 0 {
		defaultMaxWaitSec = defaultMaxWaitSeconds
	}
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_WAITING).
		Order("end_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		limit := defaultMaxWaitSec
		if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraMaxWaitSec]); raw != "" {
			if v, e := strconv.Atoi(raw); e == nil && v > 0 {
				limit = v
			}
		}
		var anchor *time.Time
		if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraFirstWaitingAt]); raw != "" {
			if ts, e := time.Parse(time.RFC3339Nano, raw); e == nil {
				anchor = &ts
			} else if ts, e := time.Parse(time.RFC3339, raw); e == nil {
				anchor = &ts
			}
		}
		if anchor == nil {
			anchor = t.EndAt
		}
		if anchor == nil {
			anchor = t.UpdateAt
		}
		if anchor == nil {
			anchor = t.StartAt
		}
		if anchor == nil {
			continue
		}
		if now.Sub(*anchor) < time.Duration(limit)*time.Second {
			continue
		}
		if t.OnWaitTimeoutAction() == task.OnWaitTimeoutWake {
			if err := i.ResumeWaitingTaskID(ctx, t.Id, "timeout"); err != nil {
				i.log.Warn().Str("task_id", t.Id).Err(err).Msg("wait timeout wake failed")
				continue
			}
			n++
			i.log.Warn().Str("task_id", t.Id).Int("max_wait_sec", limit).Msg("waiting task timed out → wake")
			continue
		}
		msg := fmt.Sprintf("等待超时（超过 %ds），已自动失败", limit)
		st := task.TaskStatus{
			Status:  task.STATUS_FAILED,
			Message: msg,
			EndAt:   &now,
		}
		if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
			DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
			TaskStatus:          st,
		}); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("fail waiting timeout failed")
			continue
		}
		n++
		i.log.Warn().Str("task_id", t.Id).Int("max_wait_sec", limit).Msg("waiting task timed out")
	}
	return n, nil
}

func (i *TaskServiceImpl) failAuditTimeouts(ctx context.Context, defaultAuditSec, batch int) (int, error) {
	// 0 = 平台默认不超时；仅任务级 audit_timeout_sec > 0 时生效
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_PENDING_AUDIT).
		Order("end_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	now := time.Now()
	n := 0
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		limit := defaultAuditSec
		if raw := strings.TrimSpace(t.StatusExtras[task.StatusExtraAuditTimeout]); raw != "" {
			if v, e := strconv.Atoi(raw); e == nil && v > 0 {
				limit = v
			}
		}
		if limit <= 0 {
			continue
		}
		anchor := t.EndAt
		if anchor == nil {
			anchor = t.UpdateAt
		}
		if anchor == nil {
			continue
		}
		if now.Sub(*anchor) < time.Duration(limit)*time.Second {
			continue
		}
		msg := fmt.Sprintf("人工审核超时（超过 %ds），已自动失败", limit)
		if t.PipelineTaskId != "" {
			_, err := pipeline.GetService().CancelPipeline(ctx, &pipeline.CancelPipelineRequest{
				PipelineTaskId: t.PipelineTaskId,
				Reason:         msg,
			})
			if err != nil {
				i.log.Warn().Str("task_id", t.Id).Err(err).Msg("audit timeout cancel pipeline failed")
				continue
			}
		} else {
			st := task.TaskStatus{Status: task.STATUS_FAILED, Message: msg, EndAt: &now}
			if err := i.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
				DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
				TaskStatus:          st,
			}); err != nil {
				continue
			}
		}
		n++
		i.log.Warn().Str("task_id", t.Id).Int("audit_timeout_sec", limit).Msg("audit task timed out")
	}
	return n, nil
}
