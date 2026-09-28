package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"gorm.io/gorm"
)

func applyPipelineDurationOrder(query *gorm.DB, orderBy string) *gorm.DB {
	switch strings.TrimSpace(orderBy) {
	case "run_ms":
		return query.Order(pipeline.SQLExprRunMs + " DESC").Order("start_at DESC")
	default:
		return query.Order("start_at DESC")
	}
}

func applyAnomalyFilter(query *gorm.DB, kind string) *gorm.DB {
	switch pipeline.NormalizeAnomalyKind(kind) {
	case pipeline.AnomalyFailed:
		return query.Where("status = ?", pipeline.STATUS_FAILED)
	case pipeline.AnomalyTimeout:
		return query.Where("message LIKE ? OR message LIKE ?",
			"%"+pipeline.CodePipelineTimeout+"%",
			"%"+pipeline.CodeAdmissionWaitTimeout+"%")
	case pipeline.AnomalyCanceled:
		return query.Where("status = ?", pipeline.STATUS_CANCELED)
	case pipeline.AnomalyAdmissionWait:
		return query.Where("admission_state = ?", pipeline.ADMISSION_STATE_WAITING)
	case pipeline.AnomalyAudit:
		return query.Where(
			`EXISTS (SELECT 1 FROM devops_tasks t WHERE t.pipeline_task_id = devops_pipeline_records.id AND t.status = ?)`,
			task.STATUS_PENDING_AUDIT,
		)
	case pipeline.AnomalyWaiting:
		return query.Where(
			`EXISTS (SELECT 1 FROM devops_tasks t WHERE t.pipeline_task_id = devops_pipeline_records.id AND t.status = ?)`,
			task.STATUS_WAITING,
		)
	case pipeline.AnomalyEscalation:
		return query.Where("escalation_at IS NOT NULL")
	case pipeline.AnomalyLiveSlow:
		return query.Where("status IN ?", []pipeline.STATUS{pipeline.STATUS_PENDDING, pipeline.STATUS_RUNNING}).
			Where(pipeline.SQLExprRunMs+" >= ?", pipeline.LiveSlowMs)
	default:
		return query
	}
}

func (i *PipelineServiceImpl) QueryPipelineAnalytics(ctx context.Context, in *pipeline.QueryPipelineAnalyticsRequest) (*pipeline.PipelineAnalytics, error) {
	if in == nil {
		in = &pipeline.QueryPipelineAnalyticsRequest{}
	}
	now := time.Now()
	window := in.NormalizedWindow()
	in.Window = window
	since := in.Since(now)

	q := pipeline.NewQueryPipelineTaskRequest()
	q.Namespace = strings.TrimSpace(in.Namespace)
	q.TemplateId = strings.TrimSpace(in.TemplateId)
	q.Since = since.UTC().Format(time.RFC3339)
	q.PageSize = uint64(pipeline.AnalyticsSampleCap)
	q.PageNumber = 1
	q.WithTemplateName = true

	set, err := i.QueryPipelineTask(ctx, q)
	if err != nil {
		return nil, err
	}
	parked, err := loadParkedIndex(ctx, pipelineIDs(set.Items))
	if err != nil {
		return nil, err
	}
	out := pipeline.BuildPipelineAnalytics(set.Items, window, since, now, parked)
	if set != nil && set.Total > int64(pipeline.AnalyticsSampleCap) {
		out.Capped = true
	}
	return out, nil
}

func pipelineIDs(items []*pipeline.PipelineTask) []string {
	ids := make([]string, 0, len(items))
	for _, p := range items {
		if p != nil && strings.TrimSpace(p.Id) != "" {
			ids = append(ids, p.Id)
		}
	}
	return ids
}

func loadParkedIndex(ctx context.Context, ids []string) (*pipeline.ParkedIndex, error) {
	out := &pipeline.ParkedIndex{
		Audit:   map[string]bool{},
		Waiting: map[string]bool{},
	}
	if len(ids) == 0 {
		return out, nil
	}
	type row struct {
		PipelineTaskId string      `gorm:"column:pipeline_task_id"`
		Status         task.STATUS `gorm:"column:status"`
	}
	var rows []row
	err := datasource.DBFromCtx(ctx).
		Table("devops_tasks").
		Select("pipeline_task_id, status").
		Where("pipeline_task_id IN ?", ids).
		Where("status IN ?", []task.STATUS{task.STATUS_PENDING_AUDIT, task.STATUS_WAITING}).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		id := strings.TrimSpace(r.PipelineTaskId)
		if id == "" {
			continue
		}
		switch r.Status {
		case task.STATUS_PENDING_AUDIT:
			out.Audit[id] = true
		case task.STATUS_WAITING:
			out.Waiting[id] = true
		}
	}
	return out, nil
}
