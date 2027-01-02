package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/evidence"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ evidence.Service = (*ServiceImpl)(nil)

// ServiceImpl 是该领域的 IoC 控制器实现。
type ServiceImpl struct {
	ioc.ObjectImpl
	artifactReader evidence.ArtifactReader
}

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ServiceImpl) Name() string { return evidence.APP_NAME }

// NewService 构造脱离 IoC 的领域实现，供测试或显式装配使用。
func NewService() evidence.Service { return &ServiceImpl{} }

func (i *ServiceImpl) reader() evidence.ArtifactReader {
	if i.artifactReader != nil {
		return i.artifactReader
	}
	return artifact.GetService()
}
