package trigger

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "trigger"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreatePolicy(ctx context.Context, req *CreatePolicyRequest) (*Policy, error)
	UpdatePolicy(ctx context.Context, req *UpdatePolicyRequest) (*Policy, error)
	DeletePolicy(ctx context.Context, req *DeletePolicyRequest) error
	DescribePolicy(ctx context.Context, req *DescribePolicyRequest) (*Policy, error)
	QueryPolicy(ctx context.Context, req *QueryPolicyRequest) (*types.Set[*Policy], error)

	HandleWebhook(ctx context.Context, req *HandleWebhookRequest) (*HandleWebhookResponse, error)
	ManualTrigger(ctx context.Context, req *ManualTriggerRequest) (*TriggerRecord, error)
	// FirePolicy 按策略派发（Cron / 内部调用）；ManualTrigger 为其薄封装。
	FirePolicy(ctx context.Context, req *FirePolicyRequest) (*TriggerRecord, error)
	// RetryTriggerRecord 对 failed / unmatched 记录重新匹配并派发（不新建幂等键）。
	RetryTriggerRecord(ctx context.Context, req *RetryTriggerRecordRequest) (*TriggerRecord, error)

	DescribeTriggerRecord(ctx context.Context, req *DescribeTriggerRecordRequest) (*TriggerRecord, error)
	QueryTriggerRecord(ctx context.Context, req *QueryTriggerRecordRequest) (*types.Set[*TriggerRecord], error)
}

type CreatePolicyRequest struct {
	Creator       string         `json:"creator,omitempty" description:"creator"`
	Namespace     string         `json:"namespace,omitempty" description:"所属空间 code"`
	EventProvider EVENT_PROVIDER `json:"event_provider" description:"事件提供方"`
	PolicySpec
}

func (r *CreatePolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	if strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("name required")
	}
	if err := r.EventProvider.Validate(); err != nil {
		return exception.NewBadRequest("%s", err.Error())
	}
	if strings.TrimSpace(r.PipelineTemplateID) == "" {
		return exception.NewBadRequest("pipeline_template_id required")
	}
	if strings.TrimSpace(string(r.EventType)) == "" {
		return exception.NewBadRequest("event_type required")
	}
	ApplyPolicySpecBoolDefaultsForCreate(&r.PolicySpec)
	r.ServiceIds = NormalizedPolicyServiceIDs(r.ServiceIds)
	if len(r.ServiceIds) == 0 {
		return exception.NewBadRequest("service_ids required")
	}
	return nil
}

type UpdatePolicyRequest struct {
	Id            string         `json:"id" description:"资源 Id"`
	Namespace     string         `json:"namespace,omitempty" description:"所属空间 code"`
	EventProvider EVENT_PROVIDER `json:"event_provider" description:"事件提供方"`
	PolicySpec
}

func (r *UpdatePolicyRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	if strings.TrimSpace(r.Namespace) == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	if err := r.EventProvider.Validate(); err != nil {
		return exception.NewBadRequest("%s", err.Error())
	}
	if strings.TrimSpace(r.PipelineTemplateID) == "" {
		return exception.NewBadRequest("pipeline_template_id required")
	}
	r.ServiceIds = NormalizedPolicyServiceIDs(r.ServiceIds)
	if len(r.ServiceIds) == 0 {
		return exception.NewBadRequest("service_ids required")
	}
	return nil
}

type DeletePolicyRequest struct {
	Id        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
}

type DescribePolicyRequest struct {
	Id           string `json:"id" description:"资源 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	WithTemplate bool   `json:"with_template" form:"with_template" description:"是否附带模板"`
	WithServices bool   `json:"with_services" form:"with_services" description:"是否附带绑定服务摘要"`
}

type QueryPolicyRequest struct {
	*request.PageRequest
	Namespace          string         `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords           string         `json:"keywords" form:"keywords" description:"关键词"`
	EventProvider      EVENT_PROVIDER `json:"event_provider" form:"event_provider" description:"事件提供方"`
	PipelineTemplateID string         `json:"pipeline_template_id" form:"pipeline_template_id" description:"流水线模板 Id"`
	ServiceId          string         `json:"service_id" form:"service_id" description:"按绑定服务 Id 筛选"`
	Enabled            *bool          `json:"enabled" form:"enabled" description:"是否启用"`
	WithTemplate       bool           `json:"with_template" form:"with_template" description:"是否附带模板摘要"`
	WithServices       bool           `json:"with_services" form:"with_services" description:"是否附带绑定服务摘要"`
}

func NewQueryPolicyRequest() *QueryPolicyRequest {
	return &QueryPolicyRequest{PageRequest: request.NewDefaultPageRequest()}
}

type HandleWebhookRequest struct {
	Provider  EVENT_PROVIDER       `json:"provider"`
	Namespace string               `json:"namespace" description:"所属空间 code"`
	AppId     string               `json:"app_id" description:"应用 Id"`
	Headers   map[string][]string  `json:"headers,omitempty"`
	Body      []byte               `json:"-"`
}

type HandleWebhookResponse struct {
	Record  *TriggerRecord   `json:"record" description:"主记录（首条）"`
	Records []*TriggerRecord `json:"records,omitempty" description:"全部派发记录（monorepo 多服务 fan-out）"`
	Matched bool             `json:"matched" description:"是否至少匹配一条策略"`
}

type ManualTriggerRequest struct {
	PolicyId    string         `json:"policy_id" description:"触发策略 Id"`
	Namespace   string         `json:"namespace" description:"所属空间 code"`
	TriggerUser string         `json:"trigger_user,omitempty" description:"触发人（可服务端注入）"`
	EventParams map[string]any `json:"event_params,omitempty" description:"事件参数，合并进运行上下文"`
	AppId       string         `json:"app_id,omitempty" description:"应用 Id（可选覆盖）"`
	// ServiceId 服务级策略必填（策略仅绑一个服务时可省略，服务端自动填充）。
	ServiceId string `json:"service_id,omitempty" description:"服务 Id（服务级策略）"`
	Branch    string `json:"branch,omitempty" description:"Git 分支"`
	Tag       string `json:"tag,omitempty" description:"Git Tag"`
	Commit    string `json:"commit,omitempty" description:"Git commit SHA"`
	// EnvName 覆盖模板步骤 agent 环境；空则用模板步骤自带 env_name。
	EnvName string `json:"env_name,omitempty" description:"覆盖 Agent 环境名；空则用模板步骤配置"`
}

func (r *ManualTriggerRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id required")
	}
	return nil
}

// FirePolicyRequest 按策略直接派发（Cron 挂 Policy 等）。
type FirePolicyRequest struct {
	PolicyId    string         `json:"policy_id" description:"触发策略 Id"`
	Namespace   string         `json:"namespace" description:"所属空间 code"`
	TriggerUser string         `json:"trigger_user,omitempty" description:"触发人"`
	TriggerType TRIGGER_TYPE   `json:"trigger_type,omitempty" description:"触发类型；默认 manual"`
	EventParams map[string]any `json:"event_params,omitempty" description:"事件参数"`
	AppId       string         `json:"app_id,omitempty"`
	ServiceId   string         `json:"service_id,omitempty" description:"服务 Id（服务级策略）"`
	Branch      string         `json:"branch,omitempty"`
	Tag         string         `json:"tag,omitempty"`
	Commit      string         `json:"commit,omitempty"`
	EnvName     string         `json:"env_name,omitempty"`
	// ExtraLabels 写入流水线 labels（如 cron_schedule_id）。
	ExtraLabels map[string]string `json:"extra_labels,omitempty"`
}

func (r *FirePolicyRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.PolicyId) == "" {
		return exception.NewBadRequest("policy_id required")
	}
	if r.TriggerType == "" {
		r.TriggerType = TRIGGER_TYPE_MANUAL
	}
	return nil
}

type DescribeTriggerRecordRequest struct {
	Id        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
	// WithRefs 填充 match_policy / pipeline_template / pipeline_task 摘要（默认 true）
	WithRefs *bool `json:"with_refs,omitempty" form:"with_refs" description:"是否填充关联对象摘要"`
}

func (r *DescribeTriggerRecordRequest) WithRefsValue() bool {
	if r == nil || r.WithRefs == nil {
		return true
	}
	return *r.WithRefs
}

type RetryTriggerRecordRequest struct {
	Id        string `json:"id" description:"触发记录 Id"`
	Namespace string `json:"namespace" description:"所属空间 code"`
}

func (r *RetryTriggerRecordRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	return nil
}

type QueryTriggerRecordRequest struct {
	*request.PageRequest
	Namespace     string                 `json:"namespace" form:"namespace" description:"所属空间 code"`
	PolicyId      string                 `json:"match_policy_id" form:"match_policy_id" description:"match policy Id"`
	Status        TRIGGER_RECORD_STATUS  `json:"status" form:"status" description:"状态"`
	EventProvider EVENT_PROVIDER         `json:"event_provider" form:"event_provider" description:"事件提供方"`
	AppId         string                 `json:"app_id" form:"app_id" description:"应用 Id"`
	TriggerType   TRIGGER_TYPE           `json:"trigger_type" form:"trigger_type"`
	// WithRefs 列表是否填充关联对象摘要（默认 false）
	WithRefs bool `json:"with_refs" form:"with_refs" description:"是否填充关联对象摘要"`
}

func NewQueryTriggerRecordRequest() *QueryTriggerRecordRequest {
	return &QueryTriggerRecordRequest{PageRequest: request.NewDefaultPageRequest()}
}
