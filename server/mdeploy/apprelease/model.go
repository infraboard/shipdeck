package apprelease

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/policy"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewApplicationRelease(spec CreateApplicationReleaseSpec) *ApplicationRelease {
	now := time.Now()
	spec.Normalize()
	return &ApplicationRelease{
		Id:                           uuid.NewString(),
		CreateAt:                     now,
		CreateApplicationReleaseSpec: spec,
		Status:                       RELEASE_STATUS_DRAFT,
		Members:                      spec.Members,
		Stages:                       []ReleaseStage{},
	}
}

// ApplicationRelease 发版单
type ApplicationRelease struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"发版单 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at;index" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at,omitempty" gorm:"column:update_at" description:"更新时间"`

	CreateApplicationReleaseSpec

	Status          RELEASE_STATUS  `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	Outcome         RELEASE_OUTCOME `json:"outcome,omitempty" gorm:"column:outcome;type:varchar(32)" description:"关单结果"`
	CurrentStageKey string          `json:"current_stage_key,omitempty" gorm:"column:current_stage_key;type:varchar(64)" description:"当前阶段键"`
	Members         []ReleaseMember `json:"members" gorm:"column:members;serializer:json;type:json" description:"成员服务"`
	Stages          []ReleaseStage  `json:"stages" gorm:"column:stages;serializer:json;type:json" description:"环境阶段"`
}

func (r *ApplicationRelease) TableName() string { return "mdeploy_application_releases" }
func (r *ApplicationRelease) String() string    { return pretty.ToJSON(r) }

type CreateApplicationReleaseSpec struct {
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间"`
	CreateBy  string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	// ApplicationId 为可选「主应用」：列表筛选 / 晋升模板参数用；真正范围以 members[].application_id 为准。
	// 创建时若省略，服务端按首个成员应用回填。
	ApplicationId  string       `json:"application_id,omitempty" gorm:"column:application_id;type:varchar(64);index" description:"主应用 Id（可选；跨应用发版时仅作索引）"`
	Name           string       `json:"name" gorm:"column:name;type:varchar(128)" description:"展示名"`
	ReleaseVersion string       `json:"release_version,omitempty" gorm:"column:release_version;type:varchar(64)" description:"业务版本号"`
	ChangeRef      string       `json:"change_ref,omitempty" gorm:"column:change_ref;type:varchar(256)" description:"git tag/sha/MR"`
	ChangeKind     CHANGE_KIND  `json:"change_kind" gorm:"column:change_kind;type:varchar(32);index;default:code" description:"变更类型：code|config_only|mixed"`
	PathProfile    PATH_PROFILE `json:"path_profile" gorm:"column:path_profile;type:varchar(32);index;default:standard" description:"路径档：standard|hotfix"`
	Remark         string       `json:"remark,omitempty" gorm:"column:remark;type:varchar(512)" description:"备注"`
	IncidentRef    string       `json:"incident_ref,omitempty" gorm:"column:incident_ref;type:varchar(128)" description:"热修事故单号"`

	// 创建时输入，落库到 Members / Stages
	Members    []ReleaseMember  `json:"members,omitempty" gorm:"-" description:"成员（写入 Members 列；可跨应用）"`
	TargetPath []TargetPathItem `json:"target_path,omitempty" gorm:"-" description:"有序环境路径（展开为 Stages）"`
}

func (r *CreateApplicationReleaseSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if len(r.Members) == 0 {
		return exception.NewBadRequest("members is required")
	}
	for _, m := range r.Members {
		if strings.TrimSpace(m.ServiceId) == "" {
			return exception.NewBadRequest("member.service_id is required")
		}
	}
	if len(r.TargetPath) == 0 {
		return exception.NewBadRequest("target_path is required")
	}
	for _, p := range r.TargetPath {
		if strings.TrimSpace(p.EnvironmentId) == "" {
			return exception.NewBadRequest("target_path.environment_id is required")
		}
	}
	if r.PathProfile == PATH_PROFILE_HOTFIX && strings.TrimSpace(r.IncidentRef) == "" && strings.TrimSpace(r.Remark) == "" {
		return exception.NewBadRequest("hotfix requires incident_ref or remark")
	}
	if err := NormalizeChangeKind(&r.ChangeKind); err != nil {
		return err
	}
	return nil
}

func (r *CreateApplicationReleaseSpec) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ApplicationId = strings.TrimSpace(r.ApplicationId)
	r.Name = strings.TrimSpace(r.Name)
	r.ChangeRef = strings.TrimSpace(r.ChangeRef)
	r.ReleaseVersion = strings.TrimSpace(r.ReleaseVersion)
	r.Remark = strings.TrimSpace(r.Remark)
	r.IncidentRef = strings.TrimSpace(r.IncidentRef)
	if r.PathProfile == "" {
		r.PathProfile = PATH_PROFILE_STANDARD
	}
	_ = NormalizeChangeKind(&r.ChangeKind)
}

type TargetPathItem struct {
	EnvironmentId  string `json:"environment_id" description:"环境 Id"`
	Order          int    `json:"order" description:"顺序，从小到大"`
	MinSoakMinutes int    `json:"min_soak_minutes,omitempty" description:"本阶段最短观察窗（分钟）"`
}

type ReleaseMember struct {
	ServiceId       string  `json:"service_id" description:"服务 Id"`
	ApplicationId   string  `json:"application_id,omitempty" description:"所属应用 Id（跨应用发版必填或由服务端按 service 回填）"`
	Role            string  `json:"role,omitempty" description:"entry|normal"`
	ConfigReleaseNo *uint64 `json:"config_release_no,omitempty" description:"配置发布号"`
}

// InvolvedApplicationIDs 返回本单涉及的全部应用（主应用 + 成员应用），去重保序。
func (r *ApplicationRelease) InvolvedApplicationIDs() []string {
	if r == nil {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, 1+len(r.Members))
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	add(r.ApplicationId)
	for _, m := range r.Members {
		add(m.ApplicationId)
	}
	return out
}

type ReleaseStage struct {
	StageKey          string              `json:"stage_key" description:"阶段键=environment_id"`
	EnvironmentId     string              `json:"environment_id" description:"环境 Id"`
	Order             int                 `json:"order" description:"推进顺序"`
	Status            STAGE_STATUS        `json:"status" description:"阶段状态"`
	Admission         ADMISSION_STATUS    `json:"admission" description:"准入状态"`
	AdmissionTicketId string              `json:"admission_ticket_id,omitempty" description:"当前准入 ApprovalTicket Id"`
	MinSoakMinutes    int                 `json:"min_soak_minutes,omitempty" description:"verified 后最短观察窗（分钟）"`
	VerifiedAt        *time.Time          `json:"verified_at,omitempty" description:"进入 verified 的时间"`
	GateSnapshot      *GateSnapshot       `json:"gate_snapshot,omitempty" description:"门槛快照（open/bind 时）"`
	Baseline          *StageBaseline      `json:"baseline,omitempty" description:"发版前基线"`
	Bindings          []ServiceBinding    `json:"bindings,omitempty" description:"服务制品绑定，本环境各会话阶段发同一版"`
	ExecutionRef      *ExecutionRef       `json:"execution_ref,omitempty" description:"执行面引用。正式方式开执行后写在这里"`
	Tracks            []ReleaseStageTrack `json:"tracks,omitempty" description:"验证轨，挂在环境上。step/purpose 只表示入口"`
	RequiredPhases    []string            `json:"required_phases,omitempty" description:"开单抄下的会话阶段 pre|gray|formal。正式必在最后"`
	ChainTagPre       string              `json:"chain_tag_pre,omitempty" description:"本环境预发阶段共用染色主键；第一次开预发执行时生成"`
	Phases            []ReleasePhase      `json:"phases,omitempty" description:"已废弃。读单时摊平进 required_phases / bindings / tracks 后清空"`
}

// ReleasePhase 环境里的一步。成员进度和验证轨挂在这里。
type ReleasePhase struct {
	Phase        string              `json:"phase" description:"pre|gray|formal"`
	Status       STAGE_STATUS        `json:"status" description:"pending|releasing|verified|passed"`
	Rollout      string              `json:"rollout,omitempty" description:"single|full_link"`
	Members      []PhaseMember       `json:"members,omitempty"`
	Tracks       []ReleaseStageTrack `json:"tracks,omitempty"`
	ExecutionRef *ExecutionRef       `json:"execution_ref,omitempty"`
}

// PhaseMember 这一发布阶段里一个服务的进度。
type PhaseMember struct {
	ServiceId    string `json:"service_id"`
	DeployUnitId string `json:"deploy_unit_id,omitempty"`
	SessionId    string `json:"session_id,omitempty"`
	Status       string `json:"status,omitempty" description:"done|failed"`
	BlockReason  string `json:"block_reason,omitempty"`
}

// ReleaseStageTrack 验证轨。Runs 只记这次跑了谁、任务和证据，不记命令，也不记账号明文。
type ReleaseStageTrack struct {
	TrackKey  string       `json:"track_key" description:"functional|api|e2e|loadtest|security|integration|custom"`
	Step      TRACK_STEP   `json:"step,omitempty" description:"stage|gray|formal；空视为 stage"`
	Required  bool         `json:"required" description:"是否挡住 advance(mark_passed)"`
	Status    TRACK_STATUS `json:"status" description:"pending|passed|failed|skipped"`
	Label     string       `json:"label,omitempty" description:"展示名；空则用 catalog"`
	Note      string       `json:"note,omitempty" description:"说明 / 决裁备注"`
	DecidedBy string       `json:"decided_by,omitempty"`
	DecidedAt *time.Time   `json:"decided_at,omitempty"`
	Runs      []TrackRun   `json:"runs,omitempty" description:"执行记录，追加"`
}

// TrackRun 一次套件执行。命令留在仓库契约里。
type TrackRun struct {
	Subject        string       `json:"subject" description:"应用或服务 Id"`
	Status         string       `json:"status" description:"running|passed|failed"`
	PipelineTaskId string       `json:"pipeline_task_id,omitempty"`
	EvidenceIds    []string     `json:"evidence_ids,omitempty"`
	Report         *TrackReport `json:"report,omitempty"`
	Note           string       `json:"note,omitempty"`
	StartedAt      *time.Time   `json:"started_at,omitempty"`
	FinishedAt     *time.Time   `json:"finished_at,omitempty"`
	// Superseded 制品更换后这一轮只供回看，不参与验证轨办结。
	Superseded bool   `json:"superseded,omitempty"`
	TargetMode string `json:"target_mode,omitempty" description:"candidate|public"`
	RepoURL    string `json:"repo_url,omitempty"`
	GitRef     string `json:"git_ref,omitempty"`
	Path       string `json:"path,omitempty"`
}

// TrackReport 这一次运行的报告。属于发版单上的这个阶段，不属于某一个制品。
type TrackReport struct {
	Summary   string            `json:"summary,omitempty"`
	RawRef    string            `json:"raw_ref,omitempty"`
	TargetURL string            `json:"target_url,omitempty"`
	Passed    int               `json:"passed,omitempty"`
	Failed    int               `json:"failed,omitempty"`
	Cases     []TrackReportCase `json:"cases,omitempty"`
}

// TrackReportCase 用例摘要。响应正文不放这里，大段内容只留在对象存储的报告文件里。
type TrackReportCase struct {
	Name   string `json:"name,omitempty"`
	Method string `json:"method,omitempty"`
	URL    string `json:"url,omitempty"`
	Expect string `json:"expect,omitempty"`
	Actual string `json:"actual,omitempty"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

// GateSnapshot 阶段门槛只读快照（P2.5）
type GateSnapshot struct {
	CapturedAt time.Time          `json:"captured_at"`
	Items      []GateSnapshotItem `json:"items,omitempty"`
}

type GateSnapshotItem struct {
	ServiceId      string                        `json:"service_id"`
	ArtifactId     string                        `json:"artifact_id"`
	Passed         bool                          `json:"passed"`
	Blocked        bool                          `json:"blocked"`
	OnFail         string                        `json:"on_fail,omitempty"`
	Summary        string                        `json:"summary,omitempty"`
	QualityEval    *artifact.ArtifactQualityEval `json:"quality_eval,omitempty" description:"门禁评估留痕：策略、证据引用、原因、例外与基线"`
	PolicyMonitor  *policy.PolicyDecision        `json:"policy_monitor,omitempty" description:"策略监控结果：仅记录，当前不阻断（monitor 模式）"`
	PolicyEnforced bool                          `json:"policy_enforced,omitempty" description:"本次策略评估是否处于 enforce 模式（true 才可能阻断）"`
}

type ServiceBinding struct {
	ServiceId       string  `json:"service_id"`
	ArtifactId      string  `json:"artifact_id,omitempty"`
	DeployUnitId    string  `json:"deploy_unit_id,omitempty"`
	SessionId       string  `json:"session_id,omitempty"`
	ConfigReleaseNo *uint64 `json:"config_release_no,omitempty"`
	// GitRef / GitSha 详情展示用，Describe 时从制品抄出，不作为绑定条件。
	GitRef string `json:"git_ref,omitempty"`
	GitSha string `json:"git_sha,omitempty"`
	// LiveArtifactId 该环境承接单元上正在跑的制品。Describe 时抄出，用来判断绑定的这一版有没有部署。
	LiveArtifactId string `json:"live_artifact_id,omitempty"`
	// LineageOk 相对上一阶段是否同源（同 digest / promoted_from）。路径起点为 true；未绑制品时省略。
	LineageOk *bool `json:"lineage_ok,omitempty"`
}

type ExecutionRef struct {
	ReleaseSessionId      string `json:"release_session_id,omitempty"`
	ReleaseProgramId      string `json:"release_program_id,omitempty"`
	PipelineTaskId        string `json:"pipeline_task_id,omitempty"`
	PromotePipelineTaskId string `json:"promote_pipeline_task_id,omitempty" description:"request-promote 触发的流水线运行"`
	RemediationId         string `json:"remediation_id,omitempty"`
}

type StageBaseline struct {
	CapturedAt    time.Time            `json:"captured_at"`
	CaptureReason string               `json:"capture_reason,omitempty"`
	Members       []BaselineMemberSnap `json:"members,omitempty"`
}

type BaselineMemberSnap struct {
	ServiceId               string  `json:"service_id"`
	DeployUnitId            string  `json:"deploy_unit_id,omitempty"`
	BaselineServiceDeployId string  `json:"baseline_service_deploy_id,omitempty"`
	ArtifactId              string  `json:"artifact_id,omitempty"`
	ArtifactRef             string  `json:"artifact_ref,omitempty"`
	ArtifactTag             string  `json:"artifact_tag,omitempty"`
	ArtifactDigest          string  `json:"artifact_digest,omitempty"`
	ConfigReleaseNo         *uint64 `json:"config_release_no,omitempty"`
	WorkloadArtifactTag     string  `json:"workload_artifact_tag,omitempty"`
	LaneId                  string  `json:"lane_id,omitempty"`
	SlotRole                string  `json:"slot_role,omitempty"`
	Source                  string  `json:"source,omitempty"`
	Note                    string  `json:"note,omitempty"`
}

// ApprovalTicket 薄域审批单（builtin 站内决裁；webhook 外部回调）
type ApprovalTicket struct {
	Id        string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	CreateAt  time.Time  `json:"create_at" gorm:"column:create_at;index"`
	UpdateAt  *time.Time `json:"update_at,omitempty" gorm:"column:update_at"`
	Namespace string     `json:"namespace" gorm:"column:namespace;type:varchar(100);index"`
	CreateBy  string     `json:"create_by" gorm:"column:create_by;type:varchar(60)"`

	ApplicationReleaseId string                 `json:"application_release_id" gorm:"column:application_release_id;type:varchar(64);index:idx_ar_stage_status,priority:1"`
	StageKey             string                 `json:"stage_key" gorm:"column:stage_key;type:varchar(64);index:idx_ar_stage_status,priority:2"`
	Provider             APPROVAL_PROVIDER      `json:"provider" gorm:"column:provider;type:varchar(32)"`
	Status               APPROVAL_TICKET_STATUS `json:"status" gorm:"column:status;type:varchar(32);index:idx_ar_stage_status,priority:3"`
	DecidedBy            string                 `json:"decided_by,omitempty" gorm:"column:decided_by;type:varchar(60)"`
	Remark               string                 `json:"remark,omitempty" gorm:"column:remark;type:varchar(512)"`
}

func (t *ApprovalTicket) TableName() string { return "mdeploy_approval_tickets" }

// ReleaseRemediation 回滚补救单（同表 JSON 子资源也可；P1 独立表便于查询）
type ReleaseRemediation struct {
	Id        string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	CreateAt  time.Time  `json:"create_at" gorm:"column:create_at"`
	UpdateAt  *time.Time `json:"update_at,omitempty" gorm:"column:update_at"`
	Namespace string     `json:"namespace" gorm:"column:namespace;type:varchar(100);index"`
	CreateBy  string     `json:"create_by" gorm:"column:create_by;type:varchar(60)"`

	ApplicationReleaseId string              `json:"application_release_id" gorm:"column:application_release_id;type:varchar(64);index"`
	StageKey             string              `json:"stage_key" gorm:"column:stage_key;type:varchar(64)"`
	EnvironmentId        string              `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index"`
	Mode                 REMEDIATION_MODE    `json:"mode" gorm:"column:mode;type:varchar(32)"`
	Status               REMEDIATION_STATUS  `json:"status" gorm:"column:status;type:varchar(32);index"`
	Members              []RemediationMember `json:"members" gorm:"column:members;serializer:json;type:json"`
}

func (r *ReleaseRemediation) TableName() string { return "mdeploy_application_release_remediations" }

type RemediationMember struct {
	ServiceId               string                    `json:"service_id"`
	BaselineServiceDeployId string                    `json:"baseline_service_deploy_id,omitempty"`
	ArtifactId              string                    `json:"artifact_id,omitempty"`
	Status                  MEMBER_REMEDIATION_STATUS `json:"status"`
	SessionId               string                    `json:"session_id,omitempty"`
	ServiceDeployId         string                    `json:"service_deploy_id,omitempty"`
	VerifiedBy              string                    `json:"verified_by,omitempty"`
	VerifiedAt              *time.Time                `json:"verified_at,omitempty"`
	// VersionDiff 只读水合：相对基线是否仍有制品/配置 Diff。有 Diff → 版本回滚；无 Diff → 只恢复切流。
	VersionDiff *bool `json:"version_diff,omitempty" gorm:"-"`
	// TrafficAligned 只读水合：多槽时基线槽是否已在承接。无 Diff 且已对齐 → 「已与基线一致」可跳过。
	TrafficAligned *bool `json:"traffic_aligned,omitempty" gorm:"-"`
}
