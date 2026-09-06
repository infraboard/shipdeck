package servicedeploy

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewServiceDeploy(spec CreateServiceDeploySpec) *ServiceDeploy {
	now := time.Now()
	return &ServiceDeploy{
		Id:                      uuid.NewString(),
		CreateAt:                now,
		CreateServiceDeploySpec: spec,
		ServiceDeployStatus: ServiceDeployStatus{
			Status:         DEPLOY_STATUS_PENDING,
			SpecSnapshot:   map[string]any{},
			ConfigSnapshot: map[string]any{},
			Progress: DeployProgress{
				CompletedKeys: []string{},
				FailedKeys:    []string{},
				PendingKeys:   []string{},
			},
		},
	}
}

func NewCreateServiceDeploySpec() *CreateServiceDeploySpec {
	return &CreateServiceDeploySpec{
		Strategy:     STRATEGY_ROLLING,
		StrategySpec: StrategySpec{},
	}
}

// ServiceDeploy 一次部署动作产生的审计/回滚主记录
type ServiceDeploy struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"部署记录 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateServiceDeploySpec
	ServiceDeployStatus
}

func (s *ServiceDeploy) TableName() string { return "mdeploy_service_deploys" }
func (s *ServiceDeploy) String() string    { return pretty.ToJSON(s) }

type CreateServiceDeploySpec struct {
	Namespace    string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	DeployUnitId string `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);index" validate:"required" description:"部署单元 Id"`
	CreateBy     string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`

	ArtifactRef string `json:"artifact_ref" gorm:"column:artifact_ref;type:varchar(512)" description:"制品引用（仓库/镜像路径）"`
	ArtifactTag string `json:"artifact_tag" gorm:"column:artifact_tag;type:varchar(128)" description:"制品 Tag"`
	ArtifactId  string `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id（优先，可展开 ref/tag）"`

	ConfigRevision  *uint64 `json:"config_revision,omitempty" gorm:"column:config_revision" description:"配置块修订号（兼容）"`
	ConfigReleaseNo *uint64 `json:"config_release_no,omitempty" gorm:"column:config_release_no" description:"钉住的配置组合发布号"`

	Strategy     DEPLOY_STRATEGY `json:"strategy" gorm:"column:strategy;type:varchar(32);index" validate:"required" description:"部署策略"`
	StrategySpec StrategySpec    `json:"strategy_spec" gorm:"column:strategy_spec;serializer:json;type:json" description:"策略参数"`

	Remark               string `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
	PipelineId           string `json:"pipeline_id" gorm:"column:pipeline_id;type:varchar(64);index" description:"关联流水线模板/定义 Id"`
	RollbackFromDeployId string `json:"rollback_from_deploy_id" gorm:"column:rollback_from_deploy_id;type:varchar(64);index" description:"回滚来源部署记录 Id"`

	DeploySource     string `json:"deploy_source" gorm:"column:deploy_source;type:varchar(32);index" description:"来源：direct|blueprint|breakglass"`
	BlueprintRunId   string `json:"blueprint_run_id" gorm:"column:blueprint_run_id;type:varchar(64);index" description:"蓝图运行 Id"`
	BreakglassReason string `json:"breakglass_reason" gorm:"column:breakglass_reason;type:varchar(512)" description:"破窗原因"`
	ReleaseSessionId string `json:"release_session_id,omitempty" gorm:"column:release_session_id;type:varchar(64);index" description:"发布会话 Id"`
}

func (r *CreateServiceDeploySpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	// 有 artifact_id 时可后补 tag；仅配置发布可省略制品
	if !r.IsConfigOnlyDeploy() && strings.TrimSpace(r.ArtifactId) == "" && strings.TrimSpace(r.ArtifactTag) == "" {
		return exception.NewBadRequest("artifact_tag or artifact_id is required")
	}
	if r.IsConfigOnlyDeploy() && r.ConfigReleaseNo == nil {
		return exception.NewBadRequest("config_release_no is required for config-only deploy")
	}
	if r.Strategy == "" {
		return exception.NewBadRequest("strategy is required")
	}
	if r.Strategy == STRATEGY_BLUE_GREEN || r.Strategy == STRATEGY_CANARY {
		return exception.NewBadRequest("strategy %s is deprecated; use ReleaseSession (session_type) with deploy.roll / session actions", r.Strategy)
	}
	return nil
}

func (r *CreateServiceDeploySpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.ArtifactRef = strings.TrimSpace(r.ArtifactRef)
	r.ArtifactTag = strings.TrimSpace(r.ArtifactTag)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.Remark = strings.TrimSpace(r.Remark)
	r.PipelineId = strings.TrimSpace(r.PipelineId)
	r.RollbackFromDeployId = strings.TrimSpace(r.RollbackFromDeployId)
	r.DeploySource = strings.TrimSpace(r.DeploySource)
	if r.DeploySource == "" {
		r.DeploySource = "direct"
	}
	r.BlueprintRunId = strings.TrimSpace(r.BlueprintRunId)
	r.BreakglassReason = strings.TrimSpace(r.BreakglassReason)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	if r.Strategy == "" {
		r.Strategy = STRATEGY_ROLLING
	}
}

// IsConfigOnlyDeploy 仅发布配置：沿用单元当前 live 制品，钉住 config_release_no。
func (r *CreateServiceDeploySpec) IsConfigOnlyDeploy() bool {
	if r == nil {
		return false
	}
	if r.ConfigReleaseNo == nil {
		return false
	}
	return strings.TrimSpace(r.ArtifactId) == "" && strings.TrimSpace(r.ArtifactTag) == ""
}

// StrategySpec 各策略参数
type StrategySpec struct {
	Rolling    *RollingStrategySpec    `json:"rolling,omitempty" description:"rolling"`
	Sequential *SequentialStrategySpec `json:"sequential,omitempty" description:"sequential"`
	BlueGreen  *BlueGreenStrategySpec  `json:"blue_green,omitempty" description:"blue green"`
	Canary     *CanaryStrategySpec     `json:"canary,omitempty" description:"canary"`
	Params     map[string]string       `json:"params,omitempty" description:"参数"`
}

type RollingStrategySpec struct {
	MaxUnavailable string `json:"max_unavailable,omitempty" description:"max unavailable"`
	MaxSurge       string `json:"max_surge,omitempty" description:"max surge"`
	TimeoutSec     int    `json:"timeout_sec,omitempty" description:"timeout sec"`
	AutoApprove    bool   `json:"auto_approve" description:"auto approve"`
}

type SequentialStrategySpec struct {
	BatchSize           int                   `json:"batch_size" description:"batch size"`
	Parallelism         int                   `json:"parallelism,omitempty" description:"parallelism"`
	OnFailure           SEQUENTIAL_ON_FAILURE `json:"on_failure" description:"on failure"`
	TargetInstanceKeys  []string              `json:"target_instance_keys,omitempty" description:"target instance keys"`
	PauseBetweenBatches bool                  `json:"pause_between_batches,omitempty" description:"pause between batches"`
}

type BlueGreenStrategySpec struct {
	ActiveColor           DEPLOY_COLOR `json:"active_color" description:"active color"`
	TargetColor           DEPLOY_COLOR `json:"target_color" description:"target color"`
	BlueGroupRef          string       `json:"blue_group_ref,omitempty" description:"blue group ref"`
	GreenGroupRef         string       `json:"green_group_ref,omitempty" description:"green group ref"`
	SwitchRequiresApprove bool         `json:"switch_requires_approve" description:"switch requires approve"`
	AutoRetireOld         bool         `json:"auto_retire_old" description:"auto retire old"`
}

type CanaryStrategySpec struct {
	Steps                  []CanaryStep `json:"steps" description:"steps"`
	RequiresApprovePerStep bool         `json:"requires_approve_per_step" description:"requires approve per step"`
}

type CanaryStep struct {
	WeightPercent int `json:"weight_percent" description:"weight percent"`
	PauseSec      int `json:"pause_sec,omitempty" description:"pause sec"`
}

// ServiceDeployStatus 状态与快照
type ServiceDeployStatus struct {
	Status     DEPLOY_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"部署状态"`
	Message    string        `json:"message" gorm:"column:message;type:text" description:"状态说明"`
	StartedAt  *time.Time    `json:"started_at" gorm:"column:started_at" description:"开始时间"`
	FinishedAt *time.Time    `json:"finished_at" gorm:"column:finished_at" description:"结束时间"`

	PipelineTaskId string         `json:"pipeline_task_id" gorm:"column:pipeline_task_id;type:varchar(64);index" description:"关联流水线运行 Id"`
	Progress       DeployProgress `json:"progress" gorm:"column:progress;serializer:json;type:json" description:"部署进度"`

	SpecSnapshot   map[string]any `json:"spec_snapshot" gorm:"column:spec_snapshot;serializer:json;type:json" description:"规格快照"`
	ConfigSnapshot map[string]any `json:"config_snapshot" gorm:"column:config_snapshot;serializer:json;type:json" description:"配置快照"`
}

type DeployProgress struct {
	CurrentWave   int      `json:"current_wave,omitempty" description:"current wave"`
	TotalWaves    int      `json:"total_waves,omitempty" description:"total waves"`
	CurrentColor  string   `json:"current_color,omitempty" description:"current color"`
	TargetColor   string   `json:"target_color,omitempty" description:"target color"`
	CanaryWeight  int      `json:"canary_weight,omitempty" description:"canary weight"`
	CompletedKeys []string `json:"completed_keys,omitempty" description:"completed keys"`
	FailedKeys    []string `json:"failed_keys,omitempty" description:"failed keys"`
	PendingKeys   []string `json:"pending_keys,omitempty" description:"pending keys"`
}
