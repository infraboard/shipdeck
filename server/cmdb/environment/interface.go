package environment

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "environment"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateEnvironment(context.Context, *CreateEnvironmentRequest) (*Environment, error)
	UpdateEnvironment(context.Context, *UpdateEnvironmentRequest) (*Environment, error)
	QueryEnvironment(context.Context, *QueryEnvironmentRequest) (*types.Set[*Environment], error)
	DescribeEnvironment(context.Context, *DescribeEnvironmentRequest) (*Environment, error)
	DeleteEnvironment(context.Context, *DeleteEnvironmentRequest) (*Environment, error)

	// 资产同步：CMDB 对接系统空间 resource_sync Job
	ListAssetSyncJobs(context.Context, *ListAssetSyncJobsRequest) (*AssetSyncJobSet, error)
	RunAssetSync(context.Context, *RunAssetSyncRequest) (*RunAssetSyncResult, error)
	QueryAssetSyncTasks(context.Context, *QueryAssetSyncTasksRequest) (*types.Set[*task.Task], error)
	DescribeAssetSyncTask(context.Context, *DescribeAssetSyncTaskRequest) (*task.Task, error)
}

func NewCreateEnvironmentRequest() *CreateEnvironmentRequest {
	return &CreateEnvironmentRequest{
		CreateEnvironmentSpec: *NewCreateEnvironmentSpec(),
	}
}

type CreateEnvironmentRequest struct {
	CreateEnvironmentSpec
}

func (r *CreateEnvironmentRequest) Validate() error {
	return r.CreateEnvironmentSpec.Validate()
}

func (r *CreateEnvironmentRequest) Normalize() {
	r.CreateEnvironmentSpec.Normalize()
}

func NewUpdateEnvironmentRequest(id string) *UpdateEnvironmentRequest {
	return &UpdateEnvironmentRequest{
		EnvironmentId:         id,
		UpdateEnvironmentSpec: UpdateEnvironmentSpec{},
	}
}

type UpdateEnvironmentRequest struct {
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	Namespace     string `json:"-" form:"-"`
	UpdateBy      string `json:"-"`
	// 可选：更新生命周期状态 setup / active / sunsetting / retired / archived
	Status STATUS `json:"status" description:"可选：更新生命周期状态 setup / active / sunsetting / retired / archived"`
	UpdateEnvironmentSpec
}

func (r *UpdateEnvironmentRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.Status != "" && !isValidStatus(r.Status) {
		return exception.NewBadRequest("status 无效，可选: setup/active/sunsetting/retired/archived")
	}
	return r.UpdateEnvironmentSpec.Validate()
}

// ValidateWithCurrent 带当前状态的转移校验（由 Service 调用）。
func (r *UpdateEnvironmentRequest) ValidateWithCurrent(current STATUS) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if r.Status == "" {
		return nil
	}
	return ValidateStatusTransition(current, r.Status, &r.UpdateEnvironmentSpec)
}

func (r *UpdateEnvironmentRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Status = NormalizeStatus(r.Status)
	r.UpdateEnvironmentSpec.Normalize()
}

func NewQueryEnvironmentRequest() *QueryEnvironmentRequest {
	return &QueryEnvironmentRequest{
		PageRequest: request.NewDefaultPageRequest(),
	}
}

type QueryEnvironmentRequest struct {
	*request.PageRequest
	Namespace    string     `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords     string     `json:"keywords" form:"keywords" description:"关键词"`
	Type         TYPE       `json:"type" form:"type"`
	Purpose      PURPOSE    `json:"purpose" form:"purpose"`
	Provider     PROVIDER   `json:"provider" form:"provider"`
	Status       STATUS     `json:"status" form:"status" description:"状态"`
	Visibility   VISIBILITY `json:"visibility" form:"visibility" description:"可见性"`
	IsProduction *bool      `json:"is_production" form:"is_production"`
}

func NewDescribeEnvironmentRequest(idOrName string) *DescribeEnvironmentRequest {
	return &DescribeEnvironmentRequest{IdOrName: idOrName}
}

type DescribeEnvironmentRequest struct {
	IdOrName  string `json:"id_or_name" validate:"required"`
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeEnvironmentRequest) Validate() error {
	return validator.Validate(r)
}

func NewDeleteEnvironmentRequest(id string) *DeleteEnvironmentRequest {
	return &DeleteEnvironmentRequest{EnvironmentId: id}
}

type DeleteEnvironmentRequest struct {
	EnvironmentId string `json:"environment_id" validate:"required" description:"环境 Id"`
	Namespace     string `json:"-" form:"-"`
	Operator      string `json:"-"`
}

func (r *DeleteEnvironmentRequest) Validate() error {
	return validator.Validate(r)
}
