package artifact

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// SPACE_QUALITY_MODE 空间质量策略模式。
type SPACE_QUALITY_MODE string

const (
	// SPACE_QUALITY_MODE_INHERIT 表示空间沿用系统质量档位。
	SPACE_QUALITY_MODE_INHERIT SPACE_QUALITY_MODE = "inherit" // 沿用系统四档
	// SPACE_QUALITY_MODE_CUSTOM 表示空间自定义质量档位覆盖。
	SPACE_QUALITY_MODE_CUSTOM SPACE_QUALITY_MODE = "custom" // 空间自定义（默认仅允许加严）
)

// ValidSpaceQualityMode 判断空间质量策略模式是否合法。
func ValidSpaceQualityMode(v string) bool {
	switch SPACE_QUALITY_MODE(v) {
	case SPACE_QUALITY_MODE_INHERIT, SPACE_QUALITY_MODE_CUSTOM:
		return true
	default:
		return false
	}
}

// SpaceQualityProfileSpec 空间对某一 criticality 的完整档位覆盖（clone 后编辑）。
type SpaceQualityProfileSpec struct {
	// Criticality：业务关键级。
	Criticality string `json:"criticality" description:"业务关键级"`
	// Name：档位名称。
	Name string `json:"name" description:"档位名称"`
	// Enabled：是否启用。
	Enabled bool `json:"enabled" description:"是否启用"`
	// Rules：规则列表。
	Rules []QualityRule `json:"rules" description:"规则列表"`
}

// SpaceQualityPolicy 空间级质量门禁策略（每空间至多一行）。
// Mode=inherit：评估直接用系统 ArtifactQualityProfile。
// Mode=custom：对 Profiles 中出现的档位用空间规则（须不低于系统基线，除非 AllowRelax）。
type SpaceQualityPolicy struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// Namespace：空间编码。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(64);not null;uniqueIndex" description:"空间编码"`
	// Mode：inherit|custom。
	Mode SPACE_QUALITY_MODE `json:"mode" gorm:"column:mode;type:varchar(16);not null;default:inherit" description:"inherit|custom"`
	// Profiles：自定义档位（custom 时）。
	Profiles []SpaceQualityProfileSpec `json:"profiles" gorm:"column:profiles;serializer:json;type:json" description:"自定义档位（custom 时）"`
	// AllowRelax：是否允许比系统更松（默认否）。
	AllowRelax bool `json:"allow_relax" gorm:"column:allow_relax" description:"是否允许比系统更松（默认否）"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	// UpdateAt：更新时间。
	UpdateAt *time.Time `json:"update_at,omitempty" gorm:"column:update_at" description:"更新时间"`
	// CreateBy：创建人。
	CreateBy string `json:"create_by,omitempty" gorm:"column:create_by;type:varchar(100)" description:"创建人"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by,omitempty" gorm:"column:update_by;type:varchar(100)" description:"更新人"`

	// SystemBaseline：系统四档基线。
	SystemBaseline []*ArtifactQualityProfile `json:"system_baseline,omitempty" gorm:"-" description:"系统四档基线"`
	// Effective：合并后生效档位。
	Effective []*ArtifactQualityProfile `json:"effective,omitempty" gorm:"-" description:"合并后生效档位"`
	// OverrideCount：custom 下覆盖档位数。
	OverrideCount int `json:"override_count" gorm:"-" description:"custom 下覆盖档位数"`
	// Persisted：是否已落库。
	Persisted bool `json:"persisted" gorm:"-" description:"是否已落库"`
}

// TableName 返回 y 的数据库表名。
func (p *SpaceQualityPolicy) TableName() string { return "mflow_space_quality_policies" }

// String 返回 y 的可读 JSON 表示，用于日志和调试。
func (p *SpaceQualityPolicy) String() string { return pretty.ToJSON(p) }

// NewEmptySpaceQualityPolicy 构造默认 inherit 的空空间质量策略。
func NewEmptySpaceQualityPolicy(nsCode string) *SpaceQualityPolicy {
	return &SpaceQualityPolicy{
		Namespace: strings.TrimSpace(nsCode),
		Mode:      SPACE_QUALITY_MODE_INHERIT,
		Profiles:  []SpaceQualityProfileSpec{},
	}
}

// Normalize 规范化 y 的空白、枚举和缺省值。
func (p *SpaceQualityPolicy) Normalize() {
	if p == nil {
		return
	}
	p.Namespace = strings.TrimSpace(p.Namespace)
	p.Mode = SPACE_QUALITY_MODE(strings.ToLower(strings.TrimSpace(string(p.Mode))))
	if p.Mode == "" {
		p.Mode = SPACE_QUALITY_MODE_INHERIT
	}
	if p.Profiles == nil {
		p.Profiles = []SpaceQualityProfileSpec{}
	}
	out := make([]SpaceQualityProfileSpec, 0, len(p.Profiles))
	seen := map[string]struct{}{}
	for _, sp := range p.Profiles {
		c := strings.ToLower(strings.TrimSpace(sp.Criticality))
		if !ValidProfileCriticality(c) {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		sp.Criticality = c
		sp.Name = strings.TrimSpace(sp.Name)
		if sp.Rules == nil {
			sp.Rules = []QualityRule{}
		}
		out = append(out, sp)
	}
	p.Profiles = out
	if p.Mode == SPACE_QUALITY_MODE_INHERIT {
		p.Profiles = []SpaceQualityProfileSpec{}
	}
	p.OverrideCount = len(p.Profiles)
}

// UpsertSpaceQualityPolicyRequest 是创建或更新空间质量策略的请求。
type UpsertSpaceQualityPolicyRequest struct {
	// Namespace：空间编码。
	Namespace string `json:"namespace" description:"空间编码"`
	// UpdateBy：更新人。
	UpdateBy string `json:"update_by" description:"更新人"`
	// Mode：inherit|custom。
	Mode SPACE_QUALITY_MODE `json:"mode" description:"inherit|custom"`
	// Profiles：custom 时的档位列表。
	Profiles []SpaceQualityProfileSpec `json:"profiles" description:"custom 时的档位列表"`
	// AllowRelax：是否允许改松（默认 false；常规 API 忽略客户端 true）。
	AllowRelax bool `json:"allow_relax" description:"是否允许改松（默认 false；常规 API 忽略客户端 true）"`
}

// Normalize 规范化 t 的空白、枚举和缺省值。
func (r *UpsertSpaceQualityPolicyRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	r.Mode = SPACE_QUALITY_MODE(strings.ToLower(strings.TrimSpace(string(r.Mode))))
	if r.Mode == "" {
		r.Mode = SPACE_QUALITY_MODE_INHERIT
	}
	if r.Profiles == nil {
		r.Profiles = []SpaceQualityProfileSpec{}
	}
}

// Validate 校验 t 的必填字段和业务约束。
func (r *UpsertSpaceQualityPolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request required")
	}
	r.Normalize()
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if !ValidSpaceQualityMode(string(r.Mode)) {
		return exception.NewBadRequest("mode must be inherit|custom")
	}
	if r.Mode == SPACE_QUALITY_MODE_CUSTOM {
		if len(r.Profiles) == 0 {
			return exception.NewBadRequest("custom mode requires profiles")
		}
		for _, sp := range r.Profiles {
			c := strings.ToLower(strings.TrimSpace(sp.Criticality))
			if !ValidProfileCriticality(c) {
				return exception.NewBadRequest("invalid criticality: %s", sp.Criticality)
			}
			for _, rule := range sp.Rules {
				if !ValidQualityRuleKind(string(rule.Kind)) {
					return exception.NewBadRequest("invalid rule kind: %s", rule.Kind)
				}
				if IsDeployVerifyKind(string(rule.Kind)) && DeployVerifyRuleHasThreshold(rule) {
					return exception.NewBadRequest("发布验证只认有没有成功证据，不设数字阈值")
				}
			}
		}
	}
	return nil
}

// NewSpaceQualityPolicyID 生成空间质量策略的 id。
func NewSpaceQualityPolicyID() string { return uuid.NewString() }

// ResolveSpaceQualityProfile 合并系统档与空间策略，得到评估用 profile。
func ResolveSpaceQualityProfile(system *ArtifactQualityProfile, space *SpaceQualityPolicy) *ArtifactQualityProfile {
	if system == nil {
		return nil
	}
	if space == nil || space.Mode != SPACE_QUALITY_MODE_CUSTOM {
		return system
	}
	for i := range space.Profiles {
		sp := &space.Profiles[i]
		if sp.Criticality == system.Criticality {
			return MaterializeSpaceProfile(system, sp)
		}
	}
	return system
}

// MaterializeSpaceProfile 用空间规格生成评估用 profile（保留系统 Id 便于溯源时可读；名称可覆盖）。
func MaterializeSpaceProfile(system *ArtifactQualityProfile, sp *SpaceQualityProfileSpec) *ArtifactQualityProfile {
	if sp == nil {
		return system
	}
	out := &ArtifactQualityProfile{
		Id:          system.Id,
		Criticality: system.Criticality,
		Name:        sp.Name,
		Enabled:     sp.Enabled,
		Rules:       append([]QualityRule(nil), sp.Rules...),
		UpdateBy:    system.UpdateBy,
		UpdateAt:    system.UpdateAt,
		CreateAt:    system.CreateAt,
	}
	if out.Name == "" {
		out.Name = system.Name
	}
	return out
}

// ValidateProfilesNotLooserThan 校验空间档不低于系统基线。
func ValidateProfilesNotLooserThan(system []*ArtifactQualityProfile, specs []SpaceQualityProfileSpec) error {
	byCrit := map[string]*ArtifactQualityProfile{}
	for _, p := range system {
		if p != nil {
			byCrit[p.Criticality] = p
		}
	}
	for _, sp := range specs {
		base := byCrit[sp.Criticality]
		if base == nil {
			return exception.NewBadRequest("unknown criticality %s", sp.Criticality)
		}
		if err := ValidateProfileNotLooser(base, &sp); err != nil {
			return err
		}
	}
	return nil
}

// ValidateProfileNotLooser 校验空间自定义档位不弱于系统基线（除非显式 allow_relax）。
func ValidateProfileNotLooser(base *ArtifactQualityProfile, sp *SpaceQualityProfileSpec) error {
	if base == nil || sp == nil {
		return nil
	}
	// 系统启用而空间关掉 = 更松
	if base.Enabled && !sp.Enabled {
		return exception.NewBadRequest("%s: cannot disable a system-enabled profile", sp.Criticality)
	}
	baseByKind := map[EVIDENCE_KIND]QualityRule{}
	for _, r := range base.Rules {
		baseByKind[r.Kind] = r
	}
	customByKind := map[EVIDENCE_KIND]QualityRule{}
	for _, r := range sp.Rules {
		customByKind[r.Kind] = r
	}
	for kind, br := range baseByKind {
		cr, ok := customByKind[kind]
		if !ok {
			if br.Require {
				return exception.NewBadRequest("%s/%s: required rule missing (looser than system)", sp.Criticality, kind)
			}
			continue
		}
		if err := validateRuleNotLooser(sp.Criticality, kind, br, cr); err != nil {
			return err
		}
	}
	return nil
}

func validateRuleNotLooser(crit string, kind EVIDENCE_KIND, base, custom QualityRule) error {
	prefix := fmt.Sprintf("%s/%s", crit, kind)
	if base.Require && !custom.Require {
		return exception.NewBadRequest("%s: require cannot be turned off", prefix)
	}
	if base.RequireGatePassed && !custom.RequireGatePassed {
		return exception.NewBadRequest("%s: require_gate_passed cannot be turned off", prefix)
	}
	if err := intCeilingNotHigher(prefix, "max_failed", base.MaxFailed, custom.MaxFailed); err != nil {
		return err
	}
	if err := intCeilingNotHigher(prefix, "max_critical", base.MaxCritical, custom.MaxCritical); err != nil {
		return err
	}
	if err := intCeilingNotHigher(prefix, "max_high", base.MaxHigh, custom.MaxHigh); err != nil {
		return err
	}
	if err := floatFloorNotLower(prefix, "min_pass_rate", base.MinPassRate, custom.MinPassRate); err != nil {
		return err
	}
	if err := floatFloorNotLower(prefix, "min_line_rate", base.MinLineRate, custom.MinLineRate); err != nil {
		return err
	}
	if err := floatFloorNotLower(prefix, "min_branch_rate", base.MinBranchRate, custom.MinBranchRate); err != nil {
		return err
	}
	if err := floatFloorNotLower(prefix, "min_diff_rate", base.MinDiffRate, custom.MinDiffRate); err != nil {
		return err
	}
	if err := floatFloorNotLower(prefix, "min_score", base.MinScore, custom.MinScore); err != nil {
		return err
	}
	if err := ratingNotLower(prefix, base.MinRating, custom.MinRating); err != nil {
		return err
	}
	return nil
}

// intCeilingNotHigher：上限类指标，custom 不得高于 base（更松）；base 有值而 custom 清空 = 更松。
func intCeilingNotHigher(prefix, field string, base, custom *int) error {
	if base == nil {
		return nil
	}
	if custom == nil {
		return exception.NewBadRequest("%s: %s cannot be cleared (system=%d)", prefix, field, *base)
	}
	if *custom > *base {
		return exception.NewBadRequest("%s: %s=%d is looser than system=%d", prefix, field, *custom, *base)
	}
	return nil
}

func floatFloorNotLower(prefix, field string, base, custom *float64) error {
	if base == nil {
		return nil
	}
	if custom == nil {
		return exception.NewBadRequest("%s: %s cannot be cleared (system=%g)", prefix, field, *base)
	}
	if *custom < *base {
		return exception.NewBadRequest("%s: %s=%g is looser than system=%g", prefix, field, *custom, *base)
	}
	return nil
}

func ratingNotLower(prefix, base, custom string) error {
	base = strings.TrimSpace(base)
	if base == "" {
		return nil
	}
	custom = strings.TrimSpace(custom)
	if custom == "" {
		return exception.NewBadRequest("%s: min_rating cannot be cleared (system=%s)", prefix, base)
	}
	if ratingRank(custom) < ratingRank(base) {
		return exception.NewBadRequest("%s: min_rating=%s is looser than system=%s", prefix, custom, base)
	}
	return nil
}

// CloneSystemProfilesToSpecs 供 UI「从系统 clone」使用。
func CloneSystemProfilesToSpecs(system []*ArtifactQualityProfile) []SpaceQualityProfileSpec {
	out := make([]SpaceQualityProfileSpec, 0, len(system))
	for _, p := range system {
		if p == nil {
			continue
		}
		rules := append([]QualityRule(nil), p.Rules...)
		out = append(out, SpaceQualityProfileSpec{
			Criticality: p.Criticality,
			Name:        p.Name,
			Enabled:     p.Enabled,
			Rules:       rules,
		})
	}
	return out
}
