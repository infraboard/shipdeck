package handlers

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
	"fmt"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&AgentAuthHandler{})
}

type AgentAuthHandler struct {
	log *zerolog.Logger

	ioc.ObjectImpl
}

func (h *AgentAuthHandler) Init() error {
	// 注册消息处理器
	protocol.RegisterMessageHandler(protocol.MSG_TYPE_AUTH, h)

	h.log = log.Sub(h.Name())
	return nil
}

func (h *AgentAuthHandler) Name() string {
	return "agent_auth_handler"
}

// handleTaskResult 处理任务结果
func (h *AgentAuthHandler) HandleMessage(ctx context.Context, req *protocol.Message) error {
	switch req.GetMessageType() {
	case protocol.MSG_TYPE_AUTH:
		fmt.Println(string(req.Headers))
		fmt.Println(string(req.Body))
		return nil
	default:
		return fmt.Errorf("不支持的消息类型: %s", req.GetMessageType())
	}
}

// func (h *AgentAuthHandler) handleAuth(ctx context.Context, auth *agent.AuthMessage) {
// 	h.log.Info().Str("agent_id", auth.AgentID).Str("auth_token", auth.AuthToken).Msg("认证成功")
// }
