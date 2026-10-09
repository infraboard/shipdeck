package deployunit

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "deploy_unit"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateDeployUnit(context.Context, *CreateDeployUnitRequest) (*DeployUnit, error)
	// EnsurePreReleaseUnit 按正式槽克隆独立预发槽；已有则原样返回。
	EnsurePreReleaseUnit(context.Context, *EnsurePreReleaseUnitRequest) (*EnsurePreReleaseUnitResult, error)
	// EnsureGrayUnit 按正式槽克隆持久灰度槽；已有则原样返回。不建会话级临时槽。
	EnsureGrayUnit(context.Context, *EnsurePreReleaseUnitRequest) (*EnsurePreReleaseUnitResult, error)
	UpdateDeployUnit(context.Context, *UpdateDeployUnitRequest) (*DeployUnit, error)
	// MigrateServiceGateway 把「服务 × 环境」下的部署单元**成组**迁到目标网关设施。
	//
	// 为什么不能逐个改：`UpdateDeployUnit` 用同泳道兄弟校验 gateway_facility_ref 一致
	// ⇒ 多槽泳道（slot_a+slot_b）逐个迁必然死锁（改谁都被另一个拒绝）。
	// 因此本方法是**唯一**的"网关搬家"入口：一个事务写完整组，判据按**目标设施**的网关位置。
	MigrateServiceGateway(context.Context, *MigrateServiceGatewayRequest) (*GatewayMigrationPlan, error)
	QueryDeployUnit(context.Context, *QueryDeployUnitRequest) (*types.Set[*DeployUnit], error)
	DescribeDeployUnit(context.Context, *DescribeDeployUnitRequest) (*DeployUnit, error)
	DeleteDeployUnit(context.Context, *DeleteDeployUnitRequest) (*DeployUnit, error)
	// PatchRuntime 由部署/同步回写运行态与副本汇总（不经用户编辑表单）
	PatchRuntime(context.Context, *PatchDeployUnitRuntimeRequest) (*DeployUnit, error)
	// MarkReleased 目标侧 Deployment/实例已删除或释放：运行态→已释放；保留单元与部署记录
	MarkReleased(context.Context, *MarkReleasedRequest) (*DeployUnit, error)
	// ObserveWorkload 观测目标侧工作负载（K8s Deployment 等）用于排障展示
	ObserveWorkload(context.Context, *ObserveWorkloadRequest) (*WorkloadObserveResponse, error)
	// GatewayCheck 经本单元已发布的网关路由做一次连通测试，不直连节点。
	GatewayCheck(context.Context, *GatewayCheckRequest) (*GatewayCheckResult, error)
	// SlotProbe 预发槽探活：控制面经集群打工作负载探测路径，不经正式网关。
	SlotProbe(context.Context, *SlotProbeRequest) (*GatewayCheckResult, error)
	// SyncPreReleaseBackend 预发槽部署后同步 Service 与 backend_ref。
	SyncPreReleaseBackend(context.Context, *DescribeDeployUnitRequest) (*DeployUnit, error)
	DescribeWorkloadConfig(context.Context, *DescribeWorkloadConfigRequest) (*WorkloadConfigResponse, error)
	ValidateWorkloadConfig(context.Context, *ValidateWorkloadConfigRequest) (*ValidateWorkloadConfigResponse, error)
	SaveWorkloadConfig(context.Context, *SaveWorkloadConfigRequest) (*WorkloadConfigResponse, error)
	// SetDesiredReplicas 维护扩缩：写回期望副本（含工作负载 spec），不开发版单
	SetDesiredReplicas(context.Context, *SetDesiredReplicasRequest) (*DeployUnit, error)
}

func NewCreateDeployUnitRequest() *CreateDeployUnitRequest {
	return &CreateDeployUnitRequest{CreateDeployUnitSpec: *NewCreateDeployUnitSpec()}
}

type CreateDeployUnitRequest struct {
	CreateDeployUnitSpec
}

func (r *CreateDeployUnitRequest) Validate() error { return r.CreateDeployUnitSpec.Validate() }
func (r *CreateDeployUnitRequest) Normalize()      { r.CreateDeployUnitSpec.Normalize() }

func NewUpdateDeployUnitRequest(id string) *UpdateDeployUnitRequest {
	return &UpdateDeployUnitRequest{
		DeployUnitId:         id,
		UpdateDeployUnitSpec: UpdateDeployUnitSpec{},
	}
}

type UpdateDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace    string `json:"-" form:"-"`
	UpdateDeployUnitSpec
	// 可选更新期望态 / 状态（不进 UpdateDeployUnitSpec 列嵌入，避免与创建 Spec 冲突）
	WorkloadSpec *WorkloadSpec `json:"workload_spec,omitempty" description:"可选更新期望态 / 状态（不进 UpdateDeployUnitSpec 列嵌入，避免与创建 Spec 冲突）"`
	// Target 投放目标（含 k8s 命名空间）：落点变更必须能更新，
	// 否则"单元落点与清单不一致"这类修正对已存在的单元永远不生效（真实踩到）。
	Target          *DeployTarget    `json:"target,omitempty" description:"投放目标"`
	Exposure        *ExposureSpec    `json:"exposure,omitempty" description:"exposure"`
	TrafficBinding  *TrafficBinding  `json:"traffic_binding,omitempty" description:"流量绑定"`
	RegistryBinding *RegistryBinding `json:"registry_binding,omitempty" description:"注册中心绑定"`
	Status          UNIT_STATUS      `json:"status,omitempty" description:"状态"`
	// SpecProfile / DeploySpecId 资源画像与选用规格（部署单元固定属性）
	SpecProfile         string `json:"spec_profile,omitempty" description:"SpecProfile / DeploySpecId 资源画像与选用规格（部署单元固定属性）"`
	DeploySpecId        string `json:"deploy_spec_id,omitempty" description:"deploy spec id（Id）"`
	IntendedSessionType string `json:"intended_session_type,omitempty" description:"multi_slot：slot_rollout（默认）| canary；阶段灰度档案用 release_shape=gray"`
}

func (r *UpdateDeployUnitRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func (r *UpdateDeployUnitRequest) Normalize() {
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.UpdateDeployUnitSpec.Normalize()
}

// MigrateServiceGatewayRequest 把「服务 × 环境」下的部署单元**成组**迁到目标网关设施。
//
// 这是"网关搬进环境以后，存量单元跟着搬家"的唯一入口（`docs/APISIX_K8S_MIGRATION.md`）：
// 记录层一次改完整组（暴露方式 + backend_ref + 网关设施），
// 并明确回**仍需重新部署**的单元 —— 暴露方式换成 ClusterIP 后，只有重新部署，
// 单元重建 Service 才会真的丢掉 NodePort（改记录 ≠ 改集群）。
type MigrateServiceGatewayRequest struct {
	// Namespace / UpdateBy 由接入层按当前令牌与显式 query 注入（与 UpdateDeployUnit 同一约定 ✓）。
	Namespace          string `json:"-" form:"-" description:"命名空间"`
	UpdateBy           string `json:"-" form:"-" description:"操作人"`
	ServiceId          string `json:"service_id" description:"服务 Id"`
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	GatewayFacilityRef string `json:"gateway_facility_ref" description:"目标网关设施 Id"`
}

func (r *MigrateServiceGatewayRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.GatewayFacilityRef = strings.TrimSpace(r.GatewayFacilityRef)
}

func (r *MigrateServiceGatewayRequest) Validate() error {
	if r.Namespace == "" || r.ServiceId == "" || r.EnvironmentId == "" {
		return exception.NewBadRequest("namespace、service_id、environment_id 都要有")
	}
	if r.GatewayFacilityRef == "" {
		return exception.NewBadRequest("gateway_facility_ref is required")
	}
	return nil
}

func NewPatchDeployUnitRuntimeRequest(id string) *PatchDeployUnitRuntimeRequest {
	return &PatchDeployUnitRuntimeRequest{DeployUnitId: id}
}

// PatchDeployUnitRuntimeRequest 回写运行态（部署流水线 / 实例同步）。
type PatchDeployUnitRuntimeRequest struct {
	DeployUnitId      string     `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace         string     `json:"namespace,omitempty"`
	Phase             UNIT_PHASE `json:"phase,omitempty"`
	PhaseMessage      string     `json:"phase_message,omitempty"`
	ReadyReplicas     *int       `json:"ready_replicas,omitempty"`
	DesiredReplicas   *int       `json:"desired_replicas,omitempty"`
	ClearPhaseMessage bool       `json:"clear_phase_message,omitempty"`
	// WorkloadName 回写**平台渲染并应用出去**的工作负载/Service 名（部署路径 ✓；空 ⇒ 不动 ✗）。
	WorkloadName string `json:"workload_name,omitempty" description:"渲染出的工作负载名"`
	// ServicePorts 回写**平台渲染并应用出去**的 Service 端口（部署路径 ✓；空 ⇒ 不动 ✗）。
	//
	// 为什么必须回写（真实卡点 ✓）：`UnitServiceEndpoint` 是**保守**判据 ✓
	// （名字 + 端口都要显式记着 ✓）⇒ 记录空则 `backend_ref` 永远推不出来 ✗
	// ⇒ 网关一直发到已失效的 NodePort ✗（见 `SyncServiceRecordFromRender` ✓ / A33 ✓）。
	ServicePorts []ExposurePort `json:"service_ports,omitempty" description:"渲染出的 Service 端口"`
}

func (r *PatchDeployUnitRuntimeRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if r.Phase != "" && !ValidPhase(r.Phase) {
		return exception.NewBadRequest("invalid phase")
	}
	for i := range r.ServicePorts {
		if r.ServicePorts[i].Port <= 0 {
			return exception.NewBadRequest("service_ports[%d].port must be > 0", i)
		}
	}
	return nil
}

func (r *PatchDeployUnitRuntimeRequest) Normalize() {
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.PhaseMessage = strings.TrimSpace(r.PhaseMessage)
	r.WorkloadName = strings.TrimSpace(r.WorkloadName)
	if r.Phase != "" {
		r.Phase = NormalizePhase(string(r.Phase))
	}
	for i := range r.ServicePorts {
		r.ServicePorts[i].Name = strings.TrimSpace(r.ServicePorts[i].Name)
		r.ServicePorts[i].Protocol = strings.ToUpper(strings.TrimSpace(r.ServicePorts[i].Protocol))
		if r.ServicePorts[i].Protocol == "" {
			r.ServicePorts[i].Protocol = "TCP"
		}
		if r.ServicePorts[i].TargetPort <= 0 {
			r.ServicePorts[i].TargetPort = r.ServicePorts[i].Port
		}
	}
}

func NewQueryDeployUnitRequest() *QueryDeployUnitRequest {
	return &QueryDeployUnitRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryDeployUnitRequest struct {
	*request.PageRequest
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords  string `json:"keywords" form:"keywords" description:"关键词"`
	AppId     string `json:"app_id" form:"app_id" description:"应用 Id"`
	ServiceId string `json:"service_id" form:"service_id" description:"服务 Id"`
	// GatewayRef 按入口路由 id 匹配（traffic_binding.gateway_ref）。无泳道的正式入口靠它定位。
	GatewayRef    string         `json:"gateway_ref" form:"gateway_ref" description:"入口路由 Id"`
	EnvironmentId string         `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Platform      PLATFORM       `json:"platform" form:"platform" description:"平台"`
	Kind          UNIT_KIND      `json:"kind" form:"kind" description:"类型/形态"`
	Status        UNIT_STATUS    `json:"status" form:"status" description:"状态"`
	Phase         UNIT_PHASE     `json:"phase" form:"phase" description:"阶段/运行态"`
	LaneId        string         `json:"lane_id" form:"lane_id" description:"泳道 Id"`
	CapacityClass CAPACITY_CLASS `json:"capacity_class" form:"capacity_class" description:"容量大类"`
	ReleaseShape  RELEASE_SHAPE  `json:"release_shape" form:"release_shape" description:"发布形态"`
	SlotRole      SLOT_ROLE      `json:"slot_role" form:"slot_role" description:"槽位角色"`
	// Unhealthy 仅不健康：降级/失败/未知，或正常运行但就绪不足。不含待部署/已停止/发布中。
	Unhealthy bool `json:"unhealthy" form:"unhealthy" description:"仅不健康"`
}

func NewDescribeDeployUnitRequest(id string) *DescribeDeployUnitRequest {
	return &DescribeDeployUnitRequest{DeployUnitId: id}
}

type DescribeDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeDeployUnitRequest) Validate() error { return validator.Validate(r) }

func NewDeleteDeployUnitRequest(id string) *DeleteDeployUnitRequest {
	return &DeleteDeployUnitRequest{DeployUnitId: id}
}

type DeleteDeployUnitRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"-" form:"-"`
	Operator     string `json:"-"`
}

func (r *DeleteDeployUnitRequest) Validate() error { return validator.Validate(r) }

func NewMarkReleasedRequest(id string) *MarkReleasedRequest {
	return &MarkReleasedRequest{DeployUnitId: id}
}

// MarkReleasedRequest 标记目标侧工作负载已释放（不删单元、不删部署记录）。
type MarkReleasedRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"-" form:"-"`
	Message      string `json:"message,omitempty" description:"说明信息"`
	UpdateBy     string `json:"update_by,omitempty" description:"更新人"`
}

func (r *MarkReleasedRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func (r *MarkReleasedRequest) Normalize() {
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Message = strings.TrimSpace(r.Message)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func NewSetDesiredReplicasRequest(id string, replicas int) *SetDesiredReplicasRequest {
	return &SetDesiredReplicasRequest{DeployUnitId: id, Replicas: replicas}
}

// SetDesiredReplicasRequest 维护扩缩：写回期望副本，不开发版单。
type SetDesiredReplicasRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace,omitempty"`
	Replicas     int    `json:"replicas" description:"期望副本数"`
	UpdateBy     string `json:"update_by,omitempty"`
}

func (r *SetDesiredReplicasRequest) Validate() error {
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if r.Replicas < 0 {
		return exception.NewBadRequest("期望副本不能为负数")
	}
	if r.Replicas > 999 {
		return exception.NewBadRequest("期望副本不能超过 999")
	}
	return nil
}

func (r *SetDesiredReplicasRequest) Normalize() {
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

type EnsurePreReleaseUnitRequest struct {
	Namespace     string `json:"namespace"`
	ServiceId     string `json:"service_id"`
	EnvironmentId string `json:"environment_id"`
	CreateBy      string `json:"create_by,omitempty"`
}

func (r *EnsurePreReleaseUnitRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
}

type EnsurePreReleaseUnitResult struct {
	Unit    *DeployUnit `json:"unit"`
	Created bool        `json:"created"`
}
