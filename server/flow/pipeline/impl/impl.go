package impl

import (
	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&PipelineServiceImpl{})
}

var _ pipeline.Service = (*PipelineServiceImpl)(nil)

type PipelineServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
	orch *pipeline.Orchestrator
}

func (i *PipelineServiceImpl) Name() string {
	return pipeline.AppName
}

func (i *PipelineServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.orch = &pipeline.Orchestrator{
		Runner:    &taskRunnerAdapter{},
		Tasks:     i,
		Pipelines: i,
	}
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&pipeline.PipelineTask{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate pipeline records failed")
			return err
		}
	}
	registerPipelineCleanable()
	return nil
}
