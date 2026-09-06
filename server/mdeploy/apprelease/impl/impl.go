package impl

import (
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ApplicationReleaseServiceImpl{})
}

var _ apprelease.Service = (*ApplicationReleaseServiceImpl)(nil)

type ApplicationReleaseServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ApplicationReleaseServiceImpl) Name() string { return apprelease.APP_NAME }

func (i *ApplicationReleaseServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		if err := db.AutoMigrate(
			&apprelease.ApplicationRelease{},
			&apprelease.ReleaseRemediation{},
			&apprelease.ApprovalTicket{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	apprelease.SetExecutionTerminalSyncer(i.syncExecutionTerminal)
	return nil
}
