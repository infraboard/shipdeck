package impl

import (
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&GatewayServiceImpl{})
}

var _ gateway.Service = (*GatewayServiceImpl)(nil)

type GatewayServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *GatewayServiceImpl) Name() string { return gateway.APP_NAME }

func (i *GatewayServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}
