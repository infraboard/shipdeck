package artifact

import (
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

// QualityMetricThreshold 是通用 PluginEvidence 的声明式指标阈值。
type QualityMetricThreshold struct {
	Metric string  `json:"metric" description:"metrics 字段，如 critical"`
	Op     string  `json:"op" description:"gte|gt|lte|lt|eq|ne"`
	Value  float64 `json:"value"`
}

// QualityRule 是按证据类型配置的一项质量门禁规则。
type QualityRule struct {
	Kind              EVIDENCE_KIND            `json:"kind" description:"证据类型，如 unit_test|sast|image_scan"`
	Require           bool                     `json:"require" description:"是否必须具备该类证据"`
	MaxFailed         *int                     `json:"max_failed,omitempty" description:"允许失败用例上限（unit_test）"`
	MinPassRate       *float64                 `json:"min_pass_rate,omitempty" description:"最低通过率 0–1（unit_test）"`
	MinLineRate       *float64                 `json:"min_line_rate,omitempty" description:"最低行覆盖率 0–1"`
	MinBranchRate     *float64                 `json:"min_branch_rate,omitempty" description:"最低分支覆盖率 0–1"`
	MinDiffRate       *float64                 `json:"min_diff_rate,omitempty" description:"最低增量覆盖率 0–1（需证据填 diff_rate）"`
	MinScore          *float64                 `json:"min_score,omitempty" description:"最低质量分"`
	MinRating         string                   `json:"min_rating,omitempty" description:"最低评级，如 A|B|C"`
	RequireGatePassed bool                     `json:"require_gate_passed,omitempty" description:"是否要求外部门禁通过"`
	MaxCritical       *int                     `json:"max_critical,omitempty" description:"允许严重漏洞上限"`
	MaxHigh           *int                     `json:"max_high,omitempty" description:"允许高危漏洞上限"`
	PluginName        string                   `json:"plugin_name,omitempty" description:"仅对指定 plugin_name 的 plugin evidence 生效；空表示任意"`
	PluginSchema      string                   `json:"plugin_schema,omitempty" description:"仅对指定 schema 的 plugin evidence 生效；需与 plugin_name 配合"`
	MetricThresholds  []QualityMetricThreshold `json:"metric_thresholds,omitempty" description:"EVIDENCE_PLUGIN 的声明式指标阈值"`
}

// ArtifactQualityProfile 按 criticality 的质量档位模板。
type ArtifactQualityProfile struct {
	Id          string        `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	Criticality string        `json:"criticality" gorm:"column:criticality;type:varchar(32);uniqueIndex" description:"业务关键级"`
	Name        string        `json:"name" gorm:"column:name;type:varchar(128)" description:"名称"`
	Enabled     bool          `json:"enabled" gorm:"column:enabled" description:"是否启用"`
	Rules       []QualityRule `json:"rules" gorm:"column:rules;serializer:json;type:json" description:"规则列表"`
	UpdateBy    string        `json:"update_by,omitempty" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
	UpdateAt    *time.Time    `json:"update_at,omitempty" gorm:"column:update_at" description:"更新时间"`
	CreateAt    time.Time     `json:"create_at" gorm:"column:create_at" description:"创建时间"`
}

// TableName 返回 e 的数据库表名。
func (p *ArtifactQualityProfile) TableName() string { return "mflow_artifact_quality_profiles" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (p *ArtifactQualityProfile) String() string { return pretty.ToJSON(p) }

// NewQualityProfile 构造一档质量门禁档位。
func NewQualityProfile(criticality, name string, rules []QualityRule) *ArtifactQualityProfile {
	now := time.Now()
	return &ArtifactQualityProfile{
		Id:          uuid.NewString(),
		Criticality: criticality,
		Name:        name,
		Enabled:     true,
		Rules:       rules,
		CreateAt:    now,
		UpdateAt:    &now,
	}
}

func intPtr(v int) *int         { return &v }
func f64Ptr(v float64) *float64 { return &v }

// DefaultQualityProfiles 四档预置阈值（可被系统设置页覆盖）。
func DefaultQualityProfiles() []*ArtifactQualityProfile {
	return []*ArtifactQualityProfile{
		NewQualityProfile(ProfileCriticalityCritical, "核心服务质量门禁", []QualityRule{
			{Kind: EVIDENCE_UNIT_TEST, Require: true, MaxFailed: intPtr(0), MinPassRate: f64Ptr(0.98)},
			{Kind: EVIDENCE_COVERAGE, Require: true, MinLineRate: f64Ptr(0.85), MinDiffRate: f64Ptr(0.80)},
			{Kind: EVIDENCE_CODE_QUALITY, Require: true, MinRating: "A", RequireGatePassed: true},
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(0)},
			{Kind: EVIDENCE_SCA, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(0)},
			{Kind: EVIDENCE_IMAGE_SCAN, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(0)},
		}),
		NewQualityProfile(ProfileCriticalityHigh, "高重要服务质量门禁", []QualityRule{
			{Kind: EVIDENCE_UNIT_TEST, Require: true, MaxFailed: intPtr(0), MinPassRate: f64Ptr(0.95)},
			{Kind: EVIDENCE_COVERAGE, Require: true, MinLineRate: f64Ptr(0.80), MinDiffRate: f64Ptr(0.70)},
			{Kind: EVIDENCE_CODE_QUALITY, Require: true, MinRating: "B", RequireGatePassed: true},
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(3)},
			{Kind: EVIDENCE_SCA, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(5)},
			{Kind: EVIDENCE_IMAGE_SCAN, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(5)},
		}),
		NewQualityProfile(ProfileCriticalityMedium, "中等服务质量门禁", []QualityRule{
			{Kind: EVIDENCE_UNIT_TEST, Require: true, MaxFailed: intPtr(0), MinPassRate: f64Ptr(0.90)},
			{Kind: EVIDENCE_COVERAGE, Require: true, MinLineRate: f64Ptr(0.70)},
			{Kind: EVIDENCE_CODE_QUALITY, Require: false, MinRating: "B"},
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(10)},
			{Kind: EVIDENCE_SCA, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(15)},
			{Kind: EVIDENCE_IMAGE_SCAN, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(10)},
		}),
		NewQualityProfile(ProfileCriticalityLow, "低重要服务质量门禁", []QualityRule{
			{Kind: EVIDENCE_UNIT_TEST, Require: false, MinPassRate: f64Ptr(0.80)},
			{Kind: EVIDENCE_COVERAGE, Require: false, MinLineRate: f64Ptr(0.60)},
			{Kind: EVIDENCE_CODE_QUALITY, Require: false},
			{Kind: EVIDENCE_SAST, Require: true, MaxCritical: intPtr(0)},
			{Kind: EVIDENCE_SCA, Require: true, MaxCritical: intPtr(0), MaxHigh: intPtr(30)},
			{Kind: EVIDENCE_IMAGE_SCAN, Require: false},
		}),
	}
}
