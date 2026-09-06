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
	"github.com/infraboard/mcube/v2/ioc/config/redis"
)

func TestReconcileOfflineAfterGraceIsOfflineActive(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-off")
	pres := presence.GetService()
	if _, err := pres.AbsentSince(ctx, "ag-off"); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-3 * time.Minute).UTC().Format(time.RFC3339Nano)
	if err := redis.Client().Set(ctx, "agent:gone:ag-off", past, 0).Err(); err != nil {
		t.Fatal(err)
	}
	n, err := svc.ReconcileOfflineAgentTasks(ctx, 60)
	if err != nil || n < 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("want failed, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeAgentOfflineActive {
		t.Fatalf("code=%s", got.FailCode())
	}
	if got.Status.OccupiesSlot() {
		t.Fatal("must leave occupying")
	}
	if !task.FailCodeAllowsAutoRetry(got.FailCode()) {
		t.Fatal("OFFLINE_ACTIVE may max_retry")
	}
}

func TestReconcileOfflineSkipsLiveSession(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-live")
	if _, err := presence.GetService().Put(ctx, &presence.Session{
		AgentID: "ag-live", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true,
	}); err != nil {
		t.Fatal(err)
	}
	n, err := svc.ReconcileOfflineAgentTasks(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("live session must not slaughter, n=%d", n)
	}
	if p0Load(t, ctx, tk.Id).Status != task.STATUS_RUNNING {
		t.Fatal("must stay running")
	}
}

func TestReconcileOfflineFreezesWhenPresenceDown(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-down")
	redis.Get().Close(context.Background())
	n, err := svc.ReconcileOfflineAgentTasks(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("presence down must freeze, n=%d", n)
	}
	if p0Load(t, ctx, tk.Id).Status != task.STATUS_RUNNING {
		t.Fatal("must not slaughter while presence down")
	}
}

func TestCheckScheduleTimeoutOrphanSchedulingNoAgent(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = ""
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	tk.Status = task.STATUS_SCHEDULING
	tk.SetScheduledConfirmed(false)
	past := time.Now().Add(-2 * time.Minute)
	tk.UpdateAt = &past
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckScheduleTimeout(ctx, 60); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("orphan scheduling should reclaim, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeConfirmTimeout {
		t.Fatalf("code=%s", got.FailCode())
	}
}

func TestOccupyingCancelWritesHopKeepsSlot(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	out, err := svc.RequestCancel(ctx, &task.CancelTaskRequest{TaskId: tk.Id})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != task.STATUS_RUNNING {
		t.Fatalf("占槽取消保持 running 直到 Result, got %s", out.Status)
	}
	if !out.IsCancelRequested() {
		t.Fatal("cancel_requested must stick")
	}
	if stub.cancels != 1 {
		t.Fatalf("must Dispatch cancel, calls=%d", stub.cancels)
	}
	raw := out.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"cancel"`) {
		t.Fatalf("want cancel hop, got %s", raw)
	}
}
