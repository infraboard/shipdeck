package dispatch

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/bus"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&Service{
		AckWaitSec: defaultAckWaitSec,
	})
}

var _ Dispatcher = (*Service)(nil)

type Service struct {
	ioc.ObjectImpl
	AckWaitSec int `json:"dispatch_ack_timeout_sec" toml:"dispatch_ack_timeout_sec" yaml:"dispatch_ack_timeout_sec"`

	NodeID string `json:"-" toml:"-" yaml:"-"`

	presence   SessionSource
	gateway    Gateway
	bus        Publisher
	log        *zerolog.Logger
	ackWaitDur time.Duration
}

func (s *Service) Name() string {
	return APP_NAME
}

func (s *Service) Init() error {
	if s.AckWaitSec <= 0 {
		s.AckWaitSec = defaultAckWaitSec
	}
	s.log = log.Sub(s.Name())
	return nil
}

func New(opts Options) *Service {
	wait := opts.AckWait
	if wait <= 0 {
		wait = time.Duration(defaultAckWaitSec) * time.Second
	}
	return &Service{
		AckWaitSec: int(wait / time.Second),
		ackWaitDur: wait,
		NodeID:     opts.NodeID,
		presence:   opts.Presence,
		gateway:    opts.Gateway,
		bus:        opts.Bus,
		log:        log.Sub(APP_NAME),
	}
}

func (s *Service) Bind(nodeID string, src SessionSource, gw Gateway) {
	s.NodeID = nodeID
	s.presence = src
	s.gateway = gw
}

func (s *Service) ackWait() time.Duration {
	if s.ackWaitDur > 0 {
		return s.ackWaitDur
	}
	if s.AckWaitSec <= 0 {
		return time.Duration(defaultAckWaitSec) * time.Second
	}
	return time.Duration(s.AckWaitSec) * time.Second
}

func (s *Service) sessions() SessionSource {
	if s.presence != nil {
		return s.presence
	}
	return nil
}

func (s *Service) Dispatch(ctx context.Context, agentID string, cmd Command) (Outcome, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return WriteFail, agent.NewError(agent.CodePresenceNoSession, "agent_id required")
	}
	if cmd.Message == nil && cmd.Kind != KindKick {
		return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, "empty frame")
	}
	if strings.TrimSpace(cmd.CorrID) == "" {
		cmd.CorrID = uuid.NewString()
	}
	src := s.sessions()
	if src == nil {
		return WriteFail, agent.NewError(agent.CodePresenceUnavailable, "presence not bound")
	}
	sess, err := src.Get(ctx, agentID)
	if err != nil {
		return WriteFail, err
	}
	if sess == nil {
		return NoSession, agent.NewError(agent.CodeDispatchNoSession, "no session")
	}
	if ns := strings.TrimSpace(cmd.Namespace); ns != "" && strings.TrimSpace(sess.Namespace) != "" && sess.Namespace != ns {
		allow := strings.TrimSpace(cmd.AllowPlatformNS)
		if allow == "" || sess.Namespace != allow {
			return WriteFail, agent.NewError(agent.CodeDispatchNSMismatch, "session namespace mismatch")
		}
	}
	cmd.Epoch = sess.Epoch

	// 会话键声称「本节点持有」，但本进程已经没有这条连接 ⇒ 旧连接已断
	// （平台重启 / 崩溃后会话键尚未过期）。
	//
	// 此时**不得**降级走 Fabric ✗：含未密封 Secret 的载荷会在 Fabric 上被
	// DISPATCH_UNSEALED_FORBIDDEN 硬失败，把任务直接判死 ✗（真实代价 2026-10-07：
	// 平台重启后约 60s 内集群 Agent 下发 100% 硬失败 ⇒「集群通道不可用」）。
	// 按「无在线会话」返回（PRESENCE_NO_SESSION ⇒ L5 写 wait_reason=no_agent 排队 ✓），
	// Agent 重连后由 Wake 排空 ✓。
	if sess.NodeID == s.NodeID && (s.gateway == nil || !s.gateway.Has(agentID)) {
		return NoSession, agent.NewError(agent.CodePresenceNoSession, "session bound to this node but no live connection")
	}

	local := s.gateway != nil && sess.NodeID == s.NodeID && s.gateway.Has(agentID)
	if local {
		ep, ok := s.gateway.Epoch(agentID)
		if !ok || ep != sess.Epoch {
			return Stale, agent.NewError(agent.CodeDispatchStaleNode, "local epoch mismatch")
		}
		if cmd.Kind == KindKick {
			if err := s.gateway.Drop(agentID); err != nil {
				return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, err.Error())
			}
			return Acked, nil
		}
		if cmd.Message == nil {
			return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, "empty frame")
		}
		if err := s.gateway.Write(agentID, cmd.Message); err != nil {
			return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, err.Error())
		}
		return Acked, nil
	}

	if cmd.Unsealed {
		return WriteFail, agent.NewError(agent.CodeDispatchUnsealedForbidden, "unsealed secret cannot leave this node")
	}
	return s.dispatchFabric(ctx, agentID, cmd)
}

type Envelope struct {
	CorrID    string            `json:"corr_id"`
	Kind      string            `json:"kind"`
	Epoch     int64             `json:"epoch"`
	AgentID   string            `json:"agent_id"`
	Namespace string            `json:"namespace"`
	Message   *protocol.Message `json:"message"`
}

func (s *Service) dispatchFabric(ctx context.Context, agentID string, cmd Command) (Outcome, error) {
	env := Envelope{
		CorrID:    cmd.CorrID,
		Kind:      cmd.Kind,
		Epoch:     cmd.Epoch,
		AgentID:   agentID,
		Namespace: cmd.Namespace,
		Message:   cmd.Message,
	}
	data, err := json.Marshal(env)
	if err != nil {
		return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, err.Error())
	}
	if err := s.publish(ctx, CmdSubject(agentID), data); err != nil {
		return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, err.Error())
	}
	return s.waitAck(ctx, cmd.CorrID)
}

func (s *Service) publish(ctx context.Context, subject string, data []byte) error {
	if s.bus != nil {
		return s.bus.Publish(ctx, subject, data)
	}
	return bus.GetService().Publish(ctx, &bus.Event{Subject: subject, Data: data})
}

func (s *Service) waitAck(ctx context.Context, corrID string) (Outcome, error) {
	wait := s.ackWait()
	res, err := redis.Client().BLPop(ctx, wait, ackKey(corrID)).Result()
	if err != nil {
		return AckTimeout, agent.NewError(agent.CodeDispatchAckTimeout, err.Error())
	}
	if len(res) < 2 {
		return AckTimeout, agent.NewError(agent.CodeDispatchAckTimeout, "empty ack")
	}
	switch res[1] {
	case "acked":
		return Acked, nil
	case "stale":
		return Stale, agent.NewError(agent.CodeDispatchStaleNode, "holder epoch mismatch")
	default:
		return WriteFail, agent.NewError(agent.CodeDispatchWriteFail, res[1])
	}
}

func (s *Service) HandleFabric(ctx context.Context, data []byte) {
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		if s.log != nil {
			s.log.Error().Err(err).Msg("解析 Fabric 命令失败")
		}
		return
	}
	ack := "write_fail"
	defer s.pushAck(context.Background(), env.CorrID, &ack)
	if s.gateway == nil || !s.gateway.Has(env.AgentID) {
		return
	}
	ep, ok := s.gateway.Epoch(env.AgentID)
	if !ok || (env.Epoch != 0 && ep != env.Epoch) {
		ack = "stale"
		return
	}
	if env.Kind == KindKick {
		if err := s.gateway.Drop(env.AgentID); err != nil {
			if s.log != nil {
				s.log.Error().Str("agent_id", env.AgentID).Err(err).Msg("Fabric Kick Drop 失败")
			}
			return
		}
		ack = "acked"
		return
	}
	if env.Message == nil {
		return
	}
	if err := s.gateway.Write(env.AgentID, env.Message); err != nil {
		if s.log != nil {
			s.log.Error().Str("agent_id", env.AgentID).Str("corr_id", env.CorrID).Err(err).Msg("Fabric 写出失败")
		}
		return
	}
	ack = "acked"
}

func (s *Service) pushAck(ctx context.Context, corrID string, ack *string) {
	if strings.TrimSpace(corrID) == "" {
		return
	}
	key := ackKey(corrID)
	_ = redis.Client().LPush(ctx, key, *ack).Err()
	_ = redis.Client().Expire(ctx, key, time.Duration(ackTTLSec)*time.Second).Err()
}
