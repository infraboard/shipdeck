package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"time"
)

func (i *AgentServiceImpl) HeartbeatReport(ctx context.Context, in *agent.HeartbeatReportRequest) (*agent.HeartbeatReportResponse, error) {
	var response *agent.HeartbeatReportResponse
	err := i.WithConn(in.AgentId, func(conn *agent.Connection) error {
		err := i.presence.Touch(ctx, in.AgentId, conn.Epoch)
		if err != nil {
			switch agent.CodeOf(err) {
			case agent.CodePresenceNoSession:
				gone, goneErr := i.presence.IsGone(ctx, in.AgentId)
				if goneErr == nil && gone {
					i.log.Warn().Str("agent_id", in.AgentId).Msg("session 已 Kick，拒绝心跳再 Put")
					_ = i.CloseConnection(ctx, agent.NewCloseConnectionRequest(in.AgentId).SetSkipOffline(true))
					return err
				}
				sess, putErr := i.presence.Put(ctx, &presence.Session{
					AgentID:     conn.Agent.Id,
					Namespace:   conn.Agent.Namespace,
					NodeID:      i.NodeName,
					Env:         conn.Agent.Env(),
					MaxRunning:  conn.Agent.GetMaxRunningTasks(),
					Features:    featuresCSV(conn.Agent),
					ProtoVer:    2,
					Indexed:     conn.Agent.IsEnabled(),
					ConnectedAt: time.Now(),
				})
				if putErr != nil {
					return putErr
				}
				conn.Epoch = sess.Epoch
				i.log.Warn().Str("agent_id", in.AgentId).Int64("epoch", sess.Epoch).Msg("session 丢失，已再 Put")
			case agent.CodeDispatchStaleNode:
				i.log.Warn().Str("agent_id", in.AgentId).Int64("epoch", conn.Epoch).Msg("epoch 落后，fencing 关闭本连接")
				go func() {
					cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					_ = i.CloseConnection(cctx, agent.NewCloseConnectionRequest(in.AgentId).SetSkipOffline(true))
				}()
				return err
			default:
				return err
			}
		}
		agentCopy := &agent.Agent{}
		*agentCopy = *conn.Agent
		response = &agent.HeartbeatReportResponse{Agent: agentCopy}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return response, nil
}
