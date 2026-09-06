package serviceinstance

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "service_instance"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	SyncServiceInstances(context.Context, *SyncServiceInstancesRequest) (*types.Set[*ServiceInstance], error)
	UpsertServiceInstance(context.Context, *UpsertServiceInstanceRequest) (*ServiceInstance, error)
	UpdateServiceInstanceStatus(context.Context, *UpdateServiceInstanceStatusRequest) (*ServiceInstance, error)
	QueryServiceInstance(context.Context, *QueryServiceInstanceRequest) (*types.Set[*ServiceInstance], error)
	DescribeServiceInstance(context.Context, *DescribeServiceInstanceRequest) (*ServiceInstance, error)
	DeleteServiceInstance(context.Context, *DeleteServiceInstanceRequest) (*ServiceInstance, error)
}

type SyncServiceInstancesRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	// 是否展开 pod → container
	ExpandContainers bool   `json:"expand_containers" description:"是否展开 pod → container"`
	Operator         string `json:"-"`
}

func (r *SyncServiceInstancesRequest) Validate() error { return validator.Validate(r) }

type UpsertServiceInstanceRequest struct {
	CreateServiceInstanceSpec
	ServiceInstanceStatus
}

func (r *UpsertServiceInstanceRequest) Validate() error {
	return r.CreateServiceInstanceSpec.Validate()
}

func (r *UpsertServiceInstanceRequest) Normalize() {
	r.CreateServiceInstanceSpec.Normalize()
	if r.ServiceInstanceStatus.Extras == nil {
		r.ServiceInstanceStatus.Extras = map[string]string{}
	}
}

type UpdateServiceInstanceStatusRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string `json:"-" form:"-"`
	ServiceInstanceStatus
}

func (r *UpdateServiceInstanceStatusRequest) Validate() error {
	if strings.TrimSpace(r.ServiceInstanceId) == "" {
		return exception.NewBadRequest("service_instance_id is required")
	}
	return nil
}

func NewQueryServiceInstanceRequest() *QueryServiceInstanceRequest {
	return &QueryServiceInstanceRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryServiceInstanceRequest struct {
	*request.PageRequest
	Namespace    string          `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId string          `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	Kind         INSTANCE_KIND   `json:"kind" form:"kind" description:"类型/形态"`
	Status       INSTANCE_STATUS `json:"status" form:"status" description:"状态"`
	NodeName     string          `json:"node_name" form:"node_name"`
	HostId       string          `json:"host_id" form:"host_id" description:"host Id"`
	Keywords     string          `json:"keywords" form:"keywords" description:"关键词"`
	Ready        *bool           `json:"ready" form:"ready" description:"是否就绪"`
}

type DescribeServiceInstanceRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeServiceInstanceRequest) Validate() error { return validator.Validate(r) }

type DeleteServiceInstanceRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string `json:"-" form:"-"`
	Operator          string `json:"-"`
}

func (r *DeleteServiceInstanceRequest) Validate() error { return validator.Validate(r) }
