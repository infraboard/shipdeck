package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// WakeDeferredTasks 扫描「等待中」且 wake_at 到期的步骤，CAS 后重新 RunTask。
func (i *TaskServiceImpl) WakeDeferredTasks(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var tasks []*task.Task
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("status = ?", task.STATUS_WAITING).
		Where("wake_at IS NOT NULL AND wake_at <= ?", now).
		Order("wake_at ASC").
		Limit(batch).
		Find(&tasks).Error
	if err != nil {
		return 0, err
	}
	woken := 0
	for _, t := range tasks {
		if t == nil || t.Id == "" {
			continue
		}
		if err := i.ResumeWaitingTaskID(ctx, t.Id, "schedule"); err != nil {
			i.log.Warn().Str("task_id", t.Id).Err(err).Msg("wake deferred failed")
			continue
		}
		woken++
		i.log.Info().Str("task_id", t.Id).Msg("deferred task woken")
	}
	return woken, nil
}

// DescribeTaskByCallbackToken 按 callback token 查找任务（用于 webhook 唤醒）。
func (i *TaskServiceImpl) DescribeTaskByCallbackToken(ctx context.Context, token string) (*task.Task, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, exception.NewBadRequest("callback token required")
	}
	ins := &task.Task{}
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("callback_token = ? AND status = ?", token, task.STATUS_WAITING).
		First(ins).Error
	if err != nil {
		return nil, exception.NewNotFound("waiting task not found for callback token")
	}
	return ins, nil
}

// ResumeWaitingTaskID CAS waiting→pending 后注入 state 并 RunTask。
func (i *TaskServiceImpl) ResumeWaitingTaskID(ctx context.Context, taskID, reason string) error {
	now := time.Now()
	if strings.TrimSpace(reason) == "" {
		reason = "manual"
	}
	msg := "wake: " + reason + " resume"
	res := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ? AND status = ?", taskID, task.STATUS_WAITING).
		Updates(map[string]any{
			"status":    task.STATUS_PENDDING,
			"wake_at":   nil,
			"message":   msg,
			"update_at": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewConflict("task already woken")
	}
	fresh, err := i.DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		return err
	}
	fresh.ResetForRerun()
	fresh.HydrateTaskState(ctx)
	fresh.InjectStateIntoInput(reason)
	fresh.RotateProgressLogsIfNeeded(ctx, reason)
	if fresh.PipelineTaskId != "" {
		if err := i.injectPipelineOutputParams(ctx, fresh); err != nil {
			i.log.Warn().Str("task_id", fresh.Id).Err(err).Msg("wake inject pipeline output failed")
		}
	}
	if _, err := i.RunTask(ctx, fresh); err != nil {
		_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", fresh.Id).
			Updates(map[string]any{
				"status":  task.STATUS_WAITING,
				"wake_at": now.Add(time.Minute),
				"message": "wake RunTask failed: " + err.Error(),
			})
		return err
	}
	return nil
}
