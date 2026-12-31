package impl

import (
	"github.com/infraboard/mcube/v2/ioc"

	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
)

func init() {
	ioc.Controller().Registry(&ArtifactExposureServiceImpl{})
}

var _ artifactexposure.Service = (*ArtifactExposureServiceImpl)(nil)

type ArtifactExposureServiceImpl struct {
	ioc.ObjectImpl
}

func (s *ArtifactExposureServiceImpl) Name() string { return artifactexposure.APP_NAME }
