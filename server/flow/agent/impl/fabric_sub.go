package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent/dispatch"

	"github.com/infraboard/mcube/v2/ioc/config/bus"
)

func (i *AgentServiceImpl) subscribeCmd(agentID string) {
	i.unsubscribeCmd(agentID)
	sub, err := bus.GetService().Subscribe(context.Background(), dispatch.CmdSubject(agentID), func(e *bus.Event) {
		if e == nil {
			return
		}
		i.dispatcher.HandleFabric(i.shutdownCtx, e.Data)
	})
	if err != nil {
		i.log.Error().Str("agent_id", agentID).Err(err).Msg("订阅 cmd.{id} 失败")
		return
	}
	i.lock.Lock()
	if i.cmdSubs == nil {
		i.cmdSubs = map[string]bus.Subscription{}
	}
	i.cmdSubs[agentID] = sub
	i.lock.Unlock()
	i.log.Info().Str("agent_id", agentID).Str("subject", dispatch.CmdSubject(agentID)).Msg("已订阅定点投递")
}

func (i *AgentServiceImpl) unsubscribeCmd(agentID string) {
	i.lock.Lock()
	var sub bus.Subscription
	if i.cmdSubs != nil {
		sub = i.cmdSubs[agentID]
		delete(i.cmdSubs, agentID)
	}
	i.lock.Unlock()
	if sub != nil {
		_ = sub.Unsubscribe()
	}
}
