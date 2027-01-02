package impl

import (
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/finding"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ finding.Service = (*ServiceImpl)(nil)

type ServiceImpl struct {
	ioc.ObjectImpl
	evidence finding.EvidenceReader
}

func (i *ServiceImpl) Name() string { return finding.APP_NAME }

func NewService() finding.Service { return &ServiceImpl{} }

func (i *ServiceImpl) evidenceReader() finding.EvidenceReader {
	if i.evidence != nil {
		return i.evidence
	}
	return artifact.GetService()
}
