package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
	"gorm.io/gorm"
)

func applyTaskDurationOrder(query *gorm.DB, orderBy string) *gorm.DB {
	switch strings.TrimSpace(orderBy) {
	case "run_ms":
		return query.Order(task.SQLExprRunMs + " DESC").Order("create_at DESC")
	case "queue_ms":
		return query.Order(task.SQLExprQueueMs + " DESC").Order("create_at DESC")
	case "total_ms":
		return query.Order(task.SQLExprTotalMs + " DESC").Order("create_at DESC")
	default:
		return query.Order("create_at DESC")
	}
}

func (s *TaskServiceImpl) QueryTaskAnalytics(ctx context.Context, in *task.QueryTaskAnalyticsRequest) (*task.TaskAnalytics, error) {
	if in == nil {
		in = &task.QueryTaskAnalyticsRequest{}
	}
	now := time.Now()
	window := in.NormalizedWindow()
	in.Window = window
	since := in.Since(now)

	q := task.NewQueryTaskRequest()
	q.Namespace = strings.TrimSpace(in.Namespace)
	q.RefJobName = strings.TrimSpace(in.RefJobName)
	q.Since = since.UTC().Format(time.RFC3339)
	q.PageSize = uint64(task.AnalyticsSampleCap)
	q.PageNumber = 1

	set, err := s.QueryTask(ctx, q)
	if err != nil {
		return nil, err
	}
	out := task.BuildTaskAnalytics(set.Items, window, since, now)
	if set != nil && set.Total > int64(task.AnalyticsSampleCap) {
		out.Capped = true
	}
	return out, nil
}
