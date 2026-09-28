package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func concurrencyCtx(t *testing.T) (context.Context, *PipelineServiceImpl) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&pipeline.PipelineTask{}, &task.Task{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db), &PipelineServiceImpl{}
}

func seedTemplateRun(t *testing.T, ctx context.Context, ns, templateID, id string, st pipeline.STATUS) *pipeline.PipelineTask {
	t.Helper()
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = ns
	req.TemplateId = templateID
	p := pipeline.NewPipelineTask(req)
	p.Id = id
	p.Status = st
	p.InitEmbeddedFields()
	p.AdmissionKey = pipeline.ComputeAdmissionKey(ns, "", templateID, "", "")
	p.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Create(p).Error; err != nil {
		t.Fatal(err)
	}
	return p
}

func TestErrIfTemplateBusy_SkipEmptyTemplate(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	if err := svc.errIfTemplateBusy(ctx, "ns-a", "", "", ""); err != nil {
		t.Fatalf("empty template_id should skip: %v", err)
	}
}

func TestErrIfTemplateBusy_ConflictOnRunning(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_RUNNING)
	err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-1", "", "")
	if !exception.IsConflictError(err) {
		t.Fatalf("want conflict, got %v", err)
	}
}

func TestErrIfTemplateBusy_ConflictOnPending(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_PENDDING)
	err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-1", "", "")
	if !exception.IsConflictError(err) {
		t.Fatalf("want conflict, got %v", err)
	}
}

func TestErrIfTemplateBusy_ExcludeSelf(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_RUNNING)
	if err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-1", "", "run-1"); err != nil {
		t.Fatalf("exclude self should pass: %v", err)
	}
}

func TestErrIfTemplateBusy_SuccessNotBusy(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_SUCCESS)
	if err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-1", "", ""); err != nil {
		t.Fatalf("success should not block: %v", err)
	}
}

func TestErrIfTemplateBusy_OtherNamespace(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_RUNNING)
	if err := svc.errIfTemplateBusy(ctx, "ns-b", "tpl-1", "", ""); err != nil {
		t.Fatalf("other namespace should not block: %v", err)
	}
}

func TestErrIfTemplateBusy_DefaultNamespace(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	seedTemplateRun(t, ctx, namespace.DEFAULT_NS_NAME, "tpl-1", "run-1", pipeline.STATUS_RUNNING)
	err := svc.errIfTemplateBusy(ctx, "", "tpl-1", "", "")
	if !exception.IsConflictError(err) {
		t.Fatalf("empty ns should use default: %v", err)
	}
}

func TestErrIfTemplateBusy_NamedGroupCrossTemplate(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	a := seedTemplateRun(t, ctx, "ns-a", "tpl-a", "run-a", pipeline.STATUS_RUNNING)
	a.ConcurrencyGroup = "prod-deploy"
	a.AdmissionKey = pipeline.ComputeAdmissionKey("ns-a", "", "tpl-a", "prod-deploy", "")
	a.LockScope = pipeline.LOCK_SCOPE_GROUP
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(a).Error; err != nil {
		t.Fatal(err)
	}
	err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-b", "prod-deploy", "")
	if !exception.IsConflictError(err) {
		t.Fatalf("same group should conflict across templates, got %v", err)
	}
	if err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-b", "other-group", ""); err != nil {
		t.Fatalf("other group should not block: %v", err)
	}
	if err := svc.errIfTemplateBusy(ctx, "ns-a", "tpl-b", "", ""); err != nil {
		t.Fatalf("empty group should only lock same template: %v", err)
	}
}

func TestRollbackNewRun(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	p := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-1", pipeline.STATUS_RUNNING)
	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "a"
	tk.PipelineTaskId = p.Id
	tk.InitEmbeddedFields()
	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		t.Fatal(err)
	}
	svc.rollbackNewRun(ctx, p)

	db := datasource.DBFromCtx(ctx)
	var n int64
	if err := db.Model(&pipeline.PipelineTask{}).Where("id = ?", p.Id).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("pipeline row still exists: %d", n)
	}
	if err := db.Model(&task.Task{}).Where("pipeline_task_id = ?", p.Id).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("child task still exists: %d", n)
	}
}
