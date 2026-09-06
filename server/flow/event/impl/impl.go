package impl

import (
	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&EventServiceImpl{})
}

var _ event.Service = (*EventServiceImpl)(nil)

type EventServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *EventServiceImpl) Name() string {
	return event.APP_NAME
}

func (i *EventServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&event.Event{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate error")
			return err
		}
		// 历史环境/公共设施审计迁入系统空间
		if err := datasource.DB().Model(&event.Event{}).
			Where("resource_kind IN ? AND namespace <> ?",
				[]string{event.ResourceKindEnvironment, event.ResourceKindFacility, event.ResourceKindCluster, event.ResourceKindNamespace},
				event.GlobalAuditNamespace()).
			Update("namespace", event.GlobalAuditNamespace()).Error; err != nil {
			i.log.Error().Err(err).Msg("migrate global audit namespace error")
			return err
		}
	}
	registerEventCleanable()
	return nil
}
