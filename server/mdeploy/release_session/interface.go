package releasesession

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

const APP_NAME = "release_session"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// InspectGrayLink 诊断灰度链路（只读）：是否可测、阻塞项与排障提示。
	InspectGrayLink(ctx context.Context, sessionID, namespace string) (*GrayLinkDiagnosis, error)
	CreateReleaseSession(context.Context, *CreateReleaseSessionRequest) (*ReleaseSession, error)
	QueryReleaseSession(context.Context, *QueryReleaseSessionRequest) (*types.Set[*ReleaseSession], error)
	DescribeReleaseSession(context.Context, *DescribeReleaseSessionRequest) (*ReleaseSession, error)
	ExecuteSessionAction(context.Context, *ExecuteSessionActionRequest) (*SessionActionResult, error)
	CompleteReleaseSession(context.Context, *CompleteReleaseSessionRequest) (*ReleaseSession, error)
	CancelReleaseSession(context.Context, *CancelReleaseSessionRequest) (*ReleaseSession, error)
	FailReleaseSession(context.Context, *FailReleaseSessionRequest) (*ReleaseSession, error)
	// RollbackReleaseSession 办结后回开场基线（completed|rollback_failed → rolling_back → rolled_back）。
	// 误标 rolled_back 但接流相对基线仍有 Diff 时，先降为 rollback_failed 再执行。
	RollbackReleaseSession(context.Context, *RollbackReleaseSessionRequest) (*ReleaseSession, error)
	ValidateReleaseSessionComplete(context.Context, *CompleteReleaseSessionRequest) error
	ReleaseHeldGrayUnit(ctx context.Context, namespace, sessionID, operator string) error
	// SyncBlueGreenWeightsAfterDeploy 部署成功后按 Ready 同步蓝绿网关权重（无会话或非蓝绿则 no-op）。
	SyncBlueGreenWeightsAfterDeploy(ctx context.Context, namespace, releaseSessionID, operator string) error
	DescribeAdmit(context.Context, string, string) (*AdmitForm, error)
	SaveAdmit(context.Context, *SaveAdmitRequest) (*AdmitForm, error)
	MarkDeleteAdmit(context.Context, string, string) (*AdmitForm, error)
	SyncAdmit(context.Context, string, string) (*gateway.AdmitSyncResult, error)
	// SyncGraySlotFromAdmit 插件确认这条会话的规则已生效后，按标签安装临时槽。已经装过则不再改路由。
	SyncGraySlotFromAdmit(context.Context, string, string) error
	// ClearGraySlot 插件确认规则已删除后，撤掉按标签选择临时槽的路由。
	ClearGraySlot(context.Context, string, string) error
}

func NewCreateReleaseSessionRequest() *CreateReleaseSessionRequest {
	return &CreateReleaseSessionRequest{}
}

type CreateReleaseSessionRequest struct {
	CreateReleaseSessionSpec
	// SharedReleaseTag 多会话共用染色主键。全链路 Program 传入；预发开执行传入 stage.chain_tag_pre。
	// 非空时原样写入 Progress.ReleaseTag，不按 session id 再生成。
	SharedReleaseTag string `json:"shared_release_tag,omitempty" gorm:"-" description:"SharedReleaseTag 多会话共用染色主键"`
	ReleaseProgramId string `json:"release_program_id,omitempty" gorm:"-" description:"release program id（Id）"`
	// RequiredPhases 发版单环境抄下的会话阶段，写入 Progress，不单独落列。
	RequiredPhases []string `json:"required_phases,omitempty" gorm:"-"`
	// FormalSessionType 正式方式。当前阶段不是正式时，SessionType 仍按阶段覆盖。
	FormalSessionType string `json:"formal_session_type,omitempty" gorm:"-"`
}

func (r *CreateReleaseSessionRequest) Validate() error { return r.CreateReleaseSessionSpec.Validate() }
func (r *CreateReleaseSessionRequest) Normalize()      { r.CreateReleaseSessionSpec.Normalize() }

func NewQueryReleaseSessionRequest() *QueryReleaseSessionRequest {
	return &QueryReleaseSessionRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryReleaseSessionRequest struct {
	*request.PageRequest
	Namespace      string         `json:"namespace" form:"namespace" description:"所属空间 code"`
	ServiceId      string         `json:"service_id" form:"service_id" description:"服务 Id"`
	EnvironmentId  string         `json:"environment_id" form:"environment_id" description:"环境 Id"`
	LaneId         string         `json:"lane_id" form:"lane_id" description:"泳道 Id"`
	DeployUnitId   string         `json:"deploy_unit_id" form:"deploy_unit_id" description:"直发会话绑定的部署单元 Id"`
	PipelineTaskId string         `json:"pipeline_task_id" form:"pipeline_task_id" description:"流水线运行 Id"`
	SessionType    SESSION_TYPE   `json:"session_type" form:"session_type" description:"会话类型"`
	Status         SESSION_STATUS `json:"status" form:"status" description:"状态"`
	ActiveOnly     bool           `json:"active_only" form:"active_only" description:"仅进行中/等待操作"`
	Keywords       string         `json:"keywords" form:"keywords" description:"关键词"`
}

type DescribeReleaseSessionRequest struct {
	ReleaseSessionId string `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeReleaseSessionRequest) Validate() error {
	if strings.TrimSpace(r.ReleaseSessionId) == "" {
		return exception.NewBadRequest("release_session_id is required")
	}
	return nil
}

type ExecuteSessionActionRequest struct {
	ReleaseSessionId string         `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string         `json:"-"`
	Operator         string         `json:"-"`
	Action           SESSION_ACTION `json:"action" validate:"required" description:"动作"`
	SessionActionSpec
}

func (r *ExecuteSessionActionRequest) Validate() error {
	if strings.TrimSpace(r.ReleaseSessionId) == "" {
		return exception.NewBadRequest("release_session_id is required")
	}
	if r.Action == "" {
		return exception.NewBadRequest("action is required")
	}
	return nil
}

func (r *ExecuteSessionActionRequest) Normalize() {
	r.SessionActionSpec.Normalize()
}

type CompleteReleaseSessionRequest struct {
	ReleaseSessionId string `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark" description:"备注"`
}

func (r *CompleteReleaseSessionRequest) Validate() error { return validator.Validate(r) }

type CancelReleaseSessionRequest struct {
	ReleaseSessionId string `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark" description:"备注"`
}

func (r *CancelReleaseSessionRequest) Validate() error { return validator.Validate(r) }

type FailReleaseSessionRequest struct {
	ReleaseSessionId string `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark" description:"备注"`
}

func (r *FailReleaseSessionRequest) Validate() error { return validator.Validate(r) }

type RollbackReleaseSessionRequest struct {
	ReleaseSessionId string `json:"release_session_id" validate:"required" description:"发布会话 Id"`
	Namespace        string `json:"-"`
	Operator         string `json:"-"`
	Remark           string `json:"remark" description:"备注"`
}

func (r *RollbackReleaseSessionRequest) Validate() error { return validator.Validate(r) }
