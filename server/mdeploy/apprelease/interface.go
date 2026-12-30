package apprelease

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "application_release"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateApplicationRelease(context.Context, *CreateApplicationReleaseRequest) (*ApplicationRelease, error)
	QueryApplicationRelease(context.Context, *QueryApplicationReleaseRequest) (*types.Set[*ApplicationRelease], error)
	DescribeApplicationRelease(context.Context, *DescribeApplicationReleaseRequest) (*ApplicationReleaseDetail, error)
	StartApplicationRelease(context.Context, *StartApplicationReleaseRequest) (*ApplicationRelease, error)
	UpdateApplicationRelease(context.Context, *UpdateApplicationReleaseRequest) (*ApplicationRelease, error)
	BindStageArtifacts(context.Context, *BindStageArtifactsRequest) (*ApplicationRelease, error)
	CaptureBaseline(context.Context, *CaptureBaselineRequest) (*ApplicationRelease, error)
	OpenExecution(context.Context, *OpenExecutionRequest) (*ApplicationReleaseDetail, error)
	RequestPromote(context.Context, *RequestPromoteRequest) (*ApplicationReleaseDetail, error)
	AdvanceStage(context.Context, *AdvanceStageRequest) (*ApplicationRelease, error)
	RetreatStage(context.Context, *RetreatStageRequest) (*ApplicationRelease, error)
	SetStageTracks(context.Context, *SetStageTracksRequest) (*ApplicationRelease, error)
	ReadStageTracks(context.Context, *StageTracksRequest) (*StageTracksView, error)
	DecideStageTrack(context.Context, *DecideStageTrackRequest) (*ApplicationRelease, error)
	RunStageTrack(context.Context, *RunStageTrackRequest) (*ApplicationRelease, error)
	AttachTrackReport(context.Context, *AttachTrackReportRequest) (*ApplicationRelease, error)
	TrackReportFileURL(context.Context, *TrackReportFileURLRequest) (*TrackReportFileURLResponse, error)
	AdmitStage(context.Context, *AdmitStageRequest) (*ApplicationRelease, error)
	RejectStageAdmission(context.Context, *RejectStageAdmissionRequest) (*ApplicationRelease, error)
	RequestAdmission(context.Context, *RequestAdmissionRequest) (*ApplicationRelease, error)
	AdmitApprovalTicket(context.Context, *DecideApprovalTicketRequest) (*ApplicationRelease, error)
	RejectApprovalTicket(context.Context, *DecideApprovalTicketRequest) (*ApplicationRelease, error)
	WebhookDecideApprovalTicket(context.Context, *WebhookDecideApprovalRequest) (*ApplicationRelease, error)
	DescribeApprovalTicket(context.Context, *DescribeApprovalTicketRequest) (*ApprovalTicket, error)
	QueryApprovalTicket(context.Context, *QueryApprovalTicketRequest) (*types.Set[*ApprovalTicket], error)
	CloseApplicationRelease(context.Context, *CloseApplicationReleaseRequest) (*ApplicationRelease, error)
	CreateRemediation(context.Context, *CreateRemediationRequest) (*ReleaseRemediation, error)
	RollbackRemediationMember(context.Context, *RollbackRemediationMemberRequest) (*ReleaseRemediation, error)
	CompleteRemediation(context.Context, *CompleteRemediationRequest) (*ReleaseRemediation, error)
	DescribeRemediation(context.Context, *DescribeRemediationRequest) (*ReleaseRemediation, error)
	Catalog(context.Context) (*ApplicationReleaseCatalog, error)
	SuggestTargetPath(context.Context, *SuggestTargetPathRequest) (*SuggestTargetPathResult, error)
	VisibleEnvironments(context.Context, *VisibleEnvironmentsRequest) (*VisibleEnvironmentSet, error)
	CDReadiness(context.Context, *CDReadinessRequest) (*CDReadinessSet, error)
	InitStagePreRelease(context.Context, *InitStagePreReleaseRequest) (*InitStagePreReleaseResult, error)
	ExportComplianceEvidence(context.Context, *ExportComplianceEvidenceRequest) (*ComplianceEvidencePackage, error)
}

type CreateApplicationReleaseRequest struct {
	CreateApplicationReleaseSpec
}

func (r *CreateApplicationReleaseRequest) Validate() error {
	r.Normalize()
	return r.CreateApplicationReleaseSpec.Validate()
}

type QueryApplicationReleaseRequest struct {
	*request.PageRequest
	Namespace     string           `json:"namespace" form:"namespace"`
	ApplicationId string           `json:"application_id" form:"application_id"`
	Status        []RELEASE_STATUS `json:"status" form:"status"`
	PathProfile   PATH_PROFILE     `json:"path_profile" form:"path_profile"`
	Keywords      string           `json:"keywords" form:"keywords"`
}

func NewQueryApplicationReleaseRequest() *QueryApplicationReleaseRequest {
	return &QueryApplicationReleaseRequest{PageRequest: request.NewDefaultPageRequest()}
}

type DescribeApplicationReleaseRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	// StageKey 焦点阶段（前端当前在看的那个）。只影响**验证轨**下发范围：
	// 只有这个阶段带 tracks，避免把非焦点阶段的运行历史（实测单阶段 174.8KB ✗）白传。
	// 留空 ⇒ 用发版单自己的 current_stage_key；传了不存在的阶段 ⇒ 同样回落并回显实际生效值。
	StageKey string `json:"stage_key"`
}

func (r *DescribeApplicationReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	return nil
}

// StageTracksRequest 读某阶段的验证轨。
//
// 默认（IncludeHistory=false）返回**与详情同一套折叠规则**的结果 ✓（每个主体最新一条未作废运行），
// 供前端切焦点时按需补这一阶段；IncludeHistory=true 返回完整追加记录（含作废轮次），
// 供「历次运行」回看（设计 §570「旧运行只供回看」✓）。
type StageTracksRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	StageKey             string `json:"stage_key" validate:"required"`
	IncludeHistory       bool   `json:"include_history"`
	Namespace            string `json:"namespace"`
}

func (r *StageTracksRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

type StartApplicationReleaseRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	Operator             string `json:"-"`
}

func (r *StartApplicationReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	return nil
}

// UpdateApplicationReleaseRequest 更新发版单（draft 可改成员/路径；in_progress 仅展示字段）
type UpdateApplicationReleaseRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`

	Name           *string       `json:"name,omitempty"`
	ReleaseVersion *string       `json:"release_version,omitempty"`
	ChangeRef      *string       `json:"change_ref,omitempty"`
	ChangeKind     *CHANGE_KIND  `json:"change_kind,omitempty"`
	Remark         *string       `json:"remark,omitempty"`
	IncidentRef    *string       `json:"incident_ref,omitempty"`
	PathProfile    *PATH_PROFILE `json:"path_profile,omitempty"`

	// 以下仅 draft：非 nil 则整表替换
	Members    *[]ReleaseMember  `json:"members,omitempty"`
	TargetPath *[]TargetPathItem `json:"target_path,omitempty"`

	Operator string `json:"-"`
}

func (r *UpdateApplicationReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if r.Members != nil {
		if len(*r.Members) == 0 {
			return exception.NewBadRequest("members cannot be empty")
		}
		for _, m := range *r.Members {
			if strings.TrimSpace(m.ServiceId) == "" {
				return exception.NewBadRequest("member.service_id is required")
			}
		}
	}
	if r.TargetPath != nil {
		if len(*r.TargetPath) == 0 {
			return exception.NewBadRequest("target_path cannot be empty")
		}
		for _, p := range *r.TargetPath {
			if strings.TrimSpace(p.EnvironmentId) == "" {
				return exception.NewBadRequest("target_path.environment_id is required")
			}
		}
	}
	return nil
}

type BindStageArtifactsRequest struct {
	ApplicationReleaseId string           `json:"application_release_id" validate:"required"`
	Namespace            string           `json:"namespace"`
	StageKey             string           `json:"stage_key" validate:"required"`
	Bindings             []ServiceBinding `json:"bindings"`
	// AutoLatest 为 true 时由服务端选取当前环境最新 available 制品。
	// 若同时带 ServiceId，则只绑定该成员（合并进现有 bindings）；否则绑定全部成员。
	AutoLatest bool   `json:"auto_latest"`
	ServiceId  string `json:"service_id,omitempty"`
	Operator   string `json:"-"`
}

func (r *BindStageArtifactsRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	if strings.TrimSpace(r.ServiceId) != "" {
		if !r.AutoLatest && len(r.Bindings) == 0 {
			return exception.NewBadRequest("service_id requires auto_latest=true or bindings")
		}
		return nil
	}
	if !r.AutoLatest && len(r.Bindings) == 0 {
		return exception.NewBadRequest("bindings is required (or set auto_latest=true)")
	}
	return nil
}

type CaptureBaselineRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	// ServiceId 非空时只采集/刷新该成员基线并合并进 stage.baseline.members。
	ServiceId    string `json:"service_id,omitempty"`
	ForceRefresh bool   `json:"force_refresh"`
	Operator     string `json:"-"`
}

func (r *CaptureBaselineRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

type OpenExecutionMemberSpec struct {
	ServiceId string `json:"service_id"`
	LaneId    string `json:"lane_id"`
	Order     int    `json:"order,omitempty"`
	Phase     string `json:"phase,omitempty"`
}

type OpenExecutionRequest struct {
	ApplicationReleaseId string                    `json:"application_release_id" validate:"required"`
	Namespace            string                    `json:"namespace"`
	StageKey             string                    `json:"stage_key" validate:"required"`
	ExecutionMode        EXECUTION_MODE            `json:"execution_mode"`
	SessionType          string                    `json:"session_type,omitempty"`
	LaneId               string                    `json:"lane_id,omitempty"`    // full_link 共用泳道（Members 未填 lane 时）
	ServiceId            string                    `json:"service_id,omitempty"` // single 模式
	EntryServiceId       string                    `json:"entry_service_id,omitempty"`
	EntryLaneId          string                    `json:"entry_lane_id,omitempty"`
	Members              []OpenExecutionMemberSpec `json:"members,omitempty"` // full_link；空则用阶段绑定 + LaneId
	// Force：阶段已有执行引用时废弃旧 ref 再开（默认不 Cancel 旧 Session/Program；见 DESIGN §17.2）
	Force bool `json:"force,omitempty"`
	// CancelAbandoned：配合 force，尽力 Cancel 旧 Session/Program（失败不阻断新开）
	CancelAbandoned bool `json:"cancel_abandoned,omitempty"`
	// ReleasePhase 环境内的发布阶段。旧单没有阶段列表时留空。
	ReleasePhase string `json:"release_phase,omitempty"`
	Operator     string `json:"-"`
}

func (r *OpenExecutionRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	if r.ExecutionMode == "" {
		r.ExecutionMode = EXECUTION_MODE_SINGLE
	}
	if r.ExecutionMode != EXECUTION_MODE_SINGLE && r.ExecutionMode != EXECUTION_MODE_FULL_LINK {
		return exception.NewBadRequest("execution_mode must be single or full_link")
	}
	return nil
}

// 晋升模式：logical=同仓库只登记并绑定；physical=跑推送 Job（默认）。
const (
	PROMOTE_MODE_LOGICAL  = "logical"
	PROMOTE_MODE_PHYSICAL = "physical"
)

// RequestPromoteRequest 触发制品晋升（logical 短路径登记，或 physical 流水线推送）
type RequestPromoteRequest struct {
	ApplicationReleaseId string            `json:"application_release_id" validate:"required"`
	Namespace            string            `json:"namespace"`
	StageKey             string            `json:"stage_key" validate:"required"` // 源阶段（已绑定制品）
	TargetStageKey       string            `json:"target_stage_key,omitempty"`    // 默认下一阶段
	Mode                 string            `json:"mode,omitempty"`                // logical|physical；空=physical
	TemplateId           string            `json:"template_id,omitempty"`         // physical：可选；空则回落空间默认晋升模板
	Params               map[string]string `json:"params,omitempty"`
	Operator             string            `json:"-"`
}

func (r *RequestPromoteRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

type RetreatStageRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	Operator             string `json:"-"`
}

func (r *RetreatStageRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

type AdmitStageRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	Operator             string `json:"-"`
}

func (r *AdmitStageRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

type RejectStageAdmissionRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	Remark               string `json:"remark,omitempty"`
	Operator             string `json:"-"`
}

func (r *RejectStageAdmissionRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

// RequestAdmissionRequest 确保阶段有 pending ApprovalTicket
type RequestAdmissionRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	Operator             string `json:"-"`
}

func (r *RequestAdmissionRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

// DecideApprovalTicketRequest builtin Ticket 通过/驳回
type DecideApprovalTicketRequest struct {
	TicketId  string `json:"ticket_id" validate:"required"`
	Namespace string `json:"namespace"`
	Remark    string `json:"remark,omitempty"`
	Operator  string `json:"-"`
}

func (r *DecideApprovalTicketRequest) Validate() error {
	if strings.TrimSpace(r.TicketId) == "" {
		return exception.NewBadRequest("ticket_id is required")
	}
	return nil
}

// WebhookDecideApprovalRequest 外部 OA/自动化回调决裁（免登录，靠空间 webhook secret）
type WebhookDecideApprovalRequest struct {
	TicketId  string                 `json:"ticket_id" validate:"required"`
	Status    APPROVAL_TICKET_STATUS `json:"status" validate:"required"` // approved | rejected
	Remark    string                 `json:"remark,omitempty"`
	DecidedBy string                 `json:"decided_by,omitempty"`
	Secret    string                 `json:"secret,omitempty"` // 也可放 Header
}

func (r *WebhookDecideApprovalRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.TicketId) == "" {
		return exception.NewBadRequest("ticket_id is required")
	}
	switch r.Status {
	case APPROVAL_TICKET_APPROVED, APPROVAL_TICKET_REJECTED:
		return nil
	default:
		return exception.NewBadRequest("status must be approved|rejected")
	}
}

// DescribeApprovalTicketRequest 查询审批单
type DescribeApprovalTicketRequest struct {
	TicketId  string `json:"ticket_id" validate:"required"`
	Namespace string `json:"namespace"`
}

func (r *DescribeApprovalTicketRequest) Validate() error {
	if strings.TrimSpace(r.TicketId) == "" {
		return exception.NewBadRequest("ticket_id is required")
	}
	return nil
}

// QueryApprovalTicketRequest 审批待办/历史列表
type QueryApprovalTicketRequest struct {
	*request.PageRequest
	Namespace            string                   `json:"namespace" form:"namespace"`
	Status               []APPROVAL_TICKET_STATUS `json:"status" form:"status"`
	ApplicationReleaseId string                   `json:"application_release_id" form:"application_release_id"`
	StageKey             string                   `json:"stage_key" form:"stage_key"`
	// Mine=true：仅当前用户可批（approver_roles）的 Ticket；pending 时排除禁自批创建人
	Mine bool `json:"mine" form:"mine"`
}

func NewQueryApprovalTicketRequest() *QueryApprovalTicketRequest {
	return &QueryApprovalTicketRequest{PageRequest: request.NewDefaultPageRequest()}
}

type AdvanceStageRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	MarkPassed           bool   `json:"mark_passed"` // true=本阶段 passed 并切下一焦点；false=仅 verified
	Operator             string `json:"-"`
}

func (r *AdvanceStageRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

// SetStageTracksRequest 整表替换阶段验证轨
type SetStageTracksRequest struct {
	ApplicationReleaseId string              `json:"application_release_id" validate:"required"`
	Namespace            string              `json:"namespace"`
	StageKey             string              `json:"stage_key" validate:"required"`
	Tracks               []ReleaseStageTrack `json:"tracks"`
	Phase                string              `json:"phase,omitempty"`
	Operator             string              `json:"-"`
}

func (r *SetStageTracksRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	return nil
}

// DecideStageTrackRequest 手工决裁单轨
type DecideStageTrackRequest struct {
	ApplicationReleaseId string       `json:"application_release_id" validate:"required"`
	Namespace            string       `json:"namespace"`
	StageKey             string       `json:"stage_key" validate:"required"`
	TrackKey             string       `json:"track_key" validate:"required"`
	Phase                string       `json:"phase,omitempty"`
	Status               TRACK_STATUS `json:"status" validate:"required"`
	Remark               string       `json:"remark,omitempty"`
	Operator             string       `json:"-"`
}

func (r *DecideStageTrackRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	if strings.TrimSpace(r.TrackKey) == "" {
		return exception.NewBadRequest("track_key is required")
	}
	return nil
}

type RunStageTrackRequest struct {
	ApplicationReleaseId string `json:"application_release_id" validate:"required"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key" validate:"required"`
	TrackKey             string `json:"track_key" validate:"required"`
	Phase                string `json:"phase,omitempty"`
	// Rerun 再跑一次。本阶段这条运行已经通过时，普通运行不会再克隆；显式重跑会新开插件任务。
	Rerun bool `json:"rerun,omitempty"`
	// Subject 只重跑这一个主体。空则按整条轨。
	Subject  string `json:"subject,omitempty"`
	Operator string `json:"-"`
}

// AttachTrackReportRequest 套件插件把这一次运行的报告写回发版单。不写制品证据。
type AttachTrackReportRequest struct {
	Namespace      string            `json:"namespace"`
	PipelineTaskId string            `json:"pipeline_task_id"`
	Summary        string            `json:"summary,omitempty"`
	RawRef         string            `json:"raw_ref,omitempty"`
	TargetURL      string            `json:"target_url,omitempty"`
	Cases          []TrackReportCase `json:"cases,omitempty"`
}

func (r *AttachTrackReportRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.PipelineTaskId) == "" {
		return exception.NewBadRequest("pipeline_task_id is required")
	}
	return nil
}

// TrackReportFileURLRequest 打开这一次运行上的报告文件。
type TrackReportFileURLRequest struct {
	ApplicationReleaseId string `json:"application_release_id"`
	Namespace            string `json:"namespace"`
	PipelineTaskId       string `json:"pipeline_task_id"`
}

// TrackReportFileURLResponse 报告文件的短时地址。
type TrackReportFileURLResponse struct {
	URL    string `json:"url"`
	RawRef string `json:"raw_ref"`
}

func (r *RunStageTrackRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	if strings.TrimSpace(r.TrackKey) == "" {
		return exception.NewBadRequest("track_key is required")
	}
	return nil
}

type CloseApplicationReleaseRequest struct {
	ApplicationReleaseId string          `json:"application_release_id" validate:"required"`
	Namespace            string          `json:"namespace"`
	Outcome              RELEASE_OUTCOME `json:"outcome" validate:"required"`
	Operator             string          `json:"-"`
}

func (r *CloseApplicationReleaseRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if r.Outcome == "" {
		return exception.NewBadRequest("outcome is required")
	}
	return nil
}

type CreateRemediationRequest struct {
	ApplicationReleaseId string           `json:"application_release_id" validate:"required"`
	Namespace            string           `json:"namespace"`
	StageKey             string           `json:"stage_key" validate:"required"`
	Mode                 REMEDIATION_MODE `json:"mode"`
	CreateBy             string           `json:"-"`
}

func (r *CreateRemediationRequest) Validate() error {
	if strings.TrimSpace(r.ApplicationReleaseId) == "" {
		return exception.NewBadRequest("application_release_id is required")
	}
	if strings.TrimSpace(r.StageKey) == "" {
		return exception.NewBadRequest("stage_key is required")
	}
	if r.Mode == "" {
		r.Mode = REMEDIATION_MODE_MANUAL
	}
	switch r.Mode {
	case REMEDIATION_MODE_MANUAL, REMEDIATION_MODE_AUTO_BATCH:
		return nil
	default:
		return exception.NewBadRequest("remediation mode must be manual|auto_batch")
	}
}

type RollbackRemediationMemberRequest struct {
	RemediationId string `json:"remediation_id" validate:"required"`
	Namespace     string `json:"namespace"`
	ServiceId     string `json:"service_id" validate:"required"`
	Operator      string `json:"-"`
}

func (r *RollbackRemediationMemberRequest) Validate() error {
	if strings.TrimSpace(r.RemediationId) == "" {
		return exception.NewBadRequest("remediation_id is required")
	}
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	return nil
}

type CompleteRemediationRequest struct {
	RemediationId string `json:"remediation_id" validate:"required"`
	Namespace     string `json:"namespace"`
	Operator      string `json:"-"`
}

func (r *CompleteRemediationRequest) Validate() error {
	if strings.TrimSpace(r.RemediationId) == "" {
		return exception.NewBadRequest("remediation_id is required")
	}
	return nil
}

type DescribeRemediationRequest struct {
	RemediationId string `json:"remediation_id" validate:"required"`
	Namespace     string `json:"namespace"`
}

func (r *DescribeRemediationRequest) Validate() error {
	if strings.TrimSpace(r.RemediationId) == "" {
		return exception.NewBadRequest("remediation_id is required")
	}
	return nil
}

// SuggestTargetPathRequest 按路径档软建议环境序（HotfixPathPolicy · P3）
type SuggestTargetPathRequest struct {
	Namespace   string       `json:"namespace" form:"namespace"`
	PathProfile PATH_PROFILE `json:"path_profile" form:"path_profile"`
}

func (r *SuggestTargetPathRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	p := PATH_PROFILE(strings.TrimSpace(string(r.PathProfile)))
	if p == "" {
		r.PathProfile = PATH_PROFILE_STANDARD
		return nil
	}
	if p != PATH_PROFILE_STANDARD && p != PATH_PROFILE_HOTFIX {
		return exception.NewBadRequest("path_profile must be standard or hotfix")
	}
	r.PathProfile = p
	return nil
}

type VisibleEnvironmentsRequest struct {
	Namespace string `json:"namespace" form:"namespace"`
}

type CDReadinessRequest struct {
	Namespace     string `json:"namespace" form:"namespace"`
	ApplicationId string `json:"application_id" form:"application_id"`
	EnvironmentId string `json:"environment_id" form:"environment_id"`
	ServiceId     string `json:"service_id" form:"service_id"`
	// ServiceIds / EnvironmentIds 是**按需加载**用的多值筛选（逗号分隔，或同名参数重复）：
	// 发版单详情只需要本单 成员服务 × 阶段环境 的就绪 ✓，
	// 不该为整个应用的「服务 × 环境」全量核算 ✗（那是发版单页 3s+ 的主因 ▸ 实测 3.2k 条 SQL）。
	ServiceIds     []string `json:"service_ids,omitempty" form:"service_ids" description:"只算这些服务的就绪"`
	EnvironmentIds []string `json:"environment_ids,omitempty" form:"environment_ids" description:"只算这些环境的就绪"`
}

type InitStagePreReleaseRequest struct {
	ApplicationReleaseId string `json:"application_release_id"`
	Namespace            string `json:"namespace"`
	StageKey             string `json:"stage_key"`
	ServiceId            string `json:"service_id,omitempty"`
	Operator             string `json:"operator,omitempty"`
}

type InitPreReleaseMemberResult struct {
	ServiceId    string `json:"service_id"`
	Kind         string `json:"kind,omitempty" description:"serving|pre|gray"`
	DeployUnitId string `json:"deploy_unit_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Created      bool   `json:"created"`
	Error        string `json:"error,omitempty"`
}

type InitStagePreReleaseResult struct {
	Created int                          `json:"created"`
	Existed int                          `json:"existed"`
	Failed  int                          `json:"failed"`
	Items   []InitPreReleaseMemberResult `json:"items"`
}
