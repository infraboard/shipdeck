package facility

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "facility"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateFacility(context.Context, *CreateFacilityRequest) (*Facility, error)
	UpdateFacility(context.Context, *UpdateFacilityRequest) (*Facility, error)
	QueryFacility(context.Context, *QueryFacilityRequest) (*types.Set[*Facility], error)
	DescribeFacility(context.Context, *DescribeFacilityRequest) (*Facility, error)
	DeleteFacility(context.Context, *DeleteFacilityRequest) (*Facility, error)
	DeleteByEnvironment(context.Context, string) error
}

func NewCreateFacilityRequest() *CreateFacilityRequest {
	return &CreateFacilityRequest{CreateFacilitySpec: *NewCreateFacilitySpec()}
}

type CreateFacilityRequest struct {
	CreateFacilitySpec
}

func (r *CreateFacilityRequest) Validate() error { return r.CreateFacilitySpec.Validate() }
func (r *CreateFacilityRequest) Normalize()      { r.CreateFacilitySpec.Normalize() }

func NewUpdateFacilityRequest(id string) *UpdateFacilityRequest {
	return &UpdateFacilityRequest{FacilityId: id, UpdateFacilitySpec: UpdateFacilitySpec{}}
}

type UpdateFacilityRequest struct {
	FacilityId string `json:"facility_id" description:"设施 Id"`
	Namespace  string `json:"-" form:"-"`
	UpdateBy   string `json:"-"`
	// 可选改名
	Name string `json:"name" description:"可选改名"`
	UpdateFacilitySpec
}

func (r *UpdateFacilityRequest) Validate() error {
	if strings.TrimSpace(r.FacilityId) == "" {
		return exception.NewBadRequest("facility_id is required")
	}
	return r.UpdateFacilitySpec.Validate()
}

func (r *UpdateFacilityRequest) Normalize() {
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.Name = strings.TrimSpace(r.Name)
	r.UpdateFacilitySpec.Normalize()
}

func NewQueryFacilityRequest() *QueryFacilityRequest {
	return &QueryFacilityRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryFacilityRequest struct {
	*request.PageRequest
	EnvironmentId  string     `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace      string     `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords       string     `json:"keywords" form:"keywords" description:"关键词"`
	Kind           KIND       `json:"kind" form:"kind" description:"类型/形态"`
	Status         STATUS     `json:"status" form:"status" description:"状态"`
	Pool           string     `json:"pool" form:"pool"`
	Enabled        *bool      `json:"enabled" form:"enabled" description:"是否启用"`
	InjectOnDeploy *bool      `json:"inject_on_deploy" form:"inject_on_deploy"`
	ShareMode      SHARE_MODE `json:"share_mode" form:"share_mode" description:"共享模式"`
}

func NewDescribeFacilityRequest(id string) *DescribeFacilityRequest {
	return &DescribeFacilityRequest{FacilityId: id}
}

type DescribeFacilityRequest struct {
	FacilityId string `json:"facility_id" validate:"required" description:"设施 Id"`
	Namespace  string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeFacilityRequest) Validate() error { return validator.Validate(r) }

func NewDeleteFacilityRequest(id string) *DeleteFacilityRequest {
	return &DeleteFacilityRequest{FacilityId: id}
}

type DeleteFacilityRequest struct {
	FacilityId string `json:"facility_id" validate:"required" description:"设施 Id"`
	Namespace  string `json:"-" form:"-"`
	Operator   string `json:"-"`
}

func (r *DeleteFacilityRequest) Validate() error { return validator.Validate(r) }
