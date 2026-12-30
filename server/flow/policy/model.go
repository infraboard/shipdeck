package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
	"github.com/infraboard/mcube/v2/exception"
)

const APP_NAME = "devsecops_policy"

type POLICY_BUNDLE_STATUS string

const (
	POLICY_BUNDLE_STATUS_DRAFT   POLICY_BUNDLE_STATUS = "draft"
	POLICY_BUNDLE_STATUS_ACTIVE  POLICY_BUNDLE_STATUS = "active"
	POLICY_BUNDLE_STATUS_RETIRED POLICY_BUNDLE_STATUS = "retired"
)

type POLICY_EFFECT string

const (
	POLICY_EFFECT_ALLOW          POLICY_EFFECT = "allow"
	POLICY_EFFECT_WARN           POLICY_EFFECT = "warn"
	POLICY_EFFECT_DENY           POLICY_EFFECT = "deny"
	POLICY_EFFECT_NEEDS_APPROVAL POLICY_EFFECT = "needs_approval"
)

type PolicyRule struct {
	Id      string        `json:"id" description:"规则 Id，例如 quality.no-new-critical"`
	When    string        `json:"when" description:"expr 表达式；空等于 true，可用 action 与 input"`
	Effect  POLICY_EFFECT `json:"effect" description:"allow|warn|deny|needs_approval"`
	Message string        `json:"message,omitempty" description:"命中的原因"`
}

// PolicyBundle 是版本化、可启停的策略包；一个 namespace 只启用一个 active 版本。
type PolicyBundle struct {
	Id           string               `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace    string               `json:"namespace" gorm:"column:namespace;type:varchar(100);index"`
	Name         string               `json:"name" gorm:"column:name;type:varchar(128)"`
	Version      string               `json:"version" gorm:"column:version;type:varchar(64)"`
	Source       string               `json:"source,omitempty" gorm:"column:source;type:varchar(255)"`
	SourceCommit string               `json:"source_commit,omitempty" gorm:"column:source_commit;type:varchar(64)"`
	Digest       string               `json:"digest" gorm:"column:digest;type:varchar(64);index"`
	Rules        []PolicyRule         `json:"rules" gorm:"column:rules;serializer:json;type:json"`
	Status       POLICY_BUNDLE_STATUS `json:"status" gorm:"column:status;type:varchar(16);index"`
	CreatedBy    string               `json:"created_by,omitempty" gorm:"column:created_by;type:varchar(60)"`
	CreatedAt    time.Time            `json:"created_at" gorm:"column:created_at"`
	ActivatedAt  *time.Time           `json:"activated_at,omitempty" gorm:"column:activated_at"`
	RetiredAt    *time.Time           `json:"retired_at,omitempty" gorm:"column:retired_at"`
}

func (b *PolicyBundle) TableName() string { return "mflow_devsecops_policy_bundles" }

type PolicyDecision struct {
	Id            string        `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace     string        `json:"namespace" gorm:"column:namespace;type:varchar(100);index"`
	BundleId      string        `json:"bundle_id" gorm:"column:bundle_id;type:varchar(64);index"`
	BundleVersion string        `json:"bundle_version,omitempty" gorm:"column:bundle_version;type:varchar(64)"`
	BundleDigest  string        `json:"bundle_digest,omitempty" gorm:"column:bundle_digest;type:varchar(64)"`
	Action        string        `json:"action" gorm:"column:action;type:varchar(128);index"`
	InputDigest   string        `json:"input_digest" gorm:"column:input_digest;type:varchar(64)"`
	Engine        string        `json:"engine,omitempty" gorm:"column:engine;type:varchar(16);default:'';index" description:"expr|opa；历史数据为空按 expr"`
	Result        POLICY_EFFECT `json:"result" gorm:"column:result;type:varchar(32)"`
	RuleId        string        `json:"rule_id,omitempty" gorm:"column:rule_id;type:varchar(128)"`
	Message       string        `json:"message,omitempty" gorm:"column:message;type:varchar(1000)"`
	EvaluatedAt   time.Time     `json:"evaluated_at" gorm:"column:evaluated_at"`
}

func (d *PolicyDecision) TableName() string { return "mflow_devsecops_policy_decisions" }

type CreatePolicyBundleRequest struct {
	Namespace    string       `json:"-"`
	Name         string       `json:"name"`
	Version      string       `json:"version"`
	Source       string       `json:"source,omitempty"`
	SourceCommit string       `json:"source_commit,omitempty"`
	Rules        []PolicyRule `json:"rules"`
	CreatedBy    string       `json:"-"`
}

func (r *CreatePolicyBundleRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Version = strings.TrimSpace(r.Version)
	r.Source = strings.TrimSpace(r.Source)
	r.SourceCommit = strings.TrimSpace(r.SourceCommit)
	r.CreatedBy = strings.TrimSpace(r.CreatedBy)
	for i := range r.Rules {
		r.Rules[i].Id = strings.TrimSpace(r.Rules[i].Id)
		r.Rules[i].When = strings.TrimSpace(r.Rules[i].When)
		r.Rules[i].Effect = POLICY_EFFECT(strings.ToLower(strings.TrimSpace(string(r.Rules[i].Effect))))
		r.Rules[i].Message = strings.TrimSpace(r.Rules[i].Message)
	}
}

func (r *CreatePolicyBundleRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Name == "" || r.Version == "" {
		return exception.NewBadRequest("name and version are required")
	}
	if len(r.Rules) == 0 {
		return exception.NewBadRequest("at least one rule is required")
	}
	seen := map[string]bool{}
	for i, rule := range r.Rules {
		if rule.Id == "" {
			return exception.NewBadRequest("rules[%d].id is required", i)
		}
		if seen[rule.Id] {
			return exception.NewBadRequest("duplicate rule id: %s", rule.Id)
		}
		seen[rule.Id] = true
		if rule.Effect != POLICY_EFFECT_ALLOW && rule.Effect != POLICY_EFFECT_WARN &&
			rule.Effect != POLICY_EFFECT_DENY && rule.Effect != POLICY_EFFECT_NEEDS_APPROVAL {
			return exception.NewBadRequest("invalid effect for rule %s: %s", rule.Id, rule.Effect)
		}
		if _, err := compilePolicyRule(rule); err != nil {
			return exception.NewBadRequest("invalid expression for rule %s: %s", rule.Id, err)
		}
	}
	return nil
}

type ActivatePolicyBundleRequest struct {
	Id        string `json:"id"`
	Namespace string `json:"-"`
	Operator  string `json:"-"`
}

func (r *ActivatePolicyBundleRequest) Normalize() {
	r.Id = strings.TrimSpace(r.Id)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Operator = strings.TrimSpace(r.Operator)
}

type QueryPolicyBundlesRequest struct {
	Namespace string `json:"-"`
	Limit     int    `json:"limit"`
}

func (r *QueryPolicyBundlesRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if r.Limit > 500 {
		r.Limit = 500
	}
}

func (r *QueryPolicyBundlesRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

type EvaluatePolicyRequest struct {
	Namespace string         `json:"-"`
	Action    string         `json:"action"`
	Input     map[string]any `json:"input,omitempty"`
}

func (r *EvaluatePolicyRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Action = strings.TrimSpace(r.Action)
}

func (r *EvaluatePolicyRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Action == "" {
		return exception.NewBadRequest("action is required")
	}
	return nil
}

type PolicyBundleSet struct {
	Total int             `json:"total"`
	Items []*PolicyBundle `json:"items"`
}

type PolicyDecisionSet struct {
	Total int               `json:"total"`
	Items []*PolicyDecision `json:"items"`
}

type QueryPolicyDecisionsRequest struct {
	Namespace string `json:"-"`
	Action    string `json:"action"`
	Limit     int    `json:"limit"`
}

func (r *QueryPolicyDecisionsRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Action = strings.TrimSpace(r.Action)
	if r.Limit <= 0 {
		r.Limit = 100
	}
	if r.Limit > 500 {
		r.Limit = 500
	}
}

func (r *QueryPolicyDecisionsRequest) Validate() error {
	if r == nil || r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	return nil
}

func PolicyBundleDigest(rules []PolicyRule) string {
	b, _ := json.Marshal(rules)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func compilePolicyRule(rule PolicyRule) (*vm.Program, error) {
	when := strings.TrimSpace(rule.When)
	if when == "" {
		when = "true"
	}
	return expr.Compile(when, expr.AsBool())
}

func effectRank(e POLICY_EFFECT) int {
	switch e {
	case POLICY_EFFECT_DENY:
		return 4
	case POLICY_EFFECT_NEEDS_APPROVAL:
		return 3
	case POLICY_EFFECT_WARN:
		return 2
	case POLICY_EFFECT_ALLOW:
		return 1
	default:
		return 0
	}
}

// EvaluatePolicyRules 是纯函数：空规则 / 无匹配时默认 allow，绝不默认 deny。
func EvaluatePolicyRules(rules []PolicyRule, action string, input map[string]any) (result POLICY_EFFECT, ruleID, message string, err error) {
	result = POLICY_EFFECT_ALLOW
	if input == nil {
		input = map[string]any{}
	}
	env := map[string]any{"action": action, "input": input}
	for _, rule := range rules {
		program, cerr := compilePolicyRule(rule)
		if cerr != nil {
			return "", "", "", cerr
		}
		out, rerr := expr.Run(program, env)
		if rerr != nil {
			return "", "", "", rerr
		}
		matched, ok := out.(bool)
		if !ok || !matched {
			continue
		}
		if effectRank(rule.Effect) > effectRank(result) {
			result = rule.Effect
			ruleID = rule.Id
			message = rule.Message
		}
	}
	return result, ruleID, message, nil
}
