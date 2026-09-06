package servicedeploy

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "service_deploy"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateServiceDeploy(context.Context, *CreateServiceDeployRequest) (*ServiceDeploy, error)
	AdvanceServiceDeploy(context.Context, *AdvanceServiceDeployRequest) (*ServiceDeploy, error)
	CancelServiceDeploy(context.Context, *CancelServiceDeployRequest) (*ServiceDeploy, error)
	RollbackServiceDeploy(context.Context, *RollbackServiceDeployRequest) (*ServiceDeploy, error)
	QueryServiceDeploy(context.Context, *QueryServiceDeployRequest) (*types.Set[*ServiceDeploy], error)
	DescribeServiceDeploy(context.Context, *DescribeServiceDeployRequest) (*ServiceDeploy, error)
	// SyncServiceDeploy 从绑定的 PipelineTask 回写状态（running/success/failed/...）
	SyncServiceDeploy(context.Context, *SyncServiceDeployRequest) (*ServiceDeploy, error)
	// RetryServiceDeploy 对失败的 native 部署记录重新执行（同一条记录重试）
	RetryServiceDeploy(context.Context, *RetryServiceDeployRequest) (*ServiceDeploy, error)
}

func NewCreateServiceDeployRequest() *CreateServiceDeployRequest {
	return &CreateServiceDeployRequest{CreateServiceDeploySpec: *NewCreateServiceDeploySpec()}
}

type CreateServiceDeployRequest struct {
	CreateServiceDeploySpec
}

func (r *CreateServiceDeployRequest) Validate() error { return r.CreateServiceDeploySpec.Validate() }
func (r *CreateServiceDeployRequest) Normalize()      { r.CreateServiceDeploySpec.Normalize() }

type AdvanceServiceDeployRequest struct {
	ServiceDeployId string         `json:"service_deploy_id" validate:"required" description:"service deploy Id"`
	Namespace       string         `json:"-" form:"-"`
	Operator        string         `json:"-"`
	Action          ADVANCE_ACTION `json:"action" validate:"required" description:"动作"`
	Remark          string         `json:"remark" description:"备注"`
}

func (r *AdvanceServiceDeployRequest) Validate() error {
	if strings.TrimSpace(r.ServiceDeployId) == "" {
		return exception.NewBadRequest("service_deploy_id is required")
	}
	if r.Action == "" {
		return exception.NewBadRequest("action is required")
	}
	return nil
}

type CancelServiceDeployRequest struct {
	ServiceDeployId string `json:"service_deploy_id" validate:"required" description:"service deploy Id"`
	Namespace       string `json:"-" form:"-"`
	Operator        string `json:"-"`
	Remark          string `json:"remark" description:"备注"`
}

func (r *CancelServiceDeployRequest) Validate() error { return validator.Validate(r) }

type RollbackServiceDeployRequest struct {
	// 被回滚的成功部署记录
	FromServiceDeployId string          `json:"from_service_deploy_id" validate:"required" description:"被回滚的成功部署记录"`
	Namespace           string          `json:"namespace" description:"所属空间 code"`
	CreateBy            string          `json:"create_by" description:"创建人"`
	Strategy            DEPLOY_STRATEGY `json:"strategy" description:"策略"`
	Remark              string          `json:"remark" description:"备注"`
	PipelineId          string          `json:"pipeline_id" description:"流水线 Id"`
}

func (r *RollbackServiceDeployRequest) Validate() error {
	if strings.TrimSpace(r.FromServiceDeployId) == "" {
		return exception.NewBadRequest("from_service_deploy_id is required")
	}
	return nil
}

func NewQueryServiceDeployRequest() *QueryServiceDeployRequest {
	return &QueryServiceDeployRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryServiceDeployRequest struct {
	*request.PageRequest
	Namespace    string          `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId     string          `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	ReleaseSessionId string          `json:"release_session_id" form:"release_session_id" description:"发布会话 Id"`
	Status       DEPLOY_STATUS   `json:"status" form:"status" description:"状态"`
	Strategy     DEPLOY_STRATEGY `json:"strategy" form:"strategy" description:"策略"`
	Keywords     string          `json:"keywords" form:"keywords" description:"关键词"`
	CreateBy     string          `json:"create_by" form:"create_by" description:"创建人"`
}

type DescribeServiceDeployRequest struct {
	ServiceDeployId string `json:"service_deploy_id" validate:"required" description:"service deploy Id"`
	Namespace       string `json:"namespace" form:"namespace" description:"所属空间 code"`
	// 是否顺带从 Pipeline 同步状态
	SyncPipeline bool `json:"sync_pipeline" form:"sync_pipeline" description:"是否顺带从 Pipeline 同步状态"`
}

func (r *DescribeServiceDeployRequest) Validate() error { return validator.Validate(r) }

type SyncServiceDeployRequest struct {
	ServiceDeployId string `json:"service_deploy_id" validate:"required" description:"service deploy Id"`
	Namespace       string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *SyncServiceDeployRequest) Validate() error {
	if strings.TrimSpace(r.ServiceDeployId) == "" {
		return exception.NewBadRequest("service_deploy_id is required")
	}
	return nil
}

type RetryServiceDeployRequest struct {
	ServiceDeployId string `json:"service_deploy_id" validate:"required" description:"service deploy Id"`
	Namespace       string `json:"-" form:"-"`
	Operator        string `json:"-"`
	Remark          string `json:"remark" description:"备注"`
}

func (r *RetryServiceDeployRequest) Validate() error { return validator.Validate(r) }
