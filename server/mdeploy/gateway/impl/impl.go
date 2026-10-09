package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&GatewayServiceImpl{})
}

var _ gateway.Service = (*GatewayServiceImpl)(nil)

type GatewayServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
	// graySlots 把插件 ack 触发的「确认后同步灰槽」按网关合并成周期性幂等收敛。
	// 见 admit_reconcile.go 的注释：ack 是 6.6 次/秒的高频心跳，重活不能挂在它上面。
	graySlots *graySlotReconciler
}

func (i *GatewayServiceImpl) Name() string { return gateway.APP_NAME }

func (i *GatewayServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.graySlots = newGraySlotReconciler(graySlotReconcileInterval, graySlotReconcileTimeout, i.applyConfirmedGraySlots)
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&gateway.AdmitConfig{}, &gateway.AdmitRule{}, &gateway.AdmitInstance{}); err != nil {
			i.log.Error().Msgf("auto migrate admit error, %s", err)
			return err
		}
	}
	if mcron.Get() != nil {
		_, _ = mcron.Get().AddFunc("0 30 3 * * *", func() {
			if _, err := i.PurgeExpiredAdmitRules(context.Background()); err != nil {
				i.log.Error().Msgf("purge admit rules: %s", err)
			}
		})
		_, _ = mcron.Get().AddFunc("0 */2 * * * *", func() {
			if _, err := i.RetryStaleAdmitSyncs(context.Background()); err != nil {
				i.log.Error().Msgf("retry admit sync: %s", err)
			}
		})
	}
	return nil
}
