package application

import (
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

var appNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func NewApplication(spec CreateApplicationSpec) *Application {
	return &Application{
		Id:                    uuid.NewString(),
		CreateAt:              time.Now(),
		CreateApplicationSpec: spec,
		Status:                STATUS_ACTIVE,
	}
}

func NewAppService(spec CreateAppServiceSpec) *AppService {
	return &AppService{
		Id:                   uuid.NewString(),
		CreateAt:             time.Now(),
		CreateAppServiceSpec: spec,
		Status:               STATUS_ACTIVE,
	}
}

type Application struct {
	Id       string     `json:"id" gorm:"column:id;primaryKey" diff:"-" description:"应用 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" diff:"-" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" diff:"-" description:"更新时间"`
	UpdateBy string     `json:"update_by" gorm:"column:update_by;type:varchar(60)" diff:"-" description:"更新人"`

	CreateApplicationSpec `diff:"应用"`
	Status                APP_STATUS    `json:"status" gorm:"column:status;type:varchar(32)" diff:"状态" description:"状态：active|disabled"`
	Services              []*AppService `json:"services,omitempty" gorm:"-" diff:"-" description:"关联服务（详情填充）"`
}

func (r *Application) TableName() string {
	return "mflow_applications"
}

func (r *Application) String() string {
	return pretty.ToJSON(r)
}

type CreateApplicationSpec struct {
	Namespace      string            `json:"namespace" gorm:"column:namespace;type:varchar(100);uniqueIndex:idx_ns_app_name" validate:"required" diff:"-" description:"所属空间 code"`
	CreateBy       string            `json:"create_by" gorm:"column:create_by;type:varchar(60)" diff:"-" description:"创建人"`
	Name           string            `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:idx_ns_app_name" validate:"required" diff:"-" description:"名称，空间内唯一"`
	DisplayName    string            `json:"display_name" gorm:"column:display_name;type:varchar(128)" diff:"展示名称" description:"展示名称"`
	Description    string            `json:"description" gorm:"column:description;type:text" diff:"描述" description:"用途描述"`
	RepoURL        string            `json:"repo_url" gorm:"column:repo_url;type:varchar(512)" validate:"required" diff:"仓库地址" description:"代码仓库地址"`
	RepoBranch     string            `json:"repo_branch" gorm:"column:repo_branch;type:varchar(128)" diff:"默认分支" description:"默认分支"`
	RepoSecretId   string            `json:"repo_secret_id" gorm:"column:repo_secret_id;type:varchar(64)" diff:"克隆凭证" description:"克隆认证密钥 Id"`
	SuiteLocations []SuiteLocation   `json:"suite_locations,omitempty" gorm:"column:suite_locations;serializer:json;type:json" diff:"套件位置" description:"应用级套件位置：e2e、integration、loadtest、security"`
	Labels         map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" diff:"标签" description:"标签"`
}

func (r *CreateApplicationSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !appNameRegex.MatchString(r.Name) {
		return exception.NewBadRequest("name 只能包含小写字母、数字、下划线、连字符，且以字母或数字开头")
	}
	locs, err := NormalizeSuiteLocations(r.SuiteLocations, "application")
	if err != nil {
		return err
	}
	r.SuiteLocations = locs
	return nil
}

func (r *CreateApplicationSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.RepoURL = strings.TrimSpace(r.RepoURL)
	r.RepoBranch = strings.TrimSpace(r.RepoBranch)
	if r.RepoBranch == "" {
		r.RepoBranch = "main"
	}
	r.RepoSecretId = strings.TrimSpace(r.RepoSecretId)
	if r.SuiteLocations == nil {
		r.SuiteLocations = []SuiteLocation{}
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
}

func NewCreateApplicationRequest() *CreateApplicationRequest {
	return &CreateApplicationRequest{
		CreateApplicationSpec: CreateApplicationSpec{
			Namespace:  namespace.DEFAULT_NS_NAME,
			RepoBranch: "main",
			Labels:     map[string]string{},
		},
		CreateDefaultService: ptrTrue(),
		Services:             []*CreateApplicationServiceItem{},
	}
}

// CreateApplicationServiceItem 创建应用时一并提交的服务草稿（事务内落库）
type CreateApplicationServiceItem struct {
	Name           string          `json:"name" validate:"required" description:"名称"`
	DisplayName    string          `json:"display_name" description:"展示名称"`
	Description    string          `json:"description" description:"描述"`
	Path           string          `json:"path" description:"路径"`
	Language       string          `json:"language" description:"编程语言（空表示全部）"`
	TechStack      string          `json:"tech_stack" description:"技术栈（空表示该语言全部）"`
	Criticality    string          `json:"criticality" description:"业务关键级"`
	BuildCommand   string          `json:"build_command" description:"build command"`
	DockerfilePath string          `json:"dockerfile_path" description:"dockerfile path"`
	BuildContext   string          `json:"build_context" description:"build context"`
	ArtifactPath   string          `json:"artifact_path" description:"artifact path"`
	Port           *int            `json:"port" description:"port"`
	HealthCheck    string          `json:"health_check" description:"health check"`
	SuiteLocations []SuiteLocation `json:"suite_locations,omitempty" description:"服务级套件位置：unit_test、functional、api"`
}

func (r *CreateApplicationServiceItem) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.Path = NormalizePath(r.Path)
	r.Language = strings.TrimSpace(r.Language)
	r.TechStack = strings.TrimSpace(r.TechStack)
	r.Criticality = strings.ToLower(strings.TrimSpace(r.Criticality))
	if r.Criticality == "" {
		r.Criticality = string(CRITICALITY_MEDIUM)
	}
	r.BuildCommand = strings.TrimSpace(r.BuildCommand)
	r.DockerfilePath = strings.TrimSpace(r.DockerfilePath)
	r.BuildContext = strings.TrimSpace(r.BuildContext)
	r.ArtifactPath = strings.TrimSpace(r.ArtifactPath)
	r.HealthCheck = strings.TrimSpace(r.HealthCheck)
	locs, err := NormalizeSuiteLocations(r.SuiteLocations, "service")
	if err == nil {
		r.SuiteLocations = locs
	}
	if r.BuildContext == "" {
		if r.Path != "" && r.Path != "/" {
			r.BuildContext = r.Path
		} else {
			r.BuildContext = "."
		}
	}
}

func (r *CreateApplicationServiceItem) Validate() error {
	if r == nil || strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("service name is required")
	}
	if !appNameRegex.MatchString(strings.TrimSpace(r.Name)) {
		return exception.NewBadRequest("service name 只能包含小写字母、数字、下划线、连字符，且以字母或数字开头")
	}
	if r.Criticality != "" && !ValidCriticality(r.Criticality) {
		return exception.NewBadRequest("invalid criticality: %s", r.Criticality)
	}
	locs, err := NormalizeSuiteLocations(r.SuiteLocations, "service")
	if err != nil {
		return err
	}
	r.SuiteLocations = locs
	return nil
}

func (r *CreateApplicationServiceItem) ToSpec(namespace, createBy, applicationId string) CreateAppServiceSpec {
	r.Normalize()
	return CreateAppServiceSpec{
		Namespace:      namespace,
		CreateBy:       createBy,
		ApplicationId:  applicationId,
		Name:           r.Name,
		DisplayName:    r.DisplayName,
		Description:    r.Description,
		Path:           r.Path,
		Language:       r.Language,
		TechStack:      r.TechStack,
		Criticality:    SERVICE_CRITICALITY(r.Criticality),
		BuildCommand:   r.BuildCommand,
		DockerfilePath: r.DockerfilePath,
		BuildContext:   r.BuildContext,
		ArtifactPath:   r.ArtifactPath,
		Port:           r.Port,
		HealthCheck:    r.HealthCheck,
		SuiteLocations: append([]SuiteLocation(nil), r.SuiteLocations...),
		Labels:         map[string]string{},
		Extension:      map[string]string{},
	}
}

type CreateApplicationRequest struct {
	CreateApplicationSpec
	// 是否同时创建默认服务（path=/），默认 true；若 Services 非空则忽略该字段
	CreateDefaultService *bool `json:"create_default_service" description:"是否同时创建默认服务（path=/），默认 true；若 Services 非空则忽略该字段"`
	// 默认服务名称，为空时使用应用 name
	DefaultServiceName string `json:"default_service_name" description:"默认服务名称，为空时使用应用 name"`
	// 一并创建的服务列表（事务内创建；非空时不再创建默认服务）
	Services []*CreateApplicationServiceItem `json:"services" description:"一并创建的服务列表（事务内创建；非空时不再创建默认服务）"`
}

func (r *CreateApplicationRequest) Validate() error {
	if err := r.CreateApplicationSpec.Validate(); err != nil {
		return err
	}
	names := map[string]struct{}{}
	paths := map[string]struct{}{}
	for i, svc := range r.Services {
		if svc == nil {
			return exception.NewBadRequest("services[%d] is required", i)
		}
		if err := svc.Validate(); err != nil {
			return exception.NewBadRequest("services[%d]: %s", i, err)
		}
		svc.Normalize()
		if _, ok := names[svc.Name]; ok {
			return exception.NewBadRequest("services 中服务标识重复: %s", svc.Name)
		}
		if _, ok := paths[svc.Path]; ok {
			return exception.NewBadRequest("services 中仓库路径重复: %s", svc.Path)
		}
		names[svc.Name] = struct{}{}
		paths[svc.Path] = struct{}{}
	}
	return nil
}

func (r *CreateApplicationRequest) Normalize() {
	r.CreateApplicationSpec.Normalize()
	r.DefaultServiceName = strings.TrimSpace(r.DefaultServiceName)
	if r.CreateDefaultService == nil {
		r.CreateDefaultService = ptrTrue()
	}
	if r.Services == nil {
		r.Services = []*CreateApplicationServiceItem{}
	}
	for _, svc := range r.Services {
		if svc != nil {
			svc.Normalize()
		}
	}
}

func (r *CreateApplicationRequest) HasServices() bool {
	return r != nil && len(r.Services) > 0
}

func (r *CreateApplicationRequest) ShouldCreateDefaultService() bool {
	if r.HasServices() {
		return false
	}
	if r == nil || r.CreateDefaultService == nil {
		return true
	}
	return *r.CreateDefaultService
}

func (r *CreateApplicationRequest) DefaultServiceNameOrAppName() string {
	if r.DefaultServiceName != "" {
		return r.DefaultServiceName
	}
	return r.Name
}

type AppService struct {
	Id       string     `json:"id" gorm:"column:id;primaryKey" diff:"-" description:"服务 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" diff:"-" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" diff:"-" description:"更新时间"`
	UpdateBy string     `json:"update_by" gorm:"column:update_by;type:varchar(60)" diff:"-" description:"更新人"`

	CreateAppServiceSpec `diff:"服务"`
	Status               APP_STATUS `json:"status" gorm:"column:status;type:varchar(32)" diff:"状态" description:"状态：active|disabled"`
}

func (r *AppService) TableName() string {
	return "mflow_services"
}

func (r *AppService) String() string {
	return pretty.ToJSON(r)
}

type CreateAppServiceSpec struct {
	Namespace      string              `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" diff:"-" description:"所属空间 code"`
	CreateBy       string              `json:"create_by" gorm:"column:create_by;type:varchar(60)" diff:"-" description:"创建人"`
	ApplicationId  string              `json:"application_id" gorm:"column:application_id;type:varchar(64);uniqueIndex:idx_app_svc_name;uniqueIndex:idx_app_svc_path" validate:"required" diff:"-" description:"所属应用 Id"`
	Name           string              `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:idx_app_svc_name" validate:"required" diff:"-" description:"服务名称，应用内唯一"`
	DisplayName    string              `json:"display_name" gorm:"column:display_name;type:varchar(128)" diff:"展示名称" description:"展示名称"`
	Description    string              `json:"description" gorm:"column:description;type:text" diff:"描述" description:"描述"`
	Path           string              `json:"path" gorm:"column:path;type:varchar(512);uniqueIndex:idx_app_svc_path" diff:"仓库内路径" description:"相对仓库根路径"`
	Language       string              `json:"language" gorm:"column:language;type:varchar(32)" diff:"语言" description:"语言，如 go/java/python"`
	TechStack      string              `json:"tech_stack" gorm:"column:tech_stack;type:varchar(64)" diff:"技术栈" description:"技术栈，如 gin/spring"`
	Criticality    SERVICE_CRITICALITY `json:"criticality" gorm:"column:criticality;type:varchar(32);index;default:medium" diff:"业务关键级" description:"业务关键级：critical|high|medium|low"`
	BuildCommand   string              `json:"build_command" gorm:"column:build_command;type:text" diff:"构建命令" description:"构建命令"`
	DockerfilePath string              `json:"dockerfile_path" gorm:"column:dockerfile_path;type:varchar(512)" diff:"Dockerfile" description:"Dockerfile 路径"`
	BuildContext   string              `json:"build_context" gorm:"column:build_context;type:varchar(512)" diff:"构建上下文" description:"构建上下文"`
	ArtifactPath   string              `json:"artifact_path" gorm:"column:artifact_path;type:varchar(512)" diff:"产物路径" description:"产物路径"`
	Port           *int                `json:"port" gorm:"column:port" diff:"端口" description:"服务端口"`
	HealthCheck    string              `json:"health_check" gorm:"column:health_check;type:varchar(512)" diff:"健康检查" description:"健康检查路径/配置"`
	SuiteLocations []SuiteLocation     `json:"suite_locations,omitempty" gorm:"column:suite_locations;serializer:json;type:json" diff:"套件位置" description:"服务级套件位置：unit_test、functional、api"`
	Labels         map[string]string   `json:"labels" gorm:"column:labels;serializer:json;type:json" diff:"标签" description:"标签"`
	Extension      map[string]string   `json:"extension" gorm:"column:extension;serializer:json;type:json" diff:"扩展属性" description:"扩展属性"`
}

func (r *CreateAppServiceSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !appNameRegex.MatchString(r.Name) {
		return exception.NewBadRequest("name 只能包含小写字母、数字、下划线、连字符，且以字母或数字开头")
	}
	if r.Criticality != "" && !ValidCriticality(string(r.Criticality)) {
		return exception.NewBadRequest("invalid criticality: %s", r.Criticality)
	}
	locs, err := NormalizeSuiteLocations(r.SuiteLocations, "service")
	if err != nil {
		return err
	}
	r.SuiteLocations = locs
	return nil
}

func (r *CreateAppServiceSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.Path = NormalizePath(r.Path)
	r.Language = strings.TrimSpace(r.Language)
	r.TechStack = strings.TrimSpace(r.TechStack)
	r.Criticality = SERVICE_CRITICALITY(strings.ToLower(strings.TrimSpace(string(r.Criticality))))
	if r.Criticality == "" {
		r.Criticality = CRITICALITY_MEDIUM
	}
	r.BuildCommand = strings.TrimSpace(r.BuildCommand)
	r.DockerfilePath = strings.TrimSpace(r.DockerfilePath)
	r.BuildContext = strings.TrimSpace(r.BuildContext)
	if r.BuildContext == "" {
		if r.Path != "" && r.Path != "/" {
			r.BuildContext = r.Path
		} else {
			r.BuildContext = "."
		}
	}
	r.ArtifactPath = strings.TrimSpace(r.ArtifactPath)
	r.HealthCheck = strings.TrimSpace(r.HealthCheck)
	if r.SuiteLocations == nil {
		r.SuiteLocations = []SuiteLocation{}
	}
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Extension == nil {
		r.Extension = map[string]string{}
	}
}

// NormalizePath 规范化服务路径：空 → /；补前导 /；非根路径去掉尾部 /
func NormalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if path != "/" {
		path = strings.TrimRight(path, "/")
	}
	return path
}

func ptrTrue() *bool {
	v := true
	return &v
}
