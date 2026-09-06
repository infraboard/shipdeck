package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/server/flow/scheduler"
	"fmt"

	"github.com/infraboard/mcube/v2/ioc/config/redis"
)

// SelectBestAgent 根据 Metric 列表，选取一个最优的 Agent ID 进行任务调度
func (s *AgentSchedulerServiceImpl) SelectBestAgent(ctx context.Context, req *scheduler.SelectBestAgentRequest) (string, error) {
	if req == nil || len(req.AgentIds) == 0 {
		return "", fmt.Errorf("agent ids is empty")
	}

	// 轮询调度算法
	if req.ScheduleAlgorithm == scheduler.ALGORITHM_ROUND_ROBIN {
		return s.selectRoundRobinByAgentIds(req.AgentIds), nil
	}

	// 查询指定 Agent 的最新指标
	svc := agent_metric.GetService()
	var allMetrics []*agent_metric.Metric

	for _, agentId := range req.AgentIds {
		metric, err := svc.DescribeLatest(ctx, agentId)
		if err != nil {
			// 跳过查询失败的 Agent
			continue
		}
		if metric != nil {
			allMetrics = append(allMetrics, metric)
		}
	}

	if len(allMetrics) == 0 {
		return "", fmt.Errorf("no available agent metrics")
	}

	// 根据调度算法选择 Agent
	switch req.ScheduleAlgorithm {
	case scheduler.ALGORITHM_CPU_FIRST:
		return s.selectCPUFirst(allMetrics), nil
	case scheduler.ALGORITHM_MEMORY_FIRST:
		return s.selectMemoryFirst(allMetrics), nil
	case scheduler.ALGORITHM_BEST_FIT:
		return s.selectBestFit(allMetrics), nil
	default:
		// 默认使用最优匹配算法
		return s.selectBestFit(allMetrics), nil
	}
}

// selectRoundRobin 轮询调度算法
// 使用 Redis 实现多实例下的真正轮询均衡
func (s *AgentSchedulerServiceImpl) selectRoundRobinByAgentIds(agentIds []string) string {
	if len(agentIds) == 0 {
		return ""
	}

	client := redis.Client()

	// 原子性递增并获取计数器值
	counter, err := client.Incr(context.Background(), s.RRRedisKey).Result()
	if err != nil {
		// Redis 失败时降级为本地计数器
		s.log.Warn().Err(err).Msg("Redis INCR failed, fallback to local counter")
		index := int(s.rrCounter % int64(len(agentIds)))
		s.rrCounter++
		return agentIds[index]
	}

	// 使用 Redis 计数器值计算索引
	index := int((counter - 1) % int64(len(agentIds)))
	return agentIds[index]
}

// selectCPUFirst CPU 型任务优先算法 - 选择 CPU 剩余最多的 Agent
func (s *AgentSchedulerServiceImpl) selectCPUFirst(metrics []*agent_metric.Metric) string {
	if len(metrics) == 0 {
		return ""
	}
	var bestAgent *agent_metric.Metric
	var maxCPUAvailable float64

	for _, metric := range metrics {
		// 计算 CPU 可用率
		cpuAvailable := 100.0 - metric.CPUUsagePercent
		if bestAgent == nil || cpuAvailable > maxCPUAvailable {
			bestAgent = metric
			maxCPUAvailable = cpuAvailable
		}
	}

	if bestAgent != nil {
		return bestAgent.AgentId
	}
	return metrics[0].AgentId
}

// selectMemoryFirst 内存型任务优先算法 - 选择内存剩余最多的 Agent
func (s *AgentSchedulerServiceImpl) selectMemoryFirst(metrics []*agent_metric.Metric) string {
	if len(metrics) == 0 {
		return ""
	}
	var bestAgent *agent_metric.Metric
	var maxMemoryAvailable float64

	for _, metric := range metrics {
		// 计算内存可用率
		memoryAvailable := 100.0 - metric.MemoryUsagePercent
		if bestAgent == nil || memoryAvailable > maxMemoryAvailable {
			bestAgent = metric
			maxMemoryAvailable = memoryAvailable
		}
	}

	if bestAgent != nil {
		return bestAgent.AgentId
	}
	return metrics[0].AgentId
}

// selectBestFit 最优匹配算法（两阶段调度）
func (s *AgentSchedulerServiceImpl) selectBestFit(metrics []*agent_metric.Metric) string {
	// 第一阶段：过滤 - 筛选出资源充足的 Agent
	candidateAgents := s.filterAgents(metrics)
	if len(candidateAgents) == 0 {
		// 如果没有通过过滤的，则使用全部 Agent
		candidateAgents = metrics
	}

	// 第二阶段：打分 - 选择最优 Agent
	bestAgent := s.scoreAndSelectAgent(candidateAgents)
	if bestAgent == nil {
		return ""
	}
	return bestAgent.AgentId
}

// filterAgents 过滤阶段：筛选资源充足的 Agent
func (s *AgentSchedulerServiceImpl) filterAgents(metrics []*agent_metric.Metric) []*agent_metric.Metric {
	var candidates []*agent_metric.Metric
	filter := s.Filter

	for _, metric := range metrics {
		// 资源充足性检查
		if metric.CPUUsagePercent >= filter.CPUUsagePercent {
			continue // CPU 使用率过高
		}
		if metric.MemoryUsagePercent >= filter.MemoryUsagePercent {
			continue // 内存使用率过高
		}
		if metric.DiskUsagePercent >= filter.DiskUsagePercent {
			continue // 磁盘使用率过高
		}
		if metric.InodeUsagePercent >= filter.InodeUsagePercent {
			continue // Inode 使用率过高
		}
		if metric.FileHandleUsagePercent >= filter.FileHandleUsagePercent {
			continue // 文件句柄使用率过高
		}

		// 通过过滤
		candidates = append(candidates, metric)
	}

	return candidates
}

// scoreAndSelectAgent 打分阶段：对候选 Agent 进行打分并选择最优
func (s *AgentSchedulerServiceImpl) scoreAndSelectAgent(candidates []*agent_metric.Metric) *agent_metric.Metric {
	if len(candidates) == 0 {
		return nil
	}

	var bestAgent *agent_metric.Metric
	var bestScore float64

	for _, agent := range candidates {
		score := s.calculateAgentScore(agent)
		if bestAgent == nil || score > bestScore {
			bestAgent = agent
			bestScore = score
		}
	}

	return bestAgent
}

// calculateAgentScore 计算 Agent 的综合得分（分数越高越优）
// 综合考虑：资源使用率、负载、任务数、资源平衡度
func (s *AgentSchedulerServiceImpl) calculateAgentScore(metric *agent_metric.Metric) float64 {
	weight := s.Score

	// 1. 资源得分：资源使用率越低越好
	resourceScore := s.calculateResourceScore(metric)

	// 2. 负载得分：系统负载越低越好
	loadScore := s.calculateLoadScore(metric)

	// 3. 任务数得分：运行任务越少越好
	taskScore := s.calculateTaskScore(metric)

	// 4. 资源平衡得分：CPU、内存、磁盘使用率越均衡越好
	balanceScore := s.calculateBalanceScore(metric)

	// 加权计算总分
	totalScore := resourceScore*weight.ResourceWeight + loadScore*weight.LoadWeight +
		taskScore*weight.TaskWeight + balanceScore*weight.BalanceWeight

	return totalScore
}

// calculateResourceScore 计算资源得分（0-100）
func (s *AgentSchedulerServiceImpl) calculateResourceScore(metric *agent_metric.Metric) float64 {
	resWeight := s.Score.Resource

	// CPU 剩余：100 - 使用率
	cpuAvailable := 100.0 - metric.CPUUsagePercent
	// 内存剩余：100 - 使用率
	memAvailable := 100.0 - metric.MemoryUsagePercent
	// 磁盘剩余：100 - 使用率
	diskAvailable := 100.0 - metric.DiskUsagePercent
	// Inode 剩余：100 - 使用率
	inodeAvailable := 100.0 - metric.InodeUsagePercent
	// 文件句柄剩余：100 - 使用率
	fhAvailable := 100.0 - metric.FileHandleUsagePercent

	// 加权平均
	score := (cpuAvailable*resWeight.CPUWeight + memAvailable*resWeight.MemoryWeight +
		diskAvailable*resWeight.DiskWeight + inodeAvailable*resWeight.InodeWeight +
		fhAvailable*resWeight.FileHandleWeight)

	return score
}

// calculateLoadScore 计算负载得分（0-100）
func (s *AgentSchedulerServiceImpl) calculateLoadScore(metric *agent_metric.Metric) float64 {
	if metric.CPUCores == 0 {
		return 50.0 // 默认中等得分
	}

	// 计算平均每核心负载
	loadPerCore := metric.LoadAverage5 / float64(metric.CPUCores)

	// 负载越低得分越高
	// 负载 < 0.5: 90-100 分
	// 负载 0.5-1.0: 70-90 分
	// 负载 1.0-2.0: 30-70 分
	// 负载 > 2.0: 0-30 分
	var score float64
	if loadPerCore < 0.5 {
		score = 90.0 + (0.5-loadPerCore)*20.0
	} else if loadPerCore < 1.0 {
		score = 70.0 + (1.0-loadPerCore)*40.0
	} else if loadPerCore < 2.0 {
		score = 30.0 + (2.0-loadPerCore)*40.0
	} else {
		score = max(0.0, 30.0-((loadPerCore-2.0)*10.0))
	}

	return score
}

// calculateTaskScore 计算任务数得分（0-100）
func (s *AgentSchedulerServiceImpl) calculateTaskScore(metric *agent_metric.Metric) float64 {
	// 运行任务数越少得分越高
	// 0 个任务: 100 分
	// 1-3 个任务: 80-100 分
	// 4-6 个任务: 50-80 分
	// 7-10 个任务: 20-50 分
	// > 10 个任务: 0-20 分
	tasks := metric.RunningTasks

	var score float64
	if tasks == 0 {
		score = 100.0
	} else if tasks <= 3 {
		score = 100.0 - float64(tasks)*6.7
	} else if tasks <= 6 {
		score = 80.0 - float64(tasks-3)*10.0
	} else if tasks <= 10 {
		score = 50.0 - float64(tasks-6)*7.5
	} else {
		score = max(0.0, 20.0-float64(tasks-10)*2.0)
	}

	return score
}

// calculateBalanceScore 计算资源平衡得分（0-100）
// CPU、内存、磁盘使用率越接近，说明资源利用越均衡
func (s *AgentSchedulerServiceImpl) calculateBalanceScore(metric *agent_metric.Metric) float64 {
	usages := []float64{
		metric.CPUUsagePercent,
		metric.MemoryUsagePercent,
		metric.DiskUsagePercent,
	}

	// 计算标准差
	mean := (usages[0] + usages[1] + usages[2]) / 3.0
	variance := 0.0
	for _, usage := range usages {
		variance += (usage - mean) * (usage - mean)
	}
	stdDev := variance / 3.0

	// 标准差越小，资源越平衡，得分越高
	// 标准差 < 5: 90-100 分
	// 标准差 5-10: 70-90 分
	// 标准差 10-20: 40-70 分
	// 标准差 > 20: 0-40 分
	var score float64
	if stdDev < 5.0 {
		score = 90.0 + (5.0-stdDev)*2.0
	} else if stdDev < 10.0 {
		score = 70.0 + (10.0-stdDev)*4.0
	} else if stdDev < 20.0 {
		score = 40.0 + (20.0-stdDev)*3.0
	} else {
		score = max(0.0, 40.0-(stdDev-20.0)*2.0)
	}

	return score
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
