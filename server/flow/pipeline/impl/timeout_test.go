package impl

import (
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/rs/zerolog"
)

func TestFailTimedOutPipelines(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	l := zerolog.Nop()
	svc.log = &l

	expired := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-expired", pipeline.STATUS_RUNNING)
	expired.TimeoutSecond = 60
	expired.StartAt = time.Now().Add(-2 * time.Minute)
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(expired).Error; err != nil {
		t.Fatal(err)
	}

	fresh := seedTemplateRun(t, ctx, "ns-a", "tpl-2", "run-fresh", pipeline.STATUS_RUNNING)
	fresh.TimeoutSecond = 3600
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(fresh).Error; err != nil {
		t.Fatal(err)
	}

	unlimited := seedTemplateRun(t, ctx, "ns-a", "tpl-3", "run-unlimited", pipeline.STATUS_RUNNING)
	unlimited.TimeoutSecond = 0
	unlimited.StartAt = time.Now().Add(-24 * time.Hour)
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(unlimited).Error; err != nil {
		t.Fatal(err)
	}

	n, err := svc.FailTimedOutPipelines(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("failed count=%d want 1", n)
	}

	got := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", expired.Id).Take(got).Error; err != nil {
		t.Fatal(err)
	}
	got.InitEmbeddedFields()
	if got.Status != pipeline.STATUS_FAILED {
		t.Fatalf("expired status=%s", got.Status)
	}
	if !strings.Contains(got.Message, pipeline.CodePipelineTimeout) {
		t.Fatalf("message=%q", got.Message)
	}

	for _, id := range []string{fresh.Id, unlimited.Id} {
		row := &pipeline.PipelineTask{}
		if err := datasource.DBFromCtx(ctx).Where("id = ?", id).Take(row).Error; err != nil {
			t.Fatal(err)
		}
		row.InitEmbeddedFields()
		if row.Status != pipeline.STATUS_RUNNING {
			t.Fatalf("%s status=%s want running", id, row.Status)
		}
	}
}

func TestEscalateApproachingTimeouts(t *testing.T) {
	ctx, svc := concurrencyCtx(t)
	l := zerolog.Nop()
	svc.log = &l

	near := seedTemplateRun(t, ctx, "ns-a", "tpl-1", "run-near", pipeline.STATUS_RUNNING)
	near.TimeoutSecond = 100
	near.StartAt = time.Now().Add(-85 * time.Second)
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(near).Error; err != nil {
		t.Fatal(err)
	}

	fresh := seedTemplateRun(t, ctx, "ns-a", "tpl-2", "run-fresh", pipeline.STATUS_RUNNING)
	fresh.TimeoutSecond = 100
	fresh.StartAt = time.Now().Add(-10 * time.Second)
	if err := datasource.DBFromCtx(ctx).Omit("Tasks").Save(fresh).Error; err != nil {
		t.Fatal(err)
	}

	n, err := svc.EscalateApproachingTimeouts(ctx, 20, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("escalated=%d want 1", n)
	}

	got := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", near.Id).Take(got).Error; err != nil {
		t.Fatal(err)
	}
	got.InitEmbeddedFields()
	if got.EscalationAt == nil {
		t.Fatal("escalation_at not set")
	}
	if got.Status != pipeline.STATUS_RUNNING {
		t.Fatalf("status=%s", got.Status)
	}
	if !strings.Contains(got.Message, "即将超时") {
		t.Fatalf("message=%q", got.Message)
	}

	n, err = svc.EscalateApproachingTimeouts(ctx, 20, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("second pass escalated=%d want 0", n)
	}

	freshRow := &pipeline.PipelineTask{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", fresh.Id).Take(freshRow).Error; err != nil {
		t.Fatal(err)
	}
	freshRow.InitEmbeddedFields()
	if freshRow.EscalationAt != nil {
		t.Fatal("fresh run should not escalate")
	}
}
