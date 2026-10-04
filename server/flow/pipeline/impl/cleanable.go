package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type pipelineCleanable struct{}

func (pipelineCleanable) ResourceKind() string { return "pipeline_task" }

func (pipelineCleanable) Stock(ctx context.Context, cutoffs storagegrade.StockCutoffs) ([]storagegrade.PriorityCount, error) {
	return storagegrade.QueryPriorityStock(ctx, &pipeline.PipelineTask{}, "start_at", " AND status IN ?", []any{pipelineTerminalStatuses()}, cutoffs)
}

func pipelineTerminalStatuses() []string {
	return []string{
		string(pipeline.STATUS_SUCCESS),
		string(pipeline.STATUS_FAILED),
		string(pipeline.STATUS_CANCELED),
	}
}

func (pipelineCleanable) PurgeBatch(ctx context.Context, priority storagegrade.StoragePriority, olderThan time.Time, limit int) (int64, error) {
	if storagegrade.Normalize(priority) == storagegrade.StoragePriorityPermanent {
		return 0, nil
	}
	if limit <= 0 {
		limit = 5000
	}
	terminal := pipelineTerminalStatuses()
	var ids []string
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Select("id").
		Where("storage_priority = ? AND start_at < ? AND status IN ?", int16(priority), olderThan, terminal).
		Order("start_at asc").
		Limit(limit).
		Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	res := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Delete(&pipeline.PipelineTask{})
	return res.RowsAffected, res.Error
}

func registerPipelineCleanable() {
	storagegrade.RegisterCleanable(pipelineCleanable{})
}
