package impl

import (
	"github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DeployUnitServiceImpl{})
}

var _ deployunit.Service = (*DeployUnitServiceImpl)(nil)

type DeployUnitServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DeployUnitServiceImpl) Name() string { return deployunit.APP_NAME }

func (i *DeployUnitServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		if err := db.AutoMigrate(&deployunit.DeployUnit{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
		if err := ensureLaneSlotUniqueIndex(db); err != nil {
			i.log.Warn().Err(err).Msg("ensure lane slot unique index skipped or failed")
		}
	}
	return nil
}
