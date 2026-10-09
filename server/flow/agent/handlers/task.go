package handlers

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/server/flow/task"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

// 同一 task 的日志 / eof 投递串行，避免并发 Publish 打乱先后。
var taskLogPublishGates sync.Map // taskId -> *sync.Mutex

func init() {
	ioc.Controller().Registry(&TaskHandler{})
}

type TaskHandler struct {
	log *zerolog.Logger

	ioc.ObjectImpl
}

func (h *TaskHandler) Init() error {
	// 注册消息处理器
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_TASK_RESULT, h)
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_AGENT_METRIC, h)
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_TASK_CONFIRM, h)
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_TASK_LOG, h)
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_TASK_LOG_EOF, h)

	// 设置日志
	h.log = log.Sub(h.Name())
	return nil
}

func (h *TaskHandler) Name() string {
	return "task_messag_handler"
}

// handleTaskResult 处理任务结果
func (h *TaskHandler) HandleMessage(ctx context.Context, req *protocol.Message) error {
	switch req.GetMessageType() {
	case protocol.MSG_TYPE_TASK_RESULT:
		result := &script.ExecutionResult{}
		if err := req.GetJSONBody(result); err != nil {
			h.log.Error().Str("task_id", result.GetTaskId()).Err(err).Msg("解析任务结果消息失败")
			return err
		}
		h.handleTaskResult(ctx, result)
	case protocol.MSG_TYPE_AGENT_METRIC:
		metric := &agent_metric.Metric{}
		if err := req.GetJSONBody(metric); err != nil {
			h.log.Error().Err(err).Msg("解析指标消息失败")
			return err
		}
		h.handleAgentMetric(ctx, metric)
	case protocol.MSG_TYPE_TASK_CONFIRM:
		confirm := &agent.TaskConfirmMessage{}
		if err := req.GetJSONBody(confirm); err != nil {
			h.log.Error().Str("task_id", confirm.TaskId).Err(err).Msg("解析任务调度确认消息失败")
			return err
		}
		h.confirmSchedule(ctx, confirm)
	case protocol.MSG_TYPE_TASK_LOG:
		log := &tasklog.TaskLog{}
		if err := req.GetJSONBody(log); err != nil {
			h.log.Error().Str("task_id", log.TaskId).Err(err).Msg("解析任务日志消息失败")
			return err
		}
		h.handleTaskLog(ctx, log)
	case protocol.MSG_TYPE_TASK_LOG_EOF:
		done := &agent.TaskLogUploadDoneMessage{}
		if err := req.GetJSONBody(done); err != nil {
			h.log.Error().Err(err).Msg("解析任务日志上传结束消息失败")
			return err
		}
		if done.TaskId == "" {
			headers := map[string]string{}
			if err := req.GetHeaders(&headers); err == nil {
				done.TaskId = headers["task_id"]
			}
		}
		h.handleTaskLogEOF(ctx, done)
	default:
		return fmt.Errorf("unknown message type: %s", req.GetMessageType())
	}
	// Agent 上报类消息无需回包，避免 Server 将原消息 echo 回 Agent
	return nil
}

func withTaskLogPublishGate(taskId string, fn func()) {
	v, _ := taskLogPublishGates.LoadOrStore(taskId, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	fn()
}

// 直接保存（异步入总线；与 eof 共用 per-task 闸门保证顺序）
func (h *TaskHandler) handleTaskLog(ctx context.Context, log *tasklog.TaskLog) {
	if log == nil || log.TaskId == "" {
		return
	}
	h.log.Debug().Str("task_id", log.TaskId).Str("content", log.Content).Msg("收到任务日志")
	withTaskLogPublishGate(log.TaskId, func() {
		if err := tasklog.GetService().SaveTaskLog(ctx, log); err != nil {
			h.log.Error().Str("task_id", log.TaskId).Err(err).Msg("保存任务日志失败")
			return
		}
		h.log.Debug().Str("task_id", log.TaskId).Msg("任务日志已投递到消息总线")
	})
}

func (h *TaskHandler) handleTaskLogEOF(ctx context.Context, done *agent.TaskLogUploadDoneMessage) {
	if done == nil || done.TaskId == "" {
		h.log.Error().Msg("日志上传结束消息缺少 task_id")
		return
	}
	h.log.Info().Str("task_id", done.TaskId).Msg("收到任务日志上传结束指令")
	// 不直接打标：走同一日志管道，先刷缓冲再写 log_upload_done_at
	withTaskLogPublishGate(done.TaskId, func() {
		if err := tasklog.GetService().NotifyLogUploadDone(ctx, done.TaskId); err != nil {
			h.log.Error().Str("task_id", done.TaskId).Err(err).Msg("投递日志上传结束事件失败")
		}
	})
}

func (h *TaskHandler) handleTaskResult(ctx context.Context, result *script.ExecutionResult) {
	taskID := result.GetTaskId()
	h.log.Info().Str("task_id", taskID).Int("exit_code", result.ExitCode).Msg("开始处理任务结果")

	if taskID == "" {
		h.log.Error().Msg("任务结果缺少 task_id，无法更新状态")
		return
	}

	// ExecutionResult -> TaskStatus
	taskStatus := convertExecutionResultToTaskStatus(result)

	updateReq := &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: *task.NewDescribeTaskRequest(taskID),
		TaskStatus:          *taskStatus,
	}

	h.log.Debug().
		Str("task_id", taskID).
		Str("status", string(taskStatus.Status)).
		Str("message", taskStatus.Message).
		Msg("准备更新任务状态")

	err := h.updateTaskStatusWithRetry(ctx, taskID, updateReq)
	if err != nil {
		if ctx.Err() != nil {
			h.log.Warn().Str("task_id", taskID).Err(ctx.Err()).Msg("Agent连接已关闭，停止处理任务结果")
			return
		}
		h.log.Error().
			Str("task_id", taskID).
			Str("status", string(taskStatus.Status)).
			Str("message", taskStatus.Message).
			Err(err).
			Msg("更新任务状态失败（已重试）")
		return
	}

	endAt := ""
	if taskStatus.EndAt != nil {
		endAt = taskStatus.EndAt.String()
	}
	h.log.Info().
		Str("task_id", taskID).
		Str("status", string(taskStatus.Status)).
		Str("message", taskStatus.Message).
		Str("end_at", endAt).
		Int("output_params_count", len(taskStatus.Output)).
		Msg("任务结果已成功更新")
}

// 结果回写重试：Agent 批量回传结果时，平台侧 MySQL 连接可能瞬时断开
//（真实事故 A37 ✓：`unexpected EOF` / `driver: bad connection` ✗）⇒ 若直接丢弃该帧，
// 任务永远停在"运行中"且 `start_at` 为空（结果帧才写 start_at ✓）✗ ⇒ 网关上游查询返回空 ✗。
// 重试是幂等的 ✓：`UpdateTaskStatus` 对已终态任务走 `CodeAgentStaleResult` 早返回 ✓。
const (
	taskResultWriteAttempts    = 3
	taskResultWriteBaseBackoff = 200 * time.Millisecond
)

// updateTaskStatusWithRetry 有界重试结果回写（退避风格与 secret webhook 重试一致 ✓）。
func (h *TaskHandler) updateTaskStatusWithRetry(ctx context.Context, taskID string, req *task.UpdateTaskStatusRequest) error {
	return retryWriteback(ctx, taskResultWriteAttempts, taskResultWriteBaseBackoff,
		func() error { return task.GetService().UpdateTaskStatus(ctx, req) },
		func(attempt int, backoff time.Duration, err error) {
			h.log.Warn().
				Str("task_id", taskID).
				Int("attempt", attempt).
				Dur("backoff", backoff).
				Err(err).
				Msg("任务结果回写失败，准备重试")
		})
}

// retryWriteback 有界重试（纯函数 ✓ 可单测 ✓）：attempts 次尝试，第 n>1 次前退避 base<<(n-2)；
// ctx 结束立即放弃 ✓；全部失败返回最后一次错误 ✓。
func retryWriteback(ctx context.Context, attempts int, base time.Duration, write func() error, onRetry func(attempt int, backoff time.Duration, err error)) error {
	if attempts <= 0 {
		attempts = 1
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if attempt > 1 {
			backoff := base << (attempt - 2)
			if onRetry != nil {
				onRetry(attempt, backoff, lastErr)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
		if err := write(); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return lastErr
}

// convertExecutionResultToTaskStatus 将 Agent 执行结果转换为任务状态
func convertExecutionResultToTaskStatus(result *script.ExecutionResult) *task.TaskStatus {
	now := time.Now()
	endAt := now
	if result.EndTime != nil {
		endAt = *result.EndTime
	}

	status := &task.TaskStatus{
		Status:       mapExecutionResultStatus(result),
		Message:      executionResultMessage(result),
		Detail:       result.ToJson(),
		StartAt:      &result.StartTime,
		EndAt:        &endAt,
		UpdateAt:     &now,
		Output:       result.OutputParams,
		ExitCode:     result.ExitCode,
		StatusExtras: make(map[string]string),
	}

	if status.Output == nil {
		status.Output = make(map[string]string)
	}
	if result.Command != "" {
		status.StatusExtras["executed_command"] = result.Command
	}
	if result.Duration > 0 {
		status.StatusExtras["duration"] = result.Duration.String()
	}
	if result.Deferred {
		status.StatusExtras["completion"] = "deferred"
	}
	if result.Retry {
		status.StatusExtras["completion"] = "retry"
	}
	if result.ManualGate {
		status.StatusExtras["completion"] = "manual_gate"
	}

	return status
}

func mapExecutionResultStatus(result *script.ExecutionResult) task.STATUS {
	if result == nil {
		return task.STATUS_FAILED
	}
	if result.Canceled {
		return task.STATUS_CANCELED
	}
	if result.Skipped {
		return task.STATUS_SKIP
	}
	if result.Deferred {
		return task.STATUS_WAITING
	}
	if result.ManualGate {
		return task.STATUS_PENDING_AUDIT
	}
	if result.Retry {
		// 先标失败，UpdateTaskStatus 侧按 retry 立即重调度
		return task.STATUS_FAILED
	}
	if result.Success {
		return task.STATUS_SUCCESS
	}
	return task.STATUS_FAILED
}

func executionResultMessage(result *script.ExecutionResult) string {
	if result.Error != "" {
		return result.Error
	}
	return result.Message
}

// handleAgentMetric 处理 Agent 指标上报
func (h *TaskHandler) handleAgentMetric(ctx context.Context, metricMsg *agent_metric.Metric) {
	h.log.Debug().
		Str("agent_id", metricMsg.AgentId).
		Float64("cpu_percent", metricMsg.CPUUsagePercent).
		Int64("mem_used_mb", metricMsg.MemoryUsedMB).
		Msg("收到 Agent 指标上报")

	if err := agent_metric.GetService().Save(ctx, metricMsg); err != nil {
		h.log.Error().Str("agent_id", metricMsg.AgentId).Err(err).Msg("保存 Agent 指标失败")
		return
	}

	h.log.Info().Str("agent_id", metricMsg.AgentId).Msg("Agent 指标已保存")
}

// confirmSchedule 确认Agent已接收任务分配
// 当收到 Agent 的调度确认消息时调用，标记调度已被确认
func (h *TaskHandler) confirmSchedule(ctx context.Context, req *agent.TaskConfirmMessage) {
	h.log.Info().Str("task_id", req.TaskId).Msg("收到Agent调度确认，准备更新状态")

	currentTask, err := describeTaskForConfirm(ctx, req.TaskId)
	if err != nil {
		h.log.Error().Str("task_id", req.TaskId).Err(err).Msg("查询任务以确认调度时失败")
		return
	}
	h.log.Debug().
		Str("task_id", req.TaskId).
		Bool("scheduled", currentTask.IsScheduled()).
		Bool("scheduled_confirmed", currentTask.IsScheduleConfirmed()).
		Str("scheduled_agent", currentTask.GetScheduledAgentId()).
		Str("status", string(currentTask.Status)).
		Msg("调度确认前任务状态快照")

	if !currentTask.IsScheduled() {
		h.log.Warn().
			Str("task_id", req.TaskId).
			Msg("任务未被标记为已调度，仍写入 Confirm 足迹")
	}

	updateAgentId := currentTask.GetScheduledAgentId()
	if req.AgentId != "" {
		updateAgentId = req.AgentId
	}
	err = task.GetService().ConfirmSchedule(ctx, req.TaskId, updateAgentId)
	if err != nil {
		h.log.Error().
			Str("task_id", req.TaskId).
			Str("agent_id", updateAgentId).
			Err(err).
			Msg("保存调度确认状态失败（关键操作）")
		// 记录为关键错误，需要告警
		return
	}

	h.log.Info().
		Str("task_id", req.TaskId).
		Str("agent_id", updateAgentId).
		Msg("✓ Agent调度确认已成功保存到数据库")
}

func describeTaskForConfirm(ctx context.Context, taskID string) (*task.Task, error) {
	var last error
	for i := 0; i < 15; i++ {
		ins, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
		if err == nil {
			return ins, nil
		}
		last = err
		if !exception.IsNotFoundError(err) {
			return nil, err
		}
		time.Sleep(40 * time.Millisecond)
	}
	return nil, last
}
