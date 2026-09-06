package impl

import (
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DeployConfigServiceImpl{})
}

var _ deployconfig.Service = (*DeployConfigServiceImpl)(nil)

type DeployConfigServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DeployConfigServiceImpl) Name() string { return deployconfig.APP_NAME }

func (i *DeployConfigServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&deployconfig.ConfigBlock{},
			&deployconfig.ConfigBlockRevision{},
			&deployconfig.ConfigAttachment{},
			&deployconfig.ConfigRelease{},
			&deployconfig.DeployConfig{},
			&deployconfig.ConfigPolicy{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
