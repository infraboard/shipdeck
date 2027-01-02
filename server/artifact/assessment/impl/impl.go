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

func (i *ServiceImpl) Name() string { return assessment.APP_NAME }

func NewService() assessment.Service { return &ServiceImpl{} }
