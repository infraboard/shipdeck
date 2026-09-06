package impl

import (
	"github.com/infraboard/shipdeck/server/cmdb/environment"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&EnvironmentServiceImpl{})
}

var _ environment.Service = (*EnvironmentServiceImpl)(nil)

type EnvironmentServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *EnvironmentServiceImpl) Name() string {
	return environment.APP_NAME
}

func (i *EnvironmentServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&environment.Environment{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
		// 存量状态别名归一
		db := datasource.DB()
		_ = db.Model(&environment.Environment{}).
			Where("status = ?", "deprecating").
			Update("status", environment.STATUS_SUNSETTING)
		_ = db.Model(&environment.Environment{}).
			Where("status = ?", "disabled").
			Update("status", environment.STATUS_RETIRED)
	}
	return nil
}
