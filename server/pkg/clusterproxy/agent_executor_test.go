package clusterproxy

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
)

// 接缝收敛的**核心判据** ✓：不论谁注册，`Get()` 都必须给出**唯一入口** ✓
// （此前 `traffic` 与 `clusterproxy` 各有一份"集群内判定" ✗）。
func TestGetDefaultsToAgentExecutor(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	if _, ok := Get().(*AgentExecutor); !ok {
		t.Fatalf("默认实现应为 *AgentExecutor，实际 %T", Get())
	}
}

func TestRegisterOverridesAndResetRestores(t *testing.T) {
	t.Cleanup(Reset)
	Register(probeStub{reachable: true})
	if _, ok := Get().(probeStub); !ok {
		t.Fatalf("Register 后应返回桩，实际 %T", Get())
	}
	Reset()
	if _, ok := Get().(*AgentExecutor); !ok {
		t.Fatalf("Reset 后应恢复默认，实际 %T", Get())
	}
}

// 超时/无 agent/通道不可用 ⇒ **不可信**（`ErrUnverifiable` ✓），**不是**"不可达" ✗。
// 这条语义直接决定灰度切流是"保持现状"还是"误撤可用路由" ✓。
func TestWaitTaskResultErrorSemantics(t *testing.T) {
	// 空任务 Id ⇒ 不可信（在触达 ioc/DB 之前就返回 ✓）
	if _, err := WaitTaskResult(context.Background(), "  ", time.Second); !errors.Is(err, ErrUnverifiable) {
		t.Fatalf("空任务 Id 应为 ErrUnverifiable，实际 %v", err)
	}

	neverDone := func(context.Context, string) (*task.Task, error) {
		return &task.Task{TaskStatus: task.TaskStatus{Status: task.STATUS_RUNNING}}, nil
	}
	// 超时 ⇒ **不可信**（不是"不可达" ✗）
	if _, err := waitTaskResult(context.Background(), "t-1", 30*time.Millisecond, time.Millisecond, neverDone); !errors.Is(err, ErrUnverifiable) {
		t.Fatalf("超时应为 ErrUnverifiable，实际 %v", err)
	}
	// ctx 取消（= 通道不可用类）⇒ 同语义
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := waitTaskResult(ctx, "t-1", time.Minute, time.Millisecond, neverDone); !errors.Is(err, ErrUnverifiable) {
		t.Fatalf("ctx 取消应为 ErrUnverifiable，实际 %v", err)
	}
	// 查询失败 ⇒ 不可信
	failQuery := func(context.Context, string) (*task.Task, error) { return nil, errors.New("db down") }
	if _, err := waitTaskResult(context.Background(), "t-1", time.Second, time.Millisecond, failQuery); !errors.Is(err, ErrUnverifiable) {
		t.Fatalf("查询失败应为 ErrUnverifiable，实际 %v", err)
	}
	// 到终态 ⇒ 直接返回
	done := func(context.Context, string) (*task.Task, error) {
		return &task.Task{TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS}}, nil
	}
	got, err := waitTaskResult(context.Background(), "t-1", time.Second, time.Millisecond, done)
	if err != nil || got == nil || got.Status != task.STATUS_SUCCESS {
		t.Fatalf("终态应直接返回：%v %v", got, err)
	}
}

func TestProbeResultFromTask(t *testing.T) {
	ok := &task.Task{TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS}}
	res := probeResultFromTask(ok, "demo-shop-web-serving.default:80")
	if !res.Reachable {
		t.Fatalf("SUCCESS 应判可达，实际 %+v", res)
	}
	// 结论必须标明**来自集群内** ✓ —— 排查"谁在观测"看这个 ✓
	if res.Viewpoint != "cluster" {
		t.Fatalf("Viewpoint 应为 cluster，实际 %q", res.Viewpoint)
	}

	bad := &task.Task{TaskStatus: task.TaskStatus{
		Status:  task.STATUS_FAILED,
		Message: "TCP 探测失败：dial tcp: connection refused",
	}}
	res = probeResultFromTask(bad, "demo-shop-web-serving.default:80")
	if res.Reachable {
		t.Fatal("FAILED 不应判可达")
	}
	if !strings.Contains(res.Reason, "connection refused") {
		t.Fatalf("Reason 应带集群内失败原因，实际 %q", res.Reason)
	}
}

// 探测任务必须能被**调度到解析出的那个集群的 agent** ✓（否则会打到别的集群 ⇒ 结论无效 ✗）。
func TestBuildProbeTaskCarriesClusterRouting(t *testing.T) {
	ag := &agent.Agent{
		Id:                 "agent-1",
		CreateAgentRequest: agent.CreateAgentRequest{Namespace: "system", Label: map[string]string{"env": "dev"}},
	}
	ts := buildProbeTask(ag, Target{Address: "demo-shop-web-serving.default:80", Protocol: "tcp"})

	if ts.Name != ProbeTaskName {
		t.Fatalf("任务名必须与 agent 侧 runner 一致，实际 %q", ts.Name)
	}
	if ts.Namespace != "system" {
		t.Fatalf("任务空间须为 agent 所在空间，实际 %q", ts.Namespace)
	}
	if ts.ScheduleAgent != "agent-1" {
		t.Fatalf("必须钉到解析出的 agent，实际 %q", ts.ScheduleAgent)
	}
	if ts.AgentLable["env_name"] != "dev" {
		t.Fatalf("env_name 须取 agent 标签，实际 %q", ts.AgentLable["env_name"])
	}
	if ts.InputParams["address"] != "demo-shop-web-serving.default:80" || ts.InputParams["protocol"] != "tcp" {
		t.Fatalf("入参不完整：%v", ts.InputParams)
	}
	if ts.TimeoutSecond != probeTaskTimeout {
		t.Fatalf("任务超时应为 %d，实际 %d", probeTaskTimeout, ts.TimeoutSecond)
	}
	// TaskSpec.Validate 要求 AgentLable 非空 ✓（否则任务建不出来 ✗）
	if err := ts.TaskSpec.Validate(); err != nil {
		t.Fatalf("探测任务应通过校验：%v", err)
	}
}

func TestAgentExecutorUnimplementedCapabilities(t *testing.T) {
	e := &AgentExecutor{}
	if _, err := e.Exec(context.Background(), "c-1", ExecRequest{}); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Exec 应为 ErrNotImplemented，实际 %v", err)
	}
	if _, err := e.Apply(context.Background(), "c-1", nil); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Apply 应为 ErrNotImplemented，实际 %v", err)
	}
	if _, err := e.Observe(context.Background(), "c-1", "Service", Ref{}); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Observe 应为 ErrNotImplemented，实际 %v", err)
	}
}

func TestResolveClusterIDRejectsEmptyEnvironment(t *testing.T) {
	if _, err := ResolveClusterID(context.Background(), "   "); err == nil {
		t.Fatal("空环境 Id 应报错，不该去猜集群")
	}
}

type probeStub struct{ reachable bool }

func (s probeStub) Probe(context.Context, string, Target) (*ProbeResult, error) {
	return &ProbeResult{Reachable: s.reachable, Viewpoint: "cluster"}, nil
}

func (probeStub) Exec(context.Context, string, ExecRequest) (*ExecResult, error) {
	return nil, ErrNotImplemented
}

func (probeStub) Apply(context.Context, string, []byte) (*ApplyResult, error) {
	return nil, ErrNotImplemented
}

func (probeStub) Observe(context.Context, string, string, Ref) (*Observed, error) {
	return nil, ErrNotImplemented
}
