package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	_ "github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{
		CleanCron:                  "0 0 0 * * ?",
		CleanBeforeHours:           24,
		MetricTopic:                "agent:metric:topic",
		MetricBatchIntervalSeconds: 3,
		MetricBatchSize:            100,
		metricBuffer:               make([]*agent_metric.Metric, 0, 100),
	})
}

var _ agent_metric.Service = (*ServiceImpl)(nil)

type ServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	CleanCron        string `json:"clean_cron" yaml:"clean_cron" toml:"clean_cron" description:"清理任务的 Cron 表达式，默认每天凌晨执行"`
	CleanBeforeHours int64  `json:"clean_before_hours" yaml:"clean_before_hours" toml:"clean_before_hours" description:"清理指定小时之前的 Agent 指标，默认24小时"`

	MetricTopic                string `json:"metric_topic" toml:"metric_topic" yaml:"metric_topic" description:"Agent 指标事件 Topic"`
	MetricBatchIntervalSeconds int64  `json:"metric_batch_interval_seconds" toml:"metric_batch_interval_seconds" yaml:"metric_batch_interval_seconds" description:"指标批量处理间隔（默认3秒）"`
	MetricBatchSize            int    `json:"metric_batch_size" toml:"metric_batch_size" yaml:"metric_batch_size" description:"指标批量大小"`

	metricBufferMu sync.Mutex
	metricBuffer   []*agent_metric.Metric

	metricCtx    context.Context
	metricCancel context.CancelFunc
	consumerDone chan struct{}
}

func (i *ServiceImpl) Init() error {
	i.log = log.Sub(i.Name())

	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&agent_metric.Metric{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate agent metric table failed")
			return err
		}
	}

	mcron.Get().AddFunc(i.CleanCron, func() {
		i.log.Info().Msg("start clean old agent metrics")
		_, err := i.Clean(
			context.Background(),
			agent_metric.NewCleanRequest(i.CleanBeforeHours),
		)
		if err != nil {
			i.log.Error().Err(err).Msg("clean old agent metrics failed")
			return
		}
		i.log.Info().Msg("clean old agent metrics success")
	})

	i.metricCtx, i.metricCancel = context.WithCancel(context.Background())
	i.consumerDone = make(chan struct{})

	go func() {
		defer close(i.consumerDone)
		i.startMetricConsumer(i.metricCtx)
	}()

	return nil
}

func (i *ServiceImpl) Close(ctx context.Context) {
	i.log.Info().Msg("开始优雅关闭 Agent 指标服务")

	if i.metricCancel != nil {
		i.metricCancel()
	}

	if i.consumerDone != nil {
		select {
		case <-i.consumerDone:
			i.log.Info().Msg("指标消费者已停止")
		case <-time.After(5 * time.Second):
			i.log.Warn().Msg("等待指标消费者停止超时")
		}
	}

	i.flushRemainingMetricBuffer(ctx)
	i.log.Info().Msg("Agent 指标服务已关闭")
}

func (i *ServiceImpl) Name() string {
	return agent_metric.AppName
}
