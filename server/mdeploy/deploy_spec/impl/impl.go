package impl

import (
	deployspec "github.com/infraboard/shipdeck/server/mdeploy/deploy_spec"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DeploySpecServiceImpl{})
}

var _ deployspec.Service = (*DeploySpecServiceImpl)(nil)

type DeploySpecServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DeploySpecServiceImpl) Name() string { return deployspec.APP_NAME }

func (i *DeploySpecServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&deployspec.DeploySpec{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
