package agent

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

func GetRegister() Register {
	return ioc.Controller().Get(APP_NAME).(Register)
}

type Register interface {
	// 注册Agent
	RegisterAgent(context.Context, *AgentRegistryRequest) (*Connection, error)
	// 获取连接
	GetConnection(context.Context, *GetConnectionRequest) (*Connection, error)
	// 关闭连接
	CloseConnection(context.Context, *CloseConnectionRequest) error
	// 心跳上报
	HeartbeatReport(context.Context, *HeartbeatReportRequest) (*HeartbeatReportResponse, error)
	// 服务关闭上下文，用于感知 graceful shutdown
	ShutdownContext() context.Context
	// IsGatewayDraining Upgrade 之前查询，避免 Drain 时仍升成 WS
	IsGatewayDraining() bool
}

func NewHeartbeatReportRequest(agentId string) *HeartbeatReportRequest {
	return &HeartbeatReportRequest{
		AgentId: agentId,
	}
}

type HeartbeatReportRequest struct {
	AgentId string `json:"agent_id" validate:"required" description:"agent Id"`
}

type HeartbeatReportResponse struct {
	Agent *Agent `json:"agent"`
}

func NewCloseConnectionRequest(agentId string) *CloseConnectionRequest {
	return &CloseConnectionRequest{
		GetConnectionRequest: *NewGetConnectionRequest(agentId),
		SkipOffline:          false,
	}
}

type CloseConnectionRequest struct {
	GetConnectionRequest
	// 是否跳过 Presence.Del（本进程 fencing 旧连接时由新注册再 Put）
	SkipOffline bool `json:"skip_offline" description:"是否跳过 Presence.Del（本进程 fencing 旧连接时由新注册再 Put）"`
	// 离线事件 reason：disconnect / kick / drain …
	Reason string `json:"reason,omitempty" description:"离线事件 reason"`
}

func (r *CloseConnectionRequest) SetSkipOffline(skip bool) *CloseConnectionRequest {
	r.SkipOffline = skip
	return r
}

func (r *CloseConnectionRequest) SetReason(reason string) *CloseConnectionRequest {
	r.Reason = reason
	return r
}

func NewGetConnectionRequest(agentId string) *GetConnectionRequest {
	return &GetConnectionRequest{
		AgentId: agentId,
	}
}

type GetConnectionRequest struct {
	AgentId string `json:"agent_id" validate:"required" description:"agent Id"`
}
