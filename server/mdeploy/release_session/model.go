package releasesession

import (
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewReleaseSession(spec CreateReleaseSessionSpec) *ReleaseSession {
	now := time.Now()
	return &ReleaseSession{
		Id:                       uuid.NewString(),
		CreateAt:                 now,
		CreateReleaseSessionSpec: spec,
		Status:                   SESSION_STATUS_AWAITING_USER,
		Progress:                 SessionProgress{DeployIds: []string{}, TrafficOpIds: []string{}},
	}
}

type ReleaseSession struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateReleaseSessionSpec
	Status SESSION_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	// AvailableActions 当前可执行动作（读时计算，不落库）
	AvailableActions []SESSION_ACTION `json:"available_actions,omitempty" gorm:"-" description:"AvailableActions 当前可执行动作（读时计算，不落库）"`
	Progress         SessionProgress  `json:"progress" gorm:"column:progress;serializer:json;type:json" description:"进度"`
	Message          string           `json:"message,omitempty" gorm:"column:message;type:varchar(512)" description:"说明信息"`

	// TrafficOps / Deploys：Describe 水合字段，不落库；办结后过程可见性以账本为准
	TrafficOps []*mtraffic.TrafficOp          `json:"traffic_ops,omitempty" gorm:"-" description:"本会话流量操作账本"`
	Deploys    []*servicedeploy.ServiceDeploy `json:"deploys,omitempty" gorm:"-" description:"本会话子部署记录"`

	// RollbackAvailable / RollbackBlockReason：读时计算，办结后回滚入口门禁
	RollbackAvailable   bool   `json:"rollback_available,omitempty" gorm:"-" description:"是否可办结后回滚"`
	RollbackBlockReason string `json:"rollback_block_reason,omitempty" gorm:"-" description:"回滚不可用原因"`
}

func (r *ReleaseSession) TableName() string { return "mdeploy_release_sessions" }
func (r *ReleaseSession) String() string    { return pretty.ToJSON(r) }

type CreateReleaseSessionSpec struct {
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	CreateBy      string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	ServiceId     string `json:"service_id" gorm:"column:service_id;type:varchar(64);index" validate:"required" description:"服务 Id"`
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" validate:"required" description:"环境 Id"`

	SessionType SESSION_TYPE `json:"session_type" gorm:"column:session_type;type:varchar(32);index" validate:"required" description:"会话类型"`
	LaneId      string       `json:"lane_id,omitempty" gorm:"column:lane_id;type:varchar(128);index" description:"泳道 Id"`
	// DeployUnitId direct/简易模式：会话只协调单个部署单元（快速部署入口）；与泳道作用域互斥
	DeployUnitId string `json:"deploy_unit_id,omitempty" gorm:"column:deploy_unit_id;type:varchar(64);index" description:"DeployUnitId direct/简易模式：会话只协调单个部署单元（快速部署入口）；与泳道作用域互斥"`

	BlueprintRunId       string  `json:"blueprint_run_id,omitempty" gorm:"column:blueprint_run_id;type:varchar(64);index" description:"蓝图运行 Id"`
	ApplicationReleaseId string  `json:"application_release_id,omitempty" gorm:"column:application_release_id;type:varchar(64);index" description:"应用发版单 Id"`
	ReleasePhase         string  `json:"release_phase,omitempty" gorm:"column:release_phase;type:varchar(16)" description:"会话当前阶段 pre|gray|formal。空表示旧会话"`
	PipelineTaskId       string  `json:"pipeline_task_id,omitempty" gorm:"column:pipeline_task_id;type:varchar(100);index" description:"流水线任务 Id"`
	TaskId               string  `json:"task_id,omitempty" gorm:"column:task_id;type:varchar(100);index" description:"任务 Id"`
	PipelineWaitToken    string  `json:"pipeline_wait_token,omitempty" gorm:"column:pipeline_wait_token;type:varchar(128)" description:"流水线等待令牌"`
	ArtifactId           string  `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64)" description:"制品 Id"`
	ArtifactRef          string  `json:"artifact_ref,omitempty" gorm:"column:artifact_ref;type:varchar(512)" description:"制品引用"`
	ArtifactTag          string  `json:"artifact_tag,omitempty" gorm:"column:artifact_tag;type:varchar(128)" description:"制品标签"`
	ConfigReleaseNo      *uint64 `json:"config_release_no,omitempty" gorm:"column:config_release_no" description:"配置发布号"`
	Remark               string  `json:"remark,omitempty" gorm:"column:remark;type:varchar(512)" description:"备注"`
}

func (r *CreateReleaseSessionSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.SessionType == "" {
		return exception.NewBadRequest("session_type is required")
	}
	if requiresSessionLane(r.SessionType) && strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required for session_type %s", r.SessionType)
	}
	if strings.TrimSpace(r.DeployUnitId) != "" {
		if r.SessionType != SESSION_DIRECT && r.SessionType != SESSION_SEQUENTIAL {
			return exception.NewBadRequest("deploy_unit_id only for direct/sequential session")
		}
		if strings.TrimSpace(r.LaneId) != "" {
			return exception.NewBadRequest("deploy_unit_id and lane_id are mutually exclusive (use lane scope OR single-unit direct mode)")
		}
	}
	return nil
}

func (r *CreateReleaseSessionSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.BlueprintRunId = strings.TrimSpace(r.BlueprintRunId)
	r.ApplicationReleaseId = strings.TrimSpace(r.ApplicationReleaseId)
	r.ReleasePhase = strings.ToLower(strings.TrimSpace(r.ReleasePhase))
	r.PipelineTaskId = strings.TrimSpace(r.PipelineTaskId)
	r.TaskId = strings.TrimSpace(r.TaskId)
	r.PipelineWaitToken = strings.TrimSpace(r.PipelineWaitToken)
	r.ApplyPipelineLinkFields()
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.ArtifactRef = strings.TrimSpace(r.ArtifactRef)
	r.ArtifactTag = strings.TrimSpace(r.ArtifactTag)
	r.Remark = strings.TrimSpace(r.Remark)
}

func requiresSessionLane(t SESSION_TYPE) bool {
	switch t {
	case SESSION_DIRECT:
		return false
	default:
		return true
	}
}

type SessionProgress struct {
	PhaseHint        string   `json:"phase_hint,omitempty" description:"phase hint"`
	Verified         bool     `json:"verified,omitempty" description:"verified"`
	CanaryWeight     int      `json:"canary_weight,omitempty" description:"canary weight"`
	ReleaseTag       string   `json:"release_tag,omitempty" description:"release tag"`
	ReleaseProgramId string   `json:"release_program_id,omitempty" description:"release program id"`
	DyeGroupId       string   `json:"dye_group_id,omitempty" description:"dye group id"` // legacy stored JSON only; cleared on API response
	GatewayTagSynced bool     `json:"gateway_tag_synced,omitempty" description:"gateway tag synced"`
	LastAction       string   `json:"last_action,omitempty" description:"last action"`
	DeployIds        []string `json:"deploy_ids,omitempty" description:"deploy ids"`
	TrafficOpIds     []string `json:"traffic_op_ids,omitempty" description:"traffic op ids"`
	ActiveSlotRole   string   `json:"active_slot_role,omitempty" description:"active slot role"`
	// BaselinePrimarySlotRole 蓝绿分批开场时的主版本侧（旧侧）slot_role；容量 +N/-N 以此为准，不随权重翻转改写。
	BaselinePrimarySlotRole string `json:"baseline_primary_slot_role,omitempty" description:"蓝绿开场主版本侧"`
	// BaselinePrimaryReplicas 开场时主侧期望副本 B：缩主侧时双侧合计下界，对侧 +N 上界。
	BaselinePrimaryReplicas int `json:"baseline_primary_replicas,omitempty" description:"蓝绿开场主侧期望副本（容量信封 B）"`
	// BaselineServiceDeployId 本场开场/阶段基线部署记录（办结后回滚换版目标）。
	BaselineServiceDeployId string `json:"baseline_service_deploy_id,omitempty" description:"开场基线 ServiceDeploy Id"`
	// EphemeralGrayUnitId 灰度阶段自动创建的临时验证槽。办结或取消会话时释放。
	EphemeralGrayUnitId string `json:"ephemeral_gray_unit_id,omitempty" description:"临时灰度验证槽"`
	WhitelistApplied    bool   `json:"whitelist_applied,omitempty" description:"规则已生效且临时槽入口可达"`
	// GrayVerified 白名单已生效之后的确认验证。更早的 ack 不算完成本阶段。
	GrayVerified bool `json:"gray_verified,omitempty" description:"灰度白名单确认验证"`
	// AdmitStatus 灰度阶段这条会话的白名单规则状态。空表示还没写入。
	AdmitStatus string `json:"admit_status,omitempty" description:"白名单规则状态"`
	// RequiredPhases 开单抄下的会话阶段。空表示旧会话没抄列表。
	// 当前仍是预发或灰度时，完成这一步进入正式，不关闭会话。只有正式办结才结束会话。
	RequiredPhases []string `json:"required_phases,omitempty" description:"会话必开阶段"`
	// FinishedPhases 已经达到结束线、正在等全体放行或已经离开的阶段。
	FinishedPhases []string `json:"finished_phases,omitempty" description:"已结束的会话阶段"`
	// FormalSessionType 进入正式阶段时用的方式。预发和灰度阶段不改这个值。
	FormalSessionType string `json:"formal_session_type,omitempty" description:"正式方式"`
	// UnitSnapshots 会话涉及单元快照（办结前落库，抗 live 删除）
	UnitSnapshots []UnitSnapshot `json:"unit_snapshots,omitempty" description:"部署单元快照（办结后可见）"`
	// ProcessEvents 部署和流量账本之外的步骤。确认验证、白名单写入和生效都记在这里。
	ProcessEvents []ProcessEvent `json:"process_events,omitempty" description:"发布过程中的步骤记录"`
}

// ProcessEvent 发布过程里的一步。同一 Key 只记一次。
type ProcessEvent struct {
	Key    string    `json:"key" description:"去重键"`
	Title  string    `json:"title" description:"过程标题"`
	Detail string    `json:"detail,omitempty" description:"补充说明"`
	At     time.Time `json:"at" description:"发生时间"`
}

// AddProcessEvent 追加一步。Key 已存在时不重复写。
func (p *SessionProgress) AddProcessEvent(key, title, detail string, at time.Time) bool {
	if p == nil {
		return false
	}
	key = strings.TrimSpace(key)
	title = strings.TrimSpace(title)
	if key == "" || title == "" {
		return false
	}
	for _, ev := range p.ProcessEvents {
		if ev.Key == key {
			return false
		}
	}
	if at.IsZero() {
		at = time.Now()
	}
	p.ProcessEvents = append(p.ProcessEvents, ProcessEvent{
		Key:    key,
		Title:  title,
		Detail: strings.TrimSpace(detail),
		At:     at,
	})
	return true
}

// ProgramID 所属全链路。旧数据可能只写在 dye_group_id。
func (s *ReleaseSession) ProgramID() string {
	if s == nil {
		return ""
	}
	id := strings.TrimSpace(s.Progress.ReleaseProgramId)
	if id == "" {
		id = strings.TrimSpace(s.Progress.DyeGroupId)
	}
	return id
}

// UnitSnapshot 发布会话内部署单元终态/过程快照
type UnitSnapshot struct {
	DeployUnitId string    `json:"deploy_unit_id" description:"部署单元 Id"`
	Name         string    `json:"name,omitempty" description:"名称"`
	SlotRole     string    `json:"slot_role,omitempty" description:"槽位角色"`
	ReleaseShape string    `json:"release_shape,omitempty" description:"发布形态"`
	Phase        string    `json:"phase,omitempty" description:"运行态"`
	Status       string    `json:"status,omitempty" description:"管理态"`
	IsActive     bool      `json:"is_active" description:"是否接流"`
	LaneId       string    `json:"lane_id,omitempty" description:"泳道 Id"`
	BackendRef   string    `json:"backend_ref,omitempty" description:"后端引用"`
	Ephemeral    bool      `json:"ephemeral,omitempty" description:"是否临时灰度槽"`
	CapturedAt   time.Time `json:"captured_at,omitempty" description:"快照时间"`
}

// SessionActionSpec 发布会话动作参数
type SessionActionSpec struct {
	DeployUnitId     string                        `json:"deploy_unit_id,omitempty"`
	ServiceDeployId  string                        `json:"service_deploy_id,omitempty"`
	ArtifactId       string                        `json:"artifact_id,omitempty" description:"制品 Id"`
	ArtifactRef      string                        `json:"artifact_ref,omitempty" description:"制品引用"`
	ArtifactTag      string                        `json:"artifact_tag,omitempty" description:"制品标签"`
	ConfigReleaseNo  *uint64                       `json:"config_release_no,omitempty" description:"配置发布号"`
	Strategy         servicedeploy.DEPLOY_STRATEGY `json:"strategy,omitempty"`
	StrategySpec     servicedeploy.StrategySpec    `json:"strategy_spec,omitempty"`
	DeploySource     string                        `json:"deploy_source,omitempty"`
	BreakglassReason string                        `json:"breakglass_reason,omitempty"`
	TargetReplicas   *int                          `json:"target_replicas,omitempty"`
	ToSlotRole       deployunit.SLOT_ROLE          `json:"to_slot_role,omitempty"`
	WeightPercent    *int                          `json:"weight_percent,omitempty"`
	Whitelist        *deployunit.TrafficPolicy     `json:"whitelist,omitempty"`
	Remark           string                        `json:"remark,omitempty" description:"备注"`
	Dye              *dye.Policy                   `json:"dye,omitempty" description:"入口准入"`
}

func (r *SessionActionSpec) Normalize() {
	if r == nil {
		return
	}
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.ServiceDeployId = strings.TrimSpace(r.ServiceDeployId)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.ArtifactRef = strings.TrimSpace(r.ArtifactRef)
	r.ArtifactTag = strings.TrimSpace(r.ArtifactTag)
	r.Remark = strings.TrimSpace(r.Remark)
	r.DeploySource = strings.TrimSpace(r.DeploySource)
	r.BreakglassReason = strings.TrimSpace(r.BreakglassReason)
	if r.Strategy == "" {
		r.Strategy = servicedeploy.STRATEGY_ROLLING
	}
}

// SessionActionResult 动作执行结果
type SessionActionResult struct {
	Session       *ReleaseSession              `json:"session" description:"session"`
	ServiceDeploy *servicedeploy.ServiceDeploy `json:"service_deploy,omitempty" description:"service deploy"`
	TrafficOp     *mtraffic.TrafficOp          `json:"traffic_op,omitempty" description:"traffic op"`
}
