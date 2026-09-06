package impl

import (
	"github.com/infraboard/shipdeck/server/mcenter/accessrequest"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func init() {
	ioc.Controller().Registry(&AccessRequestServiceImpl{})
}

var _ accessrequest.Service = (*AccessRequestServiceImpl)(nil)

type AccessRequestServiceImpl struct {
	ioc.ObjectImpl
	roleSvc   role.Service
	policySvc policy.Service
	nsSvc     namespace.Service
}

func (i *AccessRequestServiceImpl) Name() string { return accessrequest.AppName }

func (i *AccessRequestServiceImpl) Init() error {
	i.roleSvc = role.GetService()
	i.policySvc = policy.GetService()
	i.nsSvc = namespace.GetService()
	if datasource.Get().AutoMigrate {
		return datasource.DB().AutoMigrate(&accessrequest.AccessRequest{})
	}
	return nil
}
