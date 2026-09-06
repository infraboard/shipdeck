package impl

import (
	deploytemplate "github.com/infraboard/shipdeck/server/mdeploy/deploy_template"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DeployTemplateServiceImpl{})
}

var _ deploytemplate.Service = (*DeployTemplateServiceImpl)(nil)

type DeployTemplateServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DeployTemplateServiceImpl) Name() string { return deploytemplate.APP_NAME }

func (i *DeployTemplateServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		// 旧唯一索引不含 language，会挡住「语言级」与「环境默认」并存
		if db.Migrator().HasIndex(&deploytemplate.DeployTemplate{}, "idx_dt_env_plat_kind_stack") {
			_ = db.Migrator().DropIndex(&deploytemplate.DeployTemplate{}, "idx_dt_env_plat_kind_stack")
		}
		if err := db.AutoMigrate(&deploytemplate.DeployTemplate{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
