package impl

import (
	"github.com/infraboard/shipdeck/server/flow/blueprint"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&BlueprintServiceImpl{})
}

var _ blueprint.Service = (*BlueprintServiceImpl)(nil)

type BlueprintServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *BlueprintServiceImpl) Name() string {
	return blueprint.APP_NAME
}

func (i *BlueprintServiceImpl) Init() error {
	i.log = log.Sub(i.Name())

	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&blueprint.Blueprint{},
			&blueprint.EntityStageState{},
			&blueprint.StageRollback{},
			&blueprint.StageRollbackItem{},
		); err != nil {
			i.log.Error().Err(err).Msg("auto migrate blueprint error")
			return err
		}
	}

	blueprint.RegisterPipelineTerminalHandler(i.onPipelineTerminal)
	i.log.Info().Msg("blueprint pipeline terminal handler registered")
	return nil
}
