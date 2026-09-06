package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"
)

func (i *AgentServiceImpl) Has(agentID string) bool {
	return i.ConnExists(agentID)
}

func (i *AgentServiceImpl) Epoch(agentID string) (int64, bool) {
	i.lock.RLock()
	defer i.lock.RUnlock()
	conn := i.agents[agentID]
	if conn == nil {
		return 0, false
	}
	return conn.Epoch, true
}

func (i *AgentServiceImpl) Write(agentID string, msg *protocol.Message) error {
	return i.WithConn(agentID, func(conn *agent.Connection) error {
		return conn.WriteMessage(msg)
	})
}

func (i *AgentServiceImpl) Drop(agentID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return i.CloseConnection(ctx, agent.NewCloseConnectionRequest(agentID).SetReason("kick"))
}
