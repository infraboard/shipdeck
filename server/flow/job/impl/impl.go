package impl

import (
	"github.com/infraboard/shipdeck/server/flow/job"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&JobServiceImpl{})
}

var _ job.Service = (*JobServiceImpl)(nil)

type JobServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *JobServiceImpl) Name() string {
	return job.APP_NAME
}

func (i *JobServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		if err := db.AutoMigrate(&job.Job{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
		// 兼容旧字段 visiable_mode：GLOBAL(2) → is_public=true
		if db.Migrator().HasColumn(&job.Job{}, "visiable_mode") {
			if err := db.Exec(
				"UPDATE mflow_jobs SET is_public = true WHERE visiable_mode = 2 AND (is_public IS NULL OR is_public = false)",
			).Error; err != nil {
				i.log.Warn().Msgf("migrate visiable_mode to is_public: %s", err)
			}
		}
		// 历史 Job 空 category → utility（插件市场一级默认）
		if db.Migrator().HasColumn(&job.Job{}, "category") {
			if err := db.Exec(
				"UPDATE mflow_jobs SET category = ? WHERE category IS NULL OR category = ''",
				string(job.CATEGORY_UTILITY),
			).Error; err != nil {
				i.log.Warn().Msgf("backfill job category: %s", err)
			}
		}
	}
	return nil
}
