package dispatch

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
)

// TestDispatchStaleLocalSessionIsQueuedNotFatal 会话键说「本节点持有」但本进程已无连接
// （平台重启/崩溃后的窗口）⇒ 必须按「无在线会话」返回（可排队等重连 ✓），
// 而不是降级走 Fabric 把含未密封 Secret 的载荷硬失败 ✗。
// 真实代价（2026-10-07）：重启后约 60s 内集群 Agent 下发 100% 硬失败 ⇒「集群通道不可用」。
func TestDispatchStaleLocalSessionIsQueuedNotFatal(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 1, Namespace: "ns"}},
		Gateway:  &fakeGW{}, // 无本地连接
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Namespace: "ns", Message: runMsg(), Unsealed: true})
	if out != NoSession {
		t.Fatalf("out=%s, want %s", out, NoSession)
	}
	if agent.CodeOf(err) != agent.CodePresenceNoSession {
		t.Fatalf("code=%s, want %s（要能进 wait_reason=no_agent 排队，而不是把任务判死）", agent.CodeOf(err), agent.CodePresenceNoSession)
	}
}

// TestDispatchForeignNodeStillForbidden 跨节点 + 未密封 Secret ⇒ 仍必须拒绝 ✓（安全不变量不得松动）。
func TestDispatchForeignNodeStillForbidden(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw2", Epoch: 1, Namespace: "ns"}},
		Gateway:  &fakeGW{},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Namespace: "ns", Message: runMsg(), Unsealed: true})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchUnsealedForbidden {
		t.Fatalf("out=%s err=%v", out, err)
	}
}
