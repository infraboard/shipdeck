package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"

	"github.com/alicebob/miniredis/v2"
	mcuberedis "github.com/infraboard/mcube/v2/ioc/config/redis"
)

type fakePresence struct {
	sess *presence.Session
	err  error
}

func (f *fakePresence) Get(context.Context, string) (*presence.Session, error) {
	return f.sess, f.err
}

type fakeGW struct {
	has      bool
	epoch    int64
	writeErr error
	wrote    int
}

func (f *fakeGW) Has(string) bool            { return f.has }
func (f *fakeGW) Epoch(string) (int64, bool) { return f.epoch, f.has }
func (f *fakeGW) Write(string, *protocol.Message) error {
	f.wrote++
	return f.writeErr
}
func (f *fakeGW) Drop(string) error {
	f.has = false
	return nil
}

type fakeBus struct {
	fn func(subject string, data []byte) error
}

func (f *fakeBus) Publish(_ context.Context, subject string, data []byte) error {
	if f.fn != nil {
		return f.fn(subject, data)
	}
	return nil
}

var testRedisMu sync.Mutex

func testRedis(t *testing.T) {
	t.Helper()
	testRedisMu.Lock()
	t.Cleanup(testRedisMu.Unlock)
	mr := miniredis.RunT(t)
	cfg := mcuberedis.Get()
	cfg.Endpoints = []string{mr.Addr()}
	cfg.Trace = false
	cfg.Metric = false
	if err := cfg.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cfg.Close(context.Background()) })
}

func runMsg() *protocol.Message {
	return protocol.NewMessage(protocol.MSG_TYPE_TASK_RUN)
}

func TestDispatchLocalAcked(t *testing.T) {
	gw := &fakeGW{has: true, epoch: 3}
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 3, Namespace: "ns"}},
		Gateway:  gw,
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Namespace: "ns", Message: runMsg()})
	if err != nil || out != Acked || gw.wrote != 1 {
		t.Fatalf("out=%s err=%v wrote=%d", out, err, gw.wrote)
	}
}

func TestDispatchLocalWriteFail(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 1}},
		Gateway:  &fakeGW{has: true, epoch: 1, writeErr: errors.New("ws closed")},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Message: runMsg()})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchWriteFail {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestDispatchNoSession(t *testing.T) {
	d := New(Options{NodeID: "gw1", Presence: &fakePresence{}, Gateway: &fakeGW{}})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Message: runMsg()})
	if out != NoSession || agent.CodeOf(err) != agent.CodeDispatchNoSession {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestDispatchNSMismatch(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 3, Namespace: "system"}},
		Gateway:  &fakeGW{has: true, epoch: 3},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Namespace: "default", Message: runMsg()})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchNSMismatch {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestDispatchAllowPlatformNS(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 1, Namespace: "system"}},
		Gateway:  &fakeGW{has: true, epoch: 1},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{
		Kind: KindRun, Namespace: "ns-shop", AllowPlatformNS: "system", Message: runMsg(),
	})
	if err != nil || out != Acked {
		t.Fatalf("platform allow: out=%s err=%v", out, err)
	}
}

func TestDispatchUnsealedForbiddenOnFabric(t *testing.T) {
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw2", Epoch: 1}},
		Gateway:  &fakeGW{},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Message: runMsg(), Unsealed: true})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchUnsealedForbidden {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestDispatchFabricAcked(t *testing.T) {
	testRedis(t)
	d := New(Options{
		NodeID:   "gw1",
		AckWait:  2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw2", Epoch: 4}},
		Gateway:  &fakeGW{},
		Bus: &fakeBus{fn: func(subject string, data []byte) error {
			if subject != CmdSubject("a1") {
				t.Fatalf("subject %s", subject)
			}
			go func() {
				_ = mcuberedis.Client().LPush(context.Background(), ackKey("corr-1"), "acked").Err()
			}()
			return nil
		}},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, CorrID: "corr-1", Message: runMsg()})
	if err != nil || out != Acked {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestDispatchFabricAckTimeout(t *testing.T) {
	testRedis(t)
	d := New(Options{
		NodeID:   "gw1",
		AckWait:  50 * time.Millisecond,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw2", Epoch: 1}},
		Gateway:  &fakeGW{},
		Bus:      &fakeBus{},
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindRun, Message: runMsg()})
	if out != AckTimeout || agent.CodeOf(err) != agent.CodeDispatchAckTimeout {
		t.Fatalf("out=%s err=%v", out, err)
	}
}

func TestHandleFabricWriteThenAck(t *testing.T) {
	testRedis(t)
	gw := &fakeGW{has: true, epoch: 2}
	d := New(Options{NodeID: "gw1", Gateway: gw})
	data, err := json.Marshal(Envelope{CorrID: "c2", AgentID: "a1", Epoch: 2, Message: runMsg()})
	if err != nil {
		t.Fatal(err)
	}
	d.HandleFabric(context.Background(), data)
	if gw.wrote != 1 {
		t.Fatal("expected write")
	}
	res, err := mcuberedis.Client().BLPop(context.Background(), time.Second, ackKey("c2")).Result()
	if err != nil || len(res) < 2 || res[1] != "acked" {
		t.Fatalf("ack=%v err=%v", res, err)
	}
}

func TestHandleFabricKickDrops(t *testing.T) {
	testRedis(t)
	gw := &fakeGW{has: true, epoch: 2}
	d := New(Options{NodeID: "gw1", Gateway: gw})
	data, err := json.Marshal(Envelope{CorrID: "kick-1", Kind: KindKick, AgentID: "a1", Epoch: 2})
	if err != nil {
		t.Fatal(err)
	}
	d.HandleFabric(context.Background(), data)
	if gw.has {
		t.Fatal("kick should drop local conn")
	}
	if gw.wrote != 0 {
		t.Fatal("kick must not write to agent")
	}
	res, err := mcuberedis.Client().BLPop(context.Background(), time.Second, ackKey("kick-1")).Result()
	if err != nil || len(res) < 2 || res[1] != "acked" {
		t.Fatalf("ack=%v err=%v", res, err)
	}
}

func TestDispatchLocalKickDrops(t *testing.T) {
	gw := &fakeGW{has: true, epoch: 3}
	d := New(Options{
		NodeID:   "gw1",
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw1", Epoch: 3, Namespace: "ns"}},
		Gateway:  gw,
	})
	out, err := d.Dispatch(context.Background(), "a1", Command{Kind: KindKick})
	if err != nil || out != Acked {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if gw.has || gw.wrote != 0 {
		t.Fatalf("kick should drop without write, has=%v wrote=%d", gw.has, gw.wrote)
	}
}

func TestOutcomeRetryable(t *testing.T) {
	if !WriteFail.Retryable() || AckTimeout.Retryable() || Acked.Retryable() {
		t.Fatal("retryable contract")
	}
	if !Stale.Retryable() || !NoSession.Retryable() {
		t.Fatal("stale/no_session 可换人")
	}
}

func fabricTo(holder *Service) *fakeBus {
	return &fakeBus{fn: func(subject string, data []byte) error {
		holder.HandleFabric(context.Background(), data)
		return nil
	}}
}

func TestDispatchFromBHolderOnAEchoAcked(t *testing.T) {
	testRedis(t)
	holderGW := &fakeGW{has: true, epoch: 7}
	holder := New(Options{NodeID: "gw-a", Gateway: holderGW})
	issuer := New(Options{
		NodeID:  "gw-b",
		AckWait: 2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{
			AgentID: "a1", NodeID: "gw-a", Epoch: 7, Namespace: "ns",
		}},
		Gateway: &fakeGW{},
		Bus: &fakeBus{fn: func(subject string, data []byte) error {
			if subject != CmdSubject("a1") {
				t.Fatalf("subject %s", subject)
			}
			holder.HandleFabric(context.Background(), data)
			return nil
		}},
	})
	out, err := issuer.Dispatch(context.Background(), "a1", Command{
		Kind: KindEcho, CorrID: "echo-b", Namespace: "ns",
		Message: protocol.NewMessage(protocol.MSG_TYPE_ECHO),
	})
	if err != nil || out != Acked {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if holderGW.wrote != 1 {
		t.Fatalf("holder must Write Echo, wrote=%d", holderGW.wrote)
	}
}

func TestDispatchFromBHolderWriteFailIsRetryable(t *testing.T) {
	testRedis(t)
	holder := New(Options{NodeID: "gw-a", Gateway: &fakeGW{has: true, epoch: 2, writeErr: errors.New("ws closed")}})
	issuer := New(Options{
		NodeID:   "gw-b",
		AckWait:  2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw-a", Epoch: 2}},
		Gateway:  &fakeGW{},
		Bus:      fabricTo(holder),
	})
	out, err := issuer.Dispatch(context.Background(), "a1", Command{
		Kind: KindRun, CorrID: "wf-b", Message: runMsg(),
	})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchWriteFail {
		t.Fatalf("holder Write 失败必须 write_fail 可换人, out=%s err=%v", out, err)
	}
	if !out.Retryable() {
		t.Fatal("write_fail retryable")
	}
}

func TestDispatchFromBHolderStaleEpoch(t *testing.T) {
	testRedis(t)
	holder := New(Options{NodeID: "gw-a", Gateway: &fakeGW{has: true, epoch: 9}})
	issuer := New(Options{
		NodeID:   "gw-b",
		AckWait:  2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw-a", Epoch: 3}},
		Gateway:  &fakeGW{},
		Bus:      fabricTo(holder),
	})
	out, err := issuer.Dispatch(context.Background(), "a1", Command{
		Kind: KindRun, CorrID: "stale-b", Message: runMsg(),
	})
	if out != Stale || agent.CodeOf(err) != agent.CodeDispatchStaleNode {
		t.Fatalf("epoch 不一致必须 stale 不是 ack_timeout, out=%s err=%v", out, err)
	}
}

func TestDispatchFromBKickDropsA(t *testing.T) {
	testRedis(t)
	holderGW := &fakeGW{has: true, epoch: 4}
	holder := New(Options{NodeID: "gw-a", Gateway: holderGW})
	issuer := New(Options{
		NodeID:   "gw-b",
		AckWait:  2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw-a", Epoch: 4}},
		Gateway:  &fakeGW{},
		Bus:      fabricTo(holder),
	})
	out, err := issuer.Dispatch(context.Background(), "a1", Command{Kind: KindKick, CorrID: "kick-b"})
	if err != nil || out != Acked {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if holderGW.has {
		t.Fatal("Kick 必须 Drop 持有者连接")
	}
	if holderGW.wrote != 0 {
		t.Fatal("Kick 不得 Write")
	}
}

func TestDispatchFromBHolderMissingIsWriteFail(t *testing.T) {
	testRedis(t)
	holder := New(Options{NodeID: "gw-a", Gateway: &fakeGW{has: false, epoch: 1}})
	issuer := New(Options{
		NodeID:   "gw-b",
		AckWait:  2 * time.Second,
		Presence: &fakePresence{sess: &presence.Session{AgentID: "a1", NodeID: "gw-a", Epoch: 1}},
		Gateway:  &fakeGW{},
		Bus:      fabricTo(holder),
	})
	out, err := issuer.Dispatch(context.Background(), "a1", Command{
		Kind: KindRun, CorrID: "miss-b", Message: runMsg(),
	})
	if out != WriteFail || agent.CodeOf(err) != agent.CodeDispatchWriteFail {
		t.Fatalf("持有者无连接必须 write_fail, out=%s err=%v", out, err)
	}
}
