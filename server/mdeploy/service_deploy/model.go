package servicedeploy

import (
	"sort"
	"strconv"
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

func (s *ServiceDeploy) EffectiveIntent() DEPLOY_INTENT {
	if s == nil {
		return DEPLOY_INTENT_FORWARD
	}
	if s.DeployIntent == DEPLOY_INTENT_ROLLBACK || strings.TrimSpace(s.RollbackFromDeployId) != "" {
		return DEPLOY_INTENT_ROLLBACK
	}
	return DEPLOY_INTENT_FORWARD
}

func (s *ServiceDeploy) ApplyCanonicalStatus(canonical DEPLOY_STATUS) {
	if s == nil {
		return
	}
	s.Status = StatusForIntent(s.EffectiveIntent(), canonical)
}

func (s *ServiceDeploy) SnapshotDigest() string {
	if s == nil || s.SpecSnapshot == nil {
		return ""
	}
	if v, ok := s.SpecSnapshot["artifact_digest"].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func SnapshotDiffers(a, b *ServiceDeploy) bool {
	if a == nil || b == nil {
		return true
	}
	if strings.TrimSpace(a.ArtifactId) != strings.TrimSpace(b.ArtifactId) {
		return true
	}
	if a.SnapshotDigest() != "" && b.SnapshotDigest() != "" && a.SnapshotDigest() != b.SnapshotDigest() {
		return true
	}
	if strings.TrimSpace(a.ArtifactTag) != strings.TrimSpace(b.ArtifactTag) {
		return true
	}
	return configReleaseKey(a) != configReleaseKey(b)
}

func configReleaseKey(d *ServiceDeploy) string {
	if d == nil {
		return ""
	}
	if d.ConfigReleaseNo != nil {
		return strconv.FormatUint(*d.ConfigReleaseNo, 10)
	}
	if d.ConfigRevision != nil {
		return strconv.FormatUint(*d.ConfigRevision, 10)
	}
	return ""
}

type CreateServiceDeploySpec struct {
	Namespace    string `json:"namespace" gorm:"column:namespace;type:varchar(100);index;index:idx_sd_ns_app_finished,priority:1;index:idx_sd_ns_intent_status_finished,priority:1;index:idx_sd_env_ns_finished,priority:2" validate:"required" description:"所属空间 code"`
	DeployUnitId string `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);index" validate:"required" description:"部署单元 Id"`
	CreateBy     string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`

	// 统计/排行用维度：创建时从单元拷贝，禁止查询时 JOIN 单元。
	EnvironmentId string `json:"environment_id,omitempty" gorm:"column:environment_id;type:varchar(64);index:idx_sd_env_finished,priority:1;index:idx_sd_env_ns_finished,priority:1" description:"环境 Id（从单元拷贝）"`
	AppId         string `json:"app_id,omitempty" gorm:"column:app_id;type:varchar(64);index:idx_sd_ns_app_finished,priority:2" description:"应用 Id（从单元拷贝）"`
	ServiceId     string `json:"service_id,omitempty" gorm:"column:service_id;type:varchar(64)" description:"服务 Id（从单元拷贝）"`
	EnvName       string `json:"env_name,omitempty" gorm:"column:env_name;type:varchar(64)" description:"环境名冗余"`
	Platform      string `json:"platform,omitempty" gorm:"column:platform;type:varchar(32)" description:"平台（从单元拷贝）"`
	Kind          string `json:"kind,omitempty" gorm:"column:kind;type:varchar(64)" description:"形态（从单元拷贝）"`
	ReleaseShape  string `json:"release_shape,omitempty" gorm:"column:release_shape;type:varchar(32)" description:"发布形态（从单元拷贝）"`

	ArtifactRef string `json:"artifact_ref" gorm:"column:artifact_ref;type:varchar(512)" description:"制品引用（仓库/镜像路径）"`
	ArtifactTag string `json:"artifact_tag" gorm:"column:artifact_tag;type:varchar(128)" description:"制品 Tag"`
	ArtifactId  string `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id（优先，可展开 ref/tag）"`

	ConfigRevision  *uint64 `json:"config_revision,omitempty" gorm:"column:config_revision" description:"配置块修订号（兼容）"`
	ConfigReleaseNo *uint64 `json:"config_release_no,omitempty" gorm:"column:config_release_no" description:"钉住的配置组合发布号"`

	Strategy     DEPLOY_STRATEGY `json:"strategy" gorm:"column:strategy;type:varchar(32);index" validate:"required" description:"部署策略"`
	StrategySpec StrategySpec    `json:"strategy_spec" gorm:"column:strategy_spec;serializer:json;type:json" description:"策略参数"`

	Remark                  string        `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
	PipelineId              string        `json:"pipeline_id" gorm:"column:pipeline_id;type:varchar(64);index" description:"关联流水线模板/定义 Id"`
	RollbackFromDeployId    string        `json:"rollback_from_deploy_id" gorm:"column:rollback_from_deploy_id;type:varchar(64);index" description:"回滚目标：回到哪条成功记录"`
	ReplacedServiceDeployId string        `json:"replaced_service_deploy_id" gorm:"column:replaced_service_deploy_id;type:varchar(64);index" description:"被本次回滚撤掉的线上成功记录"`
	DeployIntent            DEPLOY_INTENT `json:"deploy_intent" gorm:"column:deploy_intent;type:varchar(32);index;index:idx_sd_ns_intent_status_finished,priority:2" description:"升级 forward / 回滚 rollback"`

	DeploySource     string `json:"deploy_source" gorm:"column:deploy_source;type:varchar(32);index" description:"来源：direct|blueprint|breakglass|rollback"`
	BlueprintRunId   string `json:"blueprint_run_id" gorm:"column:blueprint_run_id;type:varchar(64);index" description:"蓝图运行 Id"`
	BreakglassReason string `json:"breakglass_reason" gorm:"column:breakglass_reason;type:varchar(512)" description:"破窗原因"`
	ReleaseSessionId string `json:"release_session_id,omitempty" gorm:"column:release_session_id;type:varchar(64);index" description:"发布会话 Id"`

	// ScaleOnly 蓝绿容量 +N/-N：只改副本、不换镜像；不落库，写入 SpecSnapshot。
	ScaleOnly bool `json:"scale_only,omitempty" gorm:"-" description:"仅扩缩容，不要求制品"`
}

func (r *CreateServiceDeploySpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	// 有 artifact_id 时可后补 tag；仅配置发布 / 仅扩缩容可省略制品
	if !r.IsConfigOnlyDeploy() && !r.IsScaleOnly() && strings.TrimSpace(r.ArtifactId) == "" && strings.TrimSpace(r.ArtifactTag) == "" {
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
	r.ReplacedServiceDeployId = strings.TrimSpace(r.ReplacedServiceDeployId)
	r.DeployIntent = DEPLOY_INTENT(strings.TrimSpace(string(r.DeployIntent))).Normalize()
	if r.RollbackFromDeployId != "" {
		r.DeployIntent = DEPLOY_INTENT_ROLLBACK
	}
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
	if r.ScaleOnly {
		return false
	}
	if r.ConfigReleaseNo == nil {
		return false
	}
	return strings.TrimSpace(r.ArtifactId) == "" && strings.TrimSpace(r.ArtifactTag) == ""
}

// IsScaleOnly 仅扩缩容：不换镜像、不要求制品（蓝绿 +N/-N）。
func (r *CreateServiceDeploySpec) IsScaleOnly() bool {
	return r != nil && r.ScaleOnly
}

// IsScaleOnlyDeploy 运行态是否为仅扩缩（读 SpecSnapshot）。
func (d *ServiceDeploy) IsScaleOnlyDeploy() bool {
	if d == nil || d.SpecSnapshot == nil {
		return false
	}
	v, _ := d.SpecSnapshot[SpecKeyScaleOnly].(bool)
	return v
}

// LatestImageArtifactID 最近一次真正换过镜像的成功部署。
// 列表须已按时间倒序。蓝绿 +N/-N 的成功记录不带制品，不能当成线上版本。
func LatestImageArtifactID(items []*ServiceDeploy) string {
	for _, item := range items {
		if item == nil || item.IsScaleOnlyDeploy() {
			continue
		}
		if id := strings.TrimSpace(item.ArtifactId); id != "" {
			return id
		}
	}
	return ""
}

// BlockingFailedDeploys 仍然**阻塞会话办结**的失败部署：同一个部署单元**只认最新的一条**记录。
//
// 为什么不是"任意一条失败"✗（真实踩到 ✓）：重试一次、并且重试**已经成功** ✓ 之后，
// 那条**旧失败记录**仍留在会话的 `progress.deploy_ids` 里 ✗ ⇒ 之后每一次「发布成功」都会被
// 400 挡回来 ✗（"存在失败的部署记录，请先重试部署，或标记发布会话为失败"）——
// 而"重试部署"已经做过了 ⇒ 用户只剩"把整场会话标失败"这一条路 ✗ ⇒
// **灰度流程就此走不通** ✗（正是用户上报的现象 ✓）。
//
// 正确口径是**"这个单元现在是否还停在失败态"** ✓（由该单元最新一条记录决定 ✓），
// 而不是"历史上失败过没有"✗：最新一条不是 failed 时，旧失败已被后一次重试取代 ✓，
// 不再阻塞 ✓。返回按创建时间升序 ✓，便于把"最早卡住的那个单元"说在前面 ✓。
func BlockingFailedDeploys(rows []*ServiceDeploy) []*ServiceDeploy {
	latest := make(map[string]*ServiceDeploy, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		key := strings.TrimSpace(row.DeployUnitId)
		if key == "" {
			key = strings.TrimSpace(row.Id)
		}
		if key == "" {
			continue
		}
		if cur, ok := latest[key]; !ok || row.CreateAt.After(cur.CreateAt) {
			latest[key] = row
		}
	}
	out := make([]*ServiceDeploy, 0, len(latest))
	for _, row := range latest {
		if row.Status == DEPLOY_STATUS_FAILED {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreateAt.Before(out[j].CreateAt) })
	return out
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
	Status     DEPLOY_STATUS `json:"status" gorm:"column:status;type:varchar(32);index;index:idx_sd_ns_intent_status_finished,priority:3;index:idx_sd_status_finished,priority:1" description:"部署状态"`
	Message    string        `json:"message" gorm:"column:message;type:text" description:"状态说明"`
	StartedAt  *time.Time    `json:"started_at" gorm:"column:started_at" description:"开始时间"`
	FinishedAt *time.Time    `json:"finished_at" gorm:"column:finished_at;index:idx_sd_env_finished,priority:2;index:idx_sd_ns_app_finished,priority:3;index:idx_sd_env_ns_finished,priority:3;index:idx_sd_ns_intent_status_finished,priority:4;index:idx_sd_status_finished,priority:2" description:"结束时间"`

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
