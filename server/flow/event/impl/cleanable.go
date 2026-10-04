package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type eventCleanable struct{}

func (eventCleanable) ResourceKind() string { return "event" }

func (eventCleanable) Stock(ctx context.Context, cutoffs storagegrade.StockCutoffs) ([]storagegrade.PriorityCount, error) {
	return storagegrade.QueryPriorityStock(ctx, &event.Event{}, "time", "", nil, cutoffs)
}

func (eventCleanable) PurgeBatch(ctx context.Context, priority storagegrade.StoragePriority, olderThan time.Time, limit int) (int64, error) {
	if storagegrade.Normalize(priority) == storagegrade.StoragePriorityPermanent {
		return 0, nil
	}
	if limit <= 0 {
		limit = 5000
	}
	var ids []string
	err := datasource.DBFromCtx(ctx).Model(&event.Event{}).
		Select("id").
		Where("storage_priority = ? AND time < ?", int16(priority), olderThan).
		Order("time asc").
		Limit(limit).
		Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	res := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Delete(&event.Event{})
	return res.RowsAffected, res.Error
}

func registerEventCleanable() {
	storagegrade.RegisterCleanable(eventCleanable{})
}
