package impl

import (
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	"github.com/infraboard/shipdeck/server/mdeploy/release_program_notify"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ReleaseProgramServiceImpl{})
}

var _ releaseprogram.Service = (*ReleaseProgramServiceImpl)(nil)

type ReleaseProgramServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ReleaseProgramServiceImpl) Name() string { return releaseprogram.APP_NAME }

func (i *ReleaseProgramServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		db := datasource.DB()
		if err := db.AutoMigrate(&releaseprogram.ReleaseProgram{}, &releaseprogram.LinkTemplateRecord{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	releaseprogramnotify.RegisterReconcile(i.ReconcileProgramStatus)
	return nil
}
