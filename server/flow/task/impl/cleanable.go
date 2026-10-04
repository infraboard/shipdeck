package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/storagegrade"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type taskCleanable struct{}

func (taskCleanable) ResourceKind() string { return "task" }

func (taskCleanable) Stock(ctx context.Context, cutoffs storagegrade.StockCutoffs) ([]storagegrade.PriorityCount, error) {
	return storagegrade.QueryPriorityStock(ctx, &task.Task{}, "create_at", " AND status IN ?", []any{taskTerminalStatuses()}, cutoffs)
}

func taskTerminalStatuses() []string {
	return []string{
		string(task.STATUS_SUCCESS),
		string(task.STATUS_FAILED),
		string(task.STATUS_SKIP),
		string(task.STATUS_CANCELED),
	}
}

func (taskCleanable) PurgeBatch(ctx context.Context, priority storagegrade.StoragePriority, olderThan time.Time, limit int) (int64, error) {
	if storagegrade.Normalize(priority) == storagegrade.StoragePriorityPermanent {
		return 0, nil
	}
	if limit <= 0 {
		limit = 5000
	}
	terminal := taskTerminalStatuses()
	var ids []string
	err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Select("id").
		Where("storage_priority = ? AND create_at < ? AND status IN ?", int16(priority), olderThan, terminal).
		Order("create_at asc").
		Limit(limit).
		Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	_ = datasource.DBFromCtx(ctx).Where("task_id IN ?", ids).Delete(&task.TaskStateBlob{})
	res := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Delete(&task.Task{})
	return res.RowsAffected, res.Error
}

func registerTaskCleanable() {
	storagegrade.RegisterCleanable(taskCleanable{})
}
