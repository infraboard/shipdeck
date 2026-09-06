package impl

import (
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	_ "github.com/infraboard/shipdeck/server/mdeploy/service_deploy/executor"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ServiceDeployServiceImpl{})
}

var _ servicedeploy.Service = (*ServiceDeployServiceImpl)(nil)

type ServiceDeployServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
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
	return nil
}
