package impl

import (
	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/flow/trigger/extract"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TriggerServiceImpl{})
}

var _ trigger.Service = (*TriggerServiceImpl)(nil)

type TriggerServiceImpl struct {
	ioc.ObjectImpl
	log        *zerolog.Logger
	extractors map[trigger.EVENT_PROVIDER]trigger.EventExtractor
}

func (i *TriggerServiceImpl) Name() string {
	return trigger.APP_NAME
}

func (i *TriggerServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.extractors = map[trigger.EVENT_PROVIDER]trigger.EventExtractor{
		trigger.EVENT_PROVIDER_CUSTOM: &extract.CustomExtractor{},
		trigger.EVENT_PROVIDER_GITLAB: &extract.GitLabExtractor{},
	}
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&trigger.Policy{}, &trigger.TriggerRecord{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate trigger failed")
			return err
		}
	}
	return nil
}
