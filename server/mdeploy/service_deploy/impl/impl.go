package impl

import (
	"context"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	_ "github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ServiceDeployServiceImpl{
		RetentionFailedDays:     90,
		RetentionFailedDelete:   true,
		RetentionSuccessKeep:    30,
		RetentionSuccessMinDays: 90,
		RetentionBatchSize:      500,
		RetentionCron:           "0 20 4 * * *",
	})
}

var _ servicedeploy.Service = (*ServiceDeployServiceImpl)(nil)

type ServiceDeployServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	RetentionFailedDays     int    `json:"retention_failed_days" toml:"retention_failed_days"`
	RetentionFailedDelete   bool   `json:"retention_failed_delete" toml:"retention_failed_delete"`
	RetentionSuccessKeep    int    `json:"retention_success_keep" toml:"retention_success_keep"`
	RetentionSuccessMinDays int    `json:"retention_success_min_days" toml:"retention_success_min_days"`
	RetentionBatchSize      int    `json:"retention_batch_size" toml:"retention_batch_size"`
	RetentionCron           string `json:"retention_cron" toml:"retention_cron"`
}

func (i *ServiceDeployServiceImpl) Name() string { return servicedeploy.APP_NAME }

func (i *ServiceDeployServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&servicedeploy.ServiceDeploy{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	// 历史维度回填不依赖 AutoMigrate；MySQL 多表 UPDATE 不能带 LIMIT，见 backfillDeployDims。
	i.backfillRollbackIntent()
	i.backfillDeployDims()
	i.resealDeployStatsAfterDimBackfill()
	if i.RetentionCron != "" {
		_, _ = mcron.Get().AddFunc(i.RetentionCron, func() {
			if err := i.PurgeSnapshots(context.Background()); err != nil {
				i.log.Warn().Err(err).Msg("service_deploy snapshot retention failed")
			}
		})
	}
	return nil
}

func (i *ServiceDeployServiceImpl) backfillDeployDims() {
	db := datasource.DB()
	const batch = 5000
	for {
		var ids []string
		if err := db.Table("mdeploy_service_deploys AS d").
			Select("d.id").
			Joins("INNER JOIN mdeploy_deploy_units u ON u.id = d.deploy_unit_id").
			Where("(d.environment_id IS NULL OR d.environment_id = '') AND u.environment_id IS NOT NULL AND u.environment_id <> ''").
			Limit(batch).
			Pluck("d.id", &ids).Error; err != nil {
			i.log.Warn().Err(err).Msg("backfill service_deploy dims list failed")
			return
		}
		if len(ids) == 0 {
			break
		}
		res := db.Exec(`
UPDATE mdeploy_service_deploys d
INNER JOIN mdeploy_deploy_units u ON d.deploy_unit_id = u.id
SET
  d.environment_id = u.environment_id,
  d.app_id = u.app_id,
  d.service_id = u.service_id,
  d.env_name = u.env_name,
  d.platform = u.platform,
  d.kind = u.kind,
  d.release_shape = u.release_shape
WHERE d.id IN ?`, ids)
		if res.Error != nil {
			i.log.Warn().Err(res.Error).Msg("backfill service_deploy dims failed")
			return
		}
		if res.RowsAffected == 0 {
			i.log.Warn().Int("batch", len(ids)).Msg("backfill service_deploy dims: no rows updated, stop")
			break
		}
		i.log.Info().Int64("rows", res.RowsAffected).Msg("backfill service_deploy dims batch")
	}
	if err := db.Exec(`
UPDATE mdeploy_deploy_units u
INNER JOIN (
  SELECT deploy_unit_id, MAX(finished_at) AS last_ft
  FROM mdeploy_service_deploys
  WHERE finished_at IS NOT NULL
  GROUP BY deploy_unit_id
) t ON u.id = t.deploy_unit_id
SET u.last_deploy_finished_at = t.last_ft
WHERE u.last_deploy_finished_at IS NULL`).Error; err != nil {
		i.log.Warn().Err(err).Msg("backfill unit last_deploy_finished_at failed")
	}
	if err := db.Exec(`
UPDATE mdeploy_deploy_units u
INNER JOIN mdeploy_service_deploys d
  ON d.deploy_unit_id = u.id AND d.finished_at = u.last_deploy_finished_at
SET u.last_deploy_intent = d.deploy_intent, u.last_deploy_status = d.status
WHERE u.last_deploy_finished_at IS NOT NULL
  AND (u.last_deploy_status IS NULL OR u.last_deploy_status = '')`).Error; err != nil {
		i.log.Warn().Err(err).Msg("backfill unit last_deploy status failed")
	}
	if err := db.Exec(`
UPDATE mdeploy_deploy_units u
INNER JOIN (
  SELECT deploy_unit_id, MAX(finished_at) AS last_ft
  FROM mdeploy_service_deploys
  WHERE finished_at IS NOT NULL AND status IN (?, ?)
  GROUP BY deploy_unit_id
) t ON u.id = t.deploy_unit_id
SET u.last_success_finished_at = t.last_ft
WHERE u.last_success_finished_at IS NULL`,
		string(servicedeploy.DEPLOY_STATUS_SUCCESS),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS),
	).Error; err != nil {
		i.log.Warn().Err(err).Msg("backfill unit last_success_finished_at failed")
	}
}

// resealDeployStatsAfterDimBackfill：维度补齐后重封近窗，否则日表仍是空的。
func (i *ServiceDeployServiceImpl) resealDeployStatsAfterDimBackfill() {
	svc := deploystats.GetService()
	if svc == nil {
		return
	}
	const days = 90
	loc := time.Local
	now := time.Now().In(loc)
	for d := days; d >= 1; d-- {
		day := now.AddDate(0, 0, -d).Format("2006-01-02")
		if err := svc.SealDay(context.Background(), day); err != nil {
			i.log.Warn().Err(err).Str("day", day).Msg("reseal deploy stats day failed")
		}
	}
}

func (i *ServiceDeployServiceImpl) backfillRollbackIntent() {
	db := datasource.DB()
	_ = db.Exec(
		`UPDATE mdeploy_service_deploys SET deploy_intent = ? WHERE rollback_from_deploy_id <> '' AND (deploy_intent = '' OR deploy_intent IS NULL OR deploy_intent = ?)`,
		string(servicedeploy.DEPLOY_INTENT_ROLLBACK), string(servicedeploy.DEPLOY_INTENT_FORWARD),
	).Error
	_ = db.Exec(
		`UPDATE mdeploy_service_deploys SET deploy_intent = ? WHERE (deploy_intent = '' OR deploy_intent IS NULL)`,
		string(servicedeploy.DEPLOY_INTENT_FORWARD),
	).Error
	pairs := [][2]string{
		{string(servicedeploy.DEPLOY_STATUS_SUCCESS), string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS)},
		{string(servicedeploy.DEPLOY_STATUS_PENDING), string(servicedeploy.DEPLOY_STATUS_ROLLBACK_PENDING)},
		{string(servicedeploy.DEPLOY_STATUS_RUNNING), string(servicedeploy.DEPLOY_STATUS_ROLLING_BACK)},
		{string(servicedeploy.DEPLOY_STATUS_PAUSED), string(servicedeploy.DEPLOY_STATUS_ROLLBACK_PAUSED)},
		{string(servicedeploy.DEPLOY_STATUS_FAILED), string(servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED)},
		{string(servicedeploy.DEPLOY_STATUS_CANCELLED), string(servicedeploy.DEPLOY_STATUS_ROLLBACK_CANCELLED)},
	}
	intent := string(servicedeploy.DEPLOY_INTENT_ROLLBACK)
	for _, p := range pairs {
		_ = db.Exec(
			`UPDATE mdeploy_service_deploys SET status = ? WHERE deploy_intent = ? AND status = ?`,
			p[1], intent, p[0],
		).Error
	}
}
