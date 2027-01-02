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

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ServiceImpl) Name() string { return sbom.APP_NAME }

// NewService 构造脱离 IoC 的领域实现，供测试或显式装配使用。
func NewService() sbom.Service { return &ServiceImpl{} }
