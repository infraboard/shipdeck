package releaseprogram

import (
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
)

func NewReleaseProgram(spec CreateReleaseProgramSpec) *ReleaseProgram {
	now := time.Now()
	return &ReleaseProgram{
		Id:                       uuid.NewString(),
		CreateAt:                 now,
		CreateReleaseProgramSpec: spec,
		Name:                     "全链路发布",
		Status:                   PROGRAM_STATUS_RUNNING,
		Members:                  []ProgramMember{},
	}
}

type ReleaseProgram struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at,omitempty" gorm:"column:update_at" description:"更新时间"`

	CreateReleaseProgramSpec
	Name       string          `json:"name" gorm:"column:name;type:varchar(128)" description:"名称"`
	Status     PROGRAM_STATUS  `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	ReleaseTag string          `json:"release_tag" gorm:"column:release_tag;type:varchar(128);index" description:"发布标签"`
	Members    []ProgramMember `json:"members" gorm:"column:members;serializer:json;type:json" description:"成员列表"`
	DyePolicy  *dye.Policy     `json:"dye_policy,omitempty" gorm:"column:dye_policy;serializer:json;type:json" description:"入口准入"`
}

func (r *ReleaseProgram) TableName() string { return "mdeploy_release_programs" }

type CreateReleaseProgramSpec struct {
	Namespace            string                      `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	CreateBy             string                      `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	EnvironmentId        string                      `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"环境 Id"`
	SessionType          releasesession.SESSION_TYPE `json:"session_type" gorm:"column:session_type;type:varchar(32);index" description:"会话类型"`
	Remark               string                      `json:"remark,omitempty" gorm:"column:remark;type:varchar(512)" description:"备注"`
	ArtifactId           string                      `json:"artifact_id,omitempty" gorm:"column:artifact_id;type:varchar(64)" description:"制品 Id"`
	ArtifactRef          string                      `json:"artifact_ref,omitempty" gorm:"column:artifact_ref;type:varchar(512)" description:"制品引用"`
	ArtifactTag          string                      `json:"artifact_tag,omitempty" gorm:"column:artifact_tag;type:varchar(128)" description:"制品标签"`
	EntryServiceId       string                      `json:"entry_service_id,omitempty" gorm:"column:entry_service_id;type:varchar(64)" description:"入口服务 Id"`
	EntryLaneId          string                      `json:"entry_lane_id,omitempty" gorm:"column:entry_lane_id;type:varchar(128)" description:"入口泳道 Id"`
	BlueprintRunId       string                      `json:"blueprint_run_id,omitempty" gorm:"column:blueprint_run_id;type:varchar(64);index" description:"蓝图运行 Id"`
	ApplicationReleaseId string                      `json:"application_release_id,omitempty" gorm:"column:application_release_id;type:varchar(64);index" description:"应用发版单 Id"`
	ReleasePhase         string                      `json:"release_phase,omitempty" gorm:"-" description:"发版单发布阶段，传给成员会话"`
	PipelineTaskId       string                      `json:"pipeline_task_id,omitempty" gorm:"column:pipeline_task_id;type:varchar(100);index" description:"流水线任务 Id"`
	TaskId               string                      `json:"task_id,omitempty" gorm:"column:task_id;type:varchar(100);index" description:"任务 Id"`
	PipelineWaitToken    string                      `json:"pipeline_wait_token,omitempty" gorm:"column:pipeline_wait_token;type:varchar(128)" description:"流水线等待令牌"`
}

type ProgramMember struct {
	ServiceId   string `json:"service_id" description:"服务 Id"`
	LaneId      string `json:"lane_id" description:"泳道 Id"`
	SessionId   string `json:"session_id,omitempty" description:"session id"`
	Order       int    `json:"order,omitempty" description:"order"`
	Phase       string `json:"phase,omitempty" description:"phase"`
	ArtifactTag string `json:"artifact_tag,omitempty" description:"artifact tag"`
}

type ProgramMemberProgress struct {
	ProgramMember
	SessionStatus    releasesession.SESSION_STATUS `json:"session_status,omitempty" description:"session status"`
	MemberStatus     MEMBER_STATUS                 `json:"member_status" description:"member status"`
	Verified         bool                          `json:"verified,omitempty" description:"verified"`
	GatewayTagSynced bool                          `json:"gateway_tag_synced,omitempty" description:"gateway tag synced"`
	AdmitStatus      string                        `json:"admit_status,omitempty" description:"入口白名单规则状态"`
	OrderBlocked     bool                          `json:"order_blocked,omitempty" description:"order blocked"`
	OrderBlockReason string                        `json:"order_block_reason,omitempty" description:"order block reason"`
	// NextHint 建议下一步（读时计算，软指引）
	NextHint string `json:"next_hint,omitempty" description:"建议下一步"`
}

type CreateReleaseProgramRequest struct {
	Name string `json:"name,omitempty" description:"名称"`
	CreateReleaseProgramSpec
	Members []ProgramMemberSpec `json:"members" description:"成员列表"`
}

// AdoptReleaseProgramRequest 把已经在正式阶段的会话并进一条全链路，不再另开会话。
type AdoptReleaseProgramRequest struct {
	Name string `json:"name,omitempty" description:"名称"`
	CreateReleaseProgramSpec
	Members []AdoptMember `json:"members" description:"已有会话"`
}

type AdoptMember struct {
	ProgramMemberSpec
	SessionId string `json:"session_id" description:"已有发布会话"`
}

type ProgramMemberSpec struct {
	ServiceId   string `json:"service_id" description:"服务 Id"`
	LaneId      string `json:"lane_id" description:"泳道 Id"`
	Order       int    `json:"order,omitempty" description:"排序"`
	Phase       string `json:"phase,omitempty" description:"phase"`
	ArtifactId  string `json:"artifact_id,omitempty" description:"成员制品 Id；空则回落 Program 级"`
	ArtifactTag string `json:"artifact_tag,omitempty" description:"制品标签"`
}

type QueryReleaseProgramRequest struct {
	*request.PageRequest
	Namespace      string         `json:"namespace" form:"namespace" description:"所属空间 code"`
	EnvironmentId  string         `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Status         PROGRAM_STATUS `json:"status" form:"status" description:"状态"`
	PipelineTaskId string         `json:"pipeline_task_id" form:"pipeline_task_id" description:"流水线运行 Id"`
	Keywords       string         `json:"keywords" form:"keywords" description:"关键词"`
}

type DescribeReleaseProgramRequest struct {
	ReleaseProgramId string `json:"release_program_id" description:"release program Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
}

type CompleteReleaseProgramRequest struct {
	ReleaseProgramId string `json:"release_program_id" description:"release program Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark,omitempty" description:"备注"`
	Force            bool   `json:"force,omitempty" description:"force"`
}

type UpdateDyePolicyRequest struct {
	ReleaseProgramId string      `json:"release_program_id" description:"release program Id"`
	Namespace        string      `json:"-"`
	Operator         string      `json:"-"`
	Clear            bool        `json:"clear,omitempty" description:"撤掉准入，恢复为所有请求盖标"`
	Policy           *dye.Policy `json:"policy,omitempty" description:"入口准入"`
}

type SyncEntryGatewayRequest struct {
	ReleaseProgramId string `json:"release_program_id" description:"release program Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark,omitempty" description:"备注"`
}

type CancelReleaseProgramRequest struct {
	ReleaseProgramId string `json:"release_program_id" description:"release program Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark,omitempty" description:"备注"`
}

type ReleaseProgramDetail struct {
	*ReleaseProgram
	Members []ProgramMemberProgress `json:"members" description:"成员列表"`
	Summary ProgramSummary          `json:"summary" description:"摘要"`
}

type ProgramSummary struct {
	TotalMembers        int    `json:"total_members" description:"total members"`
	ActiveMembers       int    `json:"active_members" description:"active members"`
	VerifiedMembers     int    `json:"verified_members" description:"verified members"`
	CompletedMembers    int    `json:"completed_members" description:"completed members"`
	FailedMembers       int    `json:"failed_members,omitempty" description:"failed members"`
	CancelledMembers    int    `json:"cancelled_members,omitempty" description:"cancelled members"`
	EntryGatewaySynced  bool   `json:"entry_gateway_synced,omitempty" description:"入口白名单规则已生效"`
	AdmitStatus         string `json:"admit_status,omitempty" description:"入口白名单规则状态"`
	AdmitKey            string `json:"admit_key,omitempty" description:"入口白名单记下的 key"`
	AdmitValueCount     int    `json:"admit_value_count,omitempty" description:"这次放行的值的数量"`
	CompleteBlockReason string `json:"complete_block_reason,omitempty" description:"complete block reason"`
}

func (r *CreateReleaseProgramRequest) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Remark = strings.TrimSpace(r.Remark)
	r.ArtifactId = strings.TrimSpace(r.ArtifactId)
	r.ArtifactRef = strings.TrimSpace(r.ArtifactRef)
	r.ArtifactTag = strings.TrimSpace(r.ArtifactTag)
	r.EntryServiceId = strings.TrimSpace(r.EntryServiceId)
	r.EntryLaneId = strings.TrimSpace(r.EntryLaneId)
	r.BlueprintRunId = strings.TrimSpace(r.BlueprintRunId)
	r.ApplicationReleaseId = strings.TrimSpace(r.ApplicationReleaseId)
	r.PipelineTaskId = strings.TrimSpace(r.PipelineTaskId)
	r.TaskId = strings.TrimSpace(r.TaskId)
	r.PipelineWaitToken = strings.TrimSpace(r.PipelineWaitToken)
	for i := range r.Members {
		r.Members[i].ServiceId = strings.TrimSpace(r.Members[i].ServiceId)
		r.Members[i].LaneId = strings.TrimSpace(r.Members[i].LaneId)
		r.Members[i].Phase = strings.TrimSpace(r.Members[i].Phase)
		r.Members[i].ArtifactTag = strings.TrimSpace(r.Members[i].ArtifactTag)
	}
}

func (r *CreateReleaseProgramRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.SessionType == "" {
		return exception.NewBadRequest("session_type is required")
	}
	if !discovery.SessionTypesWithReleaseTag(r.SessionType) {
		return exception.NewBadRequest("session_type must be canary, gray, or blue_green")
	}
	if len(r.Members) < 2 {
		return exception.NewBadRequest("at least 2 members are required")
	}
	seen := map[string]struct{}{}
	for i, m := range r.Members {
		if m.ServiceId == "" {
			return exception.NewBadRequest("members[%d].service_id is required", i)
		}
		if m.LaneId == "" {
			return exception.NewBadRequest("members[%d].lane_id is required", i)
		}
		key := m.ServiceId + "\x00" + m.LaneId
		if _, ok := seen[key]; ok {
			return exception.NewBadRequest("duplicate member: service_id=%s lane_id=%s", m.ServiceId, m.LaneId)
		}
		seen[key] = struct{}{}
	}
	if err := ValidateEntryMember(r.EntryServiceId, r.EntryLaneId, r.Members); err != nil {
		return err
	}
	return nil
}

func ValidateMemberLaneUnits(sessionType releasesession.SESSION_TYPE, units []*deployunit.DeployUnit) error {
	return releasesession.ValidateSessionLane(sessionType, units)
}
