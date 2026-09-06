package scheduler

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

const (
	AppName = "agent_scheduler"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

// Service Agent 调度器接口
// 根据 Agent 指标选择最优 Agent 进行任务调度
type Service interface {
	// SelectBestAgent 根据 Metric 列表，选取一个最优的 Agent ID 进行任务调度
	// 参考 Kubernetes 调度策略，采用两阶段调度：
	// 1. 过滤阶段：筛选出资源充足的 Agent
	// 2. 打分阶段：对通过过滤的 Agent 进行打分，选择最优 Agent
	SelectBestAgent(ctx context.Context, metrics *SelectBestAgentRequest) (string, error)
}

func NewSelectBestAgentRequest() *SelectBestAgentRequest {
	return &SelectBestAgentRequest{
		ScheduleAlgorithm: ALGORITHM_ROUND_ROBIN,
		DurationMinutes:   300,
	}
}

type SelectBestAgentRequest struct {
	// Agent ID 列表
	AgentIds []string `json:"agent_ids" form:"agent_ids" query:"agent_ids" description:"Agent ID 列表"`
	// 调度算法
	ScheduleAlgorithm ALGORITHM `json:"schedule_algorithm" form:"schedule_algorithm" query:"schedule_algorithm" description:"调度算法"`
	// 统计时间范围，单位分钟
	DurationMinutes int64 `json:"duration_minutes" form:"duration_minutes" query:"duration_minutes" description:"统计时间范围，单位分钟"`
}

func (r *SelectBestAgentRequest) AddAgentId(ids ...string) *SelectBestAgentRequest {
	r.AgentIds = append(r.AgentIds, ids...)
	return r
}
