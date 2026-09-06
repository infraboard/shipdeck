package impl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func p2MarkCancelRequested(t *testing.T, ctx context.Context, tk *task.Task, mode string) {
	t.Helper()
	now := time.Now()
	if err := datasource.DBFromCtx(ctx).Model(tk).Updates(map[string]any{
		"cancel_requested_at": now,
		"cancel_mode":         mode,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func TestDumpHitCancelRequestedAborts(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	p2MarkCancelRequested(t, ctx, tk, task.CancelModeGraceful)
	if err := svc.Reconcile(ctx, "ag-1", []string{tk.Id}); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_RUNNING {
		t.Fatalf("Dump 命中已取消必须 ABORT 不停占槽，got %s", got.Status)
	}
	if stub.cancels != 1 {
		t.Fatalf("want one TASK_CANCEL, got %d", stub.cancels)
	}
	if stub.lastCancel == nil || stub.lastCancel.TaskID != tk.Id || stub.lastCancel.AgentID != "ag-1" {
		t.Fatalf("cancel target %+v", stub.lastCancel)
	}
	if stub.lastCancel.Mode != task.CancelModeGraceful {
		t.Fatalf("want graceful ABORT, mode=%s", stub.lastCancel.Mode)
	}
	raw := got.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"cancel"`) {
		t.Fatalf("want cancel hop, got %s", raw)
	}
}

func TestDumpMissCancelRequestedCASCanceled(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	p2MarkCancelRequested(t, ctx, tk, task.CancelModeForce)
	if err := svc.Reconcile(ctx, "ag-1", nil); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_CANCELED {
		t.Fatalf("Dump 不含且已取消 → CAS canceled, got %s", got.Status)
	}
	if got.Status.OccupiesSlot() {
		t.Fatal("canceled must leave occupying")
	}
	if stub.cancels != 0 {
		t.Fatalf("执行已不在，不得再 Dispatch, calls=%d", stub.cancels)
	}
}

func TestDumpLeftoverTerminalForceAbort(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	tk.Success("already done")
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.Reconcile(ctx, "ag-1", []string{tk.Id}); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_SUCCESS {
		t.Fatalf("终态 Dump leftover 不得改账本, got %s", got.Status)
	}
	if stub.cancels != 1 {
		t.Fatalf("Dump 里已终态 id 必须 force ABORT, calls=%d", stub.cancels)
	}
	if stub.lastCancel == nil || stub.lastCancel.Mode != task.CancelModeForce {
		t.Fatalf("want force ABORT, got %+v", stub.lastCancel)
	}
}

func TestOfflineForceCancelClosesLedger(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	stub.cancelErr = agent.NewError(agent.CodePresenceNoSession, "offline")
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	out, err := svc.RequestCancel(ctx, &task.CancelTaskRequest{TaskId: tk.Id, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != task.STATUS_CANCELED {
		t.Fatalf("离线强制取消账本先结, got %s", out.Status)
	}
	if stub.cancels != 1 {
		t.Fatalf("仍应尽力 Dispatch 一次, calls=%d", stub.cancels)
	}
	if !strings.Contains(out.Message, "Agent 离线") {
		t.Fatalf("message=%s", out.Message)
	}
}

func TestLateResultAbortsStaleExecutor(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	tk.Failedf("already failed")
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	st := *task.NewTaskStatus()
	st.Success("late success")
	if err := svc.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: *task.NewDescribeTaskRequest(tk.Id),
		TaskStatus:          st,
	}); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("迟到 Result 不得复活, got %s", got.Status)
	}
	if stub.cancels != 1 {
		t.Fatalf("迟到 Result 必须再发 ABORT, calls=%d", stub.cancels)
	}
	if stub.lastCancel == nil || stub.lastCancel.Mode != task.CancelModeForce {
		t.Fatalf("want force ABORT, got %+v", stub.lastCancel)
	}
	raw := got.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, agent.CodeAgentStaleResult) {
		t.Fatalf("want AGENT_STALE_RESULT hop, got %s", raw)
	}
}

func TestWakeInflightMaxLeavesQueueHead(t *testing.T) {
	ctx, svc := p0Ctx(t)
	p1UseAgent(t, agent.NewError(agent.CodeScheduleOccupancyFull, "should not run"))
	svc.WakeInflightMax = 1
	if !svc.tryAcquireWake() {
		t.Fatal("first slot")
	}
	t.Cleanup(svc.releaseWake)

	tk := p1WaitTask(t, ctx, task.WaitReasonOccupancy, "")
	if err := presence.GetService().WaitPush(ctx, "ns", "dev", tk.Id, time.Now()); err != nil {
		t.Fatal(err)
	}
	n, err := svc.WakeQueued(ctx, "ns", "dev", 8)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("满槽不得 Pop, n=%d", n)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_QUEUED {
		t.Fatalf("必须留在队头, status=%s", got.Status)
	}
	l, err := presence.GetService().WaitLen(ctx, "ns", "dev")
	if err != nil || l != 1 {
		t.Fatalf("队头必须还在, len=%d err=%v", l, err)
	}
}

func TestTryAcquireWakeRejectsWhenFull(t *testing.T) {
	svc := &TaskServiceImpl{WakeInflightMax: 1}
	if !svc.tryAcquireWake() {
		t.Fatal("first")
	}
	if svc.tryAcquireWake() {
		t.Fatal("second must fail at cap=1")
	}
	svc.releaseWake()
	if !svc.tryAcquireWake() {
		t.Fatal("after release")
	}
	svc.releaseWake()
}
