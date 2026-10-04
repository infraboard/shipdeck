package impl

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type cronRecordCleanable struct{}

func (cronRecordCleanable) ResourceKind() string { return "cron_record" }

func (cronRecordCleanable) Stock(ctx context.Context, cutoffs storagegrade.StockCutoffs) ([]storagegrade.PriorityCount, error) {
	return storagegrade.QueryPriorityStock(
		ctx, &crontab.CronRecord{}, "triggered_at", " AND status <> ?",
		[]any{crontab.RECORD_STATUS_RECEIVED}, cutoffs,
	)
}

func (cronRecordCleanable) PurgeBatch(ctx context.Context, priority storagegrade.StoragePriority, olderThan time.Time, limit int) (int64, error) {
	if storagegrade.Normalize(priority) == storagegrade.StoragePriorityPermanent {
		return 0, nil
	}
	if limit <= 0 {
		limit = 5000
	}
	var ids []string
	err := datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).
		Select("id").
		Where("storage_priority = ? AND triggered_at < ? AND status <> ?", int16(priority), olderThan, crontab.RECORD_STATUS_RECEIVED).
		Order("triggered_at asc").
		Limit(limit).
		Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	res := datasource.DBFromCtx(ctx).Where("id IN ?", ids).Delete(&crontab.CronRecord{})
	return res.RowsAffected, res.Error
}

func registerCronRecordCleanable() {
	storagegrade.RegisterCleanable(cronRecordCleanable{})
}
