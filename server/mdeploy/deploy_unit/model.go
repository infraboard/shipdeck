package deployunit

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	deployspec "github.com/infraboard/shipdeck/server/mdeploy/deploy_spec"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewDeployUnit(spec CreateDeployUnitSpec) *DeployUnit {
	return &DeployUnit{
		Id:                   uuid.NewString(),
		CreateAt:             time.Now(),
		CreateDeployUnitSpec: spec,
		Status:               UNIT_STATUS_ACTIVE,
		Phase:                PHASE_PENDING,
		ReadyReplicas:        0,
		DesiredReplicas:      0,
		ObservedGeneration:   0,
	}
}

func NewCreateDeployUnitSpec() *CreateDeployUnitSpec {
	return &CreateDeployUnitSpec{
		Platform:      PLATFORM_K8S,
		Kind:          KIND_DEPLOYMENT,
		InstanceModel: INSTANCE_MODEL_REPLICAS,
		Target:        DeployTarget{},
		WorkloadSpec:  WorkloadSpec{KindSpec: map[string]any{}},
		Exposure:      ExposureSpec{Type: EXPOSURE_NONE, Ports: []ExposurePort{}, Hosts: []string{}, Annotations: map[string]string{}, Extras: map[string]string{}},
		UpdateDeployUnitSpec: UpdateDeployUnitSpec{
			Labels:      map[string]string{},
			Annotations: map[string]string{},
		},
	}
}

// DeployUnit 部署单元：服务 × 环境 × 运行形态的长期管理对象
type DeployUnit struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateDeployUnitSpec
	// Status 管理态：启用 / 停用 / 删除中
	Status UNIT_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"Status 管理态：启用 / 停用 / 删除中"`
	// Phase 运行态：对齐 K8s Deployment 统一抽象（pending/deploying/running/...）
	Phase UNIT_PHASE `json:"phase" gorm:"column:phase;type:varchar(32);index;default:pending" description:"Phase 运行态：对齐 K8s Deployment 统一抽象（pending/deploying/running/...）"`
	// PhaseMessage 运行态补充说明（最近一次观测/发布摘要）
	PhaseMessage string `json:"phase_message,omitempty" gorm:"column:phase_message;type:varchar(512)" description:"PhaseMessage 运行态补充说明（最近一次观测/发布摘要）"`

	// 汇总态（可由实例/部署回写）
	ReadyReplicas      int   `json:"ready_replicas" gorm:"column:ready_replicas" description:"汇总态（可由实例/部署回写）"`
	DesiredReplicas    int   `json:"desired_replicas" gorm:"column:desired_replicas" description:"期望副本数"`
	ObservedGeneration int64 `json:"observed_generation" gorm:"column:observed_generation" description:"观测代数"`

	// 最近一次部署终态（统计闲置 / 占用，写路径回写，禁止按单元 max(finished_at)）
	LastDeployFinishedAt  *time.Time `json:"last_deploy_finished_at,omitempty" gorm:"column:last_deploy_finished_at" description:"最近一次部署终态时间"`
	LastDeployIntent      string     `json:"last_deploy_intent,omitempty" gorm:"column:last_deploy_intent;type:varchar(32)" description:"最近一次部署意图"`
	LastDeployStatus      string     `json:"last_deploy_status,omitempty" gorm:"column:last_deploy_status;type:varchar(32)" description:"最近一次部署状态"`
	LastSuccessFinishedAt *time.Time `json:"last_success_finished_at,omitempty" gorm:"column:last_success_finished_at;index:idx_du_env_last_success,priority:2" description:"最近一次升级或回滚成功时间"`

	// LaneIntegrity Describe 时按同泳道单元计算（不落库）；无泳道或 single 时为空
	LaneIntegrity *LaneIntegrityView `json:"lane_integrity,omitempty" gorm:"-" description:"泳道完整性提示"`
	LastRelease   *LastReleaseView   `json:"last_release,omitempty" gorm:"-" description:"最近一次发布结果"`
	Access        *AccessView        `json:"access,omitempty" gorm:"-" description:"访问入口"`
	// Health 列表摘要健康（由运行态推导，不落库；详情 live 观测仍走 Observe）
	Health WorkloadHealth `json:"health,omitempty" gorm:"-" description:"列表摘要健康"`
}

// LastReleaseView 这次发布成败（Describe 水合）
type LastReleaseView struct {
	Outcome              string `json:"outcome"`
	ApplicationReleaseId string `json:"application_release_id,omitempty"`
	ReleaseSessionId     string `json:"release_session_id,omitempty"`
	ServiceDeployId      string `json:"service_deploy_id,omitempty"`
	ArtifactRef          string `json:"artifact_ref,omitempty"`
	Reason               string `json:"reason,omitempty"`
	CompletedAt          string `json:"completed_at,omitempty"`
}

// LaneSiblingView 同泳道槽位摘要（运行面「现在谁承接」）。
type LaneSiblingView struct {
	Id       string    `json:"id"`
	Name     string    `json:"name"`
	SlotRole SLOT_ROLE `json:"slot_role,omitempty"`
	IsActive bool      `json:"is_active"`
}

// LaneIntegrityView 泳道槽位完整性（详情页引导补齐对端，会话创建仍强校验）
type LaneIntegrityView struct {
	Complete   bool               `json:"complete"`
	Shape      string             `json:"shape,omitempty"`
	LaneId     string             `json:"lane_id,omitempty"`
	UnitCount  int                `json:"unit_count"`
	Missing    []string           `json:"missing,omitempty"`
	Message    string             `json:"message,omitempty"`
	SiblingIds []string           `json:"sibling_ids,omitempty"`
	Siblings   []*LaneSiblingView `json:"siblings,omitempty"`
}

func (d *DeployUnit) TableName() string { return "mdeploy_deploy_units" }

func (d *DeployUnit) String() string { return pretty.ToJSON(d) }

// CreateDeployUnitSpec 创建时核心字段（投放目标创建后建议冻结）
type CreateDeployUnitSpec struct {
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);uniqueIndex:idx_du_ns_svc_env_plat_kind_name" validate:"required" description:"所属空间 code"`
	CreateBy      string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	AppId         string `json:"app_id" gorm:"column:app_id;type:varchar(64);index" validate:"required" description:"应用 Id"`
	ServiceId     string `json:"service_id" gorm:"column:service_id;type:varchar(64);uniqueIndex:idx_du_ns_svc_env_plat_kind_name" validate:"required" description:"服务 Id"`
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);uniqueIndex:idx_du_ns_svc_env_plat_kind_name;index:idx_du_env_last_success,priority:1" validate:"required" description:"环境 Id"`
	// 冗余，对齐 Agent env_name
	EnvName string `json:"env_name" gorm:"column:env_name;type:varchar(64);index" description:"冗余，对齐 Agent env_name"`

	Platform      PLATFORM       `json:"platform" gorm:"column:platform;type:varchar(32);uniqueIndex:idx_du_ns_svc_env_plat_kind_name" validate:"required" description:"平台"`
	Kind          UNIT_KIND      `json:"kind" gorm:"column:kind;type:varchar(64);uniqueIndex:idx_du_ns_svc_env_plat_kind_name" validate:"required" description:"类型/形态"`
	InstanceModel INSTANCE_MODEL `json:"instance_model" gorm:"column:instance_model;type:varchar(32)" validate:"required" description:"实例模型"`
	// SpecProfile 资源画像：general|cpu|memory|io|custom，固定落在部署单元属性上
	SpecProfile string `json:"spec_profile" gorm:"column:spec_profile;type:varchar(32);index" description:"SpecProfile 资源画像：general|cpu|memory|io|custom，固定落在部署单元属性上"`
	// DeploySpecId 选用的环境规格 Id（可选）
	DeploySpecId string       `json:"deploy_spec_id,omitempty" gorm:"column:deploy_spec_id;type:varchar(64);index" description:"DeploySpecId 选用的环境规格 Id（可选）"`
	Target       DeployTarget `json:"target" gorm:"column:target;serializer:json;type:json" description:"投放目标"`
	// 展示名，空间内与唯一键组合唯一
	Name string `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:idx_du_ns_svc_env_plat_kind_name" validate:"required" description:"展示名，空间内与唯一键组合唯一"`

	WorkloadSpec WorkloadSpec `json:"workload_spec" gorm:"column:workload_spec;serializer:json;type:json" description:"工作负载规格"`
	// Exposure 访问暴露期望（Service/Ingress/端口等声明，执行由 Pipeline 落实）
	Exposure ExposureSpec `json:"exposure" gorm:"column:exposure;serializer:json;type:json" description:"Exposure 访问暴露期望（Service/Ingress/端口等声明，执行由 Pipeline 落实）"`

	// 发布档案（Release Profile，见 DESIGN.md §3）
	LaneId        string         `json:"lane_id,omitempty" gorm:"column:lane_id;type:varchar(128);index" description:"发布档案（Release Profile，见 DESIGN.md §3）"`
	CapacityClass CAPACITY_CLASS `json:"capacity_class,omitempty" gorm:"column:capacity_class;type:varchar(32);index" description:"容量档位"`
	ReleaseShape  RELEASE_SHAPE  `json:"release_shape,omitempty" gorm:"column:release_shape;type:varchar(32);index" description:"发布形态"`
	SlotRole      SLOT_ROLE      `json:"slot_role,omitempty" gorm:"column:slot_role;type:varchar(32);index" description:"槽位角色"`
	// IntendedSessionType multi_slot：slot_rollout（灰度，默认）或 canary；阶段灰度档案用 release_shape=gray
	IntendedSessionType string           `json:"intended_session_type,omitempty" gorm:"column:intended_session_type;type:varchar(32)" description:"multi_slot 放量方式：slot_rollout（默认）| canary"`
	TrafficBinding      *TrafficBinding  `json:"traffic_binding,omitempty" gorm:"column:traffic_binding;serializer:json;type:json" description:"流量绑定"`
	RegistryBinding     *RegistryBinding `json:"registry_binding,omitempty" gorm:"column:registry_binding;serializer:json;type:json" description:"注册中心绑定"`

	UpdateDeployUnitSpec
}

func (r *CreateDeployUnitSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if strings.TrimSpace(r.AppId) == "" {
		return exception.NewBadRequest("app_id is required")
	}
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("name is required")
	}
	if r.Platform == "" {
		return exception.NewBadRequest("platform is required")
	}
	if r.Kind == "" {
		return exception.NewBadRequest("kind is required")
	}
	if r.InstanceModel == "" {
		r.InstanceModel = DefaultInstanceModel(r.Platform, r.Kind)
	}
	if r.SpecProfile == "" {
		r.SpecProfile = string(deployspec.PROFILE_GENERAL)
	}
	if !deployspec.ValidProfile(deployspec.PROFILE(r.SpecProfile)) {
		return exception.NewBadRequest("invalid spec_profile")
	}
	return ValidateReleaseProfile(r)
}

func (r *CreateDeployUnitSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.AppId = strings.TrimSpace(r.AppId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.EnvName = strings.TrimSpace(r.EnvName)
	r.Name = strings.TrimSpace(r.Name)
	r.SpecProfile = strings.ToLower(strings.TrimSpace(r.SpecProfile))
	r.DeploySpecId = strings.TrimSpace(r.DeploySpecId)
	if r.SpecProfile == "" {
		r.SpecProfile = string(deployspec.PROFILE_GENERAL)
	}
	if r.InstanceModel == "" {
		r.InstanceModel = DefaultInstanceModel(r.Platform, r.Kind)
	}
	if r.WorkloadSpec.KindSpec == nil {
		r.WorkloadSpec.KindSpec = map[string]any{}
	}
	r.Exposure.Normalize()
	r.Target.Normalize()
	r.normalizeReleaseProfile()
	r.UpdateDeployUnitSpec.Normalize()
}

func (r *CreateDeployUnitSpec) normalizeReleaseProfile() {
	if r == nil {
		return
	}
	r.LaneId = strings.TrimSpace(r.LaneId)
	if r.CapacityClass != "" {
		r.CapacityClass = CAPACITY_CLASS(strings.ToLower(string(r.CapacityClass)))
	}
	if r.ReleaseShape != "" {
		r.ReleaseShape = RELEASE_SHAPE(strings.ToLower(string(r.ReleaseShape)))
	}
	if r.SlotRole != "" {
		r.SlotRole = SLOT_ROLE(strings.ToLower(string(r.SlotRole)))
	}
	r.IntendedSessionType = strings.ToLower(strings.TrimSpace(r.IntendedSessionType))
	if r.TrafficBinding != nil {
		r.TrafficBinding.Normalize()
	}
	if r.RegistryBinding != nil {
		r.RegistryBinding.Normalize()
	}
}

// UpdateDeployUnitSpec 可变更描述类属性
type UpdateDeployUnitSpec struct {
	Description string            `json:"description" gorm:"column:description;type:text" description:"描述"`
	Labels      map[string]string `json:"labels" gorm:"column:labels;serializer:json;type:json" description:"标签"`
	Annotations map[string]string `json:"annotations" gorm:"column:annotations;serializer:json;type:json" description:"注解"`
	UpdateBy    string            `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
}

func (r *UpdateDeployUnitSpec) Normalize() {
	if r == nil {
		return
	}
	r.Description = strings.TrimSpace(r.Description)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Annotations == nil {
		r.Annotations = map[string]string{}
	}
}

// DeployTarget 投放目标：引用环境公共设施（可发现、可选用；凭证在 Facility→Secret）。
type DeployTarget struct {
	// FacilityRef 钉死某一公共设施 Id；空则按 FacilityPool / 环境内可用设施挑选
	FacilityRef string `json:"facility_ref,omitempty" description:"FacilityRef 钉死某一公共设施 Id；空则按 FacilityPool / 环境内可用设施挑选"`
	// FacilityPool 同构调度池：与 Facility.pool 对齐（生产双活推荐）
	FacilityPool string `json:"facility_pool,omitempty" description:"FacilityPool 同构调度池：与 Facility.pool 对齐（生产双活推荐）"`

	// ClusterRef 兼容旧字段，等同 FacilityRef（读时回填，写时双写）
	ClusterRef string `json:"cluster_ref,omitempty" description:"ClusterRef 兼容旧字段，等同 FacilityRef（读时回填，写时双写）"`
	// ClusterPool 兼容旧字段，等同 FacilityPool
	ClusterPool string `json:"cluster_pool,omitempty" description:"ClusterPool 兼容旧字段，等同 FacilityPool"`

	Region       string `json:"region,omitempty" description:"region"`
	K8sNamespace string `json:"k8s_namespace,omitempty" description:"k8s namespace"`
	HostGroupId  string `json:"host_group_id,omitempty" description:"host group id"`
	AccountRef   string `json:"account_ref,omitempty" description:"account ref"`
	StackName    string `json:"stack_name,omitempty" description:"stack name"`
	// CpuArch 目标 CPU/OCI 架构，如 linux/amd64；vm 部署选制品必填可解析
	CpuArch string            `json:"cpu_arch,omitempty" description:"CpuArch 目标 CPU/OCI 架构，如 linux/amd64；vm 部署选制品必填可解析"`
	Extras  map[string]string `json:"extras,omitempty" description:"extras"`
}

// Normalize 统一 facility_* 与历史 cluster_*。
func (t *DeployTarget) Normalize() {
	if t == nil {
		return
	}
	t.FacilityRef = strings.TrimSpace(t.FacilityRef)
	t.FacilityPool = strings.TrimSpace(t.FacilityPool)
	t.ClusterRef = strings.TrimSpace(t.ClusterRef)
	t.ClusterPool = strings.TrimSpace(t.ClusterPool)
	if t.FacilityRef == "" {
		t.FacilityRef = t.ClusterRef
	}
	if t.FacilityPool == "" {
		t.FacilityPool = t.ClusterPool
	}
	// 公共设施与同构池二选一：钉死设施时清空 pool
	if t.FacilityRef != "" {
		t.FacilityPool = ""
		t.ClusterPool = ""
	}
	// 双写，保证新旧客户端都能读到
	t.ClusterRef = t.FacilityRef
	t.ClusterPool = t.FacilityPool
	t.Region = strings.TrimSpace(t.Region)
	t.K8sNamespace = strings.TrimSpace(t.K8sNamespace)
	t.HostGroupId = strings.TrimSpace(t.HostGroupId)
	t.AccountRef = strings.TrimSpace(t.AccountRef)
	t.StackName = strings.TrimSpace(t.StackName)
	t.CpuArch = strings.TrimSpace(t.CpuArch)
	if t.CpuArch == "" && t.Extras != nil {
		if v := strings.TrimSpace(t.Extras["cpu_arch"]); v != "" {
			t.CpuArch = v
		} else if v := strings.TrimSpace(t.Extras["platform"]); v != "" {
			t.CpuArch = v
		}
	}
	if t.Extras == nil {
		t.Extras = map[string]string{}
	}
}

// EffectiveFacilityRef 解析投放设施 Id（优先 facility_ref）。
func (t DeployTarget) EffectiveFacilityRef() string {
	if r := strings.TrimSpace(t.FacilityRef); r != "" {
		return r
	}
	return strings.TrimSpace(t.ClusterRef)
}

// EffectiveFacilityPool 解析同构池（优先 facility_pool）。
func (t DeployTarget) EffectiveFacilityPool() string {
	if p := strings.TrimSpace(t.FacilityPool); p != "" {
		return p
	}
	return strings.TrimSpace(t.ClusterPool)
}

// WorkloadSpec 工作负载期望态（按 Platform+Kind 解释）
type WorkloadSpec struct {
	ArtifactId  string         `json:"artifact_id,omitempty" description:"制品 Id"`
	ArtifactRef string         `json:"artifact_ref,omitempty" description:"artifact ref"`
	ArtifactTag string         `json:"artifact_tag,omitempty" description:"artifact tag"`
	Replicas    *int           `json:"replicas,omitempty" description:"replicas"`
	KindSpec    map[string]any `json:"kind_spec,omitempty" description:"kind spec"`
}

// EXPOSURE_TYPE 访问暴露类型
type EXPOSURE_TYPE string

func (t EXPOSURE_TYPE) String() string { return string(t) }

const (
	EXPOSURE_NONE          EXPOSURE_TYPE = "none"
	EXPOSURE_CLUSTER_IP    EXPOSURE_TYPE = "cluster_ip"
	EXPOSURE_NODE_PORT     EXPOSURE_TYPE = "node_port"
	EXPOSURE_LOAD_BALANCER EXPOSURE_TYPE = "load_balancer"
	EXPOSURE_INGRESS       EXPOSURE_TYPE = "ingress"
	EXPOSURE_HOST_PORT     EXPOSURE_TYPE = "host_port"
	EXPOSURE_EXTERNAL_NAME EXPOSURE_TYPE = "external_name"
)

// ExposureSpec 服务如何被访问（期望声明）
type ExposureSpec struct {
	Enabled     bool              `json:"enabled" description:"是否启用"`
	Type        EXPOSURE_TYPE     `json:"type,omitempty" description:"类型"`
	Ports       []ExposurePort    `json:"ports,omitempty" description:"ports"`
	Hosts       []string          `json:"hosts,omitempty" description:"Host 列表"`
	PathPrefix  string            `json:"path_prefix,omitempty" description:"path prefix"`
	ExternalURL string            `json:"external_url,omitempty" description:"external url"`
	Annotations map[string]string `json:"annotations,omitempty" description:"annotations"`
	Extras      map[string]string `json:"extras,omitempty" description:"extras"`
}

type ExposurePort struct {
	Name       string `json:"name,omitempty" description:"名称"`
	Port       int    `json:"port" description:"port"`
	TargetPort int    `json:"target_port,omitempty" description:"target port"`
	Protocol   string `json:"protocol,omitempty" description:"protocol"` // TCP / UDP
	NodePort   int    `json:"node_port,omitempty" description:"node port"`
}

func (e *ExposureSpec) Normalize() {
	if e == nil {
		return
	}
	if e.Type == "" {
		e.Type = EXPOSURE_NONE
	}
	if e.Ports == nil {
		e.Ports = []ExposurePort{}
	}
	if e.Hosts == nil {
		e.Hosts = []string{}
	}
	if e.Annotations == nil {
		e.Annotations = map[string]string{}
	}
	if e.Extras == nil {
		e.Extras = map[string]string{}
	}
	e.PathPrefix = strings.TrimSpace(e.PathPrefix)
	e.ExternalURL = strings.TrimSpace(e.ExternalURL)
	for i := range e.Ports {
		if e.Ports[i].Protocol == "" {
			e.Ports[i].Protocol = "TCP"
		}
		if e.Ports[i].TargetPort == 0 {
			e.Ports[i].TargetPort = e.Ports[i].Port
		}
	}
}

// PipelineInjectParams 供部署流水线落实 Ingress/Service 时消费。
// 约定键：
//   - exposure_enabled / exposure_type
//   - exposure_hosts / exposure_path_prefix / exposure_external_url
//   - exposure_ports_json
//   - exposure_port / exposure_target_port（首端口快捷字段）
func (e *ExposureSpec) PipelineInjectParams() map[string]any {
	out := map[string]any{
		"exposure_enabled": "false",
		"exposure_type":    string(EXPOSURE_NONE),
	}
	if e == nil {
		return out
	}
	if e.Enabled {
		out["exposure_enabled"] = "true"
	}
	if e.Type != "" {
		out["exposure_type"] = string(e.Type)
	}
	if len(e.Hosts) > 0 {
		out["exposure_hosts"] = strings.Join(e.Hosts, ",")
	}
	if e.PathPrefix != "" {
		out["exposure_path_prefix"] = e.PathPrefix
	}
	if e.ExternalURL != "" {
		out["exposure_external_url"] = e.ExternalURL
	}
	if len(e.Ports) > 0 {
		out["exposure_port"] = fmt.Sprintf("%d", e.Ports[0].Port)
		tp := e.Ports[0].TargetPort
		if tp == 0 {
			tp = e.Ports[0].Port
		}
		out["exposure_target_port"] = fmt.Sprintf("%d", tp)
		out["exposure_protocol"] = e.Ports[0].Protocol
		if e.Ports[0].NodePort > 0 {
			out["exposure_node_port"] = fmt.Sprintf("%d", e.Ports[0].NodePort)
		}
		// 紧凑 JSON，避免引入 encoding/json 循环依赖时可手拼；这里用标准库
		b, err := json.Marshal(e.Ports)
		if err == nil {
			out["exposure_ports_json"] = string(b)
		}
	}
	return out
}

// DefaultInstanceModel 按平台与形态给出默认拓扑
func DefaultInstanceModel(platform PLATFORM, kind UNIT_KIND) INSTANCE_MODEL {
	switch platform {
	case PLATFORM_K8S:
		switch kind {
		case KIND_JOB, KIND_CRONJOB:
			return INSTANCE_MODEL_SINGLETON
		default:
			return INSTANCE_MODEL_REPLICAS
		}
	case PLATFORM_VM:
		switch kind {
		case KIND_SINGLE_HOST:
			return INSTANCE_MODEL_SINGLETON
		default:
			return INSTANCE_MODEL_MEMBERS
		}
	case PLATFORM_AWS:
		switch kind {
		case KIND_CFN_STACK, KIND_LAMBDA:
			return INSTANCE_MODEL_SINGLETON
		case KIND_ASG, KIND_ECS_SERVICE:
			return INSTANCE_MODEL_MEMBERS
		default:
			return INSTANCE_MODEL_SINGLETON
		}
	default:
		return INSTANCE_MODEL_SINGLETON
	}
}

// TrafficBindingGatewayRef 取流量绑定里的 gateway_ref（解析 APISIX 路由用）。
//
// 单独给一个访问器：调用方（诊断/自检）只需要这一个值，
// 不应到处写 `if u.TrafficBinding != nil` 这种判空（真实事故里就是漏了它）。
func (u *DeployUnit) TrafficBindingGatewayRef() string {
	if u == nil || u.TrafficBinding == nil {
		return ""
	}
	return u.TrafficBinding.GatewayRef
}
