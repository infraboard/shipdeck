package impl

import (
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ReleaseSessionServiceImpl{})
}

var _ releasesession.Service = (*ReleaseSessionServiceImpl)(nil)

type ReleaseSessionServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ReleaseSessionServiceImpl) Name() string { return releasesession.APP_NAME }

func (i *ReleaseSessionServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		if err := db.AutoMigrate(&releasesession.ReleaseSession{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
