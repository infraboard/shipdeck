package deployspec

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "deploy_spec"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateDeploySpec(context.Context, *CreateDeploySpecRequest) (*DeploySpec, error)
	UpdateDeploySpec(context.Context, *UpdateDeploySpecRequest) (*DeploySpec, error)
	QueryDeploySpec(context.Context, *QueryDeploySpecRequest) (*types.Set[*DeploySpec], error)
	DescribeDeploySpec(context.Context, *DescribeDeploySpecRequest) (*DeploySpec, error)
	DeleteDeploySpec(context.Context, *DeleteDeploySpecRequest) (*DeploySpec, error)
	Import(context.Context, *ImportRequest) (*DeploySpec, error)
	Resolve(context.Context, *ResolveRequest) (*ResolveResult, error)
	GetPreset(context.Context, *GetPresetRequest) (*PresetDetail, error)
	PreviewScale(context.Context, *PreviewScaleRequest) (*PreviewScaleResult, error)
	Catalog(context.Context) (*CatalogResponse, error)
}

type CreateDeploySpecRequest struct {
	CreateDeploySpecSpec
}

func (r *CreateDeploySpecRequest) Validate() error  { return r.CreateDeploySpecSpec.Validate() }
func (r *CreateDeploySpecRequest) Normalize()        { r.CreateDeploySpecSpec.Normalize() }

type UpdateDeploySpecRequest struct {
	SpecId string `json:"spec_id" description:"spec Id"`
	UpdateDeploySpecSpec
}

func (r *UpdateDeploySpecRequest) Validate() error {
	if strings.TrimSpace(r.SpecId) == "" {
		return exception.NewBadRequest("spec_id is required")
	}
	return nil
}
func (r *UpdateDeploySpecRequest) Normalize() {
	r.SpecId = strings.TrimSpace(r.SpecId)
	r.UpdateDeploySpecSpec.Normalize()
}

type QueryDeploySpecRequest struct {
	*request.PageRequest
	EnvironmentId string      `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string      `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords      string      `json:"keywords" form:"keywords" description:"关键词"`
	DeployMode    DEPLOY_MODE `json:"deploy_mode" form:"deploy_mode" description:"部署模式"`
	Profile       PROFILE     `json:"profile" form:"profile" description:"资源画像"`
	Enabled       *bool       `json:"enabled" form:"enabled" description:"是否启用"`
}

func NewQueryDeploySpecRequest() *QueryDeploySpecRequest {
	return &QueryDeploySpecRequest{PageRequest: request.NewDefaultPageRequest()}
}

type DescribeDeploySpecRequest struct {
	SpecId string `json:"spec_id" validate:"required" description:"spec Id"`
}

func NewDescribeDeploySpecRequest(id string) *DescribeDeploySpecRequest {
	return &DescribeDeploySpecRequest{SpecId: id}
}
func (r *DescribeDeploySpecRequest) Validate() error { return validator.Validate(r) }

type DeleteDeploySpecRequest struct {
	SpecId   string `json:"spec_id" validate:"required" description:"spec Id"`
	Operator string `json:"-"`
}

func NewDeleteDeploySpecRequest(id string) *DeleteDeploySpecRequest {
	return &DeleteDeploySpecRequest{SpecId: id}
}
func (r *DeleteDeploySpecRequest) Validate() error { return validator.Validate(r) }

type ImportRequest struct {
	EnvironmentId string         `json:"environment_id" validate:"required" description:"环境 Id"`
	DeployMode    DEPLOY_MODE    `json:"deploy_mode" validate:"required" description:"部署模式"`
	Profile       PROFILE        `json:"profile" description:"资源画像"`
	Size          SIZE           `json:"size" description:"规格档"`
	Name          string         `json:"name" description:"名称"`
	DisplayName   string         `json:"display_name" description:"展示名称"`
	Description   string         `json:"description" description:"描述"`
	Spec          map[string]any `json:"spec" description:"规格内容"`
	FromPreset    string         `json:"from_preset" description:"来自预置"`
	IsDefault     bool           `json:"is_default" description:"是否默认"`
	Overwrite     bool           `json:"overwrite" description:"overwrite"`
	CreateBy      string         `json:"-"`
}

func (r *ImportRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.DeployMode = DEPLOY_MODE(strings.ToLower(strings.TrimSpace(string(r.DeployMode))))
	r.Profile = PROFILE(strings.ToLower(strings.TrimSpace(string(r.Profile))))
	if r.Profile == "" {
		r.Profile = PROFILE_GENERAL
	}
	r.Size = SIZE(strings.ToLower(strings.TrimSpace(string(r.Size))))
	if r.Size == "" && r.Profile != PROFILE_CUSTOM {
		r.Size = SIZE_MEDIUM
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.FromPreset = strings.TrimSpace(r.FromPreset)
	if r.Spec == nil {
		r.Spec = map[string]any{}
	}
	if r.Name == "" {
		r.Name = string(r.DeployMode) + "-" + string(r.Profile) + "-" + string(r.Size)
	}
	if r.DisplayName == "" {
		r.DisplayName = r.Name
	}
	if r.FromPreset == "" && r.Profile != PROFILE_CUSTOM {
		r.FromPreset = string(r.DeployMode) + "/" + string(r.Profile) + "/" + string(r.Size)
	}
}

func (r *ImportRequest) Validate() error {
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if !ValidMode(r.DeployMode) {
		return exception.NewBadRequest("invalid deploy_mode")
	}
	if !ValidProfile(r.Profile) {
		return exception.NewBadRequest("invalid profile")
	}
	if !ValidSize(r.Size) {
		return exception.NewBadRequest("invalid size")
	}
	return nil
}

type ResolveRequest struct {
	EnvironmentId string      `json:"environment_id" validate:"required" description:"环境 Id"`
	DeployMode    DEPLOY_MODE `json:"deploy_mode" validate:"required" description:"部署模式，如 k8s|host"`
	// Profile 规格类型；未指定部署规格 Id 时，按该类型回落默认档
	Profile      PROFILE `json:"profile,omitempty" description:"规格类型；无 deploy_spec_id 时按类型回落默认档"`
	DeploySpecId string  `json:"deploy_spec_id" description:"显式钉死的规格 Id；优先于环境默认"`
}

func (r *ResolveRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.DeployMode = DEPLOY_MODE(strings.ToLower(strings.TrimSpace(string(r.DeployMode))))
	r.Profile = PROFILE(strings.ToLower(strings.TrimSpace(string(r.Profile))))
	r.DeploySpecId = strings.TrimSpace(r.DeploySpecId)
}

func (r *ResolveRequest) Validate() error {
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if !ValidMode(r.DeployMode) {
		return exception.NewBadRequest("invalid deploy_mode")
	}
	if r.Profile != "" && !ValidProfile(r.Profile) {
		return exception.NewBadRequest("invalid profile")
	}
	return nil
}

type ResolveSource string

const (
	ResolveSourceExplicit ResolveSource = "explicit"
	ResolveSourceDefault  ResolveSource = "environment_default"
	ResolveSourceNone     ResolveSource = "none"
)

type ResolveResult struct {
	Source  ResolveSource `json:"source" description:"来源"`
	Spec    *DeploySpec   `json:"spec,omitempty" description:"命中的部署规格"`
	Message string        `json:"message,omitempty" description:"解析说明"`
}

type GetPresetRequest struct {
	DeployMode DEPLOY_MODE `json:"deploy_mode" description:"部署模式"`
	Profile    PROFILE     `json:"profile" description:"资源画像"`
	Size       SIZE        `json:"size" description:"规格档"`
}

type PreviewScaleRequest struct {
	DeployMode  DEPLOY_MODE    `json:"deploy_mode" description:"部署模式"`
	Spec        map[string]any `json:"spec" description:"待缩放的规格内容"`
	CPUScale    float64        `json:"cpu_scale" description:"CPU 缩放比例，如 1.5"`
	MemoryScale float64        `json:"memory_scale" description:"内存缩放比例，如 2.0"`
}

type PreviewScaleResult struct {
	Spec map[string]any `json:"spec" description:"规格内容"`
}
