package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/policy"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ policy.Service = (*ServiceImpl)(nil)

type ServiceImpl struct {
	ioc.ObjectImpl
	artifactReader policy.ArtifactReader
}

func (i *ServiceImpl) Name() string { return policy.APP_NAME }

func NewService() policy.Service { return &ServiceImpl{} }

func (i *ServiceImpl) reader() policy.ArtifactReader {
	if i.artifactReader != nil {
		return i.artifactReader
	}
	return artifact.GetService()
}
