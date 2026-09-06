package impl

import (
	"github.com/infraboard/shipdeck/server/flow/application"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ApplicationServiceImpl{})
}

var _ application.Service = (*ApplicationServiceImpl)(nil)

type ApplicationServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ApplicationServiceImpl) Name() string {
	return application.APP_NAME
}

func (i *ApplicationServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&application.Application{}, &application.AppService{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
