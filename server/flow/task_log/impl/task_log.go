package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

// QueryTaskLog implements log.Service.
func (i *TaskLogServiceImpl) QueryTaskLog(ctx context.Context, in *tasklog.QueryTaskLogRequest) (*types.Set[*tasklog.TaskLog], error) {
	// 校验必填参数
	if in.TaskId == "" {
		return nil, exception.NewBadRequest("task_id is required")
	}

	i.log.Debug().Str("task_id", in.TaskId).Msg("开始查询任务日志")

	set := types.New[*tasklog.TaskLog]()
	// 按时间升序和序列号升序排序，保证日志顺序正确
	query := datasource.DBFromCtx(ctx).Model(&tasklog.TaskLog{}).Where("task_id = ?", in.TaskId).Order("time ASC, sequence ASC")
	if in.StartAt != nil {
		query = query.Where("time >= ?", in.StartAt)
	}
	if in.StartSequence > 0 {
		// 当指定了起始序号时，需要配合时间一起使用
		// 逻辑：time > start_at OR (time = start_at AND sequence > start_sequence)
		if in.StartAt != nil {
			query = query.Where("(time > ? OR (time = ? AND sequence > ?))", in.StartAt, in.StartAt, in.StartSequence)
		} else {
			// 如果没有指定时间，只按序号过滤可能不准确，因为序号是按任务维度的
			query = query.Where("sequence > ?", in.StartSequence)
		}
	}

	// 查询总算
	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	// 查询具体的数据
	err = query.
		Limit(int(in.PageSize)).
		Offset(int(in.ComputeOffset())).
		Find(&set.Items).
		Error
	if err != nil {
		i.log.Error().Str("task_id", in.TaskId).Err(err).Msg("查询任务日志失败")
		return nil, err
	}

	i.log.Debug().Str("task_id", in.TaskId).Int("count", len(set.Items)).Msg("成功查询任务日志")
	return set, nil
}

// ClearTaskLogs 删除指定任务的全部落库日志（不经 bus，同步删）。
func (i *TaskLogServiceImpl) ClearTaskLogs(ctx context.Context, taskId string) error {
	taskId = strings.TrimSpace(taskId)
	if taskId == "" {
		return exception.NewBadRequest("task_id is required")
	}
	// 同步丢掉缓冲里该任务未 flush 的事件，避免删后又被刷回
	i.logBufferMu.Lock()
	kept := make([]*TaskLogEvent, 0, len(i.logBuffer))
	for _, ev := range i.logBuffer {
		if ev == nil || ev.TaskId == taskId {
			continue
		}
		kept = append(kept, ev)
	}
	i.logBuffer = kept
	i.logBufferMu.Unlock()

	res := datasource.DBFromCtx(ctx).Where("task_id = ?", taskId).Delete(&tasklog.TaskLog{})
	if res.Error != nil {
		i.log.Error().Str("task_id", taskId).Err(res.Error).Msg("清空任务日志失败")
		return res.Error
	}
	i.log.Info().Str("task_id", taskId).Int64("deleted", res.RowsAffected).Msg("已清空任务日志(rotate_progress)")
	return nil
}

// SaveTaskLog implements log.Service.
func (i *TaskLogServiceImpl) SaveTaskLog(ctx context.Context, in *tasklog.TaskLog) error {
	if in == nil {
		i.log.Error().Msg("尝试保存空的任务日志")
		return fmt.Errorf("log.TaskLog is nil")
	}

	i.log.Debug().Str("task_id", in.TaskId).Int("content_length", len(in.Content)).Msg("开始异步保存任务日志")

	// 构造日志事件
	event := &TaskLogEvent{
		Log:    in,
		TaskId: in.TaskId,
	}

	// 发布到消息总线（异步处理）
	eventData, err := json.Marshal(event)
	if err != nil {
		i.log.Error().Err(err).Str("task_id", in.TaskId).Msg("序列化日志事件失败")
		return err
	}

	err = bus.GetService().Publish(ctx, &bus.Event{
		Subject: i.LogTopic,
		Data:    eventData,
	})
	if err != nil {
		i.log.Error().Err(err).Str("task_id", in.TaskId).Msg("发布日志事件失败")
		return err
	}

	i.log.Debug().Str("task_id", in.TaskId).Msg("成功发布任务日志到消息总线")
	return nil
}

// NotifyLogUploadDone 将结束事件送入与 SaveTaskLog 同一 Topic，保证「先日志后打标」。
func (i *TaskLogServiceImpl) NotifyLogUploadDone(ctx context.Context, taskId string) error {
	taskId = strings.TrimSpace(taskId)
	if taskId == "" {
		return exception.NewBadRequest("task_id is required")
	}
	event := &TaskLogEvent{TaskId: taskId, Done: true}
	eventData, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := bus.GetService().Publish(ctx, &bus.Event{
		Subject: i.LogTopic,
		Data:    eventData,
	}); err != nil {
		i.log.Error().Err(err).Str("task_id", taskId).Msg("发布日志上传结束事件失败")
		return err
	}
	i.log.Info().Str("task_id", taskId).Msg("已投递日志上传结束事件")
	return nil
}
