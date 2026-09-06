package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
)

const LogModeRotateProgress = "rotate_progress"

// AttachTaskLog 将 Task 的 LogInfo/LogError 等输出接入 task_log 持久化与 SSE。
func (t *Task) AttachTaskLog(ctx context.Context) *Task {
	if t == nil {
		return t
	}
	taskID := t.Id
	t.SetLogCallback(func(content string) {
		_ = AppendTaskLog(ctx, taskID, content)
	})
	return t
}

// AppendTaskLog 写入一条调度/系统日志到运行日志流（IOC 未就绪时静默跳过，便于单测）。
func AppendTaskLog(ctx context.Context, taskID, content string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" || content == "" {
		return nil
	}
	svc := taskLogServiceOrNil()
	if svc == nil {
		return nil
	}
	return svc.SaveTaskLog(ctx, &tasklog.TaskLog{
		TaskId:  taskID,
		Content: content,
		Time:    time.Now(),
	})
}

// ClearTaskLogs 清空任务运行日志（IOC 未就绪时静默跳过）。
func ClearTaskLogs(ctx context.Context, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	svc := taskLogServiceOrNil()
	if svc == nil {
		return nil
	}
	return svc.ClearTaskLogs(ctx, taskID)
}

// WantsRotateProgress 是否启用轮询日志覆盖。
func (t *Task) WantsRotateProgress() bool {
	if t == nil {
		return false
	}
	t.InitEmbeddedFields()
	mode := strings.TrimSpace(t.StatusExtras[StatusExtraLogMode])
	if mode == "" && t.TaskState != nil {
		mode = strings.TrimSpace(t.TaskState[OutputKeyLogMode])
	}
	return strings.EqualFold(mode, LogModeRotateProgress)
}

// RotateProgressLogsIfNeeded Resume/Wake 前：清空上轮日志并写进度摘要行。
func (t *Task) RotateProgressLogsIfNeeded(ctx context.Context, reason string) {
	if t == nil || !t.WantsRotateProgress() {
		return
	}
	_ = ClearTaskLogs(ctx, t.Id)
	progress := strings.TrimSpace(t.StatusExtras[StatusExtraProgress])
	if progress == "" && t.TaskState != nil {
		progress = strings.TrimSpace(t.TaskState[OutputKeyProgress])
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[PROGRESS] %s - attempt=%d wake=%s", ts, t.Attempt(), reason)
	if progress != "" {
		line += " progress=" + progress
	}
	line += "\n"
	_ = AppendTaskLog(ctx, t.Id, line)
}

// AppendDeferredProgressLog deferred 落库后写一行进度（不覆盖历史；覆盖在下次 wake 时做）。
func (t *Task) AppendDeferredProgressLog(ctx context.Context) {
	if t == nil {
		return
	}
	progress := strings.TrimSpace(t.StatusExtras[StatusExtraProgress])
	if progress == "" {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	_ = AppendTaskLog(ctx, t.Id, fmt.Sprintf("[PROGRESS] %s - deferred progress=%s attempt=%d\n", ts, progress, t.Attempt()))
}

func taskLogServiceOrNil() tasklog.Service {
	defer func() { _ = recover() }()
	return tasklog.GetService()
}
