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

type ServiceImpl struct {
	ioc.ObjectImpl
	artifactReader evidence.ArtifactReader
}

func (i *ServiceImpl) Name() string { return evidence.APP_NAME }

func NewService() evidence.Service { return &ServiceImpl{} }

func (i *ServiceImpl) reader() evidence.ArtifactReader {
	if i.artifactReader != nil {
		return i.artifactReader
	}
	return artifact.GetService()
}
