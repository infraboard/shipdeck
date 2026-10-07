package impl

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

type p1AgentStub struct {
	ioc.ObjectImpl
	// 嵌入接口 ✓：`agent.Service` 的方法集**还在演进** ✓，逐个人肉实现会变成
	// "接口加一个方法 ⇒ 另一个包的单测**整体 panic**" ✗
	//（真实踩到：会话 1–5 给 `agent.Service` 加了 `CachePrune` / `WorkspaceGC` ✓，
	// 本桩没跟上 ⇒ 整个包的用例被 panic 带走 ✗，缺陷淹在噪声里 ✗）。
	// 未显式覆盖的方法**被调用时**才 nil panic ✓ —— 失败依旧响亮 ✓，不会静默通过 ✗。
	agent.Service
	runErr     error
	cancelErr  error
	cancels    int
	lastCancel *agent.CancelTaskRequest
	// echoRunTask=true 时按"下发成功"返回入参任务 ✓（模拟真实 agent.Service 的下发 ✓，
	// 供"探测任务不泄漏占槽"这类**成功路径**用例使用 ✓）。
	echoRunTask bool
}

func (s *p1AgentStub) Name() string { return agent.APP_NAME }

func (s *p1AgentStub) RunTask(_ context.Context, in *task.Task) (*task.Task, error) {
	if s.runErr != nil {
		return nil, s.runErr
	}
	if s.echoRunTask {
		// 与真实 `dispatchToAgent` 对齐 ✓：下发即**标记已调度**（写 scheduled_agent + 起确认 TTL ✓），
		// 否则任务没有 `scheduled_agent` ⇒ 结果回来时 `releaseOccupancy` 找不到 agent 而不还槽 ✗
		//（这是真实链路里由 agent 服务完成的一步 ✓，桩不能省 ✗）。
		in.MarkScheduled(in.ScheduleAgent)
		return in, nil
	}
	return nil, nil
}
func (s *p1AgentStub) CancelTask(_ context.Context, in *agent.CancelTaskRequest) error {
	s.cancels++
	s.lastCancel = in
	return s.cancelErr
}
func (s *p1AgentStub) CreateAgent(context.Context, *agent.CreateAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *p1AgentStub) UpdateAgent(context.Context, *agent.UpdateAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *p1AgentStub) QueryAgent(context.Context, *agent.QueryAgentRequest) (*types.Set[*agent.Agent], error) {
	return types.New[*agent.Agent](), nil
}
func (s *p1AgentStub) DescribeAgent(context.Context, *agent.DescribeAgentRequest) (*agent.Agent, error) {
	return nil, nil
}
func (s *p1AgentStub) DeleteAgent(context.Context, *agent.DeleteAgentRequest) error { return nil }
func (s *p1AgentStub) DrainGateway(context.Context, bool) error                     { return nil }
func (s *p1AgentStub) GatewaySelf(context.Context) *agent.GatewaySelf               { return &agent.GatewaySelf{} }
func (s *p1AgentStub) Kick(context.Context, string) error                           { return nil }
func (s *p1AgentStub) Echo(context.Context, string) (*agent.EchoResponse, error) {
	return &agent.EchoResponse{}, nil
}
func (s *p1AgentStub) Explain(context.Context, *agent.ExplainRequest) (*agent.ExplainResult, error) {
	return &agent.ExplainResult{}, nil
}
func (s *p1AgentStub) Runtime(context.Context, string) (*agent.AgentRuntime, error) {
	return &agent.AgentRuntime{}, nil
}
func (s *p1AgentStub) RuntimeByEnv(context.Context, string, string) (*agent.EnvRuntime, error) {
	return &agent.EnvRuntime{}, nil
}
func (s *p1AgentStub) GatewayBoard(context.Context, string) (*agent.GatewayBoard, error) {
	return &agent.GatewayBoard{}, nil
}
func (s *p1AgentStub) Rebalance(context.Context, *agent.RebalanceRequest) (*agent.RebalanceResult, error) {
	return &agent.RebalanceResult{}, nil
}
func (s *p1AgentStub) RepairOccupancy(context.Context, string) (*agent.RepairOccupancyResult, error) {
	return &agent.RepairOccupancyResult{}, nil
}
func (s *p1AgentStub) RepairOccupancyAll(context.Context) ([]*agent.RepairOccupancyResult, error) {
	return nil, nil
}
func (s *p1AgentStub) DrainAgent(context.Context, string, bool) error { return nil }
func (s *p1AgentStub) PauseEnv(context.Context, *agent.PauseEnvRequest) error {
	return nil
}
func (s *p1AgentStub) ResumeEnv(context.Context, *agent.ResumeEnvRequest) error {
	return nil
}

var (
	p1AgentOnce sync.Once
	p1Agent     = &p1AgentStub{}
)

func p1UseAgent(t *testing.T, runErr error) *p1AgentStub {
	t.Helper()
	p1AgentOnce.Do(func() { ioc.Controller().Registry(p1Agent) })
	p1Agent.runErr = runErr
	p1Agent.cancelErr = nil
	p1Agent.cancels = 0
	p1Agent.lastCancel = nil
	p1Agent.echoRunTask = false
	return p1Agent
}

func p1WaitTask(t *testing.T, ctx context.Context, waitReason, pipelineID string) *task.Task {
	t.Helper()
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{"env_name": "dev"}
	tk.PipelineTaskId = pipelineID
	tk.InitEmbeddedFields()
	tk.MarkQueued()
	tk.WaitReason = waitReason
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestClaimSchedulingCAS(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, "", "")
	ok, err := svc.ClaimScheduling(ctx, tk.Id)
	if err != nil || !ok {
		t.Fatalf("first claim: ok=%v err=%v", ok, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_SCHEDULING {
		t.Fatalf("want scheduling, got %s", got.Status)
	}
	ok, err = svc.ClaimScheduling(ctx, tk.Id)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("second claim must fail")
	}
}

func TestClaimSchedulingRejectsOccupying(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "ag-1")
	ok, err := svc.ClaimScheduling(ctx, tk.Id)
	if err != nil || ok {
		t.Fatalf("occupying claim ok=%v err=%v", ok, err)
	}
	if p0Load(t, ctx, tk.Id).Status != task.STATUS_DISPATCHED {
		t.Fatal("must stay dispatched")
	}
}

func TestClaimSchedulingRejectsCancelRequested(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, "", "")
	now := time.Now()
	if err := datasource.DBFromCtx(ctx).Model(tk).Update("cancel_requested_at", now).Error; err != nil {
		t.Fatal(err)
	}
	ok, err := svc.ClaimScheduling(ctx, tk.Id)
	if err != nil || ok {
		t.Fatalf("cancel-requested claim ok=%v err=%v", ok, err)
	}
}

func TestRunTaskClaimFailDoesNotDispatch(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, agent.NewError(agent.CodeScheduleOccupancyFull, "should not run"))
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	tk.AgentLable = map[string]string{"env_name": "dev"}
	_, err := svc.RunTask(ctx, tk)
	if err == nil || !strings.Contains(err.Error(), "already occupying") {
		t.Fatalf("want occupying conflict, got %v", err)
	}
	if stub.cancels != 0 {
		t.Fatal("CAS fail must not touch Agent")
	}
	if p0Load(t, ctx, tk.Id).Status != task.STATUS_RUNNING {
		t.Fatal("ledger must stay running")
	}
}

func TestQueuedCancelDoesNotDispatchFrame(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	pres := presence.GetService()
	if err := pres.WaitPush(ctx, "ns", "dev", tk.Id, time.Now()); err != nil {
		t.Fatal(err)
	}
	out, err := svc.RequestCancel(ctx, &task.CancelTaskRequest{TaskId: tk.Id})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != task.STATUS_CANCELED {
		t.Fatalf("want canceled, got %s", out.Status)
	}
	if stub.cancels != 0 {
		t.Fatalf("queued cancel must not Dispatch TASK_CANCEL, calls=%d", stub.cancels)
	}
	n, err := pres.WaitLen(ctx, "ns", "dev")
	if err != nil || n != 0 {
		t.Fatalf("wait index must ZREM, len=%d err=%v", n, err)
	}
}

func TestOccupancyFullParksQueued(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p1UseAgent(t, agent.NewError(agent.CodeScheduleOccupancyFull, "full"))
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{"env_name": "dev"}
	out, err := svc.RunTask(ctx, tk)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != task.STATUS_QUEUED || out.WaitReason != task.WaitReasonOccupancy {
		t.Fatalf("want occupancy queue, status=%s wait=%s", out.Status, out.WaitReason)
	}
	raw := p0Load(t, ctx, tk.Id).StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"wait"`) {
		t.Fatalf("want wait hop, got %s", raw)
	}
	n, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || n != 1 {
		t.Fatalf("WaitPush len=%d err=%v", n, err)
	}
}

func TestFailIfBusyDoesNotQueue(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p1UseAgent(t, agent.NewError(agent.CodeScheduleOccupancyFull, "full"))
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{"env_name": "dev"}
	tk.FailIfBusy = true
	_, err := svc.RunTask(ctx, tk)
	if agent.CodeOf(err) != agent.CodeScheduleOccupancyFull {
		t.Fatalf("want SCHEDULE_OCCUPANCY_FULL, got %v", err)
	}
	_, derr := svc.DescribeTask(ctx, task.NewDescribeTaskRequest(tk.Id))
	if derr == nil {
		t.Fatal("fail_if_busy must not persist a wait row")
	}
	n, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || n != 0 {
		t.Fatalf("must not WaitPush, len=%d err=%v", n, err)
	}
}

func TestPresenceUnavailableDoesNotQueue(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p1UseAgent(t, agent.NewError(agent.CodePresenceUnavailable, "redis down"))
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{"env_name": "dev"}
	_, err := svc.RunTask(ctx, tk)
	if agent.CodeOf(err) != agent.CodePresenceUnavailable {
		t.Fatalf("want PRESENCE_UNAVAILABLE, got %v", err)
	}
	n, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || n != 0 {
		t.Fatalf("must not queue, len=%d err=%v", n, err)
	}
}

func TestQueueFullPerEnv(t *testing.T) {
	ctx, svc := p0Ctx(t)
	svc.MaxQueuedPerEnv = 1
	if err := presence.GetService().WaitPush(ctx, "ns", "dev", "holder", time.Now()); err != nil {
		t.Fatal(err)
	}
	tk := p1WaitTask(t, ctx, "", "")
	if err := svc.parkCapacityWait(ctx, tk, task.WaitReasonOccupancy); agent.CodeOf(err) != agent.CodeQueueFull {
		t.Fatalf("want QUEUE_FULL, got %v", err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.WaitReason != "" || got.Status != task.STATUS_QUEUED {
		t.Fatalf("must not park over cap: status=%s wait=%s", got.Status, got.WaitReason)
	}
}

func TestQueueFullPerPipeline(t *testing.T) {
	ctx, svc := p0Ctx(t)
	svc.MaxQueuedPerEnv = 100
	svc.MaxQueuedPerPipeline = 1
	_ = p1WaitTask(t, ctx, task.WaitReasonOccupancy, "pipe-1")
	tk := p1WaitTask(t, ctx, "", "pipe-1")
	if err := svc.ensureQueueCapacity(ctx, tk, "ns", "dev"); agent.CodeOf(err) != agent.CodeQueueFull {
		t.Fatalf("want QUEUE_FULL pipeline, got %v", err)
	}
}

func TestNoAgentParksQueued(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p1UseAgent(t, agent.NewError(agent.CodePresenceNoSession, "no live session"))
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = "ns"
	tk.AgentLable = map[string]string{"env_name": "dev"}
	out, err := svc.RunTask(ctx, tk)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != task.STATUS_QUEUED || out.WaitReason != task.WaitReasonNoAgent {
		t.Fatalf("want no_agent queue, status=%s wait=%s", out.Status, out.WaitReason)
	}
	if out.QueueDeadline == nil || !out.QueueDeadline.After(time.Now()) {
		t.Fatal("queue_deadline must be in the future")
	}
	raw := p0Load(t, ctx, tk.Id).StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"wait"`) {
		t.Fatalf("want wait hop, got %s", raw)
	}
	n, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || n != 1 {
		t.Fatalf("WaitPush len=%d err=%v", n, err)
	}
}

func TestFailQueueTimeoutsOccupancy(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	past := time.Now().Add(-time.Second)
	if err := datasource.DBFromCtx(ctx).Model(tk).Updates(map[string]any{
		"queue_deadline": past,
		"wait_queued_at": past,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := presence.GetService().WaitPush(ctx, "ns", "dev", tk.Id, past); err != nil {
		t.Fatal(err)
	}
	n, err := svc.FailQueueTimeouts(ctx, 50)
	if err != nil || n < 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("status=%s", got.Status)
	}
	if got.FailCode() != agent.CodeScheduleWaitTimeout {
		t.Fatalf("code=%s", got.FailCode())
	}
	if task.FailCodeAllowsAutoRetry(got.FailCode()) {
		t.Fatal("SCHEDULE_WAIT_TIMEOUT must not auto-retry")
	}
	l, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || l != 0 {
		t.Fatalf("wait index must drop, len=%d err=%v", l, err)
	}
}

func TestFailQueueTimeoutsNoAgent(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, task.WaitReasonNoAgent, "")
	past := time.Now().Add(-time.Second)
	if err := datasource.DBFromCtx(ctx).Model(tk).Update("queue_deadline", past).Error; err != nil {
		t.Fatal(err)
	}
	n, err := svc.FailQueueTimeouts(ctx, 50)
	if err != nil || n < 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.FailCode() != agent.CodeScheduleWaitTimeout {
		t.Fatalf("code=%s", got.FailCode())
	}
}

func TestFailQueueTimeoutsSkipsEnvPaused(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, task.WaitReasonEnvPaused, "")
	past := time.Now().Add(-time.Hour)
	if err := datasource.DBFromCtx(ctx).Model(tk).Update("queue_deadline", past).Error; err != nil {
		t.Fatal(err)
	}
	n, err := svc.FailQueueTimeouts(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_QUEUED || got.WaitReason != task.WaitReasonEnvPaused {
		t.Fatalf("env_paused must not SCHEDULE_WAIT_TIMEOUT, status=%s wait=%s n=%d", got.Status, got.WaitReason, n)
	}
}

func TestFailQueueTimeoutsOrphanQueued(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, "", "")
	stale := time.Now().Add(-queuedOrphanTimeout - time.Second)
	if err := datasource.DBFromCtx(ctx).Model(tk).Update("update_at", stale).Error; err != nil {
		t.Fatal(err)
	}
	n, err := svc.FailQueueTimeouts(ctx, 50)
	if err != nil || n < 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("orphan queued should fail, got %s", got.Status)
	}
	if got.FailCode() != "" {
		t.Fatalf("orphan has no wait_reason code, got %s", got.FailCode())
	}
	if !strings.Contains(got.Message, "编排中断") {
		t.Fatalf("message=%s", got.Message)
	}
}

func TestFailQueueTimeoutsIgnoresFreshQueued(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p1WaitTask(t, ctx, "", "")
	n, err := svc.FailQueueTimeouts(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_QUEUED {
		t.Fatalf("fresh queued without wait_reason must stay, status=%s n=%d", got.Status, n)
	}
}
