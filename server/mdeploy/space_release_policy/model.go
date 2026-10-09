package spacereleasepolicy

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const APP_NAME = "space_release_policy"

// SpaceReleasePolicy 空间发版策略（每空间至多一行）。
type SpaceReleasePolicy struct {
	Id        string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace string     `json:"namespace" gorm:"column:namespace;type:varchar(64);not null;uniqueIndex" description:"空间编码"`
	CreateAt  time.Time  `json:"create_at" gorm:"column:create_at"`
	UpdateAt  *time.Time `json:"update_at" gorm:"column:update_at"`
	CreateBy  string     `json:"create_by" gorm:"column:create_by;type:varchar(100)"`
	UpdateBy  string     `json:"update_by" gorm:"column:update_by;type:varchar(100)"`

	DefaultPromoteTemplateID   string                 `json:"default_promote_template_id" gorm:"column:default_promote_template_id;type:varchar(64)"`
	AllowedChangeRefPatterns   []string               `json:"allowed_change_ref_patterns" gorm:"column:allowed_change_ref_patterns;serializer:json;type:json"`
	RequireCriticalSodDisjoint bool                   `json:"require_critical_sod_disjoint" gorm:"column:require_critical_sod_disjoint;type:bool;default:false"`
	AllowAutoBatchRemediation  bool                   `json:"allow_auto_batch_remediation" gorm:"column:allow_auto_batch_remediation;type:bool;default:true"`
	ApprovalProvider           string                 `json:"approval_provider" gorm:"column:approval_provider;type:varchar(32);default:builtin"`
	ApprovalWebhookSecret      string                 `json:"approval_webhook_secret,omitempty" gorm:"column:approval_webhook_secret;type:varchar(256)"`
	ApprovalWebhookHintURL     string                 `json:"approval_webhook_hint_url" gorm:"column:approval_webhook_hint_url;type:varchar(512)"`
	NotifyWebhookURL           string                 `json:"notify_webhook_url" gorm:"column:notify_webhook_url;type:varchar(512)"`
	DefaultPathProfile         string                 `json:"default_path_profile" gorm:"column:default_path_profile;type:varchar(32)" description:"创建发版单默认路径档 standard|hotfix；空=standard"`
	StandardPathTypes          []string               `json:"standard_path_types" gorm:"column:standard_path_types;serializer:json;type:json" description:"标准档环境类型序；空=内置"`
	HotfixPathTypes            []string               `json:"hotfix_path_types" gorm:"column:hotfix_path_types;serializer:json;type:json" description:"热修档环境类型序；空=内置"`
	VerifyAccounts             []VerifyAccountBinding `json:"verify_accounts,omitempty" gorm:"column:verify_accounts;serializer:json;type:json" description:"回归账号：环境类型 + 契约名 → 凭证 Id，不含明文"`
	ReleasePhasePlans          []ReleasePhasePlan     `json:"release_phase_plans,omitempty" gorm:"column:release_phase_plans;serializer:json;type:json" description:"按环境类型勾选会话必开阶段。空=默认。正式由服务端补上"`

	// HasApprovalWebhookSecret GET 脱敏：是否已配置密钥（不回传明文）
	HasApprovalWebhookSecret bool `json:"has_approval_webhook_secret" gorm:"-"`
}

func (p *SpaceReleasePolicy) TableName() string { return "mdeploy_space_release_policies" }
func (p *SpaceReleasePolicy) String() string    { return pretty.ToJSON(p) }

func NewEmptyPolicy(nsCode string) *SpaceReleasePolicy {
	return &SpaceReleasePolicy{
		Namespace:                 strings.TrimSpace(nsCode),
		ApprovalProvider:          "builtin",
		AllowedChangeRefPatterns:  []string{},
		StandardPathTypes:         []string{},
		HotfixPathTypes:           []string{},
		AllowAutoBatchRemediation: true,
	}
}

func (p *SpaceReleasePolicy) PrepareForResponse() *SpaceReleasePolicy {
	if p == nil {
		return NewEmptyPolicy("")
	}
	out := *p
	out.HasApprovalWebhookSecret = strings.TrimSpace(p.ApprovalWebhookSecret) != ""
	out.ApprovalWebhookSecret = ""
	if out.AllowedChangeRefPatterns == nil {
		out.AllowedChangeRefPatterns = []string{}
	}
	if out.StandardPathTypes == nil {
		out.StandardPathTypes = []string{}
	}
	if out.HotfixPathTypes == nil {
		out.HotfixPathTypes = []string{}
	}
	if strings.TrimSpace(out.ApprovalProvider) == "" {
		out.ApprovalProvider = "builtin"
	}
	if out.VerifyAccounts == nil {
		out.VerifyAccounts = []VerifyAccountBinding{}
	}
	if out.ReleasePhasePlans == nil {
		out.ReleasePhasePlans = []ReleasePhasePlan{}
	}
	return &out
}

// ReleasePhasePlan 某环境类型的会话必开阶段。正式由服务端补上，不能拿掉。抄进发版单环境的 required_phases，不再生成环境内 phases[]。
type ReleasePhasePlan struct {
	EnvType string   `json:"env_type"`
	Phases  []string `json:"phases"`
}

// VerifyAccountBinding 契约里的账号名指向已有凭证。值不放在这里。
type VerifyAccountBinding struct {
	EnvType  string `json:"env_type" description:"test|pre|prod"`
	Name     string `json:"name" description:"契约里的账号名"`
	SecretId string `json:"secret_id" description:"凭证 Id"`
}

// UpsertSpaceReleasePolicyRequest PUT body。
type UpsertSpaceReleasePolicyRequest struct {
	Namespace string `json:"namespace" validate:"required"`
	UpdateBy  string `json:"update_by"`

	DefaultPromoteTemplateID   string   `json:"default_promote_template_id"`
	AllowedChangeRefPatterns   []string `json:"allowed_change_ref_patterns"`
	RequireCriticalSodDisjoint bool     `json:"require_critical_sod_disjoint"`
	AllowAutoBatchRemediation  bool     `json:"allow_auto_batch_remediation"`
	ApprovalProvider           string   `json:"approval_provider"`
	// ApprovalWebhookSecret nil=保留旧值；非 nil=覆盖（含空串清空）
	ApprovalWebhookSecret  *string  `json:"approval_webhook_secret"`
	ApprovalWebhookHintURL string   `json:"approval_webhook_hint_url"`
	NotifyWebhookURL       string   `json:"notify_webhook_url"`
	DefaultPathProfile     string   `json:"default_path_profile"`
	StandardPathTypes      []string `json:"standard_path_types"`
	HotfixPathTypes        []string `json:"hotfix_path_types"`
	// VerifyAccounts nil=保留旧值；空数组=清空
	VerifyAccounts *[]VerifyAccountBinding `json:"verify_accounts,omitempty"`
	// ReleasePhasePlans nil=保留旧值；空数组=改回默认
	ReleasePhasePlans *[]ReleasePhasePlan `json:"release_phase_plans,omitempty"`
}

func (r *UpsertSpaceReleasePolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	provider := strings.ToLower(strings.TrimSpace(r.ApprovalProvider))
	if provider == "" {
		provider = "builtin"
	}
	if provider != "builtin" && provider != "webhook" {
		return exception.NewBadRequest("approval_provider must be builtin|webhook")
	}
	r.ApprovalProvider = provider

	patterns := make([]string, 0, len(r.AllowedChangeRefPatterns))
	for _, p := range r.AllowedChangeRefPatterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		patterns = append(patterns, p)
	}
	r.AllowedChangeRefPatterns = patterns

	r.DefaultPromoteTemplateID = strings.TrimSpace(r.DefaultPromoteTemplateID)
	r.ApprovalWebhookHintURL = strings.TrimSpace(r.ApprovalWebhookHintURL)
	r.NotifyWebhookURL = strings.TrimSpace(r.NotifyWebhookURL)
	if r.NotifyWebhookURL != "" {
		if !strings.HasPrefix(r.NotifyWebhookURL, "https://") && !strings.HasPrefix(r.NotifyWebhookURL, "http://") {
			return exception.NewBadRequest("notify_webhook_url must be http(s) URL")
		}
	}
	if r.ApprovalWebhookHintURL != "" {
		if !strings.HasPrefix(r.ApprovalWebhookHintURL, "https://") && !strings.HasPrefix(r.ApprovalWebhookHintURL, "http://") {
			return exception.NewBadRequest("approval_webhook_hint_url must be http(s) URL")
		}
	}

	profile := strings.ToLower(strings.TrimSpace(r.DefaultPathProfile))
	switch profile {
	case "", "standard", "hotfix":
		r.DefaultPathProfile = profile
	default:
		return exception.NewBadRequest("default_path_profile must be standard|hotfix or empty")
	}
	var err error
	if r.StandardPathTypes, err = normalizePathTypes(r.StandardPathTypes); err != nil {
		return err
	}
	if r.HotfixPathTypes, err = normalizePathTypes(r.HotfixPathTypes); err != nil {
		return err
	}
	if r.VerifyAccounts != nil {
		normalized, err := normalizeVerifyAccounts(*r.VerifyAccounts)
		if err != nil {
			return err
		}
		r.VerifyAccounts = &normalized
	}
	if r.ReleasePhasePlans != nil {
		plans, err := normalizeReleasePhasePlans(*r.ReleasePhasePlans)
		if err != nil {
			return err
		}
		r.ReleasePhasePlans = &plans
	}
	return nil
}

func normalizeReleasePhasePlans(raw []ReleasePhasePlan) ([]ReleasePhasePlan, error) {
	out := make([]ReleasePhasePlan, 0, len(raw))
	seenEnv := map[string]struct{}{}
	for _, item := range raw {
		item.EnvType = strings.ToLower(strings.TrimSpace(item.EnvType))
		if item.EnvType == "" && len(item.Phases) == 0 {
			continue
		}
		if !pathTypeOK(item.EnvType) {
			return nil, exception.NewBadRequest("release phase env_type %q is invalid", item.EnvType)
		}
		if _, ok := seenEnv[item.EnvType]; ok {
			return nil, exception.NewBadRequest("release phases for %s are duplicated", item.EnvType)
		}
		seenEnv[item.EnvType] = struct{}{}
		phases, err := orderedReleasePhases(item.Phases)
		if err != nil {
			return nil, err
		}
		item.Phases = phases
		out = append(out, item)
	}
	return out, nil
}

func orderedReleasePhases(raw []string) ([]string, error) {
	seen := map[string]struct{}{}
	for _, item := range raw {
		key := strings.ToLower(strings.TrimSpace(item))
		if key == "" {
			continue
		}
		switch key {
		case "pre", "gray", "formal":
			seen[key] = struct{}{}
		default:
			return nil, exception.NewBadRequest("发布阶段只能是预发、灰度白名单验证或正式")
		}
	}
	out := make([]string, 0, 3)
	for _, key := range []string{"pre", "gray", "formal"} {
		if _, ok := seen[key]; ok || key == "formal" {
			out = append(out, key)
		}
	}
	return out, nil
}

func pathTypeOK(t string) bool {
	if t == "" || len(t) > 32 {
		return false
	}
	for _, c := range t {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func normalizePathTypes(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := map[string]struct{}{}
	for _, t := range raw {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		for _, c := range t {
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' && c != '-' {
				return nil, exception.NewBadRequest("path type %q must be [a-z0-9_-]", t)
			}
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out, nil
}

func normalizeVerifyAccounts(raw []VerifyAccountBinding) ([]VerifyAccountBinding, error) {
	out := make([]VerifyAccountBinding, 0, len(raw))
	seen := map[string]struct{}{}
	for _, item := range raw {
		item.EnvType = strings.ToLower(strings.TrimSpace(item.EnvType))
		item.Name = strings.TrimSpace(item.Name)
		item.SecretId = strings.TrimSpace(item.SecretId)
		if item.EnvType == "" && item.Name == "" && item.SecretId == "" {
			continue
		}
		switch item.EnvType {
		case "test", "pre", "prod":
		default:
			return nil, exception.NewBadRequest("verify account env_type must be test|pre|prod")
		}
		if !verifyAccountNameOK(item.Name) {
			return nil, exception.NewBadRequest("verify account name %q is invalid", item.Name)
		}
		if item.SecretId == "" {
			return nil, exception.NewBadRequest("verify account %s needs a secret", item.Name)
		}
		key := item.EnvType + "\n" + item.Name
		if _, ok := seen[key]; ok {
			return nil, exception.NewBadRequest("verify account %s is duplicated for %s", item.Name, item.EnvType)
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out, nil
}

func verifyAccountNameOK(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for i, c := range name {
		if i == 0 {
			if c < 'a' || c > 'z' {
				return false
			}
			continue
		}
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}

func NewPolicyID() string { return uuid.NewString() }

// ApplySpecFromExtras 把 extras 解析结果写入策略行。
func ApplySpecFromExtras(p *SpaceReleasePolicy, extras map[string]string) {
	if p == nil {
		return
	}
	spec := SpecFromExtras(extras)
	p.DefaultPromoteTemplateID = spec.DefaultPromoteTemplateID
	p.AllowedChangeRefPatterns = spec.AllowedChangeRefPatterns
	p.RequireCriticalSodDisjoint = spec.RequireCriticalSodDisjoint
	p.AllowAutoBatchRemediation = spec.AllowAutoBatchRemediation
	p.ApprovalProvider = spec.ApprovalProvider
	p.ApprovalWebhookSecret = spec.ApprovalWebhookSecret
	p.ApprovalWebhookHintURL = spec.ApprovalWebhookHintURL
	p.NotifyWebhookURL = spec.NotifyWebhookURL
}

// SpaceReleasePolicySpec 仅用于 extras 解析（非 GORM）。
type SpaceReleasePolicySpec struct {
	DefaultPromoteTemplateID   string
	AllowedChangeRefPatterns   []string
	RequireCriticalSodDisjoint bool
	AllowAutoBatchRemediation  bool
	ApprovalProvider           string
	ApprovalWebhookSecret      string
	ApprovalWebhookHintURL     string
	NotifyWebhookURL           string
}
