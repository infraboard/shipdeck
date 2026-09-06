package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

func (i *AgentServiceImpl) DrainGateway(_ context.Context, on bool) error {
	i.gwDraining.Store(on)
	if i.log != nil {
		i.log.Info().Bool("on", on).Msg("Gateway Drain")
	}
	return nil
}

func (i *AgentServiceImpl) GatewaySelf(_ context.Context) *agent.GatewaySelf {
	timeout := i.GatewayDrainTimeoutSec
	if timeout <= 0 {
		timeout = agent.GatewayDrainTimeoutSec
	}
	return &agent.GatewaySelf{
		NodeID:          i.NodeName,
		LocalWS:         i.localConnCount(),
		Draining:        i.gwDraining.Load(),
		DrainTimeoutSec: timeout,
	}
}

func (i *AgentServiceImpl) localConnCount() int {
	i.lock.RLock()
	defer i.lock.RUnlock()
	return len(i.agents)
}

func (i *AgentServiceImpl) IsGatewayDraining() bool {
	return i.gwDraining.Load()
}

func (i *AgentServiceImpl) rejectIfGatewayDraining() error {
	if i.gwDraining.Load() {
		return agent.NewError(agent.CodeGWDraining, "gateway draining")
	}
	return nil
}

func (i *AgentServiceImpl) OnPreStop(ctx context.Context) error {
	i.log.Info().Msg("Gateway Drain：拒新注册，等待已有连接排空")
	if i.shutdownCancel != nil {
		i.shutdownCancel()
	}
	_ = i.DrainGateway(ctx, true)
	timeout := time.Duration(i.GatewayDrainTimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = time.Duration(agent.GatewayDrainTimeoutSec) * time.Second
	}
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for i.localConnCount() > 0 && time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			i.log.Warn().Msg("OnPreStop 被取消，Kick 剩余连接")
			closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			i.closeAllConnections(closeCtx)
			cancel()
			return ctx.Err()
		case <-ticker.C:
		}
	}
	left := i.localConnCount()
	if left > 0 {
		i.log.Warn().Int("left", left).Msg("Drain 超时，Kick 剩余连接")
	}
	i.closeAllConnections(ctx)
	return nil
}

func (i *AgentServiceImpl) Close(ctx context.Context) {
	i.closeAllConnections(ctx)
}

func (i *AgentServiceImpl) closeAllConnections(ctx context.Context) {
	i.lock.RLock()
	agentIds := make([]string, 0, len(i.agents))
	for id := range i.agents {
		agentIds = append(agentIds, id)
	}
	i.lock.RUnlock()

	for _, id := range agentIds {
		req := agent.NewCloseConnectionRequest(id)
		if err := i.CloseConnection(ctx, req); err != nil {
			i.log.Warn().Err(err).Str("agent_id", id).Msg("关闭 Agent 连接失败")
		}
	}
}

func (i *AgentServiceImpl) ShutdownContext() context.Context {
	return i.shutdownCtx
}
