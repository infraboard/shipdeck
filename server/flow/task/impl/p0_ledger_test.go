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

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var p0RedisMu sync.Mutex

func p0Ctx(t *testing.T) (context.Context, *TaskServiceImpl) {
	t.Helper()
	p0RedisMu.Lock()
	t.Cleanup(p0RedisMu.Unlock)
	mr := miniredis.RunT(t)
	cfg := redis.Get()
	cfg.Endpoints = []string{mr.Addr()}
	cfg.Trace = false
	cfg.Metric = false
	if err := cfg.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cfg.Close(context.Background()) })

	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&task.Task{}); err != nil {
		t.Fatal(err)
	}
	l := zerolog.Nop()
	_ = presence.GetService()
	return datasource.WithTransactionCtx(context.Background(), db), &TaskServiceImpl{log: &l}
}

func p0Occupying(t *testing.T, ctx context.Context, status task.STATUS, agentID string) *task.Task {
	t.Helper()
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = ""
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	tk.Status = status
	tk.SetScheduledAgentId(agentID)
	tk.SetScheduledConfirmed(false)
	past := time.Now().Add(-time.Minute)
	tk.ScheduledAt = &past
	tk.UpdateAt = &past
	tk.ScheduledConfirmTTL = 15
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
	return tk
}

func p0Load(t *testing.T, ctx context.Context, id string) *task.Task {
	t.Helper()
	got, err := (&TaskServiceImpl{}).DescribeTask(ctx, task.NewDescribeTaskRequest(id))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestDumpSetIgnoresBlank(t *testing.T) {
	hit := dumpSet([]string{" ", "a", "", "a"})
	if _, ok := hit["a"]; !ok {
		t.Fatal("expected a")
	}
	if _, ok := hit[""]; ok {
		t.Fatal("blank id")
	}
}

func TestReconcileDumpHitAttachesDispatched(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "ag-1")
	if err := svc.Reconcile(ctx, "ag-1", []string{tk.Id}); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_RUNNING {
		t.Fatalf("dump hit should confirm → running, got %s", got.Status)
	}
	if !got.IsScheduleConfirmed() {
		t.Fatal("should be confirmed")
	}
	raw := got.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"confirm"`) && !strings.Contains(raw, `"hop":"reattach"`) {
		t.Fatalf("want confirm or reattach hop, got %s", raw)
	}
}

func TestReclaimDeletedIsAgentDeleted(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	if err := svc.ReclaimDeleted(ctx, "ag-1"); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("deleted agent should reclaim, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeAgentDeleted {
		t.Fatalf("code=%s", got.FailCode())
	}
	if got.Status.OccupiesSlot() {
		t.Fatal("AGENT_DELETED must leave occupying")
	}
	if !task.FailCodeAllowsAutoRetry(got.FailCode()) {
		t.Fatal("AGENT_DELETED may max_retry 换人")
	}
	if !strings.Contains(got.StatusExtras[task.StatusExtraDispatchTrace], `"hop":"reclaim"`) {
		t.Fatalf("want reclaim hop, got %s", got.StatusExtras[task.StatusExtraDispatchTrace])
	}
}

func TestReconcileDumpMissIsExecLost(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-1")
	if err := svc.Reconcile(ctx, "ag-1", nil); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("dump miss should fail, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeAgentExecLost {
		t.Fatalf("code=%s", got.FailCode())
	}
	if got.Status.OccupiesSlot() {
		t.Fatal("exec lost must leave occupying")
	}
	if !strings.Contains(got.StatusExtras[task.StatusExtraDispatchTrace], `"hop":"reclaim"`) {
		t.Fatalf("want reclaim hop, got %s", got.StatusExtras[task.StatusExtraDispatchTrace])
	}
}

func TestConfirmTimeoutDoesNotRetry(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "ag-1")
	tk.SetMaxRetry(3)
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckScheduleTimeout(ctx, 15); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("confirm timeout should fail, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeConfirmTimeout {
		t.Fatalf("code=%s", got.FailCode())
	}
	if task.FailCodeAllowsAutoRetry(got.FailCode()) {
		t.Fatal("CONFIRM_TIMEOUT must not auto-retry / 改派")
	}
	if got.Status == task.STATUS_QUEUED || got.Status == task.STATUS_SCHEDULING {
		t.Fatal("must not requeue")
	}
}

func TestConfirmTimeoutSkipsQueued(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = ""
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	tk.MarkQueued()
	past := time.Now().Add(-time.Hour)
	tk.UpdateAt = &past
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckScheduleTimeout(ctx, 1); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_QUEUED {
		t.Fatalf("queued must not be confirm-timeouted, got %s", got.Status)
	}
}

func TestCheckpointDispatchCreatesRowConfirmCanHit(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "docker_runner"
	tk.Namespace = ""
	tk.AgentLable = map[string]string{}
	tk.InitEmbeddedFields()
	tk.MarkScheduling()
	tk.MarkScheduled("ag-cp")
	if err := svc.CheckpointDispatch(ctx, tk); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.GetScheduledAgentId() != "ag-cp" {
		t.Fatalf("scheduled_agent=%s", got.GetScheduledAgentId())
	}
	if got.Status != task.STATUS_SCHEDULING {
		t.Fatalf("want scheduling before TASK_RUN, got %s", got.Status)
	}
	if err := svc.ConfirmSchedule(ctx, tk.Id, "ag-cp"); err != nil {
		t.Fatal(err)
	}
	got = p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_RUNNING {
		t.Fatalf("Confirm after checkpoint must hit row, got %s", got.Status)
	}
	if !got.IsScheduleConfirmed() {
		t.Fatal("should be confirmed")
	}
}

func TestStaleConfirmDoesNotChangeTerminal(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "ag-1")
	tk.Success("already done")
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.ConfirmSchedule(ctx, tk.Id, "ag-1"); err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_SUCCESS {
		t.Fatalf("stale confirm must not change terminal, got %s", got.Status)
	}
	raw := got.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"confirm"`) {
		t.Fatalf("stale confirm should still write hop, got %s", raw)
	}
	if !strings.Contains(raw, agent.CodeAgentStaleResult) {
		t.Fatalf("want AGENT_STALE_RESULT on hop, got %s", raw)
	}
}

func TestStaleResultDoesNotChangeTerminal(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "")
	tk.SetScheduledAgentId("")
	tk.Failedf("already failed")
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	st := *task.NewTaskStatus()
	st.Success("late success")
	err := svc.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: *task.NewDescribeTaskRequest(tk.Id),
		TaskStatus:          st,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("stale result must not revive task, got %s", got.Status)
	}
}
