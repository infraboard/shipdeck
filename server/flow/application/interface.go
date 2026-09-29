package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const (
	APP_NAME = "application"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateApplication(ctx context.Context, req *CreateApplicationRequest) (*Application, error)
	UpdateApplication(ctx context.Context, req *UpdateApplicationRequest) (*Application, error)
	QueryApplication(ctx context.Context, req *QueryApplicationRequest) (*types.Set[*Application], error)
	DescribeApplication(ctx context.Context, req *DescribeApplicationRequest) (*Application, error)
	DeleteApplication(ctx context.Context, req *DeleteApplicationRequest) (*Application, error)
	// ResolveActiveByRepoPath 按 GitLab path_with_namespace（或等价路径）解析唯一启用应用。
	// 0 命中返回 (nil, nil)；多命中返回 Conflict。
	ResolveActiveByRepoPath(ctx context.Context, req *ResolveByRepoPathRequest) (*Application, error)

	CreateService(ctx context.Context, req *CreateServiceRequest) (*AppService, error)
	UpdateService(ctx context.Context, req *UpdateServiceRequest) (*AppService, error)
	QueryService(ctx context.Context, req *QueryServiceRequest) (*types.Set[*AppService], error)
	DescribeService(ctx context.Context, req *DescribeServiceRequest) (*AppService, error)
	DeleteService(ctx context.Context, req *DeleteServiceRequest) (*AppService, error)
}

// ResolveByRepoPathRequest Webhook 用：namespace + path_with_namespace → Application。
type ResolveByRepoPathRequest struct {
	Namespace string `json:"namespace" description:"所属空间 code"`
	RepoPath  string `json:"repo_path" description:"GitLab path_with_namespace 或仓库路径"`
}

func (r *ResolveByRepoPathRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.RepoPath = NormalizeRepoPath(r.RepoPath)
}

func NewUpdateApplicationRequest(id string) *UpdateApplicationRequest {
	return &UpdateApplicationRequest{
		ApplicationId: id,
		UpdateApplicationSpec: UpdateApplicationSpec{
			Labels: map[string]string{},
		},
	}
}

type UpdateApplicationSpec struct {
	DisplayName    string            `json:"display_name" description:"展示名称"`
	Description    string            `json:"description" description:"描述"`
	RepoURL        string            `json:"repo_url" validate:"required" description:"repo URL"`
	RepoBranch     string            `json:"repo_branch"`
	RepoSecretId   string            `json:"repo_secret_id" description:"repo secret Id"`
	SuiteLocations []SuiteLocation   `json:"suite_locations,omitempty" description:"应用级套件位置；省略则保留原值"`
	Labels         map[string]string `json:"labels" description:"标签"`
	Status         APP_STATUS        `json:"status" description:"状态"`
}

type UpdateApplicationRequest struct {
	ApplicationId string `json:"id" validate:"required" description:"资源 Id"`
	UpdateBy      string `json:"update_by" description:"更新人"`
	Namespace     string `json:"-"`
	UpdateApplicationSpec
}

func (r *UpdateApplicationRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ApplicationId) == "" {
		return fmt.Errorf("id is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if _, err := NormalizeSuiteLocations(r.SuiteLocations, "application"); err != nil {
		return err
	}
	return nil
}

func (r *UpdateApplicationRequest) Normalize() {
	if r == nil {
		return
	}
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.RepoURL = strings.TrimSpace(r.RepoURL)
	r.RepoBranch = strings.TrimSpace(r.RepoBranch)
	if r.RepoBranch == "" {
		r.RepoBranch = "main"
	}
	r.RepoSecretId = strings.TrimSpace(r.RepoSecretId)
	if r.SuiteLocations != nil {
		locs, err := NormalizeSuiteLocations(r.SuiteLocations, "application")
		if err == nil {
			r.SuiteLocations = locs
		}
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	// status 为空时保留原值，由 impl 决定；不在此强制改为 active
}

func NewQueryApplicationRequest() *QueryApplicationRequest {
	return &QueryApplicationRequest{
		PageRequest: *request.NewDefaultPageRequest(),
	}
}

type QueryApplicationRequest struct {
	request.PageRequest
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords  string `json:"keywords" form:"keywords" description:"关键词"`
	Name      string `json:"name" form:"name" description:"名称"`
	Status    string `json:"status" form:"status" description:"状态"`
}

func NewDescribeApplicationRequest(idOrName string) *DescribeApplicationRequest {
	return &DescribeApplicationRequest{
		ApplicationIdOrName: idOrName,
	}
}

type DescribeApplicationRequest struct {
	ApplicationIdOrName string `json:"id_or_name"`
	Namespace           string `json:"namespace" description:"所属空间 code"`
	WithServices        bool   `json:"with_services" form:"with_services"`
}

func (r *DescribeApplicationRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ApplicationIdOrName) == "" {
		return fmt.Errorf("id_or_name is required")
	}
	return nil
}

func NewDeleteApplicationRequest(idOrName string) *DeleteApplicationRequest {
	return &DeleteApplicationRequest{
		DescribeApplicationRequest: *NewDescribeApplicationRequest(idOrName),
	}
}

type DeleteApplicationRequest struct {
	DescribeApplicationRequest
	// 操作人（由 API 层从 Token 注入）
	Operator string `json:"operator" description:"操作人（由 API 层从 Token 注入）"`
}

func NewCreateServiceRequest(applicationId string) *CreateServiceRequest {
	return &CreateServiceRequest{
		CreateAppServiceSpec: CreateAppServiceSpec{
			ApplicationId: applicationId,
			Path:          "/",
			Labels:        map[string]string{},
			Extension:     map[string]string{},
		},
	}
}

type CreateServiceRequest struct {
	CreateAppServiceSpec
}

func (r *CreateServiceRequest) Validate() error {
	return r.CreateAppServiceSpec.Validate()
}

func (r *CreateServiceRequest) Normalize() {
	r.CreateAppServiceSpec.Normalize()
}

func NewUpdateServiceRequest(applicationId, serviceId string) *UpdateServiceRequest {
	return &UpdateServiceRequest{
		ApplicationId: applicationId,
		ServiceId:     serviceId,
		UpdateAppServiceSpec: UpdateAppServiceSpec{
			Labels:    map[string]string{},
			Extension: map[string]string{},
		},
	}
}

type UpdateAppServiceSpec struct {
	DisplayName    string              `json:"display_name" description:"展示名称"`
	Description    string              `json:"description" description:"描述"`
	Path           string              `json:"path"`
	Language       string              `json:"language" description:"编程语言（空表示全部）"`
	TechStack      string              `json:"tech_stack" description:"技术栈（空表示该语言全部）"`
	Criticality    SERVICE_CRITICALITY `json:"criticality" description:"业务关键级"`
	BuildCommand   string              `json:"build_command"`
	DockerfilePath string              `json:"dockerfile_path"`
	BuildContext   string              `json:"build_context"`
	ArtifactPath   string              `json:"artifact_path"`
	Port           *int                `json:"port"`
	HealthCheck    string              `json:"health_check"`
	SuiteLocations []SuiteLocation     `json:"suite_locations,omitempty" description:"服务级套件位置；省略则保留原值"`
	Labels         map[string]string   `json:"labels" description:"标签"`
	Extension      map[string]string   `json:"extension"`
	Status         APP_STATUS          `json:"status" description:"状态"`
}

type UpdateServiceRequest struct {
	ApplicationId string `json:"application_id" validate:"required" description:"应用 Id"`
	ServiceId     string `json:"service_id" validate:"required" description:"服务 Id"`
	UpdateBy      string `json:"update_by" description:"更新人"`
	Namespace     string `json:"-"`
	UpdateAppServiceSpec
}

func (r *UpdateServiceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ApplicationId) == "" || strings.TrimSpace(r.ServiceId) == "" {
		return fmt.Errorf("application_id and service_id are required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if r.Criticality != "" && !ValidCriticality(string(r.Criticality)) {
		return fmt.Errorf("invalid criticality: %s", r.Criticality)
	}
	if _, err := NormalizeSuiteLocations(r.SuiteLocations, "service"); err != nil {
		return err
	}
	return nil
}

func (r *UpdateServiceRequest) Normalize() {
	if r == nil {
		return
	}
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	if strings.TrimSpace(r.Path) != "" {
		r.Path = NormalizePath(r.Path)
	}
	r.Language = strings.TrimSpace(r.Language)
	r.TechStack = strings.TrimSpace(r.TechStack)
	r.Criticality = SERVICE_CRITICALITY(strings.ToLower(strings.TrimSpace(string(r.Criticality))))
	if r.Criticality == "" {
		r.Criticality = CRITICALITY_MEDIUM
	}
	r.BuildCommand = strings.TrimSpace(r.BuildCommand)
	r.DockerfilePath = strings.TrimSpace(r.DockerfilePath)
	r.BuildContext = strings.TrimSpace(r.BuildContext)
	r.ArtifactPath = strings.TrimSpace(r.ArtifactPath)
	r.HealthCheck = strings.TrimSpace(r.HealthCheck)
	if r.SuiteLocations != nil {
		locs, err := NormalizeSuiteLocations(r.SuiteLocations, "service")
		if err == nil {
			r.SuiteLocations = locs
		}
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Extension == nil {
		r.Extension = map[string]string{}
	}
}

func NewQueryServiceRequest(applicationId string) *QueryServiceRequest {
	return &QueryServiceRequest{
		PageRequest:   *request.NewDefaultPageRequest(),
		ApplicationId: applicationId,
	}
}

type QueryServiceRequest struct {
	request.PageRequest
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
	ApplicationId string `json:"application_id" form:"application_id" description:"应用 Id"`
	Keywords      string `json:"keywords" form:"keywords" description:"关键词"`
	Name          string `json:"name" form:"name" description:"名称"`
	Status        string `json:"status" form:"status" description:"状态"`
}

func NewDescribeServiceRequest(applicationId, serviceId string) *DescribeServiceRequest {
	return &DescribeServiceRequest{
		ApplicationId: applicationId,
		ServiceId:     serviceId,
	}
}

type DescribeServiceRequest struct {
	ApplicationId string `json:"application_id" description:"应用 Id"`
	ServiceId     string `json:"service_id" description:"服务 Id"`
	Namespace     string `json:"namespace" description:"所属空间 code"`
}

func (r *DescribeServiceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ApplicationId) == "" || strings.TrimSpace(r.ServiceId) == "" {
		return fmt.Errorf("application_id and service_id are required")
	}
	return nil
}

func NewDeleteServiceRequest(applicationId, serviceId string) *DeleteServiceRequest {
	return &DeleteServiceRequest{
		DescribeServiceRequest: *NewDescribeServiceRequest(applicationId, serviceId),
	}
}

type DeleteServiceRequest struct {
	DescribeServiceRequest
	// 操作人（由 API 层从 Token 注入）
	Operator string `json:"operator" description:"操作人（由 API 层从 Token 注入）"`
}
