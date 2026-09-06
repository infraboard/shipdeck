package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/event"
)

// recordAgentPresenceEvent 记录 Presence 真上线/真离线（Register Put / Del）。
// 心跳 Touch、fencing SkipOffline、Redis 闪断再 Put 不写事件，避免刷屏。
func (i *AgentServiceImpl) recordAgentPresenceEvent(
	ctx context.Context,
	typ string,
	ins *agent.Agent,
	agentID string,
	name string,
	namespace string,
	nodeID string,
	epoch int64,
	reason string,
) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" || typ == "" {
		return
	}
	if ins != nil {
		if name == "" {
			name = ins.Name
		}
		if namespace == "" {
			namespace = ins.Namespace
		}
	}
	if name == "" {
		name = agentID
	}
	if nodeID == "" {
		nodeID = i.NodeName
	}
	msg := reason
	if typ == event.TypeAgentOnline {
		msg = fmt.Sprintf("上线 node=%s epoch=%d", nodeID, epoch)
		if reason != "" && reason != "register" {
			msg = fmt.Sprintf("%s (%s)", msg, reason)
		}
	} else if typ == event.TypeAgentOffline {
		msg = fmt.Sprintf("离线 node=%s epoch=%d", nodeID, epoch)
		if reason != "" {
			msg = fmt.Sprintf("%s (%s)", msg, reason)
		}
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(namespace).
		SetOperator(nodeID).
		SetType(typ).
		SetResourceKind(event.ResourceKindAgent).
		SetResourceName(name).
		SetMessage(msg).
		SetReason(reason).
		SetLabel(event.LabelAgentID, agentID).
		SetMeta("node_id", nodeID).
		SetMeta("epoch", strconv.FormatInt(epoch, 10)).
		SetStoragePriority(event.StoragePriorityMedium))
}
