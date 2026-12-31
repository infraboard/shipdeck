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
	RollbackDeployUnit(context.Context, *RollbackDeployUnitRequest) (*ServiceDeploy, error)
	// RedeployDeployUnit 把部署单元的**当前期望态**重新下发一遍（重建工作负载 + Service）。
	//
	// 与 `deploy.roll` 的分工见 `redeploy.go` 顶部：版本推进走会话，期望态重下发走这里；
	// 两者共用同一个实现 `CreateServiceDeploy`。它与会话阶段**解耦** ⇒ 会话走过
	// `gray`/`pre` 后仍能修该槽的 Service 形态漂移（A56）。
	RedeployDeployUnit(context.Context, *RedeployDeployUnitRequest) (*ServiceDeploy, error)
	DescribeRollbackPlan(context.Context, *DescribeRollbackPlanRequest) (*RollbackPlan, error)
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
	// 回滚钉住：创建时优先用目标记录的 digest / 配置快照，避免 live 制品漂移。
	PinArtifactDigest string         `json:"-"`
	PinConfigSnapshot map[string]any `json:"-"`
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
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
	DeployUnitId string `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	// DeployUnitIds 批量按多个部署单元查（发版详情 live 制品预热用；与 DeployUnitId 同时传时 AND）。
	DeployUnitIds    []string        `json:"deploy_unit_ids,omitempty" form:"deploy_unit_ids" description:"部署单元 Id 列表（批量）"`
	ReleaseSessionId string          `json:"release_session_id" form:"release_session_id" description:"发布会话 Id"`
	Status           DEPLOY_STATUS   `json:"status" form:"status" description:"状态"`
	Strategy         DEPLOY_STRATEGY `json:"strategy" form:"strategy" description:"策略"`
	Keywords         string          `json:"keywords" form:"keywords" description:"关键词"`
	CreateBy         string          `json:"create_by" form:"create_by" description:"创建人"`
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

type RollbackDeployUnitRequest struct {
	DeployUnitId       string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	ToServiceDeployId  string `json:"to_service_deploy_id" validate:"required" description:"回到哪条成功记录"`
	Reason             string `json:"reason" validate:"required" description:"回滚原因"`
	Namespace          string `json:"namespace" description:"所属空间 code"`
	CreateBy           string `json:"create_by" description:"创建人"`
	ReleaseSessionId   string `json:"release_session_id,omitempty" description:"挂接发布会话；办结后回滚时忽略该会话的活跃锁"`
	SkipTrafficRestore bool   `json:"-" description:"仅测试；生产路径由适配器决定"`
}

func (r *RollbackDeployUnitRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if strings.TrimSpace(r.ToServiceDeployId) == "" {
		return exception.NewBadRequest("to_service_deploy_id is required")
	}
	if strings.TrimSpace(r.Reason) == "" {
		return exception.NewBadRequest("reason is required")
	}
	return nil
}

func (r *RollbackDeployUnitRequest) Normalize() {
	if r == nil {
		return
	}
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.ToServiceDeployId = strings.TrimSpace(r.ToServiceDeployId)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
}

type DescribeRollbackPlanRequest struct {
	DeployUnitId      string `json:"deploy_unit_id" form:"-" description:"部署单元 Id"`
	ToServiceDeployId string `json:"to_service_deploy_id" form:"to_service_deploy_id" description:"目标成功记录"`
	Focus             string `json:"focus" form:"focus" description:"previous=预选上一有 Diff 的成功版"`
	Namespace         string `json:"namespace" form:"-"`
	// AllowSessionId 办结后会话回滚：忽略该会话自身的活跃锁（rolling_back）
	AllowSessionId string `json:"-" form:"-"`
}

func (r *DescribeRollbackPlanRequest) Normalize() {
	if r == nil {
		return
	}
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.ToServiceDeployId = strings.TrimSpace(r.ToServiceDeployId)
	r.Focus = strings.TrimSpace(r.Focus)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.AllowSessionId = strings.TrimSpace(r.AllowSessionId)
}

type RollbackPlan struct {
	Current          *RollbackSideView    `json:"current" description:"当前线上"`
	Target           *RollbackSideView    `json:"target,omitempty" description:"目标快照"`
	Candidates       []*RollbackCandidate `json:"candidates" description:"可选成功记录"`
	Diff             *RollbackDiff        `json:"diff" description:"制品/配置差异"`
	Plan             []string             `json:"plan" description:"计划三句"`
	Blockers         []RollbackBlocker    `json:"blockers" description:"阻断"`
	CanExecute       bool                 `json:"can_execute"`
	Drift            bool                 `json:"drift" description:"观测与最近成功记录不一致"`
	SupportsRollback bool                 `json:"supports_rollback"`
	HasActiveSession bool                 `json:"has_active_session"`
	ReleaseId        string               `json:"application_release_id,omitempty"`
	// SuggestedSessionId 存在可办结后回滚的会话时提示主入口（不禁用本页选版）
	SuggestedSessionId   string `json:"suggested_session_id,omitempty"`
	SuggestedSessionHint string `json:"suggested_session_hint,omitempty"`
}

type RollbackSideView struct {
	ServiceDeployId string `json:"service_deploy_id,omitempty"`
	UnitName        string `json:"unit_name,omitempty"`
	EnvironmentName string `json:"environment_name,omitempty"`
	Platform        string `json:"platform,omitempty"`
	Kind            string `json:"kind,omitempty"`
	SlotRole        string `json:"slot_role,omitempty"`
	Serving         bool   `json:"is_serving"`
	PeerName        string `json:"peer_name,omitempty"`
	ArtifactRef     string `json:"artifact_ref,omitempty"`
	ArtifactTag     string `json:"artifact_tag,omitempty"`
	ArtifactDigest  string `json:"artifact_digest,omitempty"`
	ConfigReleaseNo string `json:"config_release_no,omitempty"`
	CreateBy        string `json:"create_by,omitempty"`
	CreateAt        string `json:"create_at,omitempty"`
	FromRollback    bool   `json:"from_rollback"`
	ObserveDigest   string `json:"observe_digest,omitempty"`
	ReadyCount      int    `json:"ready_count,omitempty"`
	DesiredCount    int    `json:"desired_count,omitempty"`
	Strategy        string `json:"strategy,omitempty"`
	ReleaseId       string `json:"application_release_id,omitempty"`
	SessionId       string `json:"release_session_id,omitempty"`
}

type RollbackCandidate struct {
	ServiceDeployId   string `json:"service_deploy_id"`
	Status            string `json:"status"`
	ArtifactRef       string `json:"artifact_ref,omitempty"`
	ArtifactTag       string `json:"artifact_tag,omitempty"`
	ArtifactDigest    string `json:"artifact_digest,omitempty"`
	ConfigReleaseNo   string `json:"config_release_no,omitempty"`
	CreateBy          string `json:"create_by,omitempty"`
	CreateAt          string `json:"create_at,omitempty"`
	Selectable        bool   `json:"selectable"`
	Reason            string `json:"reason,omitempty"`
	IsCurrent         bool   `json:"is_current"`
	FromRollback      bool   `json:"from_rollback"`
	IsReleaseBaseline bool   `json:"is_release_baseline,omitempty"`
}

type RollbackDiff struct {
	Artifact bool `json:"artifact"`
	Digest   bool `json:"digest"`
	Config   bool `json:"config"`
}

func (d *RollbackDiff) HasDiff() bool {
	return d != nil && (d.Artifact || d.Digest || d.Config)
}

type RollbackBlocker struct {
	Code   string `json:"code"`
	Reason string `json:"reason"`
}
