package impl

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// AuditTask 人工审核：approve 放行 / retry 重试 / reject 终止。
func (i *PipelineServiceImpl) AuditTask(ctx context.Context, in *pipeline.AuditTaskRequest) (*pipeline.PipelineTask, error) {
	if in == nil || strings.TrimSpace(in.PipelineTaskId) == "" || strings.TrimSpace(in.TaskId) == "" {
		return nil, exception.NewBadRequest("pipeline_task_id and task_id required")
	}
	action := pipeline.AUDIT_ACTION(strings.ToLower(strings.TrimSpace(string(in.Action))))
	p, err := i.loadPipelineWithTasks(ctx, in.PipelineTaskId, in.Namespace)
	if err != nil {
		return nil, err
	}
	// 人机 audit_roles 由 api 层 AuthorizePipelineAudit
	if p.IsComplete() {
		return nil, exception.NewBadRequest("pipeline already complete")
	}
	t := p.GetTaskById(in.TaskId)
	if t == nil {
		return nil, exception.NewNotFound("task %s not found", in.TaskId)
	}
	if t.Status != task.STATUS_PENDING_AUDIT {
		return nil, exception.NewBadRequest("task is not pending audit (status=%s)", t.Status)
	}

	by := strings.TrimSpace(in.ApprovedBy)
	reason := strings.TrimSpace(in.Reason)

	switch action {
	case pipeline.AUDIT_APPROVE:
		msg := "audit approved"
		if reason != "" {
			msg = reason
		}
		t.Skipf("%s", msg)
		t.InitEmbeddedFields()
		if by != "" {
			t.StatusExtras[task.StatusExtraAuditBy] = by
		}
		if err := i.SaveTask(ctx, t); err != nil {
			return nil, err
		}
		p.CurrentAuditTaskIds = removeTaskID(p.CurrentAuditTaskIds, t.Id)
		p.Message = ""
		if err := i.SavePipeline(ctx, p); err != nil {
			return nil, err
		}
		if err := i.orch.Advance(ctx, p); err != nil {
			return p, err
		}
	case pipeline.AUDIT_RETRY:
		t.ResetForRerun()
		t.HydrateTaskState(ctx)
		t.InjectStateIntoInput("manual")
		if err := i.SaveTask(ctx, t); err != nil {
			return nil, err
		}
		p.CurrentAuditTaskIds = removeTaskID(p.CurrentAuditTaskIds, t.Id)
		p.Message = ""
		_ = i.SavePipeline(ctx, p)
		if _, err := task.GetService().RunTask(ctx, t); err != nil {
			return nil, err
		}
	case pipeline.AUDIT_REJECT:
		msg := "audit rejected"
		if reason != "" {
			msg = reason
		}
		return i.CancelPipeline(ctx, &pipeline.CancelPipelineRequest{
			PipelineTaskId: p.Id,
			Namespace:      in.Namespace,
			Reason:         msg,
		})
	default:
		return nil, exception.NewBadRequest("action must be approve|retry|reject")
	}
	return i.loadPipelineWithTasks(ctx, p.Id, in.Namespace)
}

// ResumeWaitingTask 手动唤醒等待中步骤。
func (i *PipelineServiceImpl) ResumeWaitingTask(ctx context.Context, in *pipeline.ResumeWaitingTaskRequest) (*task.Task, error) {
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return nil, exception.NewBadRequest("task_id required")
	}
	t, err := task.GetService().DescribeTask(ctx, &task.DescribeTaskRequest{
		TaskId:    in.TaskId,
		Namespace: in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	if t.PipelineTaskId != "" {
		if _, err := i.loadPipelineWithTasks(ctx, t.PipelineTaskId, in.Namespace); err != nil {
			return nil, err
		}
		// 人机 run_roles 由 api 层 AuthorizePipelineOperate
	}
	if t.Status != task.STATUS_WAITING {
		return nil, exception.NewBadRequest("task is not waiting (status=%s)", t.Status)
	}
	if err := task.GetService().ResumeWaitingTaskID(ctx, t.Id, "manual"); err != nil {
		return nil, err
	}
	return task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(t.Id))
}

// CallbackResumeTask webhook / 外部系统凭 callback token（对齐 Step Functions Task Token）。
func (i *PipelineServiceImpl) CallbackResumeTask(ctx context.Context, in *pipeline.CallbackResumeTaskRequest) (*task.Task, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	tok := strings.TrimSpace(in.Token)
	if tok == "" {
		return nil, exception.NewBadRequest("token required")
	}
	t, err := task.GetService().DescribeTaskByCallbackToken(ctx, tok)
	if err != nil {
		return nil, err
	}
	if t.Status != task.STATUS_WAITING {
		return nil, exception.NewBadRequest("task is not waiting (status=%s)", t.Status)
	}

	action := strings.ToLower(strings.TrimSpace(in.Action))
	if action == "" {
		action = "resume"
	}

	switch action {
	case "heartbeat":
		return i.callbackHeartbeat(ctx, t, in)
	case "resume":
		return i.callbackResume(ctx, t, in)
	case "success":
		return i.callbackTerminal(ctx, t, in, task.STATUS_SUCCESS)
	case "failure":
		return i.callbackTerminal(ctx, t, in, task.STATUS_FAILED)
	default:
		return nil, exception.NewBadRequest("action must be resume|heartbeat|success|failure")
	}
}

func (i *PipelineServiceImpl) callbackMergeState(ctx context.Context, t *task.Task, state map[string]string) error {
	if len(state) == 0 {
		return nil
	}
	t.InitEmbeddedFields()
	t.MergeTaskStateFromOutput(state)
	t.SpillTaskStateIfNeeded(ctx)
	return i.SaveTask(ctx, t)
}

func (i *PipelineServiceImpl) callbackHeartbeat(ctx context.Context, t *task.Task, in *pipeline.CallbackResumeTaskRequest) (*task.Task, error) {
	if err := i.callbackMergeState(ctx, t, in.State); err != nil {
		return nil, err
	}
	fresh, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(t.Id))
	if err != nil {
		return nil, err
	}
	fresh.InitEmbeddedFields()
	sec := in.WakeAfterSec
	if sec <= 0 {
		if raw := strings.TrimSpace(fresh.StatusExtras[task.StatusExtraWakeAfterSec]); raw != "" {
			if n, e := strconv.Atoi(raw); e == nil && n > 0 {
				sec = n
			}
		}
	}
	if sec <= 0 {
		sec = task.DefaultPollIntervalSec
	}
	now := time.Now()
	wake := now.Add(time.Duration(sec) * time.Second)
	fresh.WakeAt = &wake
	fresh.StatusExtras[task.StatusExtraWakeAfterSec] = strconv.Itoa(sec)
	// 续期：刷新累计等待锚点，避免 heartbeat 期间被 max_wait 误杀；清除 escalation 以便再次告警
	fresh.StatusExtras[task.StatusExtraFirstWaitingAt] = now.Format(time.RFC3339Nano)
	delete(fresh.StatusExtras, task.StatusExtraEscalationAt)
	delete(fresh.StatusExtras, task.StatusExtraEscalationKind)
	delete(fresh.StatusExtras, task.StatusExtraEscalationMsg)
	fresh.Message = "callback heartbeat"
	fresh.UpdateAt = &now
	if msg := strings.TrimSpace(in.Message); msg != "" {
		fresh.Message = msg
	}
	if err := i.SaveTask(ctx, fresh); err != nil {
		return nil, err
	}
	_ = task.AppendTaskLog(ctx, fresh.Id, "[PROGRESS] heartbeat wake_at extended sec="+strconv.Itoa(sec)+"\n")
	return fresh, nil
}

func (i *PipelineServiceImpl) callbackResume(ctx context.Context, t *task.Task, in *pipeline.CallbackResumeTaskRequest) (*task.Task, error) {
	if err := i.callbackMergeState(ctx, t, in.State); err != nil {
		return nil, err
	}
	// 先消费 token，防重放双唤醒
	if err := invalidateCallbackToken(ctx, t.Id); err != nil {
		return nil, err
	}
	if err := task.GetService().ResumeWaitingTaskID(ctx, t.Id, "callback"); err != nil {
		return nil, err
	}
	return task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(t.Id))
}

func (i *PipelineServiceImpl) callbackTerminal(ctx context.Context, t *task.Task, in *pipeline.CallbackResumeTaskRequest, status task.STATUS) (*task.Task, error) {
	if err := i.callbackMergeState(ctx, t, in.State); err != nil {
		return nil, err
	}
	if err := invalidateCallbackToken(ctx, t.Id); err != nil {
		return nil, err
	}
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		if status == task.STATUS_SUCCESS {
			msg = "callback success"
		} else {
			msg = "callback failure"
		}
	}
	now := time.Now()
	st := task.TaskStatus{
		Status:  status,
		Message: msg,
		EndAt:   &now,
	}
	if len(in.State) > 0 {
		st.Output = in.State
	}
	if err := task.GetService().UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: task.DescribeTaskRequest{TaskId: t.Id},
		TaskStatus:          st,
	}); err != nil {
		return nil, err
	}
	return task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(t.Id))
}

func invalidateCallbackToken(ctx context.Context, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ? AND status = ?", taskID, task.STATUS_WAITING).
		Updates(map[string]any{
			"callback_token": "",
			"update_at":      now,
		})
	if res.Error != nil {
		return res.Error
	}
	// 同步清 extras（列已空，查找失败；extras 防泄漏）
	t, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		return nil
	}
	t.InitEmbeddedFields()
	delete(t.StatusExtras, task.StatusExtraCallbackToken)
	if t.Output != nil {
		delete(t.Output, task.OutputKeyCallbackToken)
	}
	t.CallbackToken = ""
	_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", taskID).
		Updates(&task.TaskUpdate{TaskStatus: &t.TaskStatus})
	return nil
}

func removeTaskID(ids []string, drop string) []string {
	filtered := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != drop {
			filtered = append(filtered, id)
		}
	}
	return filtered
}
