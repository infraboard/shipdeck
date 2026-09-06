package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"encoding/json"
	"fmt"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// publishMetricEvent 发布指标事件到消息总线
func (i *ServiceImpl) publishMetricEvent(ctx context.Context, metric *agent_metric.Metric) error {
	// 序列化指标数据
	data, err := json.Marshal(metric)
	if err != nil {
		i.log.Error().Err(err).Str("agent_id", metric.AgentId).Msg("序列化指标数据失败")
		return err
	}

	// 发布到消息总线
	err = bus.GetService().Publish(ctx, &bus.Event{
		Subject: i.MetricTopic,
		Data:    data,
	})
	if err != nil {
		i.log.Error().Err(err).Str("agent_id", metric.AgentId).Str("topic", i.MetricTopic).Msg("发布指标事件失败")
		return err
	}

	i.log.Debug().Str("agent_id", metric.AgentId).Str("topic", i.MetricTopic).Msg("指标事件发布成功")
	return nil
}

// startMetricConsumer 启动指标事件消费者
func (i *ServiceImpl) startMetricConsumer(ctx context.Context) {
	i.log.Info().Str("topic", i.MetricTopic).Msg("启动指标事件消费者")

	// 创建定时刷新任务的完成信号
	flushDone := make(chan struct{})

	// 启动定时刷新任务
	go func() {
		defer close(flushDone)
		i.startMetricFlushTimer(ctx)
	}()

	// 消费指标事件
	err := bus.GetService().TopicSubscribe(ctx, i.MetricTopic, func(e *bus.Event) {
		// 解析指标事件
		var metric agent_metric.Metric
		err := json.Unmarshal(e.Data, &metric)
		if err != nil {
			i.log.Error().Err(err).Msg("解析指标事件失败")
			return
		}

		// 将事件加入缓冲区
		i.bufferMetricEvent(&metric)
	})

	if err != nil {
		i.log.Error().Err(err).Msg("订阅指标Topic失败")
		return
	}

	// 等待定时刷新任务完成
	<-flushDone
	i.log.Info().Msg("指标事件消费者已停止")
}

// bufferMetricEvent 缓冲指标事件
func (i *ServiceImpl) bufferMetricEvent(metric *agent_metric.Metric) {
	i.metricBufferMu.Lock()
	defer i.metricBufferMu.Unlock()

	// 添加到缓冲区
	i.metricBuffer = append(i.metricBuffer, metric)

	// 检查是否达到批量大小阈值
	if len(i.metricBuffer) >= i.MetricBatchSize {
		go i.flushMetricBuffer()
	}
}

// flushMetricBufferTimer 定时刷新指标缓冲区
func (i *ServiceImpl) flushMetricBufferTimer() {
	i.metricBufferMu.Lock()
	size := len(i.metricBuffer)
	i.metricBufferMu.Unlock()

	if size > 0 {
		i.log.Debug().Int("buffer_size", size).Msg("定时触发指标缓冲区刷新")
		go i.flushMetricBuffer()
	}
}

// startMetricFlushTimer 启动指标缓冲区定时刷新任务
func (i *ServiceImpl) startMetricFlushTimer(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(i.MetricBatchIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			i.log.Debug().Msg("指标定时刷新任务收到停止信号")
			return
		case <-ticker.C:
			i.flushMetricBufferTimer()
		}
	}
}

// flushMetricBuffer 批量刷新指标缓冲区到数据库
func (i *ServiceImpl) flushMetricBuffer() {
	i.metricBufferMu.Lock()
	if len(i.metricBuffer) == 0 {
		i.metricBufferMu.Unlock()
		return
	}

	// 提取所有缓冲事件（原子操作）
	metrics := make([]*agent_metric.Metric, len(i.metricBuffer))
	copy(metrics, i.metricBuffer)
	i.metricBuffer = i.metricBuffer[:0] // 清空缓冲区
	i.metricBufferMu.Unlock()

	// 批量处理指标
	i.processMetricBatch(metrics)
}

// processMetricBatch 批量处理指标数据
func (i *ServiceImpl) processMetricBatch(metrics []*agent_metric.Metric) {
	if len(metrics) == 0 {
		return
	}

	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		i.log.Info().
			Int("batch_size", len(metrics)).
			Dur("duration", duration).
			Msg("批量处理指标完成")
	}()

	// 小批量处理（避免单个事务过大）
	batchSize := 100
	for len(metrics) > 0 {
		size := batchSize
		if len(metrics) < batchSize {
			size = len(metrics)
		}

		batch := metrics[:size]
		metrics = metrics[size:]

		if err := i.saveMetricBatch(batch); err != nil {
			i.log.Error().Err(err).Int("batch_size", len(batch)).Msg("批量保存指标失败")
			// 继续处理下一批，不中断整个流程
		}
	}
}

// saveMetricBatch 批量保存指标到数据库
func (i *ServiceImpl) saveMetricBatch(metrics []*agent_metric.Metric) error {
	if len(metrics) == 0 {
		return nil
	}

	return datasource.DB().Transaction(func(tx *gorm.DB) error {
		// 批量插入
		result := tx.CreateInBatches(metrics, len(metrics))
		if result.Error != nil {
			return fmt.Errorf("批量插入指标失败: %w", result.Error)
		}

		i.log.Debug().
			Int("inserted_count", int(result.RowsAffected)).
			Msg("批量插入指标成功")

		return nil
	})
}

// flushRemainingMetricBuffer 处理剩余的指标缓冲区数据（优雅关闭时调用）
func (i *ServiceImpl) flushRemainingMetricBuffer(ctx context.Context) {
	i.metricBufferMu.Lock()
	remaining := len(i.metricBuffer)
	i.metricBufferMu.Unlock()

	if remaining > 0 {
		i.log.Info().Int("remaining", remaining).Msg("处理剩余指标缓冲区数据")

		// 强制刷新一次
		i.flushMetricBuffer()

		// 等待一小段时间确保处理完成
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
		}
	}
}

// GetMetricBufferSize 获取当前指标缓冲区大小（用于监控）
func (i *ServiceImpl) GetMetricBufferSize() int {
	i.metricBufferMu.Lock()
	defer i.metricBufferMu.Unlock()
	return len(i.metricBuffer)
}
