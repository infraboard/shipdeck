package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

const (
	rebalanceSkipBusy           = "busy"
	rebalanceSkipDraining       = "agent_draining"
	rebalanceSkipCooldown        = "cooldown"
	rebalanceSkipMaxAge         = "max_age"
	rebalanceSkipOccupancyDrift = "occupancy_drift"
	rebalanceSkipEnvLastIdle    = "env_last_idle"
	rebalanceSkipBatchFull      = "batch_full"
	rebalanceSelectIdle         = "idle"
)

// Rebalance 从最胖（或指定）Gateway 上 Kick 空闲连接（§8.5）。不指定目标副本；周期器未落地。
func (i *AgentServiceImpl) Rebalance(ctx context.Context, in *agent.RebalanceRequest) (*agent.RebalanceResult, error) {
	if in == nil {
		in = &agent.RebalanceRequest{}
	}
	ns := strings.TrimSpace(in.Namespace)
	batchK := in.BatchK
	if batchK <= 0 {
		batchK = i.RebalanceBatchK
	}
	if batchK <= 0 {
		batchK = agent.RebalanceBatchKDefault
	}
	out := &agent.RebalanceResult{
		DryRun:   in.DryRun,
		BatchK:   batchK,
		Selected: []*agent.RebalanceCandidate{},
		Skipped:  []*agent.RebalanceCandidate{},
		Kicked:   []string{},
		Errors:   map[string]string{},
	}

	board, err := i.GatewayBoard(ctx, ns)
	if err != nil {
		return nil, err
	}
	source := pickRebalanceSource(board, strings.TrimSpace(in.NodeID))
	if source == nil {
		return out, nil
	}
	out.SourceNode = source.NodeID

	sessionsByEnv := countIdleByEnv(board)
	now := time.Now()
	cooldown := time.Duration(i.RebalanceCooldownSec) * time.Second
	if cooldown <= 0 {
		cooldown = time.Duration(agent.RebalanceCooldownSecDefault) * time.Second
	}
	maxAge := time.Duration(i.RebalanceMaxAgeSec) * time.Second

	type scored struct {
		ag     *agent.GatewayBoardAgent
		reason string
	}
	var candidates []scored
	for _, ag := range source.Agents {
		if ag == nil {
			continue
		}
		cand := &agent.RebalanceCandidate{
			AgentID: ag.AgentID,
			Name:    ag.Name,
			NodeID:  source.NodeID,
			Env:     ag.Env,
		}
		reason, ok := i.rebalanceIdleReason(ctx, ag, now, cooldown, maxAge)
		if !ok {
			cand.Reason = reason
			out.Skipped = append(out.Skipped, cand)
			continue
		}
		candidates = append(candidates, scored{ag: ag, reason: reason})
	}
	sort.SliceStable(candidates, func(a, b int) bool {
		ca, cb := candidates[a].ag, candidates[b].ag
		if !ca.ConnectedAt.Equal(cb.ConnectedAt) {
			return ca.ConnectedAt.Before(cb.ConnectedAt)
		}
		return ca.AgentID < cb.AgentID
	})

	takenEnv := map[string]int{}
	for _, c := range candidates {
		ag := c.ag
		cand := &agent.RebalanceCandidate{
			AgentID: ag.AgentID,
			Name:    ag.Name,
			NodeID:  source.NodeID,
			Env:     ag.Env,
			Reason:  c.reason,
		}
		if len(out.Selected) >= batchK {
			cand.Reason = rebalanceSkipBatchFull
			out.Skipped = append(out.Skipped, cand)
			continue
		}
		envKey := envKeyOf(ag.Env)
		// 禁止一批内踢光某 env 的全部空闲；仅 1 个空闲时仍可踢（人工扩容场景）
		idleN := sessionsByEnv[envKey]
		if idleN > 1 && idleN-takenEnv[envKey] <= 1 {
			cand.Reason = rebalanceSkipEnvLastIdle
			out.Skipped = append(out.Skipped, cand)
			continue
		}
		out.Selected = append(out.Selected, cand)
		takenEnv[envKey]++
	}

	if in.DryRun || len(out.Selected) == 0 {
		return out, nil
	}
	for _, cand := range out.Selected {
		if err := i.Kick(ctx, cand.AgentID); err != nil {
			out.Errors[cand.AgentID] = err.Error()
			i.log.Warn().Str("agent_id", cand.AgentID).Err(err).Msg("再均衡 Kick 失败")
			continue
		}
		out.Kicked = append(out.Kicked, cand.AgentID)
		i.log.Info().
			Str("agent_id", cand.AgentID).
			Str("from_node", out.SourceNode).
			Msg("再均衡 Kick 空闲连接")
	}
	return out, nil
}

func (i *AgentServiceImpl) rebalanceIdleReason(
	ctx context.Context,
	ag *agent.GatewayBoardAgent,
	now time.Time,
	cooldown, maxAge time.Duration,
) (string, bool) {
	if ag.Draining {
		return rebalanceSkipDraining, false
	}
	if !ag.ConnectedAt.IsZero() && now.Sub(ag.ConnectedAt) < cooldown {
		return rebalanceSkipCooldown, false
	}
	if maxAge > 0 {
		if ag.ConnectedAt.IsZero() || now.Sub(ag.ConnectedAt) < maxAge {
			return rebalanceSkipMaxAge, false
		}
	}
	running, err := i.presence.Running(ctx, ag.AgentID)
	if err != nil {
		return err.Error(), false
	}
	occ, err := occupyingCount(ctx, ag.AgentID)
	if err != nil {
		return err.Error(), false
	}
	if running != occ {
		return rebalanceSkipOccupancyDrift, false
	}
	if running > 0 || occ > 0 {
		return rebalanceSkipBusy, false
	}
	return rebalanceSelectIdle, true
}

func pickRebalanceSource(board *agent.GatewayBoard, wantNode string) *agent.GatewayBoardNode {
	if board == nil {
		return nil
	}
	wantNode = strings.TrimSpace(wantNode)
	var best *agent.GatewayBoardNode
	for _, gw := range board.Gateways {
		if gw == nil {
			continue
		}
		if gw.ProcessDraining {
			continue
		}
		if wantNode != "" {
			if gw.NodeID == wantNode {
				return gw
			}
			continue
		}
		if len(gw.Agents) == 0 {
			continue
		}
		if best == nil || len(gw.Agents) > len(best.Agents) {
			best = gw
			continue
		}
		if len(gw.Agents) == len(best.Agents) && gw.NodeID < best.NodeID {
			best = gw
		}
	}
	if wantNode != "" {
		return nil
	}
	return best
}

func countIdleByEnv(board *agent.GatewayBoard) map[string]int {
	out := map[string]int{}
	if board == nil {
		return out
	}
	for _, gw := range board.Gateways {
		if gw == nil || gw.ProcessDraining {
			continue
		}
		for _, ag := range gw.Agents {
			if ag == nil || ag.Draining || ag.Running > 0 {
				continue
			}
			out[envKeyOf(ag.Env)]++
		}
	}
	return out
}

func envKeyOf(env string) string {
	env = strings.TrimSpace(env)
	if env == "" {
		return "(none)"
	}
	return env
}
