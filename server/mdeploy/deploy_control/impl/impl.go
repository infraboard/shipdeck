package impl

import (
	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DeployControlServiceImpl{})
}

var _ deploycontrol.Service = (*DeployControlServiceImpl)(nil)

type DeployControlServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DeployControlServiceImpl) Name() string { return deploycontrol.APP_NAME }

func (i *DeployControlServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&deploycontrol.DeployPolicy{},
			&deploycontrol.DeployWindow{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
