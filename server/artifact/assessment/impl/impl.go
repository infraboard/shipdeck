package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/assessment"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ assessment.Service = (*ServiceImpl)(nil)

// ServiceImpl 通过 artifact core facade 获取 SBOM 安全视图来校验 finding fingerprint；
// 这样避免 assessment↔sbom 的 package 循环依赖。disposition 表仍只归本子域所有。
type ServiceImpl struct {
	ioc.ObjectImpl
}

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ServiceImpl) Name() string { return assessment.APP_NAME }

// NewService 构造脱离 IoC 的领域实现，供测试或显式装配使用。
func NewService() assessment.Service { return &ServiceImpl{} }
