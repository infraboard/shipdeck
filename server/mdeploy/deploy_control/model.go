package deploycontrol

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewDeployPolicy(spec CreateDeployPolicySpec) *DeployPolicy {
	now := time.Now()
	return &DeployPolicy{
		Id:                     uuid.NewString(),
		CreateAt:               now,
		CreateDeployPolicySpec: spec,
	}
}

// DeployPolicy 部署管控策略
type DeployPolicy struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"策略 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy string     `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`

	CreateDeployPolicySpec
}

func (p *DeployPolicy) TableName() string { return "mdeploy_deploy_policies" }
func (p *DeployPolicy) String() string    { return pretty.ToJSON(p) }

type CreateDeployPolicySpec struct {
	ScopeType SCOPE_TYPE `json:"scope_type" gorm:"column:scope_type;type:varchar(32);index;uniqueIndex:uk_policy_scope" validate:"required" description:"作用域类型：environment|env_type|namespace|global"`
	ScopeRef  string     `json:"scope_ref" gorm:"column:scope_ref;type:varchar(128);index;uniqueIndex:uk_policy_scope" description:"作用域引用"`
	Enabled   bool       `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" description:"是否启用"`
	Timezone  string     `json:"timezone" gorm:"column:timezone;type:varchar(64)" description:"时区"`

	DirectDeploy           DIRECT_DEPLOY `json:"direct_deploy" gorm:"column:direct_deploy;type:varchar(16)" validate:"required" description:"直接部署：allow|deny"`
	AllowedStrategies      []string      `json:"allowed_strategies" gorm:"column:allowed_strategies;serializer:json;type:json" description:"允许的部署策略列表"`
	RequirePublishedConfig bool          `json:"require_published_config" gorm:"column:require_published_config;type:bool;default:false" description:"是否要求已发布配置"`

	BreakglassEnabled        bool `json:"breakglass_enabled" gorm:"column:breakglass_enabled;type:bool;default:false" description:"是否允许破窗"`
	BreakglassReasonRequired bool `json:"breakglass_reason_required" gorm:"column:breakglass_reason_required;type:bool;default:true" description:"破窗是否必须填写原因"`

	Remark string `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
}

func (r *CreateDeployPolicySpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	switch r.ScopeType {
	case SCOPE_ENVIRONMENT, SCOPE_ENV_TYPE, SCOPE_NAMESPACE:
		if strings.TrimSpace(r.ScopeRef) == "" {
			return exception.NewBadRequest("scope_ref is required for scope_type=%s", r.ScopeType)
		}
	case SCOPE_GLOBAL:
		// ok
	default:
		return exception.NewBadRequest("invalid scope_type: %s", r.ScopeType)
	}
	switch r.DirectDeploy {
	case DIRECT_DEPLOY_ALLOW, DIRECT_DEPLOY_DENY:
	default:
		return exception.NewBadRequest("direct_deploy must be allow or deny")
	}
	return nil
}

func (r *CreateDeployPolicySpec) Normalize() {
	if r == nil {
		return
	}
	r.ScopeType = SCOPE_TYPE(strings.TrimSpace(string(r.ScopeType)))
	r.ScopeRef = strings.TrimSpace(r.ScopeRef)
	if r.ScopeType == SCOPE_GLOBAL {
		r.ScopeRef = ""
	}
	r.Timezone = strings.TrimSpace(r.Timezone)
	if r.Timezone == "" {
		r.Timezone = DefaultTimezone
	}
	r.DirectDeploy = DIRECT_DEPLOY(strings.TrimSpace(string(r.DirectDeploy)))
	if r.DirectDeploy == "" {
		r.DirectDeploy = DIRECT_DEPLOY_ALLOW
	}
	r.Remark = strings.TrimSpace(r.Remark)
	out := make([]string, 0, len(r.AllowedStrategies))
	for _, s := range r.AllowedStrategies {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	r.AllowedStrategies = out
}

func NewDeployWindow(spec CreateDeployWindowSpec) *DeployWindow {
	now := time.Now()
	return &DeployWindow{
		Id:                     uuid.NewString(),
		CreateAt:               now,
		CreateDeployWindowSpec: spec,
	}
}

// DeployWindow 变更窗口 / 封网
type DeployWindow struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"窗口 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreateBy string     `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`

	CreateDeployWindowSpec
}

func (w *DeployWindow) TableName() string { return "mdeploy_deploy_windows" }
func (w *DeployWindow) String() string    { return pretty.ToJSON(w) }

type CreateDeployWindowSpec struct {
	Kind      WINDOW_KIND `json:"kind" gorm:"column:kind;type:varchar(16);index" validate:"required" description:"窗口类型：deny|allow"`
	ScopeType SCOPE_TYPE  `json:"scope_type" gorm:"column:scope_type;type:varchar(32);index" validate:"required" description:"作用域类型"`
	ScopeRef  string      `json:"scope_ref" gorm:"column:scope_ref;type:varchar(128);index" description:"作用域引用"`
	Enabled   bool        `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" description:"是否启用"`
	Timezone  string      `json:"timezone" gorm:"column:timezone;type:varchar(64)" description:"时区"`

	StartAt time.Time `json:"start_at" gorm:"column:start_at;index" validate:"required" description:"开始时间"`
	EndAt   time.Time `json:"end_at" gorm:"column:end_at;index" validate:"required" description:"结束时间"`

	Reason string `json:"reason" gorm:"column:reason;type:varchar(512)" description:"原因（必填）"`
	Remark string `json:"remark" gorm:"column:remark;type:varchar(512)" description:"备注"`
}

func (r *CreateDeployWindowSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	switch r.Kind {
	case WINDOW_KIND_DENY, WINDOW_KIND_ALLOW:
	default:
		return exception.NewBadRequest("kind must be deny or allow")
	}
	switch r.ScopeType {
	case SCOPE_ENVIRONMENT, SCOPE_ENV_TYPE, SCOPE_NAMESPACE:
		if strings.TrimSpace(r.ScopeRef) == "" {
			return exception.NewBadRequest("scope_ref is required for scope_type=%s", r.ScopeType)
		}
	case SCOPE_GLOBAL:
	default:
		return exception.NewBadRequest("invalid scope_type: %s", r.ScopeType)
	}
	if r.EndAt.Before(r.StartAt) || r.EndAt.Equal(r.StartAt) {
		return exception.NewBadRequest("end_at must be after start_at")
	}
	if strings.TrimSpace(r.Reason) == "" {
		return exception.NewBadRequest("reason is required")
	}
	return nil
}

func (r *CreateDeployWindowSpec) Normalize() {
	if r == nil {
		return
	}
	r.Kind = WINDOW_KIND(strings.TrimSpace(string(r.Kind)))
	r.ScopeType = SCOPE_TYPE(strings.TrimSpace(string(r.ScopeType)))
	r.ScopeRef = strings.TrimSpace(r.ScopeRef)
	if r.ScopeType == SCOPE_GLOBAL {
		r.ScopeRef = ""
	}
	r.Timezone = strings.TrimSpace(r.Timezone)
	r.Reason = strings.TrimSpace(r.Reason)
	r.Remark = strings.TrimSpace(r.Remark)
}

// EvaluateResult 管控求值结果
type EvaluateResult struct {
	Allowed           bool          `json:"allowed" description:"是否允许"`
	Code              EVALUATE_CODE `json:"code,omitempty" description:"求值结果码"`
	Reason            string        `json:"reason,omitempty" description:"允许/拒绝原因"`
	EffectivePolicyId string        `json:"effective_policy_id,omitempty" description:"生效策略 Id"`
	MatchedWindowId   string        `json:"matched_window_id,omitempty" description:"命中的窗口 Id"`
	Policy            *DeployPolicy `json:"policy,omitempty" description:"生效策略详情"`
}

func AllowedResult(policy *DeployPolicy) *EvaluateResult {
	r := &EvaluateResult{Allowed: true}
	if policy != nil {
		r.EffectivePolicyId = policy.Id
		r.Policy = policy
	}
	return r
}

func BlockedResult(code EVALUATE_CODE, reason string, policy *DeployPolicy, windowId string) *EvaluateResult {
	r := &EvaluateResult{
		Allowed:         false,
		Code:            code,
		Reason:          reason,
		MatchedWindowId: windowId,
	}
	if policy != nil {
		r.EffectivePolicyId = policy.Id
		r.Policy = policy
	}
	return r
}
