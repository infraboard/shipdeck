package impl

import (
	"github.com/infraboard/shipdeck/server/flow/template"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TemplateServiceImpl{})
}

var _ template.Service = (*TemplateServiceImpl)(nil)

type TemplateServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *TemplateServiceImpl) Name() string {
	return template.APP_NAME
}

func (i *TemplateServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&template.Template{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate template failed")
			return err
		}
	}
	return nil
}
