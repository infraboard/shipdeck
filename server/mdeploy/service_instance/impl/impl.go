package impl

import (
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ServiceInstanceServiceImpl{})
}

var _ serviceinstance.Service = (*ServiceInstanceServiceImpl)(nil)

type ServiceInstanceServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ServiceInstanceServiceImpl) Name() string { return serviceinstance.APP_NAME }

func (i *ServiceInstanceServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&serviceinstance.ServiceInstance{}, &serviceinstance.ServiceInstanceImage{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
