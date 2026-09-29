package impl

import (
	"github.com/infraboard/shipdeck/server/cmdb/domain"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DomainServiceImpl{})
}

var _ domain.Service = (*DomainServiceImpl)(nil)

type DomainServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DomainServiceImpl) Name() string { return domain.APP_NAME }

func (i *DomainServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.DB() != nil && datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&domain.DomainZone{},
			&domain.DnsRecord{},
			&domain.HostBinding{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
