package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/scheduler"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/template"

	"github.com/google/uuid"
)

// RunTask 先占槽再下发。Write 明确失败则 DECR 并继续试下一个候选。
func (i *AgentServiceImpl) RunTask(ctx context.Context, in *task.Task) (*task.Task, error) {
	i.log.Debug().Str("task_id", in.Id).Msg("运行任务")

	// 注意：这里**不再**顺手跑 `ReclaimOrphanRunningTasks` ✓。
	// 该职责的唯一入口是看门狗（`@every 1m` ✓）；放在下发热点路径上有两个真实代价 ✗：
	//   1) 每次下发做一次全表扫描 ✗（性能）；
	//   2) `log_upload_done_at` 之后、结果帧到达之前是**必然存在的窗口** ✓，
	//      在这里回收会把**正在正常执行的任务判死** ✗（A37 的"结果丢失"根因 ✓，
	//      详见 task.ReclaimOrphanRunningTasks 注释与 orphanReclaimGrace ✓）。

	if specified := strings.TrimSpace(in.ScheduleAgent); specified != "" {
		ag, err := i.occupySpecified(ctx, in, specified)
		if err != nil {
			i.log.Error().Str("task_id", in.Id).Str("agent_id", specified).Err(err).Msg("指定 Agent 占槽失败")
			return nil, err
		}
		in.LogSuccess(fmt.Sprintf("任务已成功调度到指定 Agent [%s] (节点: %s)", ag.Name, ag.NodeName))
		return i.dispatchOccupied(ctx, in, ag)
	}

	return i.selectOccupyAndDispatch(ctx, in)
}

func envPausedErr(ctx context.Context, pres presence.Presence, ns, env string) error {
	if pres == nil {
		return nil
	}
	until, err := pres.EnvPausedUntil(ctx, ns, env)
	if err != nil {
		return err
	}
	if until != nil {
		return agent.NewError(agent.CodeEnvPaused, "env paused until "+until.UTC().Format(time.RFC3339))
	}
	return nil
}

func (i *AgentServiceImpl) selectOccupyAndDispatch(ctx context.Context, in *task.Task) (*task.Task, error) {
	envName := strings.TrimSpace(in.AgentLable["env_name"])
	runtimeNS := strings.TrimSpace(in.Namespace)
	lookupNS := runtimeNS
	lookupEnv := envName
	// 资产同步 / 定时触发的系统空间 Job：Task 常属 system，但 Agent 挂在环境/调度所属空间
	if in.Label != nil {
		src := strings.TrimSpace(in.Label["source"])
		if src == "asset_sync" || src == "cron_schedule" {
			if ens := strings.TrimSpace(in.Label["environment_namespace"]); ens != "" {
				lookupNS = ens
			}
		}
	}
	crossNS := false
	quotaHeld := false
	if lookupNS != "" && runtimeNS != "" && lookupNS != runtimeNS {
		crossNS = true
		in.InitEmbeddedFields()
		if in.Extras == nil {
			in.Extras = map[string]string{}
		}
		in.Extras[template.ExtraCrossNSSchedule] = "true"
		in.Extras["agent_namespace"] = lookupNS
		in.Extras["runtime_namespace"] = runtimeNS
	}
	in.LogInfo(fmt.Sprintf("开始调度任务到环境: %v lookup_ns=%s", in.AgentLable, lookupNS))

	if err := envPausedErr(ctx, i.presence, lookupNS, lookupEnv); err != nil {
		return nil, err
	}

	ids, err := i.presence.Candidates(ctx, lookupNS, lookupEnv)
	if err != nil {
		in.LogError(fmt.Sprintf("查询在线候选失败: %s", err.Error()))
		return nil, err
	}
	if len(ids) == 0 && i.allowPlatformCrossNS(in) {
		cfg := template.GetPlatformScopeConfig()
		pNS := template.TaskPlatformRunnerNS(in)
		pEnv := template.TaskPlatformRunnerEnv(in)
		if err := envPausedErr(ctx, i.presence, pNS, pEnv); err != nil {
			return nil, err
		}
		if _, qerr := i.presence.TryIncrPlatformQuota(ctx, runtimeNS, cfg.MaxConcurrentPerRuntimeNS); qerr != nil {
			in.LogError(qerr.Error())
			return nil, qerr
		}
		quotaHeld = true
		ids, err = i.presence.Candidates(ctx, pNS, pEnv)
		if err != nil {
			_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
			in.LogError(fmt.Sprintf("查询平台 CI Runner 候选失败: %s", err.Error()))
			return nil, err
		}
		if len(ids) == 0 {
			_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
			msg := fmt.Sprintf(
				"本空间与平台 CI Runner 池（%s:%s）均无在线 Agent；请在本空间注册 Agent，或确保 system 空间有 env=%s 的平台 Runner",
				pNS, pEnv, pEnv,
			)
			in.LogError(msg)
			return nil, agent.NewError(agent.CodeScheduleNoCandidate, msg)
		}
		crossNS = true
		lookupNS = pNS
		lookupEnv = pEnv
		in.InitEmbeddedFields()
		if in.Extras == nil {
			in.Extras = map[string]string{}
		}
		in.Extras[template.ExtraCrossNSSchedule] = "true"
		in.Extras["agent_namespace"] = pNS
		in.Extras["runtime_namespace"] = runtimeNS
		in.LogInfo(fmt.Sprintf("本空间无候选，使用平台 CI Runner（%s:%s）", pNS, pEnv))
	}
	if len(ids) == 0 {
		// 诊断按实际选池 namespace（跨域调度时 ≠ Task.Namespace）
		return nil, i.emptyCandidateError(ctx, in, lookupNS, lookupEnv)
	}

	inventory, err := i.loadInventory(ctx, in, lookupNS, lookupEnv, ids)
	if err != nil {
		if quotaHeld {
			_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
		}
		return nil, err
	}
	if len(inventory) == 0 {
		if quotaHeld {
			_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
		}
		in.LogError(fmt.Sprintf("环境 [%s] 在线会话无法匹配启用档案", lookupEnv))
		return nil, agent.NewError(agent.CodeScheduleNoCandidate, "no enabled inventory for live candidates")
	}

	order := rrOrder(ctx, ids)
	in.LogInfo(fmt.Sprintf("找到 %d 个在线候选，按 RR 逐个占槽", len(order)))

	var lastErr error
	full := 0
	filters := map[string]int{}
	for _, id := range order {
		ag := inventory[id]
		if ag == nil {
			continue
		}
		picked, err := i.tryOccupy(ctx, in, ag)
		if err != nil {
			lastErr = err
			switch agent.CodeOf(err) {
			case agent.CodePresenceUnavailable:
				if quotaHeld {
					_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
				}
				return nil, err
			case agent.CodeScheduleOccupancyFull:
				full++
				filters["full"]++
				in.LogWarn(fmt.Sprintf("Agent [%s] 槽位已满，试下一个", ag.Name))
			case agent.CodeAgentDraining:
				filters["draining"]++
				in.LogWarn(fmt.Sprintf("Agent [%s] 不可选: %s", ag.Name, err.Error()))
			case agent.CodePresenceNoSession:
				filters["no_session"]++
				in.LogWarn(fmt.Sprintf("Agent [%s] 不可选: %s", ag.Name, err.Error()))
			default:
				in.LogWarn(fmt.Sprintf("Agent [%s] 占槽失败: %s", ag.Name, err.Error()))
			}
			continue
		}
		in.AppendDispatchHop(task.DispatchHop{
			Hop:        agent.HopSchedule,
			Code:       agent.ExplainOK,
			AgentID:    picked.Id,
			Env:        lookupEnv,
			Candidates: len(order),
			Filter:     filters,
			Algorithm:  "rr",
		})
		out, err := i.dispatchToAgent(ctx, in, picked)
		if err != nil {
			if decrErr := i.presence.DecrRunning(ctx, picked.Id); decrErr != nil {
				i.log.Warn().Str("task_id", in.Id).Str("agent_id", picked.Id).Err(decrErr).Msg("下发失败后还槽失败")
			}
			// 跨 NS 配额在全部候选失败时统一还；单次下发失败保留配额继续试同池
			go func(ns, env string) {
				wctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				defer cancel()
				_, _ = task.GetService().WakeQueued(wctx, ns, env, 1)
			}(runtimeNS, envName)
			lastErr = err
			in.LogWarn(fmt.Sprintf("Agent [%s] 下发失败，还槽后试下一个: %s", picked.Name, err.Error()))
			continue
		}
		in.LogSuccess(fmt.Sprintf("任务已成功调度到Agent [%s] (节点: %s) cross_ns=%v", picked.Name, picked.NodeName, crossNS))
		return out, nil
	}

	if quotaHeld {
		_ = i.presence.DecrPlatformQuota(ctx, runtimeNS)
	}
	if full > 0 {
		in.AppendDispatchHop(task.DispatchHop{
			Hop:        agent.HopSchedule,
			Code:       agent.CodeScheduleOccupancyFull,
			Env:        lookupEnv,
			Candidates: len(order),
			Filter:     filters,
			Algorithm:  "rr",
		})
		in.LogError(fmt.Sprintf("环境 [%s] 中所有在线 Agent 槽位已满", lookupEnv))
		return nil, agent.NewError(agent.CodeScheduleOccupancyFull, "all candidates occupancy full")
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, i.emptyCandidateError(ctx, in, lookupNS, lookupEnv)
}

// allowPlatformCrossNS 本空间优先失败后是否可查平台池（需 flag + Expand 打标 + 非亲和强制本机）。
func (i *AgentServiceImpl) allowPlatformCrossNS(in *task.Task) bool {
	if in == nil || !template.CrossNSPlatformScheduleEnabled() {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(in.Extras[template.ExtraAffinityLocalOnly]), "true") {
		return false
	}
	return template.TaskStampedPlatformEligible(in)
}

func platformAllowNS(in *task.Task) string {
	if in == nil {
		return ""
	}
	if !strings.EqualFold(strings.TrimSpace(in.Extras[template.ExtraCrossNSSchedule]), "true") {
		return ""
	}
	if ans := strings.TrimSpace(in.Extras["agent_namespace"]); ans != "" {
		return ans
	}
	return template.TaskPlatformRunnerNS(in)
}

func releasePlatformQuotaIfHeld(ctx context.Context, pres presence.Presence, in *task.Task) {
	if pres == nil || in == nil {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(in.Extras[template.ExtraCrossNSSchedule]), "true") {
		return
	}
	_ = pres.DecrPlatformQuota(ctx, strings.TrimSpace(in.Namespace))
}

func (i *AgentServiceImpl) dispatchOccupied(ctx context.Context, in *task.Task, agentIns *agent.Agent) (*task.Task, error) {
	out, err := i.dispatchToAgent(ctx, in, agentIns)
	if err != nil {
		if decrErr := i.presence.DecrRunning(ctx, agentIns.Id); decrErr != nil {
			i.log.Warn().Str("task_id", in.Id).Str("agent_id", agentIns.Id).Err(decrErr).Msg("下发失败后还槽失败")
		}
		releasePlatformQuotaIfHeld(ctx, i.presence, in)
		go func(ns, env string) {
			wctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			_, _ = task.GetService().WakeQueued(wctx, ns, env, 1)
		}(strings.TrimSpace(in.Namespace), in.EnvName())
		return nil, err
	}
	return out, nil
}

func (i *AgentServiceImpl) dispatchToAgent(ctx context.Context, in *task.Task, agentIns *agent.Agent) (*task.Task, error) {
	i.log.Info().
		Str("task_id", in.Id).
		Str("task_name", in.Name).
		Str("agent_id", agentIns.Id).
		Str("agent_name", agentIns.Name).
		Str("agent_node", agentIns.NodeName).
		Str("current_node", i.NodeName).
		Msg("任务调度完成")

	if i.ScheduledConfirmTTL > 0 {
		in.ScheduledConfirmTTL = i.ScheduledConfirmTTL
	}
	in.MarkScheduled(agentIns.Id)

	if err := sealSensitiveInputParams(ctx, agentIns, in); err != nil {
		i.log.Error().Str("task_id", in.Id).Str("agent_id", agentIns.Id).Err(err).Msg("密封任务入参失败")
		return nil, err
	}

	msg, err := agent.NewTaskRunMessage(uuid.New(), in)
	if err != nil {
		return nil, err
	}
	if err := task.GetService().CheckpointDispatch(ctx, in); err != nil {
		i.log.Error().Str("task_id", in.Id).Str("agent_id", agentIns.Id).Err(err).Msg("TASK_RUN 写出前落库失败")
		return nil, err
	}
	out, err := i.dispatcher.Dispatch(ctx, agentIns.Id, dispatch.Command{
		Kind:            dispatch.KindRun,
		Namespace:       in.Namespace,
		AllowPlatformNS: platformAllowNS(in),
		Message:         msg,
		Unsealed:        hasUnsealedSecrets(in),
	})
	path := "fabric"
	if i.Has(agentIns.Id) {
		path = "local"
	}
	code := agent.CodeDispatchWriteFail
	switch out {
	case dispatch.Acked:
		code = ""
	case dispatch.AckTimeout:
		code = agent.CodeDispatchAckTimeout
	case dispatch.NoSession:
		code = agent.CodeDispatchNoSession
	case dispatch.Stale:
		code = agent.CodeDispatchStaleNode
	}
	in.AppendDispatchHop(task.DispatchHop{
		Hop:      agent.HopDispatch,
		Code:     code,
		AgentID:  agentIns.Id,
		FromNode: i.NodeName,
		ToNode:   agentIns.NodeName,
		Path:     path,
		CorrID:   msg.GetRequestID(),
	})
	if err != nil && out.Retryable() {
		i.log.Error().Str("task_id", in.Id).Str("agent_id", agentIns.Id).Str("outcome", out.String()).Err(err).Msg("投递失败")
		return nil, err
	}
	if out == dispatch.AckTimeout {
		in.LogWarn("投递 ACK 超时，按 maybe-delivered 粘原 Agent，不换人")
		i.log.Warn().Str("task_id", in.Id).Str("agent_id", agentIns.Id).Msg("Dispatch ack_timeout")
		return in, nil
	}
	if out != dispatch.Acked {
		if err != nil {
			return nil, err
		}
		return nil, agent.NewError(agent.CodeDispatchWriteFail, out.String())
	}
	in.LogInfo(fmt.Sprintf("任务已下发至 Agent [%s]，等待确认…", agentIns.Name))
	in.MarkDispatched()
	return in, nil
}

// ScheduledAgent 兼容旧调用：只占槽不投递。主路径请走 RunTask。
func (i *AgentServiceImpl) ScheduledAgent(ctx context.Context, in *task.Task) (*agent.Agent, error) {
	if specified := strings.TrimSpace(in.ScheduleAgent); specified != "" {
		return i.occupySpecified(ctx, in, specified)
	}
	envName := strings.TrimSpace(in.AgentLable["env_name"])
	ns := strings.TrimSpace(in.Namespace)
	ids, err := i.presence.Candidates(ctx, ns, envName)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, i.emptyCandidateError(ctx, in, ns, envName)
	}
	inventory, err := i.loadInventory(ctx, in, ns, envName, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range rrOrder(ctx, ids) {
		ag := inventory[id]
		if ag == nil {
			continue
		}
		picked, err := i.tryOccupy(ctx, in, ag)
		if err != nil {
			if agent.CodeOf(err) == agent.CodePresenceUnavailable {
				return nil, err
			}
			continue
		}
		return picked, nil
	}
	return nil, agent.NewError(agent.CodeScheduleOccupancyFull, "all candidates occupancy full")
}

func (i *AgentServiceImpl) occupySpecified(ctx context.Context, in *task.Task, agentID string) (*agent.Agent, error) {
	in.LogInfo(fmt.Sprintf("开始调度任务到指定 Agent: %s", agentID))
	ag, err := i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(agentID))
	if err != nil {
		in.LogError(fmt.Sprintf("指定 Agent [%s] 不存在: %s", agentID, err.Error()))
		return nil, agent.NewError(agent.CodeInvNotFound, err.Error())
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns != "" && strings.TrimSpace(ag.Namespace) != "" && ag.Namespace != ns {
		if !(i.allowPlatformCrossNS(in) && ag.Namespace == template.TaskPlatformRunnerNS(in)) {
			in.LogError(fmt.Sprintf("指定 Agent [%s] 不属于当前空间", ag.Name))
			return nil, agent.NewError(agent.CodeInvNotFound, "agent namespace mismatch")
		}
		cfg := template.GetPlatformScopeConfig()
		if _, qerr := i.presence.TryIncrPlatformQuota(ctx, ns, cfg.MaxConcurrentPerRuntimeNS); qerr != nil {
			return nil, qerr
		}
		in.InitEmbeddedFields()
		if in.Extras == nil {
			in.Extras = map[string]string{}
		}
		in.Extras[template.ExtraCrossNSSchedule] = "true"
		in.Extras["agent_namespace"] = ag.Namespace
		in.Extras["runtime_namespace"] = ns
		in.LogInfo(fmt.Sprintf("指定平台 CI Runner Agent [%s]", ag.Name))
	}
	if !ag.IsEnabled() {
		in.LogError(fmt.Sprintf("指定 Agent [%s] 已停用", ag.Name))
		return nil, agent.NewError(agent.CodeInvDisabled, "specified agent disabled")
	}
	if err := envPausedErr(ctx, i.presence, ns, strings.TrimSpace(in.AgentLable["env_name"])); err != nil {
		return nil, err
	}
	return i.tryOccupy(ctx, in, ag)
}

func (i *AgentServiceImpl) tryOccupy(ctx context.Context, in *task.Task, ag *agent.Agent) (*agent.Agent, error) {
	sess, err := i.presence.Get(ctx, ag.Id)
	if err != nil {
		return nil, err
	}
	if sess == nil {
		return nil, agent.NewError(agent.CodePresenceNoSession, "no session")
	}
	if sess.Draining {
		return nil, agent.NewError(agent.CodeAgentDraining, "draining")
	}
	if _, err := i.presence.TryIncrRunning(ctx, ag.Id); err != nil {
		return nil, err
	}
	ag.NodeName = sess.NodeID
	hint := sess.MaxRunning
	in.MaxRunningHint = &hint
	in.SetScheduledAgentId(ag.Id)
	return ag, nil
}

func (i *AgentServiceImpl) emptyCandidateError(ctx context.Context, in *task.Task, ns, envName string) error {
	req := agent.NewQueryAgentRequest().SetEnabled(true).SetEnvName(envName)
	req.Namespace = ns
	req.PageSize = 1
	set, err := i.QueryAgent(ctx, req)
	if err != nil {
		return err
	}
	if set.Total == 0 {
		in.LogError(fmt.Sprintf("环境 [%s] 中没有启用的Agent", envName))
		return agent.NewError(agent.CodeScheduleNoCandidate, "no enabled agent in env")
	}
	in.LogError(fmt.Sprintf("环境 [%s] 中没有在线的Agent", envName))
	return agent.NewError(agent.CodePresenceNoSession, "no live session in env")
}

func (i *AgentServiceImpl) loadInventory(ctx context.Context, in *task.Task, ns, env string, ids []string) (map[string]*agent.Agent, error) {
	req := agent.NewQueryAgentRequest().SetEnabled(true)
	if strings.TrimSpace(env) != "" {
		req.SetEnvName(env)
	}
	req.Namespace = ns
	req.AgentIds = append([]string{}, ids...)
	req.PageSize = uint64(len(ids))
	if req.PageSize < 1 {
		req.PageSize = 20
	}
	if feature := strings.TrimSpace(in.AgentLable["feature"]); feature != "" {
		req.SetFeature(feature)
	}
	set, err := i.QueryAgent(ctx, req)
	if err != nil {
		in.LogError(fmt.Sprintf("查询 Agent 档案失败: %s", err.Error()))
		return nil, err
	}
	out := make(map[string]*agent.Agent, len(set.Items))
	for _, ag := range set.Items {
		if ag != nil {
			out[ag.Id] = ag
		}
	}
	return out, nil
}

func rrOrder(ctx context.Context, ids []string) []string {
	if len(ids) <= 1 {
		return append([]string{}, ids...)
	}
	start, err := scheduler.GetService().SelectBestAgent(ctx, scheduler.NewSelectBestAgentRequest().AddAgentId(ids...))
	if err != nil || strings.TrimSpace(start) == "" {
		return append([]string{}, ids...)
	}
	idx := 0
	for i, id := range ids {
		if id == start {
			idx = i
			break
		}
	}
	out := make([]string, 0, len(ids))
	out = append(out, ids[idx:]...)
	out = append(out, ids[:idx]...)
	return out
}
