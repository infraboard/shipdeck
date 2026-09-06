package impl

import (
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func init() {
	ioc.Controller().Registry(&EndpointServiceImpl{})
}

var _ endpoint.Service = (*EndpointServiceImpl)(nil)

type EndpointServiceImpl struct {
	ioc.ObjectImpl
}

func (i *EndpointServiceImpl) Name() string { return endpoint.AppName }

func (i *EndpointServiceImpl) Init() error {
	if datasource.Get().AutoMigrate {
		return datasource.DB().AutoMigrate(&endpoint.Endpoint{})
	}
	return nil
}
