package deploycontrol

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "deploy_control"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// Policy
	EnsureDeployPolicy(context.Context, *EnsureDeployPolicyRequest) (*DeployPolicy, error)
	UpdateDeployPolicy(context.Context, *UpdateDeployPolicyRequest) (*DeployPolicy, error)
	QueryDeployPolicy(context.Context, *QueryDeployPolicyRequest) (*types.Set[*DeployPolicy], error)
	DescribeDeployPolicy(context.Context, *DescribeDeployPolicyRequest) (*DeployPolicy, error)
	DescribeEffectivePolicy(context.Context, *DescribeEffectivePolicyRequest) (*DeployPolicy, error)
	DeleteDeployPolicy(context.Context, *DeleteDeployPolicyRequest) (*DeployPolicy, error)

	// Window
	CreateDeployWindow(context.Context, *CreateDeployWindowRequest) (*DeployWindow, error)
	UpdateDeployWindow(context.Context, *UpdateDeployWindowRequest) (*DeployWindow, error)
	QueryDeployWindow(context.Context, *QueryDeployWindowRequest) (*types.Set[*DeployWindow], error)
	DescribeDeployWindow(context.Context, *DescribeDeployWindowRequest) (*DeployWindow, error)
	DeleteDeployWindow(context.Context, *DeleteDeployWindowRequest) (*DeployWindow, error)

	// Evaluate
	Evaluate(context.Context, *EvaluateRequest) (*EvaluateResult, error)

	// Breakglass 审计
	QueryBreakglassEvents(context.Context, *QueryBreakglassEventsRequest) (*types.Set[*BreakglassEvent], error)
	DescribeBreakglassEvent(context.Context, *DescribeBreakglassEventRequest) (*BreakglassEvent, error)
	ReviewBreakglassEvent(context.Context, *ReviewBreakglassEventRequest) (*BreakglassEvent, error)
}

// ---- Policy ----

type EnsureDeployPolicyRequest struct {
	CreateBy string `json:"create_by" description:"创建人"`
	CreateDeployPolicySpec
}

func (r *EnsureDeployPolicyRequest) Validate() error { return r.CreateDeployPolicySpec.Validate() }
func (r *EnsureDeployPolicyRequest) Normalize() {
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.CreateDeployPolicySpec.Normalize()
}

type UpdateDeployPolicyRequest struct {
	PolicyId string `json:"policy_id" validate:"required" description:"policy Id"`
	CreateDeployPolicySpec
}

func (r *UpdateDeployPolicyRequest) Validate() error {
	if strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id is required")
	}
	return r.CreateDeployPolicySpec.Validate()
}
func (r *UpdateDeployPolicyRequest) Normalize() {
	r.PolicyId = strings.TrimSpace(r.PolicyId)
	r.CreateDeployPolicySpec.Normalize()
}

func NewQueryDeployPolicyRequest() *QueryDeployPolicyRequest {
	return &QueryDeployPolicyRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryDeployPolicyRequest struct {
	*request.PageRequest
	ScopeType SCOPE_TYPE `json:"scope_type" form:"scope_type" description:"作用域类型"`
	ScopeRef  string     `json:"scope_ref" form:"scope_ref" description:"作用域引用"`
	Enabled   *bool      `json:"enabled" form:"enabled" description:"是否启用"`
	Keywords  string     `json:"keywords" form:"keywords" description:"关键词"`
}

type DescribeDeployPolicyRequest struct {
	PolicyId string `json:"policy_id" validate:"required" description:"policy Id"`
}

func (r *DescribeDeployPolicyRequest) Validate() error {
	if strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id is required")
	}
	return nil
}

type DescribeEffectivePolicyRequest struct {
	EnvironmentId string `json:"environment_id" form:"environment_id" validate:"required" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func (r *DescribeEffectivePolicyRequest) Validate() error {
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}
func (r *DescribeEffectivePolicyRequest) Normalize() {
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

type DeleteDeployPolicyRequest struct {
	PolicyId string `json:"policy_id" validate:"required" description:"policy Id"`
}

func (r *DeleteDeployPolicyRequest) Validate() error {
	if strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id is required")
	}
	return nil
}

// ---- Window ----

type CreateDeployWindowRequest struct {
	CreateBy string `json:"create_by" description:"创建人"`
	CreateDeployWindowSpec
}

func (r *CreateDeployWindowRequest) Validate() error { return r.CreateDeployWindowSpec.Validate() }
func (r *CreateDeployWindowRequest) Normalize() {
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.CreateDeployWindowSpec.Normalize()
}

type UpdateDeployWindowRequest struct {
	WindowId string `json:"window_id" validate:"required" description:"window Id"`
	CreateDeployWindowSpec
}

func (r *UpdateDeployWindowRequest) Validate() error {
	if strings.TrimSpace(r.WindowId) == "" {
		return exception.NewBadRequest("window_id is required")
	}
	return r.CreateDeployWindowSpec.Validate()
}
func (r *UpdateDeployWindowRequest) Normalize() {
	r.WindowId = strings.TrimSpace(r.WindowId)
	r.CreateDeployWindowSpec.Normalize()
}

func NewQueryDeployWindowRequest() *QueryDeployWindowRequest {
	return &QueryDeployWindowRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryDeployWindowRequest struct {
	*request.PageRequest
	Kind      WINDOW_KIND `json:"kind" form:"kind" description:"类型/形态"`
	ScopeType SCOPE_TYPE  `json:"scope_type" form:"scope_type" description:"作用域类型"`
	ScopeRef  string      `json:"scope_ref" form:"scope_ref" description:"作用域引用"`
	Enabled   *bool       `json:"enabled" form:"enabled" description:"是否启用"`
	Keywords  string      `json:"keywords" form:"keywords" description:"关键词"`
	// ActiveOnly 只返回当前时间命中的窗口
	ActiveOnly bool `json:"active_only" form:"active_only" description:"ActiveOnly 只返回当前时间命中的窗口"`
}

type DescribeDeployWindowRequest struct {
	WindowId string `json:"window_id" validate:"required" description:"window Id"`
}

func (r *DescribeDeployWindowRequest) Validate() error {
	if strings.TrimSpace(r.WindowId) == "" {
		return exception.NewBadRequest("window_id is required")
	}
	return nil
}

type DeleteDeployWindowRequest struct {
	WindowId string `json:"window_id" validate:"required" description:"window Id"`
}

func (r *DeleteDeployWindowRequest) Validate() error {
	if strings.TrimSpace(r.WindowId) == "" {
		return exception.NewBadRequest("window_id is required")
	}
	return nil
}

// ---- Evaluate ----

type EvaluateRequest struct {
	Namespace        string        `json:"namespace" description:"所属空间 code"`
	DeployUnitId     string        `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	EnvironmentId    string        `json:"environment_id" description:"环境 Id；空则从单元推断"`
	Strategy         string        `json:"strategy" description:"发布策略提示（可选）"`
	Source           DEPLOY_SOURCE `json:"source" description:"来源：direct|blueprint|application_release|breakglass|operate"`
	BlueprintRunId   string        `json:"blueprint_run_id" description:"蓝图运行 Id（来源为蓝图时）"`
	BreakglassReason string        `json:"breakglass_reason" description:"破窗原因；封网/窗口外强制放行时填写"`
	Operator         string        `json:"operator" description:"操作人（可服务端注入）"`
	// RecordBreakglass 为 true 且放行破窗时写审计事件（CreateServiceDeploy 路径使用）
	RecordBreakglass bool `json:"-"`
}

func (r *EvaluateRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	return nil
}

func (r *EvaluateRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Strategy = strings.TrimSpace(r.Strategy)
	r.Source = DEPLOY_SOURCE(strings.TrimSpace(string(r.Source)))
	if r.Source == "" {
		r.Source = DEPLOY_SOURCE_DIRECT
	}
	r.BlueprintRunId = strings.TrimSpace(r.BlueprintRunId)
	r.BreakglassReason = strings.TrimSpace(r.BreakglassReason)
	r.Operator = strings.TrimSpace(r.Operator)
}

// ---- Breakglass ----

type BreakglassEvent struct {
	Id              string `json:"id" description:"事件 Id"`
	Time            string `json:"time" description:"发生时间"`
	Namespace       string `json:"namespace" description:"所属空间"`
	Operator        string `json:"operator" description:"操作人"`
	DeployUnitId    string `json:"deploy_unit_id" description:"部署单元 Id"`
	DeployUnitName  string `json:"deploy_unit_name" description:"部署单元名称"`
	EnvironmentId   string `json:"environment_id" description:"环境 Id"`
	EnvironmentName string `json:"environment_name" description:"环境名称"`
	Strategy        string `json:"strategy" description:"部署策略"`
	PolicyId        string `json:"policy_id" description:"命中策略 Id"`
	Reason          string `json:"reason" description:"破窗原因"`
	Message         string `json:"message" description:"摘要信息"`
	Detail          string `json:"detail" description:"详情"`
	ReviewedAt      string `json:"reviewed_at,omitempty" description:"审阅时间"`
	ReviewedBy      string `json:"reviewed_by,omitempty" description:"审阅人"`
	ReviewNote      string `json:"review_note,omitempty" description:"审阅备注"`
}

func NewQueryBreakglassEventsRequest() *QueryBreakglassEventsRequest {
	return &QueryBreakglassEventsRequest{PageRequest: request.NewDefaultPageRequest()}
}

type QueryBreakglassEventsRequest struct {
	*request.PageRequest
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Operator      string `json:"operator" form:"operator" description:"操作人"`
}

type DescribeBreakglassEventRequest struct {
	EventId string `json:"event_id" description:"event Id"`
}

type ReviewBreakglassEventRequest struct {
	EventId  string `json:"event_id" description:"破窗审计事件 Id"`
	Note     string `json:"note" description:"审阅备注"`
	Reviewer string `json:"-"`
}

func (r *ReviewBreakglassEventRequest) Validate() error {
	if strings.TrimSpace(r.EventId) == "" {
		return exception.NewBadRequest("event_id is required")
	}
	r.Note = strings.TrimSpace(r.Note)
	r.Reviewer = strings.TrimSpace(r.Reviewer)
	if r.Reviewer == "" {
		return exception.NewBadRequest("reviewer is required")
	}
	return nil
}
