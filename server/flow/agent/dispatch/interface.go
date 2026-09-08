package dispatch

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"

	"github.com/infraboard/mcube/v2/ioc"
)

const APP_NAME = "agent_dispatch"

const (
	defaultAckWaitSec = 5
	ackTTLSec         = 30
)

func GetService() Dispatcher {
	return ioc.Controller().Get(APP_NAME).(Dispatcher)
}

// Outcome 一次 Dispatch 的交割结果。write_fail 与 ack_timeout 禁止合成一个 error。
type Outcome int

const (
	Acked Outcome = iota
	WriteFail
	AckTimeout
	NoSession
	Stale
)

func (o Outcome) String() string {
	switch o {
	case Acked:
		return "acked"
	case WriteFail:
		return "write_fail"
	case AckTimeout:
		return "ack_timeout"
	case NoSession:
		return "no_session"
	case Stale:
		return "stale"
	default:
		return "unknown"
	}
}

func (o Outcome) Retryable() bool {
	return o == WriteFail || o == NoSession || o == Stale
}

const (
	KindRun    = "run"
	KindCancel = "cancel"
	KindAbort  = "abort"
	KindEcho   = "echo"
	KindDrain       = "drain"
	KindKick        = "kick"
	KindWorkspaceGC = "workspace_gc"
	KindCachePrune  = "cache_prune"
)

// Command 一次定点投递。
type Command struct {
	Kind      string
	CorrID    string
	Namespace string
	// AllowPlatformNS 非空时：session.ns 可为该平台空间（业务→system:ci 例外，P1c）。
	AllowPlatformNS string
	Epoch     int64
	Message   *protocol.Message
	Unsealed  bool
}

// Gateway 本进程 WS。Write 返回值就是本地 ACK。
type Gateway interface {
	Has(agentID string) bool
	Epoch(agentID string) (int64, bool)
	Write(agentID string, msg *protocol.Message) error
	// Drop Kick 本进程连接：关 WS + Del session。
	Drop(agentID string) error
}

// Dispatcher L3 投递。
type Dispatcher interface {
	Dispatch(ctx context.Context, agentID string, cmd Command) (Outcome, error)
	HandleFabric(ctx context.Context, data []byte)
}

type SessionSource interface {
	Get(ctx context.Context, agentID string) (*presence.Session, error)
}

type Publisher interface {
	Publish(ctx context.Context, subject string, data []byte) error
}

type Options struct {
	NodeID   string
	AckWait  time.Duration
	Presence SessionSource
	Gateway  Gateway
	Bus      Publisher
}
