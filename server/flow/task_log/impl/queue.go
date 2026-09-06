package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/task_log/watch"

	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// startLogConsumer 启动日志事件消费者（从消息总线消费日志事件）
func (i *TaskLogServiceImpl) startLogConsumer(ctx context.Context) {
	i.log.Info().
		Str("topic", i.LogTopic).
		Dur("batch_interval", i.logBatchInterval).
		Int("batch_size", i.LogBatchSize).
		Msg("日志事件消费者已启动")

	// 订阅日志Topic
	busService := bus.GetService()

	// 创建定时刷新任务的完成信号
	flushDone := make(chan struct{})

	// 启动定时刷新任务
	go func() {
		defer close(flushDone)
		i.startLogFlushTimer(ctx)
	}()

	// 消费日志事件
	err := busService.TopicSubscribe(ctx, i.LogTopic, func(e *bus.Event) {
		// 解析日志事件
		event := &TaskLogEvent{}
		err := json.Unmarshal(e.Data, event)
		if err != nil {
			i.log.Error().Err(err).Msg("解析日志事件失败")
			return
		}

		// 将事件加入缓冲区
		watch.GetHub().Publish(watch.Event{
			TaskID: event.TaskId,
			Log:    event.Log,
			Done:   event.Done,
		})
		i.bufferedLog(event)
	})

	if err != nil {
		i.log.Error().Err(err).Msg("订阅日志Topic失败")
		return
	}

	// 等待定时刷新任务完成
	<-flushDone
	i.log.Info().Msg("日志事件消费者已停止")
}

// bufferedLog 将日志事件加入缓冲区；Done 事件立即冲刷该任务缓冲并打标。
func (i *TaskLogServiceImpl) bufferedLog(event *TaskLogEvent) {
	if event == nil {
		return
	}
	if event.Done {
		i.handleLogUploadDoneEvent(event.TaskId)
		return
	}

	i.logBufferMu.Lock()

	// 缓冲区过载保护：如果缓冲区超过批量大小的3倍，触发立即处理
	bufferSize := len(i.logBuffer)
	if bufferSize >= i.LogBatchSize*3 {
		i.log.Warn().
			Int("buffer_size", bufferSize).
			Int("batch_size", i.LogBatchSize).
			Msg("日志缓冲区过载，触发紧急处理")

		events := make([]*TaskLogEvent, len(i.logBuffer))
		copy(events, i.logBuffer)
		i.logBuffer = make([]*TaskLogEvent, 0, i.LogBatchSize)
		i.logBufferMu.Unlock()
		i.flushLogBuffer(context.Background(), events)

		i.logBufferMu.Lock()
	}

	i.logBuffer = append(i.logBuffer, event)

	if len(i.logBuffer) >= i.LogBatchSize {
		i.log.Debug().
			Int("buffer_size", len(i.logBuffer)).
			Msg("日志缓冲区达到批量大小，触发处理")

		events := make([]*TaskLogEvent, len(i.logBuffer))
		copy(events, i.logBuffer)
		i.logBuffer = make([]*TaskLogEvent, 0, i.LogBatchSize)
		i.logBufferMu.Unlock()
		i.flushLogBuffer(context.Background(), events)
		return
	}

	i.log.Debug().
		Str("task_id", event.TaskId).
		Int("buffer_size", len(i.logBuffer)).
		Msg("日志事件已加入缓冲区")
	i.logBufferMu.Unlock()
}

// handleLogUploadDoneEvent 先落库该任务仍在缓冲中的日志，再写 log_upload_done_at。
func (i *TaskLogServiceImpl) handleLogUploadDoneEvent(taskId string) {
	if taskId == "" {
		return
	}
	i.logBufferMu.Lock()
	toFlush := make([]*TaskLogEvent, 0)
	remain := make([]*TaskLogEvent, 0, len(i.logBuffer))
	for _, e := range i.logBuffer {
		if e == nil {
			continue
		}
		if e.TaskId == taskId && e.Log != nil && !e.Done {
			toFlush = append(toFlush, e)
			continue
		}
		remain = append(remain, e)
	}
	i.logBuffer = remain
	i.logBufferMu.Unlock()

	i.flushLogBuffer(context.Background(), toFlush)
	if err := task.GetService().MarkLogUploadDone(context.Background(), taskId); err != nil {
		i.log.Error().Str("task_id", taskId).Err(err).Msg("标记日志上传结束失败")
		return
	}
	i.log.Info().
		Str("task_id", taskId).
		Int("flushed", len(toFlush)).
		Msg("日志上传结束：缓冲已刷尽并打标")
}

// startLogFlushTimer 启动定时刷新日志缓冲区的任务
func (i *TaskLogServiceImpl) startLogFlushTimer(ctx context.Context) {
	ticker := time.NewTicker(i.logBatchInterval)
	defer ticker.Stop()

	i.log.Info().
		Dur("flush_interval", i.logBatchInterval).
		Msg("日志缓冲区定时刷新任务已启动")

	for {
		select {
		case <-ctx.Done():
			i.log.Info().Msg("日志缓冲区定时刷新任务已停止")
			return
		case <-ticker.C:
			i.flushLogBufferTimer(ctx)
		}
	}
}

// flushLogBufferTimer 定时刷新日志缓冲区
func (i *TaskLogServiceImpl) flushLogBufferTimer(ctx context.Context) {
	i.logBufferMu.Lock()

	if len(i.logBuffer) == 0 {
		i.logBufferMu.Unlock()
		return
	}

	// 复制缓冲区数据并清空
	events := make([]*TaskLogEvent, len(i.logBuffer))
	copy(events, i.logBuffer)
	i.logBuffer = make([]*TaskLogEvent, 0, i.LogBatchSize)
	i.logBufferMu.Unlock()

	// 在锁外进行数据库操作
	i.flushLogBuffer(ctx, events)
}

// flushLogBuffer 批量处理日志事件，写入数据库
func (i *TaskLogServiceImpl) flushLogBuffer(ctx context.Context, events []*TaskLogEvent) {
	if len(events) == 0 {
		return
	}

	batchSize := len(events)

	// 创建超时context（根据批量大小动态调整超时时间）
	timeout := 15 * time.Second
	if batchSize > 200 {
		timeout = 30 * time.Second // 中等批量给适中时间
	}
	flushCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	db := datasource.DBFromCtx(flushCtx)

	// 使用事务处理批量插入，提升效率并简化代码逻辑
	err := db.Transaction(func(tx *gorm.DB) error {
		successCount := 0
		failureCount := 0

		// 在事务内逐个执行 Create 操作
		for _, event := range events {
			if event == nil || event.Log == nil || event.Done {
				continue
			}
			if err := tx.Create(event.Log).Error; err != nil {
				failureCount++
				i.log.Warn().Err(err).Str("task_id", event.TaskId).Msg("保存任务日志失败")
			} else {
				successCount++
			}
		}

		i.log.Info().
			Int("batch_size", batchSize).
			Int("success", successCount).
			Int("failure", failureCount).
			Msg("日志事件批量处理完成")

		return nil
	})

	if err != nil {
		i.log.Error().Err(err).Int("batch_size", batchSize).Msg("日志事件批量处理事务失败")
	}
}

// GetLogBufferSize 获取当前日志缓冲区大小（用于监控）
func (i *TaskLogServiceImpl) GetLogBufferSize() int {
	i.logBufferMu.Lock()
	defer i.logBufferMu.Unlock()
	return len(i.logBuffer)
}

// GetLogConsumerStats 获取日志消费者统计信息
func (i *TaskLogServiceImpl) GetLogConsumerStats() map[string]interface{} {
	return map[string]interface{}{
		"buffer_size":     i.GetLogBufferSize(),
		"batch_size":      i.LogBatchSize,
		"batch_interval":  i.logBatchInterval.String(),
		"topic":           i.LogTopic,
		"consumer_active": i.logCtx != nil && i.logCtx.Err() == nil,
	}
}
