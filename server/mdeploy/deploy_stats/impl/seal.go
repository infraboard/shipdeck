package impl

import (
	"context"
	"strings"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/lock"
)

const lockKeySeal = "mdeploy:deploy_stats:seal"

func (i *ServiceImpl) SealDay(ctx context.Context, day string) error {
	day = strings.TrimSpace(day)
	start, end, ok := deploystats.DayBounds(i.loc(), day)
	if !ok {
		return exception.NewBadRequest("invalid stat_date")
	}
	lk := lock.L().New(lockKeySeal+":"+day, 10*time.Minute)
	if err := lk.TryLock(ctx); err != nil {
		i.log.Debug().Err(err).Str("day", day).Msg("seal lock not obtained, skip")
		return nil
	}
	defer func() { _ = lk.UnLock(ctx) }()

	db := datasource.DBFromCtx(ctx)
	fwd := string(servicedeploy.DEPLOY_INTENT_FORWARD)
	rb := string(servicedeploy.DEPLOY_INTENT_ROLLBACK)
	success := string(servicedeploy.DEPLOY_STATUS_SUCCESS)
	failed := string(servicedeploy.DEPLOY_STATUS_FAILED)
	cancelled := string(servicedeploy.DEPLOY_STATUS_CANCELLED)
	rbSuccess := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS)
	rbFailed := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED)
	rbCancelled := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_CANCELLED)

	if err := db.Exec(`
INSERT INTO mdeploy_deploy_stat_daily (
  stat_date, environment_id, namespace, app_id, service_id,
  forward_terminal, success, failed, cancelled,
  rollback_terminal, rollback_success, rollback_failed, rollback_cancelled, change_fail
)
SELECT
  ?,
  IFNULL(NULLIF(d.environment_id, ''), u.environment_id),
  IFNULL(d.namespace, ''),
  IFNULL(NULLIF(d.app_id, ''), u.app_id),
  IFNULL(NULLIF(d.service_id, ''), u.service_id),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status IN (?, ?, ?) THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status IN (?, ?, ?) THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END),
  SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? AND r.id IS NOT NULL AND r.deploy_intent = ? AND r.status = ? THEN 1 ELSE 0 END)
FROM mdeploy_service_deploys d
INNER JOIN mdeploy_deploy_units u ON u.id = d.deploy_unit_id
LEFT JOIN mdeploy_service_deploys r ON r.id = d.replaced_service_deploy_id
WHERE d.finished_at >= ? AND d.finished_at < ?
  AND IFNULL(NULLIF(d.environment_id, ''), u.environment_id) IS NOT NULL
  AND IFNULL(NULLIF(d.environment_id, ''), u.environment_id) <> ''
GROUP BY
  IFNULL(NULLIF(d.environment_id, ''), u.environment_id),
  d.namespace,
  IFNULL(NULLIF(d.app_id, ''), u.app_id),
  IFNULL(NULLIF(d.service_id, ''), u.service_id)
ON DUPLICATE KEY UPDATE
  forward_terminal = VALUES(forward_terminal),
  success = VALUES(success),
  failed = VALUES(failed),
  cancelled = VALUES(cancelled),
  rollback_terminal = VALUES(rollback_terminal),
  rollback_success = VALUES(rollback_success),
  rollback_failed = VALUES(rollback_failed),
  rollback_cancelled = VALUES(rollback_cancelled),
  change_fail = VALUES(change_fail)
`,
		day,
		fwd, success, failed, cancelled,
		fwd, success,
		fwd, failed,
		fwd, cancelled,
		rb, rbSuccess, rbFailed, rbCancelled,
		rb, rbSuccess,
		rb, rbFailed,
		rb, rbCancelled,
		rb, rbSuccess, fwd, success,
		start, end,
	).Error; err != nil {
		return err
	}

	idleCutoff := time.Now().Add(-time.Duration(i.IdleAfterDays) * 24 * time.Hour)
	active := string(deployunit.UNIT_STATUS_ACTIVE)
	return db.Exec(`
INSERT INTO mdeploy_env_occupancy_daily (
  stat_date, environment_id, namespace,
  unit_count, service_count, app_count, unhealthy_count, idle_count
)
SELECT
  ?,
  IFNULL(environment_id, ''),
  IFNULL(namespace, ''),
  COUNT(*),
  COUNT(DISTINCT service_id),
  COUNT(DISTINCT app_id),
  SUM(CASE
    WHEN phase IN ('degraded','failed','unknown') THEN 1
    WHEN phase = 'running' AND desired_replicas > 0 AND ready_replicas < desired_replicas THEN 1
    WHEN phase IS NULL OR phase = '' THEN 1
    ELSE 0 END),
  SUM(CASE WHEN last_success_finished_at IS NULL OR last_success_finished_at < ? THEN 1 ELSE 0 END)
FROM mdeploy_deploy_units
WHERE status = ? AND environment_id IS NOT NULL AND environment_id <> ''
GROUP BY environment_id, namespace
ON DUPLICATE KEY UPDATE
  unit_count = VALUES(unit_count),
  service_count = VALUES(service_count),
  app_count = VALUES(app_count),
  unhealthy_count = VALUES(unhealthy_count),
  idle_count = VALUES(idle_count)
`, day, idleCutoff, active).Error
}

func (i *ServiceImpl) PurgeDaily(ctx context.Context) error {
	loc := i.loc()
	now := time.Now().In(loc)
	cutoff := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).
		AddDate(0, -i.RetentionDailyMonths, 0).Format("2006-01-02")
	db := datasource.DBFromCtx(ctx)
	for {
		res := db.Exec(`DELETE FROM mdeploy_deploy_stat_daily WHERE stat_date < ? LIMIT 5000`, cutoff)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			break
		}
	}
	for {
		res := db.Exec(`DELETE FROM mdeploy_env_occupancy_daily WHERE stat_date < ? LIMIT 5000`, cutoff)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			break
		}
	}
	i.log.Info().Str("cutoff", cutoff).Msg("purged deploy stats daily rows")
	return nil
}
