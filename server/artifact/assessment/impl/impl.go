package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/assessment"
	artifactsbom "github.com/infraboard/shipdeck/server/artifact/sbom"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ assessment.Service = (*ServiceImpl)(nil)

// ServiceImpl depends on the SBOM subdomain for validating that a finding
// fingerprint exists in the current SBOM security view. It uses datasource for
// its own disposition table only.
type ServiceImpl struct {
	ioc.ObjectImpl
	sbomSvc artifactsbom.Service
}

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ServiceImpl) Name() string { return assessment.APP_NAME }

// NewService 构造脱离 IoC 的领域实现，供测试或显式装配使用。
func NewService() assessment.Service { return &ServiceImpl{} }
