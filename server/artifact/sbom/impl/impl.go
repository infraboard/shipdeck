package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/sbom"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ sbom.Service = (*ServiceImpl)(nil)

// ServiceImpl is stateless; persistence comes from datasource.DBFromCtx(ctx).
type ServiceImpl struct {
	ioc.ObjectImpl
}

func (i *ServiceImpl) Name() string { return sbom.APP_NAME }

func NewService() sbom.Service { return &ServiceImpl{} }
