package impl

import (
	"context"
	"time"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

const snapshotNonEmptySQL = `(JSON_LENGTH(COALESCE(spec_snapshot, CAST('{}' AS JSON))) > 0 OR JSON_LENGTH(COALESCE(config_snapshot, CAST('{}' AS JSON))) > 0)`

const emptySnapshotSQL = `CAST('{}' AS JSON)`

const maxRetentionBatches = 2000

func failedRetentionStatuses() []string {
	return []string{
		string(servicedeploy.DEPLOY_STATUS_FAILED),
		string(servicedeploy.DEPLOY_STATUS_CANCELLED),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_CANCELLED),
	}
}

func successRetentionStatuses() []string {
	return []string{
		string(servicedeploy.DEPLOY_STATUS_SUCCESS),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS),
	}
}

func (i *ServiceDeployServiceImpl) PurgeSnapshots(ctx context.Context) error {
	batch := i.retentionBatch()
	strippedFailed, deletedFailed, strippedSuccess := int64(0), int64(0), int64(0)
	if i.RetentionFailedDays > 0 {
		cutoff := time.Now().AddDate(0, 0, -i.RetentionFailedDays)
		n, err := i.stripSnapshots(ctx, failedRetentionStatuses(), cutoff, batch)
		if err != nil {
			return err
		}
		strippedFailed = n
		if i.RetentionFailedDelete {
			n, err = i.deleteFinished(ctx, failedRetentionStatuses(), cutoff, batch)
			if err != nil {
				return err
			}
			deletedFailed = n
		}
	}
	if i.RetentionSuccessKeep > 0 {
		minDays := i.RetentionSuccessMinDays
		if minDays <= 0 {
			minDays = 90
		}
		cutoff := time.Now().AddDate(0, 0, -minDays)
		n, err := i.stripSuccessVictims(ctx, cutoff, i.RetentionSuccessKeep, batch)
		if err != nil {
			return err
		}
		strippedSuccess = n
	}
	if strippedFailed+deletedFailed+strippedSuccess > 0 {
		i.log.Info().
			Int64("failed_stripped", strippedFailed).
			Int64("failed_deleted", deletedFailed).
			Int64("success_stripped", strippedSuccess).
			Msg("service_deploy snapshot retention done")
	}
	return nil
}

func (i *ServiceDeployServiceImpl) retentionBatch() int {
	if i.RetentionBatchSize <= 0 {
		return 500
	}
	return i.RetentionBatchSize
}

func (i *ServiceDeployServiceImpl) stripSnapshots(ctx context.Context, statuses []string, cutoff time.Time, batch int) (int64, error) {
	db := datasource.DBFromCtx(ctx)
	var total int64
	sql := `UPDATE mdeploy_service_deploys
SET spec_snapshot = ` + emptySnapshotSQL + `, config_snapshot = ` + emptySnapshotSQL + `
WHERE finished_at IS NOT NULL AND finished_at < ? AND status IN ? AND ` + snapshotNonEmptySQL + `
LIMIT ?`
	for n := 0; n < maxRetentionBatches; n++ {
		res := db.Exec(sql, cutoff, statuses, batch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			break
		}
	}
	return total, nil
}

func (i *ServiceDeployServiceImpl) deleteFinished(ctx context.Context, statuses []string, cutoff time.Time, batch int) (int64, error) {
	db := datasource.DBFromCtx(ctx)
	var total int64
	sql := `DELETE FROM mdeploy_service_deploys
WHERE finished_at IS NOT NULL AND finished_at < ? AND status IN ?
LIMIT ?`
	for n := 0; n < maxRetentionBatches; n++ {
		res := db.Exec(sql, cutoff, statuses, batch)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if res.RowsAffected < int64(batch) {
			break
		}
	}
	return total, nil
}

func (i *ServiceDeployServiceImpl) stripSuccessVictims(ctx context.Context, cutoff time.Time, keep, batch int) (int64, error) {
	db := datasource.DBFromCtx(ctx)
	var total int64
	idSQL := `SELECT id FROM (
  SELECT id, finished_at, spec_snapshot, config_snapshot,
    ROW_NUMBER() OVER (PARTITION BY deploy_unit_id ORDER BY finished_at DESC, id DESC) AS rn
  FROM mdeploy_service_deploys
  WHERE status IN ? AND finished_at IS NOT NULL
) t
WHERE t.rn > ? AND t.finished_at < ? AND (
  JSON_LENGTH(COALESCE(t.spec_snapshot, CAST('{}' AS JSON))) > 0
  OR JSON_LENGTH(COALESCE(t.config_snapshot, CAST('{}' AS JSON))) > 0
)
LIMIT ?`
	updSQL := `UPDATE mdeploy_service_deploys
SET spec_snapshot = ` + emptySnapshotSQL + `, config_snapshot = ` + emptySnapshotSQL + `
WHERE id IN ?`
	statuses := successRetentionStatuses()
	for n := 0; n < maxRetentionBatches; n++ {
		var ids []string
		if err := db.Raw(idSQL, statuses, keep, cutoff, batch).Scan(&ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			break
		}
		res := db.Exec(updSQL, ids)
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
		if len(ids) < batch {
			break
		}
	}
	return total, nil
}
