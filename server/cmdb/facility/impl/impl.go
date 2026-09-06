package impl

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&FacilityServiceImpl{})
}

var _ facility.Service = (*FacilityServiceImpl)(nil)

type FacilityServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *FacilityServiceImpl) Name() string {
	return facility.APP_NAME
}

func (i *FacilityServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&facility.Facility{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
