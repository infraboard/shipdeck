package presence

import (
	"context"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
)

const APP_NAME = "agent_presence"

func GetService() Presence {
	return ioc.Controller().Get(APP_NAME).(Presence)
}

// Presence 热运行视图（session / idx / epoch / occupancy / env gate / wait index）。
type Presence interface {
	Put(ctx context.Context, s *Session) (*Session, error)
	Touch(ctx context.Context, agentID string, epoch int64) error
	Del(ctx context.Context, agentID string, epoch int64) error
	Get(ctx context.Context, agentID string) (*Session, error)
	Candidates(ctx context.Context, namespace, env string) ([]string, error)
	LiveIDs(ctx context.Context, namespace string) ([]string, error)
	ListSessions(ctx context.Context, namespace string) ([]*Session, error)
	ProjectIndex(ctx context.Context, agentID, namespace, env string, enabled bool, maxRunning int) error
	TryIncrRunning(ctx context.Context, agentID string) (int, error)
	DecrRunning(ctx context.Context, agentID string) error
	TryIncrPlatformQuota(ctx context.Context, runtimeNS string, limit int) (int, error)
	DecrPlatformQuota(ctx context.Context, runtimeNS string) error
	Running(ctx context.Context, agentID string) (int, error)
	SetDraining(ctx context.Context, agentID string, on bool) error
	RepairOccupancy(ctx context.Context, agentID string, count int) (int, error)
	Healthy(ctx context.Context) error
	GC(ctx context.Context, namespace, env string) error
	PauseEnv(ctx context.Context, namespace, env string, until time.Time) error
	ResumeEnv(ctx context.Context, namespace, env string) error
	EnvPausedUntil(ctx context.Context, namespace, env string) (*time.Time, error)
	WaitPush(ctx context.Context, namespace, env, taskID string, queuedAt time.Time) error
	WaitPop(ctx context.Context, namespace, env string, n int) ([]string, error)
	WaitRemove(ctx context.Context, namespace, env, taskID string) error
	WaitLen(ctx context.Context, namespace, env string) (int64, error)
	// WaitRank 任务是否仍在该等待队里（对账"行还在排队、队里却没有"的走失任务 ✓）。
	WaitRank(ctx context.Context, namespace, env, taskID string) (bool, error)
	ListWaitQueues(ctx context.Context) ([]WaitQueue, error)
	AbsentSince(ctx context.Context, agentID string) (*time.Time, error)
	IsGone(ctx context.Context, agentID string) (bool, error)
}

// Session Redis HASH agent:session:{id}。在线 = 键存在。命令失败不得当成离线。
type Session struct {
	AgentID     string
	Namespace   string
	NodeID      string
	Epoch       int64
	ConnectedAt time.Time
	LeaseSec    int
	Env         string
	MaxRunning  int
	Features    string
	ProtoVer    int
	Draining    bool
	Advertise   string
	Indexed     bool // 停用 Agent 仍登记 session，但不进 idx
}

// WaitQueue 一个 ns+env 的容量等待队。
type WaitQueue struct {
	Namespace string
	Env       string
}

func (s *Session) Clone() *Session {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}
