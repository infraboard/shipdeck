package impl

import (
	"github.com/infraboard/shipdeck/server/flow/scheduler"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&AgentSchedulerServiceImpl{
		Filter: FilterThreshold{
			CPUUsagePercent:        80.0,
			MemoryUsagePercent:     80.0,
			DiskUsagePercent:       85.0,
			InodeUsagePercent:      85.0,
			FileHandleUsagePercent: 80.0,
		},
		Score: ScoreWeight{
			ResourceWeight: 0.4,
			LoadWeight:     0.3,
			TaskWeight:     0.2,
			BalanceWeight:  0.1,
			Resource: ResourceWeight{
				CPUWeight:        0.3,
				MemoryWeight:     0.3,
				DiskWeight:       0.2,
				InodeWeight:      0.1,
				FileHandleWeight: 0.1,
			},
		},
		RRRedisKey: "agent:scheduler:round_robin:counter",
	})
}

var _ scheduler.Service = (*AgentSchedulerServiceImpl)(nil)

type AgentSchedulerServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	// 过滤阶段阈值配置
	Filter FilterThreshold `json:"filter" yaml:"filter" toml:"filter" description:"过滤阶段阈值配置"`

	// 打分阶段权重配置
	Score ScoreWeight `json:"score" yaml:"score" toml:"score" description:"打分阶段权重配置"`

	// 轮询调度计数器（用于 Round Robin 算法）
	rrCounter int64

	// 使用 Redis INCR 原子性递增计数器，实现多实例轮询
	RRRedisKey string `json:"rr_redis_key" yaml:"rr_redis_key" toml:"rr_redis_key" description:"使用 Redis INCR 原子性递增计数器，实现多实例轮询"`
}

// FilterThreshold 过滤阈值配置
type FilterThreshold struct {
	// CPU 使用率阈值（百分比）
	CPUUsagePercent float64 `json:"cpu_usage_percent" yaml:"cpu_usage_percent" toml:"cpu_usage_percent" description:"CPU 使用率阈值（百分比）"`
	// 内存使用率阈值（百分比）
	MemoryUsagePercent float64 `json:"memory_usage_percent" yaml:"memory_usage_percent" toml:"memory_usage_percent" description:"内存使用率阈值（百分比）"`
	// 磁盘使用率阈值（百分比）
	DiskUsagePercent float64 `json:"disk_usage_percent" yaml:"disk_usage_percent" toml:"disk_usage_percent" description:"磁盘使用率阈值（百分比）"`
	// Inode 使用率阈值（百分比）
	InodeUsagePercent float64 `json:"inode_usage_percent" yaml:"inode_usage_percent" toml:"inode_usage_percent" description:"Inode 使用率阈值（百分比）"`
	// 文件句柄使用率阈值（百分比）
	FileHandleUsagePercent float64 `json:"file_handle_usage_percent" yaml:"file_handle_usage_percent" toml:"file_handle_usage_percent" description:"文件句柄使用率阈值（百分比）"`
}

// ScoreWeight 打分权重配置
type ScoreWeight struct {
	// 资源得分权重（0-1）
	ResourceWeight float64 `json:"resource_weight" yaml:"resource_weight" toml:"resource_weight" description:"资源得分权重（0-1）"`
	// 负载得分权重（0-1）
	LoadWeight float64 `json:"load_weight" yaml:"load_weight" toml:"load_weight" description:"负载得分权重（0-1）"`
	// 任务数得分权重（0-1）
	TaskWeight float64 `json:"task_weight" yaml:"task_weight" toml:"task_weight" description:"任务数得分权重（0-1）"`
	// 资源平衡得分权重（0-1）
	BalanceWeight float64 `json:"balance_weight" yaml:"balance_weight" toml:"balance_weight" description:"资源平衡得分权重（0-1）"`

	// 资源得分内部权重
	Resource ResourceWeight `json:"resource" yaml:"resource" toml:"resource" description:"资源得分内部权重"`
}

// ResourceWeight 资源得分内部权重配置
type ResourceWeight struct {
	// CPU 权重（0-1）
	CPUWeight float64 `json:"cpu_weight" yaml:"cpu_weight" toml:"cpu_weight" description:"CPU 权重（0-1）"`
	// 内存权重（0-1）
	MemoryWeight float64 `json:"memory_weight" yaml:"memory_weight" toml:"memory_weight" description:"内存权重（0-1）"`
	// 磁盘权重（0-1）
	DiskWeight float64 `json:"disk_weight" yaml:"disk_weight" toml:"disk_weight" description:"磁盘权重（0-1）"`
	// Inode 权重（0-1）
	InodeWeight float64 `json:"inode_weight" yaml:"inode_weight" toml:"inode_weight" description:"Inode 权重（0-1）"`
	// 文件句柄权重（0-1）
	FileHandleWeight float64 `json:"file_handle_weight" yaml:"file_handle_weight" toml:"file_handle_weight" description:"文件句柄权重（0-1）"`
}

func (i *AgentSchedulerServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}

func (i *AgentSchedulerServiceImpl) Name() string {
	return scheduler.AppName
}
