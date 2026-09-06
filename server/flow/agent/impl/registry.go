package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/lock"
)

func (i *AgentServiceImpl) checkProtoVer(ver int) error {
	minV, maxV := i.protoRange()
	if ver < minV {
		return agent.NewErrorf(agent.CodeProtoTooOld, "proto_ver=%d min=%d", ver, minV)
	}
	if ver > maxV {
		return agent.NewErrorf(agent.CodeProtoUnsupported, "proto_ver=%d max=%d", ver, maxV)
	}
	return nil
}

func (i *AgentServiceImpl) protoRange() (int, int) {
	minV := i.MinAgentProto
	maxV := i.MaxAgentProto
	if minV <= 0 {
		minV = 2
	}
	if maxV <= 0 {
		maxV = 2
	}
	return minV, maxV
}

func featuresCSV(a *agent.Agent) string {
	if a == nil {
		return ""
	}
	return strings.Join(a.Features, ",")
}

// RegisterAgent implements agent.Register.
func (i *AgentServiceImpl) RegisterAgent(ctx context.Context, in *agent.AgentRegistryRequest) (*agent.Connection, error) {
	if err := i.rejectIfGatewayDraining(); err != nil {
		return nil, err
	}
	if in.ProtoVer == 0 {
		in.ProtoVer = 2
	}
	if err := i.checkProtoVer(in.ProtoVer); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	agentLock := lock.L().New(in.AgentId, time.Duration(i.RegistryLockTimeoutSeconds)*time.Second)
	if err := agentLock.TryLock(ctx); err != nil {
		return nil, exception.NewInternalServerError("获取Agent注册锁失败: %s", err)
	}
	defer agentLock.UnLock(ctx)

	ins, err := i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(in.AgentId))
	if err != nil {
		if exception.IsNotFoundError(err) {
			return nil, exception.NewUnauthorized("%s", agent.NewError(agent.CodeInvNotFound, "unauthorized").Error())
		}
		return nil, err
	}
	if err := ins.ValidateKey(in.AgentId, in.AgentKey); err != nil {
		i.log.Error().Msgf("agent %s key error: %s", ins.Name, err)
		return nil, exception.NewUnauthorized("%s", agent.NewError(agent.CodeInvKeyMismatch, "unauthorized").Error())
	}

	hasMemoryConn := i.ConnExists(in.AgentId)
	if hasMemoryConn {
		i.log.Info().Msgf("Agent %s 已存在本进程连接，fencing 关闭旧连接", in.AgentId)
		req := agent.NewCloseConnectionRequest(in.AgentId).
			SetSkipOffline(true)
		_ = i.CloseConnection(ctx, req)
	}

	in.SetRegistryAt(time.Now())
	in.SetNodeName(i.NodeName)

	conn := agent.NewConnection(in.GetWebSocketConn(), ins)
	conn.OnDump = func(ids []string) {
		dctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := task.GetService().Reconcile(dctx, ins.Id, ids); err != nil {
			i.log.Warn().Str("agent_id", ins.Id).Err(err).Msg("Dump Reconcile 失败")
		}
	}
	i.AddConn(conn)

	var registerErr error
	defer func() {
		if registerErr != nil {
			rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			i.DelConn(in.AgentId)
			if conn.Epoch > 0 {
				_ = i.presence.Del(rollbackCtx, in.AgentId, conn.Epoch)
			}
		}
	}()

	sess, err := i.presence.Put(ctx, &presence.Session{
		AgentID:     ins.Id,
		Namespace:   ins.Namespace,
		NodeID:      i.NodeName,
		Env:         ins.Env(),
		MaxRunning:  ins.GetMaxRunningTasks(),
		Features:    featuresCSV(ins),
		ProtoVer:    in.ProtoVer,
		Indexed:     ins.IsEnabled(),
		ConnectedAt: time.Now(),
	})
	if err != nil {
		registerErr = err
		return nil, err
	}
	conn.Epoch = sess.Epoch

	conn.StartMessageLoop(i.shutdownCtx)

	identity := agent.AgentRegistryInfo{
		HostName:     in.HostName,
		Address:      in.Address,
		AgentVersion: in.AgentVersion,
		RegistryAt:   in.RegistryAt,
	}
	registerErr = datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Updates(&identity).Error
	if registerErr != nil {
		return nil, registerErr
	}

	if err := i.persistEncCapability(ctx, ins, in); err != nil {
		i.log.Warn().Err(err).Str("agent_id", ins.Id).Msg("写入 Agent 加密能力 metadata 失败")
	} else if refreshed, e := i.DescribeAgent(ctx, agent.NewDescribeAgentRequestById(ins.Id)); e == nil && refreshed != nil {
		conn.Agent = refreshed
	}
	i.invalidateAgentCache(ctx, ins.Id, ins.Name)
	i.log.Info().Str("agent_id", ins.Id).Int64("epoch", conn.Epoch).Bool("enabled", ins.IsEnabled()).Msg("Agent 已登记 Presence session")
	i.recordAgentPresenceEvent(ctx, event.TypeAgentOnline, ins, ins.Id, ins.Name, ins.Namespace, i.NodeName, conn.Epoch, "register")
	i.subscribeCmd(ins.Id)
	i.armDumpTimeout(conn)
	if ins.IsEnabled() {
		n := 1
		if ins.GetMaxRunningTasks() > 0 {
			n = ins.GetMaxRunningTasks()
		}
		go func(ns, env string, limit int) {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			if _, err := task.GetService().WakeQueued(ctx, ns, env, limit); err != nil {
				i.log.Warn().Str("agent_id", ins.Id).Str("env", env).Err(err).Msg("上线 WakeQueued 失败")
			}
		}(ins.Namespace, ins.Env(), n)
	}
	return conn, nil
}

func (i *AgentServiceImpl) persistEncCapability(ctx context.Context, ins *agent.Agent, in *agent.AgentRegistryRequest) error {
	if ins == nil || in == nil {
		return nil
	}
	meta := map[string]string{}
	for k, v := range ins.Metadata {
		meta[k] = v
	}
	if in.EncReady {
		meta[agent.MetaEncReady] = "true"
	} else {
		meta[agent.MetaEncReady] = "false"
	}
	if kid := strings.TrimSpace(in.EncKid); kid != "" {
		meta[agent.MetaEncReportedKid] = kid
	} else {
		delete(meta, agent.MetaEncReportedKid)
	}
	return datasource.DBFromCtx(ctx).Model(&agent.Agent{}).Where("id = ?", ins.Id).
		Update("metadata", meta).Error
}

func (i *AgentServiceImpl) GetConnection(ctx context.Context, in *agent.GetConnectionRequest) (*agent.Connection, error) {
	i.lock.RLock()
	conn := i.agents[in.AgentId]
	i.lock.RUnlock()
	if conn == nil {
		return nil, exception.NewNotFound("agent %s connection not found", in.AgentId)
	}
	return conn, nil
}

// CloseConnection Kick：关连接 + Del session（epoch 匹配才删）。
func (i *AgentServiceImpl) CloseConnection(ctx context.Context, in *agent.CloseConnectionRequest) error {
	conn := i.GetAndRemoveConn(in.AgentId)
	if conn == nil {
		return nil
	}
	i.unsubscribeCmd(in.AgentId)

	err := conn.Close()
	if err != nil {
		i.log.Error().Msgf("agent %s connection close error, %s", in.AgentId, err)
	}

	if !in.SkipOffline {
		if err := i.presence.Del(ctx, conn.Agent.Id, conn.Epoch); err != nil {
			i.log.Error().Err(err).Str("agent_id", conn.Agent.Id).Msg("Presence.Del 失败")
			return err
		}
		i.invalidateAgentCache(ctx, conn.Agent.Id, conn.Agent.Name)
		name, ns := "", ""
		if conn.Agent != nil {
			name = conn.Agent.Name
			ns = conn.Agent.Namespace
		}
		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			reason = "disconnect"
		}
		i.recordAgentPresenceEvent(ctx, event.TypeAgentOffline, conn.Agent, conn.Agent.Id, name, ns, i.NodeName, conn.Epoch, reason)
	}

	i.log.Info().Msgf("agent %s 连接已关闭 epoch=%d", in.AgentId, conn.Epoch)
	return nil
}

func (i *AgentServiceImpl) armDumpTimeout(conn *agent.Connection) {
	if conn == nil || conn.Agent == nil {
		return
	}
	wait := time.Duration(i.ReconnectDumpTimeoutSec) * time.Second
	if wait <= 0 {
		wait = 5 * time.Second
	}
	agentID := conn.Agent.Id
	epoch := conn.Epoch
	time.AfterFunc(wait, func() {
		i.lock.RLock()
		live := i.agents[agentID]
		i.lock.RUnlock()
		if live == nil || live.Epoch != epoch {
			return
		}
		if !live.SettleDump() {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		i.log.Warn().Str("agent_id", agentID).Int64("epoch", epoch).Msg("Put 后无 Dump，按 dump=[] 回收")
		if err := task.GetService().Reconcile(ctx, agentID, nil); err != nil {
			i.log.Warn().Str("agent_id", agentID).Err(err).Msg("空 Dump Reconcile 失败")
		}
	})
}
