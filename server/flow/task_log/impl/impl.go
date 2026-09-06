package impl

import (
	"context"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	_ "github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TaskLogServiceImpl{
		LogTopic:                "task:log:topic",
		LogBatchIntervalSeconds: 3,   // 3秒批量间隔，减少DB写入频率
		LogBatchSize:            100, // 100批量大小，适合中等规模
	})
}

var _ tasklog.Service = (*TaskLogServiceImpl)(nil)

type TaskLogServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	// 异步批量日志处理配置
	LogTopic                string `json:"log_topic" toml:"log_topic" yaml:"log_topic" description:"异步批量日志处理配置"`
	LogBatchIntervalSeconds int64  `json:"log_batch_interval_seconds" toml:"log_batch_interval_seconds" yaml:"log_batch_interval_seconds"`
	LogBatchSize            int    `json:"log_batch_size" toml:"log_batch_size" yaml:"log_batch_size"`

	logBatchInterval time.Duration

	// 日志缓冲区
	logBufferMu sync.Mutex
	logBuffer   []*TaskLogEvent

	// 日志消费者生命周期管理
	logCtx          context.Context
	logCancel       context.CancelFunc
	logConsumerDone chan struct{}
}

// TaskLogEvent 任务日志事件（用于bus消息总线）
type TaskLogEvent struct {
	Log    *tasklog.TaskLog `json:"log"`
	TaskId string           `json:"task_id" description:"task Id"`
	// Done=true 表示该任务日志流结束（无 Content）；须排在同 task 日志事件之后处理。
	Done bool `json:"done,omitempty" description:"Done=true 表示该任务日志流结束（无 Content）；须排在同 task 日志事件之后处理"`
}

func (i *TaskLogServiceImpl) Init() error {
	i.log = log.Sub(i.Name())

	// 根据配置初始化缓冲区，容量与批量大小保持一致
	i.logBuffer = make([]*TaskLogEvent, 0, i.LogBatchSize)
	i.logBatchInterval = time.Duration(i.LogBatchIntervalSeconds) * time.Second

	if datasource.Get().AutoMigrate {
		err := datasource.DB().AutoMigrate(&tasklog.TaskLog{})
		if err != nil {
			return err
		}
	}

	// 初始化日志消费者上下文和完成信号
	i.logCtx, i.logCancel = context.WithCancel(context.Background())
	i.logConsumerDone = make(chan struct{})

	// 启动异步批量日志处理任务（消费消息总线中的日志事件）
	go func() {
		defer close(i.logConsumerDone)
		i.startLogConsumer(i.logCtx)
	}()

	return nil
}

func (i *TaskLogServiceImpl) Name() string {
	return tasklog.APP_NAME
}

func (i *TaskLogServiceImpl) Close(ctx context.Context) {
	i.log.Info().Msg("开始优雅关闭TaskLog服务")

	// 1. 停止日志消费者，避免接收新事件
	if i.logCancel != nil {
		i.log.Info().Msg("停止日志事件消费者")
		i.logCancel()
	}

	// 2. 等待消费者完成（最多等待5秒）
	if i.logConsumerDone != nil {
		select {
		case <-i.logConsumerDone:
			i.log.Info().Msg("日志消费者已停止")
		case <-time.After(5 * time.Second):
			i.log.Warn().Msg("等待日志消费者停止超时")
		}
	}

	// 3. 处理剩余的缓冲区数据
	i.flushRemainingLogBuffer(ctx)

	i.log.Info().Msg("TaskLog服务优雅关闭完成")
}

// flushRemainingLogBuffer 处理关闭时剩余的日志缓冲区数据
func (i *TaskLogServiceImpl) flushRemainingLogBuffer(ctx context.Context) {
	i.logBufferMu.Lock()

	if len(i.logBuffer) == 0 {
		i.logBufferMu.Unlock()
		i.log.Info().Msg("日志缓冲区为空，无需处理")
		return
	}

	// 复制缓冲区数据
	remainingEvents := make([]*TaskLogEvent, len(i.logBuffer))
	copy(remainingEvents, i.logBuffer)
	i.logBuffer = make([]*TaskLogEvent, 0, i.LogBatchSize)
	i.logBufferMu.Unlock()

	i.log.Info().
		Int("remaining_events", len(remainingEvents)).
		Msg("处理关闭时剩余的日志缓冲区数据")

	// 同步处理剩余事件（不使用goroutine，避免竞态）
	i.flushLogBuffer(ctx, remainingEvents)
}
