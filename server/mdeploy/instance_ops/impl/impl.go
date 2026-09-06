package impl

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Controller().Registry(&InstanceOpsServiceImpl{})
}

func (i *InstanceOpsServiceImpl) Name() string { return instanceops.APP_NAME }

func (i *InstanceOpsServiceImpl) Init() error {
	i.deployUnit = deployunit.GetService()
	i.serviceInstance = serviceinstance.GetService()
	return nil
}
