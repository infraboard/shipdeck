package impl

import (
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"context"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/shipdeck/server/mdeploy/reconcile"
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
	// 启动**统一对账框架**的第一个实例：发布槽就绪度。
	// 刻意走**周期**驱动（不挂事件路径 ✗ —— 本会话两次踩到"挂在走不到的路径上" ✗）。
	reconcile.RegisterSlotReadiness()
	reconcile.StartPeriodic(context.Background(), reconcile.IntervalFromEnv(), i.log)
	return nil
}
