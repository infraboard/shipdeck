package impl

import (
	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&PipelineServiceImpl{
		AdmissionMaxWaitingPerKey: 20,
		AdmissionMaxWaitingPerNS:  200,
		AdmissionMaxWaitingGlobal: 5000,
		AdmissionWaitSec:          3600,
		AdmissionWaitSecCap:       86400,
	})
}

var _ pipeline.Service = (*PipelineServiceImpl)(nil)

type PipelineServiceImpl struct {
	ioc.ObjectImpl
	log  *zerolog.Logger
	orch *pipeline.Orchestrator

	AdmissionMaxWaitingPerKey int `json:"admission_max_waiting_per_key" toml:"admission_max_waiting_per_key" yaml:"admission_max_waiting_per_key" env:"PIPELINE_ADMISSION_MAX_WAITING_PER_KEY"`
	AdmissionMaxWaitingPerNS  int `json:"admission_max_waiting_per_ns" toml:"admission_max_waiting_per_ns" yaml:"admission_max_waiting_per_ns" env:"PIPELINE_ADMISSION_MAX_WAITING_PER_NS"`
	AdmissionMaxWaitingGlobal int `json:"admission_max_waiting_global" toml:"admission_max_waiting_global" yaml:"admission_max_waiting_global" env:"PIPELINE_ADMISSION_MAX_WAITING_GLOBAL"`
	AdmissionWaitSec          int `json:"admission_wait_sec" toml:"admission_wait_sec" yaml:"admission_wait_sec" env:"PIPELINE_ADMISSION_WAIT_SEC"`
	AdmissionWaitSecCap       int `json:"admission_wait_sec_cap" toml:"admission_wait_sec_cap" yaml:"admission_wait_sec_cap" env:"PIPELINE_ADMISSION_WAIT_SEC_CAP"`
}

func (i *PipelineServiceImpl) Name() string {
	return pipeline.AppName
}

func (i *PipelineServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if i.AdmissionMaxWaitingPerKey <= 0 {
		i.AdmissionMaxWaitingPerKey = 20
	}
	if i.AdmissionMaxWaitingPerNS <= 0 {
		i.AdmissionMaxWaitingPerNS = 200
	}
	if i.AdmissionMaxWaitingGlobal <= 0 {
		i.AdmissionMaxWaitingGlobal = 5000
	}
	if i.AdmissionWaitSec <= 0 {
		i.AdmissionWaitSec = 3600
	}
	if i.AdmissionWaitSecCap <= 0 {
		i.AdmissionWaitSecCap = 86400
	}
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
