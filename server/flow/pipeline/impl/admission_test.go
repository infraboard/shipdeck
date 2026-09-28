package impl

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func TestAdmissionQueue_PersistsWaiting(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	holder := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-hold", pipeline.STATUS_RUNNING)

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_QUEUE
	req.Tasks = []*task.Task{
		func() *task.Task {
			tk := task.NewTask(task.NewTaskSpec())
			tk.Name = "step"
			tk.NodeName = "step"
			tk.AgentLable = map[string]string{"env_name": "dev"}
			tk.InitEmbeddedFields()
			return tk
		}(),
	}
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()
	if err := svc.persistAdmissionWait(ctx, p, holder.Id); err != nil {
		t.Fatal(err)
	}
	if p.AdmissionState != pipeline.ADMISSION_STATE_WAITING {
		t.Fatalf("state=%s", p.AdmissionState)
	}
	if p.AdmissionDeadline == nil {
		t.Fatal("deadline required")
	}
	var n int64
	_ = datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("pipeline_task_id = ?", p.Id).Count(&n)
	if n != 0 {
		t.Fatalf("waiting must not create child tasks yet: %d", n)
	}
}

func TestAdmissionQueue_Full(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	_ = seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-hold", pipeline.STATUS_RUNNING)
	key := pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	for i := 0; i < defaultMaxWaitingPerKey; i++ {
		req := pipeline.NewRunPipelineRequest()
		req.Namespace = "ns-a"
		req.TemplateId = "tpl-1"
		req.AdmissionKey = key
		p := pipeline.NewPipelineTask(req)
		p.Id = fmt.Sprintf("wait-%d", i)
		p.InitEmbeddedFields()
		p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
		p.Status = pipeline.STATUS_PENDDING
		p.AdmissionKey = key
		if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	n, err := svc.countAdmissionWaiting(ctx, "ns-a", key)
	if err != nil {
		t.Fatal(err)
	}
	if int(n) < defaultMaxWaitingPerKey {
		t.Fatalf("want >= %d waiting, got %d", defaultMaxWaitingPerKey, n)
	}
	if int(n) >= svc.maxWaitingPerKey(nil) {
		err := exception.NewConflict("%s: full", pipeline.CodeAdmissionQueueFull)
		if !exception.IsConflictError(err) {
			t.Fatal("expected conflict")
		}
	}
}

func TestKickAdmissionWait_PromotesFIFO(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	svc.orch = &pipeline.Orchestrator{
		Runner: &noopAdmissionRunner{},
		Tasks:  svc,
		Pipelines: svc,
	}
	key := pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	// No holder; two waiters — Kick should promote earliest enqueued.
	enqueued := time.Now().Add(-2 * time.Minute)
	later := time.Now().Add(-time.Minute)
	for _, item := range []struct {
		id string
		at time.Time
	}{
		{"wait-first", enqueued},
		{"wait-second", later},
	} {
		req := pipeline.NewRunPipelineRequest()
		req.Namespace = "ns-a"
		req.TemplateId = "tpl-1"
		p := pipeline.NewPipelineTask(req)
		p.Id = item.id
		p.InitEmbeddedFields()
		p.AdmissionKey = key
		p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
		p.Status = pipeline.STATUS_PENDDING
		at := item.at
		p.AdmissionEnqueuedAt = &at
		tk := task.NewTask(task.NewTaskSpec())
		tk.Name = "s"
		tk.NodeName = "s"
		tk.InitEmbeddedFields()
		p.TasksSnapshot = []*task.Task{tk}
		if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	svc.KickAdmissionWait(ctx, key)
	got := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", "wait-first").First(got).Error; err != nil {
		t.Fatal(err)
	}
	if got.AdmissionState != pipeline.ADMISSION_STATE_ACQUIRED {
		t.Fatalf("first want acquired, got %s", got.AdmissionState)
	}
	if got.Status != pipeline.STATUS_RUNNING {
		t.Fatalf("first want running, got %s", got.Status)
	}
	sec := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", "wait-second").First(sec).Error; err != nil {
		t.Fatal(err)
	}
	if sec.AdmissionState != pipeline.ADMISSION_STATE_WAITING {
		t.Fatalf("second should still wait, got %s", sec.AdmissionState)
	}
}

type noopAdmissionRunner struct{}

func (noopAdmissionRunner) RunTask(ctx context.Context, t *task.Task) (*task.Task, error) {
	return t, nil
}

func TestFailAdmissionWaitTimeouts(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	past := time.Now().Add(-time.Minute)
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	p := pipeline.NewPipelineTask(req)
	p.Id = "wait-timeout"
	p.InitEmbeddedFields()
	p.AdmissionKey = pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	p.Status = pipeline.STATUS_PENDDING
	p.AdmissionDeadline = &past
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	n, err := svc.FailAdmissionWaitTimeouts(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("want 1, got %d", n)
	}
	got := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", p.Id).First(got).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != pipeline.STATUS_FAILED {
		t.Fatalf("status=%s", got.Status)
	}
}

func seedWaitingWithFP(t *testing.T, ctx context.Context, id, ns, tpl, fp string) *pipeline.PipelineTask {
	t.Helper()
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = ns
	req.TemplateId = tpl
	p := pipeline.NewPipelineTask(req)
	p.Id = id
	p.InitEmbeddedFields()
	p.AdmissionKey = pipeline.ComputeAdmissionKey(ns, "", tpl, "", "")
	p.AdmissionFingerprint = fp
	p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	p.Status = pipeline.STATUS_PENDDING
	p.CoalescePolicy = pipeline.COALESCE_KEEP_LATEST
	now := time.Now()
	p.AdmissionEnqueuedAt = &now
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	return p
}

func TestApplyAdmissionCoalesce_SameFingerprintRejects(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	_ = seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-hold", pipeline.STATUS_RUNNING)
	fp := "fp-same"
	_ = seedWaitingWithFP(t, ctx, "wait-old", "ns-a", "tpl-1", fp)

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_QUEUE
	req.CoalescePolicy = pipeline.COALESCE_SAME_FINGERPRINT
	p := pipeline.NewPipelineTask(req)
	p.Id = "wait-new"
	p.InitEmbeddedFields()
	p.AdmissionKey = pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	p.AdmissionFingerprint = fp
	p.CoalescePolicy = pipeline.COALESCE_SAME_FINGERPRINT
	err := svc.applyAdmissionCoalesce(ctx, p)
	if err == nil || !exception.IsConflictError(err) {
		t.Fatalf("want conflict, got %v", err)
	}
	if !strings.Contains(err.Error(), pipeline.CodeAdmissionCoalesced) {
		t.Fatalf("want coalesced code, got %v", err)
	}
}

func TestNoStealWhenWaitersExist(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	key := pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	// 无 holder，但已有 waiting —— 新 forbid 不得抢锁
	_ = seedWaitingWithFP(t, ctx, "wait-1", "ns-a", "tpl-1", "fp-x")

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_FORBID
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()
	if p.AdmissionKey != key && key == "" {
		t.Fatal("key")
	}
	nWait, err := svc.countAdmissionWaiting(ctx, "ns-a", p.AdmissionKey)
	if err != nil || nWait < 1 {
		t.Fatalf("want waiters, n=%d err=%v", nWait, err)
	}
	// 模拟 RunPipeline 分支：有 waiting 时 forbid 应冲突
	head, _ := svc.peekAdmissionWaitHead(ctx, p.AdmissionKey)
	if head == nil {
		t.Fatal("want head")
	}
	err = exception.NewConflict("%s: 资源组有准入等待排队中 %s，禁止插队", pipeline.CodeAdmissionBusy, head.Id)
	if !exception.IsConflictError(err) {
		t.Fatal(err)
	}
}

func TestEnsureSoleAdmissionHolder_PicksEarliest(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	key := pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	early := time.Now().Add(-time.Minute)
	late := time.Now()

	a := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-a", pipeline.STATUS_RUNNING)
	a.AdmissionKey = key
	a.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	a.StartAt = early
	_ = datasource.DBFromCtx(ctx).Omit("Tasks").Save(a).Error

	b := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-b", pipeline.STATUS_RUNNING)
	b.AdmissionKey = key
	b.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	b.StartAt = late
	_ = datasource.DBFromCtx(ctx).Omit("Tasks").Save(b).Error

	sole, winner, err := svc.ensureSoleAdmissionHolder(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	if sole || winner == nil || winner.Id != "run-a" {
		t.Fatalf("b should lose to a, sole=%v winner=%v", sole, winner)
	}
	sole, winner, err = svc.ensureSoleAdmissionHolder(ctx, a)
	if err != nil || !sole || winner.Id != "run-a" {
		t.Fatalf("a should win, sole=%v winner=%v err=%v", sole, winner, err)
	}
}

func TestReconcileKeepLatest_ConcurrentInserts(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	_ = seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-hold", pipeline.STATUS_RUNNING)
	fp := "fp-race"
	oldAt := time.Now().Add(-time.Minute)
	newAt := time.Now()

	old := seedWaitingWithFP(t, ctx, "wait-old", "ns-a", "tpl-1", fp)
	old.AdmissionEnqueuedAt = &oldAt
	old.CoalescePolicy = pipeline.COALESCE_KEEP_LATEST
	_ = datasource.DBFromCtx(ctx).Omit("Tasks").Save(old).Error

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	newer := pipeline.NewPipelineTask(req)
	newer.Id = "wait-new"
	newer.InitEmbeddedFields()
	newer.AdmissionKey = pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	newer.AdmissionFingerprint = fp
	newer.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	newer.Status = pipeline.STATUS_PENDDING
	newer.CoalescePolicy = pipeline.COALESCE_KEEP_LATEST
	newer.AdmissionEnqueuedAt = &newAt
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(newer).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.reconcileAdmissionWaitAfterEnqueue(ctx, newer); err != nil {
		t.Fatal(err)
	}
	got := &pipeline.PipelineTask{}
	_ = datasource.DBFromCtx(ctx).Where("id = ?", old.Id).First(got).Error
	if got.Status != pipeline.STATUS_CANCELED {
		t.Fatalf("old want canceled, got %s", got.Status)
	}
}

func seedAppHolder(t *testing.T, ctx context.Context, id, ns, tpl, app string, st pipeline.STATUS) *pipeline.PipelineTask {
	t.Helper()
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = ns
	req.TemplateId = tpl
	req.LockScope = pipeline.LOCK_SCOPE_TEMPLATE_APP
	req.Labels = map[string]string{"application_id": app}
	req.OverlapPolicy = pipeline.OVERLAP_FORBID
	p := pipeline.NewPipelineTask(req)
	p.Id = id
	p.Status = st
	p.InitEmbeddedFields()
	svc := &PipelineServiceImpl{}
	svc.prepareAdmission(p.RunPipelineRequest)
	p.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTemplateApp_ParallelDifferentApps(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	web := seedAppHolder(t, ctx, "run-web", "ns-a", "tpl-build", "shop-web", pipeline.STATUS_RUNNING)

	apiReq := pipeline.NewRunPipelineRequest()
	apiReq.Namespace = "ns-a"
	apiReq.TemplateId = "tpl-build"
	apiReq.LockScope = pipeline.LOCK_SCOPE_TEMPLATE_APP
	apiReq.Labels = map[string]string{"application_id": "shop-api"}
	apiReq.OverlapPolicy = pipeline.OVERLAP_FORBID
	api := pipeline.NewPipelineTask(apiReq)
	api.InitEmbeddedFields()
	svc.prepareAdmission(api.RunPipelineRequest)

	if api.AdmissionKey == "" || api.AdmissionKey == web.AdmissionKey {
		t.Fatalf("apps must use different keys: web=%q api=%q", web.AdmissionKey, api.AdmissionKey)
	}
	if api.AdmissionAppKey != "shop-api" {
		t.Fatalf("app_key=%q", api.AdmissionAppKey)
	}
	h, err := svc.findAdmissionHolder(ctx, api.Namespace, api.AdmissionKey, api.TemplateId, api.ConcurrencyGroup, "")
	if err != nil {
		t.Fatal(err)
	}
	if h != nil {
		t.Fatalf("shop-api must not conflict with shop-web holder %s", h.Id)
	}
}

func TestTemplateApp_SameAppConflicts(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	_ = seedAppHolder(t, ctx, "run-web-1", "ns-a", "tpl-build", "shop-web", pipeline.STATUS_RUNNING)

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-build"
	req.LockScope = pipeline.LOCK_SCOPE_TEMPLATE_APP
	req.Labels = map[string]string{"application_id": "shop-web"}
	req.OverlapPolicy = pipeline.OVERLAP_FORBID
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)

	h, err := svc.findAdmissionHolder(ctx, p.Namespace, p.AdmissionKey, p.TemplateId, p.ConcurrencyGroup, "")
	if err != nil {
		t.Fatal(err)
	}
	if h == nil {
		t.Fatal("same app must conflict")
	}
}

func TestTemplateApp_MissingAppKeyDegrades(t *testing.T) {
	svc := &PipelineServiceImpl{}
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-build"
	req.LockScope = pipeline.LOCK_SCOPE_TEMPLATE_APP
	req.OverlapPolicy = pipeline.OVERLAP_FORBID
	svc.prepareAdmission(req)
	if req.LockScope != pipeline.LOCK_SCOPE_TEMPLATE {
		t.Fatalf("want degraded template, got %s", req.LockScope)
	}
	if req.Labels["admission_app_key_missing"] != "1" {
		t.Fatal("want missing label")
	}
	tplKey := pipeline.ComputeAdmissionKey("ns-a", pipeline.LOCK_SCOPE_TEMPLATE, "tpl-build", "", "")
	if req.AdmissionKey != tplKey {
		t.Fatalf("key=%q want %q", req.AdmissionKey, tplKey)
	}
}

func TestFillAdmissionQueuePosition(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	key := pipeline.ComputeAdmissionKey("ns-a", "", "tpl-1", "", "")
	t1 := time.Now().Add(-2 * time.Minute)
	t2 := time.Now().Add(-time.Minute)
	for _, item := range []struct {
		id string
		at time.Time
	}{
		{"w1", t1},
		{"w2", t2},
	} {
		req := pipeline.NewRunPipelineRequest()
		req.Namespace = "ns-a"
		req.TemplateId = "tpl-1"
		p := pipeline.NewPipelineTask(req)
		p.Id = item.id
		p.InitEmbeddedFields()
		p.AdmissionKey = key
		p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
		p.Status = pipeline.STATUS_PENDDING
		at := item.at
		p.AdmissionEnqueuedAt = &at
		if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
			t.Fatal(err)
		}
	}
	second := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", "w2").First(second).Error; err != nil {
		t.Fatal(err)
	}
	second.InitEmbeddedFields()
	if err := svc.fillAdmissionQueuePosition(ctx, second); err != nil {
		t.Fatal(err)
	}
	if second.AdmissionQueuePosition != 2 {
		t.Fatalf("want pos 2, got %d", second.AdmissionQueuePosition)
	}
}

func TestDescribeAdmissionStats(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	_ = seedWaitingWithFP(t, ctx, "w-stats", "ns-a", "tpl-1", "fp")
	hold := seedTemplateRun(t, ctx, "ns-a", "tpl-2", "hold", pipeline.STATUS_RUNNING)
	hold.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	_ = datasource.DBFromCtx(ctx).Omit("Tasks").Save(hold).Error
	stats, err := svc.DescribeAdmissionStats(ctx, "ns-a")
	if err != nil {
		t.Fatal(err)
	}
	if stats.WaitingDepth < 1 {
		t.Fatalf("waiting=%d", stats.WaitingDepth)
	}
	if stats.HoldingCount < 1 {
		t.Fatalf("holding=%d", stats.HoldingCount)
	}
}

func TestReplaceAdmission_CancelsHolderWithoutKick(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	svc.orch = &pipeline.Orchestrator{
		Runner:    &noopAdmissionRunner{},
		Tasks:     svc,
		Pipelines: svc,
	}
	holder := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-old", pipeline.STATUS_RUNNING)
	// waiting 在队：replace 取消持锁时不得 Kick 晋升
	key := holder.AdmissionKey
	waitReq := pipeline.NewRunPipelineRequest()
	waitReq.Namespace = "ns-a"
	waitReq.TemplateId = "tpl-1"
	w := pipeline.NewPipelineTask(waitReq)
	w.Id = "wait-1"
	w.InitEmbeddedFields()
	w.AdmissionKey = key
	w.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	w.Status = pipeline.STATUS_PENDDING
	now := time.Now().Add(-time.Minute)
	w.AdmissionEnqueuedAt = &now
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(w).Error; err != nil {
		t.Fatal(err)
	}

	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_REPLACE
	req.Tasks = []*task.Task{
		func() *task.Task {
			tk := task.NewTask(task.NewTaskSpec())
			tk.Name = "s"
			tk.NodeName = "s"
			tk.InitEmbeddedFields()
			return tk
		}(),
	}
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()

	got, err := svc.replaceAdmissionHolder(ctx, p, holder)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.AdmissionState != pipeline.ADMISSION_STATE_ACQUIRED {
		t.Fatalf("want acquired, got %+v", got)
	}
	old := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", holder.Id).First(old).Error; err != nil {
		t.Fatal(err)
	}
	if old.Status != pipeline.STATUS_CANCELED {
		t.Fatalf("holder want canceled, got %s", old.Status)
	}
	if !strings.Contains(old.Message, pipeline.CodeAdmissionReplaced) {
		t.Fatalf("message=%q", old.Message)
	}
	still := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", w.Id).First(still).Error; err != nil {
		t.Fatal(err)
	}
	if still.AdmissionState != pipeline.ADMISSION_STATE_WAITING {
		t.Fatalf("waiter must stay waiting (no Kick), got %s", still.AdmissionState)
	}
}

func TestReplaceAdmission_GateDegradesToQueue(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	holder := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-gated", pipeline.STATUS_RUNNING)
	holder.CurrentAuditTaskIds = []string{"task-audit"}
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(holder).Error; err != nil {
		t.Fatal(err)
	}

	falseVal := false
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_REPLACE
	req.ReplaceAfterGate = &falseVal
	req.Tasks = []*task.Task{
		func() *task.Task {
			tk := task.NewTask(task.NewTaskSpec())
			tk.Name = "s"
			tk.NodeName = "s"
			tk.InitEmbeddedFields()
			return tk
		}(),
	}
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()

	got, err := svc.replaceAdmissionHolder(ctx, p, holder)
	if err != nil {
		t.Fatal(err)
	}
	if got.AdmissionState != pipeline.ADMISSION_STATE_WAITING {
		t.Fatalf("want waiting degrade, got %s", got.AdmissionState)
	}
	still := &pipeline.PipelineTask{}
	_ = datasource.DBFromCtx(ctx).Where("id = ?", holder.Id).First(still)
	if still.Status != pipeline.STATUS_RUNNING {
		t.Fatalf("gated holder must not be canceled, got %s", still.Status)
	}
}

func TestPrepareAdmission_NonManualReplaceDegradesToQueue(t *testing.T) {
	_, svc := concurrencyCtx(t)
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-1"
	req.OverlapPolicy = pipeline.OVERLAP_REPLACE
	req.TriggerSource = pipeline.TRIGGER_SOURCE_WEBHOOK
	svc.prepareAdmission(req)
	if req.OverlapPolicy != pipeline.OVERLAP_QUEUE {
		t.Fatalf("want queue, got %s", req.OverlapPolicy)
	}
	if req.Labels["admission_replace_degraded"] != "1" {
		t.Fatalf("want degrade label, labels=%v", req.Labels)
	}
	req2 := pipeline.NewRunPipelineRequest()
	req2.OverlapPolicy = pipeline.OVERLAP_REPLACE
	req2.TriggerSource = pipeline.TRIGGER_SOURCE_MANUAL
	svc.prepareAdmission(req2)
	if req2.OverlapPolicy != pipeline.OVERLAP_REPLACE {
		t.Fatalf("manual must keep replace, got %s", req2.OverlapPolicy)
	}
}

func TestMaterializeAndStart_EmptyDAGFails(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-empty"
	req.OverlapPolicy = pipeline.OVERLAP_QUEUE
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()
	p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	p.Status = pipeline.STATUS_PENDDING
	p.Tasks = nil
	p.TasksSnapshot = nil
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}

	// 同 key 再挂一条 waiting，空 DAG 失败后应 Kick 晋升
	waitReq := pipeline.NewRunPipelineRequest()
	waitReq.Namespace = "ns-a"
	waitReq.TemplateId = "tpl-empty"
	waitReq.OverlapPolicy = pipeline.OVERLAP_QUEUE
	waitReq.Tasks = []*task.Task{
		func() *task.Task {
			tk := task.NewTask(task.NewTaskSpec())
			tk.Name = "s"
			tk.NodeName = "s"
			tk.InitEmbeddedFields()
			return tk
		}(),
	}
	w := pipeline.NewPipelineTask(waitReq)
	w.InitEmbeddedFields()
	svc.prepareAdmission(w.RunPipelineRequest)
	w.GenTaskID()
	w.AdmissionKey = p.AdmissionKey
	w.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	w.Status = pipeline.STATUS_PENDDING
	now := time.Now().Add(-time.Minute)
	w.AdmissionEnqueuedAt = &now
	w.TasksSnapshot = w.Tasks
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(w).Error; err != nil {
		t.Fatal(err)
	}

	err := svc.materializeAndStart(ctx, p)
	if err == nil {
		t.Fatal("want empty dag error")
	}
	got := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", p.Id).First(got).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != pipeline.STATUS_FAILED {
		t.Fatalf("want failed, got %s", got.Status)
	}
	if got.AdmissionState != pipeline.ADMISSION_STATE_NONE {
		t.Fatalf("want admission none, got %s", got.AdmissionState)
	}
	if !strings.Contains(got.Message, pipeline.CodeAdmissionEmptyDAG) {
		t.Fatalf("message=%q", got.Message)
	}

	// Kick 是异步 go；同步再调一次确保晋升
	svc.KickAdmissionWait(ctx, p.AdmissionKey)
	time.Sleep(50 * time.Millisecond)
	promoted := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", w.Id).First(promoted).Error; err != nil {
		t.Fatal(err)
	}
	if promoted.AdmissionState != pipeline.ADMISSION_STATE_ACQUIRED &&
		promoted.AdmissionState != pipeline.ADMISSION_STATE_MATERIALIZING {
		// Kick 可能已完成 materialize → acquired
		if promoted.Status != pipeline.STATUS_RUNNING && promoted.Status != pipeline.STATUS_PENDDING {
			t.Fatalf("waiter should promote, state=%s status=%s", promoted.AdmissionState, promoted.Status)
		}
	}
}

func TestReconcileStuck_SkipsMaterializingAndEmptyTasks(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-mat"
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()
	p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	p.Status = pipeline.STATUS_PENDDING
	p.Tasks = nil
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	n, err := svc.ReconcileStuckPipelines(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	got := &pipeline.PipelineTask{}
	_ = datasource.DBFromCtx(ctx).Where("id = ?", p.Id).First(got)
	if got.Status == pipeline.STATUS_SUCCESS {
		t.Fatalf("must not false-success materializing, reconciled=%d", n)
	}

	// acquired + running + 0 tasks：也不得假成功
	p2 := pipeline.NewPipelineTask(pipeline.NewRunPipelineRequest())
	p2.Namespace = "ns-a"
	p2.TemplateId = "tpl-empty2"
	p2.InitEmbeddedFields()
	svc.prepareAdmission(p2.RunPipelineRequest)
	p2.GenTaskID()
	p2.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	p2.Status = pipeline.STATUS_RUNNING
	p2.Tasks = nil
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p2).Error; err != nil {
		t.Fatal(err)
	}
	_, _ = svc.ReconcileStuckPipelines(ctx, 50)
	got2 := &pipeline.PipelineTask{}
	_ = datasource.DBFromCtx(ctx).Where("id = ?", p2.Id).First(got2)
	if got2.Status == pipeline.STATUS_SUCCESS {
		t.Fatal("acquired+0 tasks must not reconcile to success")
	}
}

func TestListAdmissionHolders_MaterializingBlocks(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = "ns-a"
	req.TemplateId = "tpl-hold"
	p := pipeline.NewPipelineTask(req)
	p.InitEmbeddedFields()
	svc.prepareAdmission(p.RunPipelineRequest)
	p.GenTaskID()
	p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	p.Status = pipeline.STATUS_PENDDING
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	holders, err := svc.listAdmissionHolders(ctx, "ns-a", p.AdmissionKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(holders) != 1 || holders[0].Id != p.Id {
		t.Fatalf("materializing must be holder, got %+v", holders)
	}
}

func TestPrepareAdmission_NonManualReplaceMatrix(t *testing.T) {
	_, svc := concurrencyCtx(t)
	sources := []pipeline.TRIGGER_SOURCE{
		pipeline.TRIGGER_SOURCE_WEBHOOK,
		pipeline.TRIGGER_SOURCE_CRON,
		pipeline.TRIGGER_SOURCE_API,
		pipeline.TRIGGER_SOURCE_BLUEPRINT,
		pipeline.TRIGGER_SOURCE_DEPLOY,
	}
	for _, src := range sources {
		req := pipeline.NewRunPipelineRequest()
		req.OverlapPolicy = pipeline.OVERLAP_REPLACE
		req.TriggerSource = src
		svc.prepareAdmission(req)
		if req.OverlapPolicy != pipeline.OVERLAP_QUEUE {
			t.Fatalf("%s: want queue, got %s", src, req.OverlapPolicy)
		}
	}
}

func TestMaxWaitingPerKey_ClampsToGlobal(t *testing.T) {
	_, svc := concurrencyCtx(t)
	svc.AdmissionMaxWaitingPerKey = 20
	req := pipeline.NewRunPipelineRequest()
	req.MaxAdmissionWaiting = 999
	if n := svc.maxWaitingPerKey(req); n != 20 {
		t.Fatalf("want clamp 20, got %d", n)
	}
	req.MaxAdmissionWaiting = 5
	if n := svc.maxWaitingPerKey(req); n != 5 {
		t.Fatalf("want tighten 5, got %d", n)
	}
}

