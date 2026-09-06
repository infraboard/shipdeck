package blueprint

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/tools/pretty"
)

// BlueprintStatus 蓝图状态（由已执行 pipeline 聚合，也可手动关闭）。
type BlueprintStatus string

const (
	// STATUS_EXPANDING 保留枚举；devops MVP 同步展开，不使用异步 expanding。
	STATUS_EXPANDING BlueprintStatus = "expanding"
	STATUS_DRAFT     BlueprintStatus = "draft"
	STATUS_RUNNING   BlueprintStatus = "running"
	STATUS_CLOSED    BlueprintStatus = "closed"
)

func (s BlueprintStatus) IsTerminal() bool {
	return s == STATUS_CLOSED
}

// BlueprintOutcome 关单结果。
type BlueprintOutcome string

const (
	OUTCOME_SUCCESS BlueprintOutcome = "success"
	OUTCOME_FAILED  BlueprintOutcome = "failed"
	OUTCOME_ABORTED BlueprintOutcome = "aborted"
)

func (o BlueprintOutcome) Title() string {
	switch o {
	case OUTCOME_SUCCESS:
		return "发布成功"
	case OUTCOME_FAILED:
		return "发布失败"
	case OUTCOME_ABORTED:
		return "发布终止"
	default:
		return ""
	}
}

// Blueprint 多流水线编排容器。
// 创建时仅生成待执行计划（PipelinePlans）；用户点击执行后才 RunPipeline。
type Blueprint struct {
	ID       string     `gorm:"column:id;type:varchar(100);primaryKey" json:"id" yaml:"id" description:"蓝图 Id"`
	Creator  string     `gorm:"column:creator;type:varchar(100)" json:"creator" yaml:"creator" description:"创建人"`
	CreateAt *time.Time `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty" yaml:"create_at,omitempty" description:"创建时间"`
	UpdateAt *time.Time `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty" yaml:"update_at,omitempty" description:"更新时间"`

	BlueprintSpec

	RefPipelineTasks       []*pipeline.PipelineTask `gorm:"-" json:"ref_pipeline_tasks,omitempty" yaml:"ref_pipeline_tasks,omitempty" description:"关联流水线运行（查询填充）"`
	EntityStageStates      []*EntityStageState      `gorm:"-" json:"entity_stage_states,omitempty" yaml:"entity_stage_states,omitempty" description:"实体阶段推进态"`
	RollbackStats          *RollbackStats           `gorm:"-" json:"rollback_stats,omitempty" yaml:"rollback_stats,omitempty" description:"打回统计"`
	ActiveRollbacksSummary *ActiveRollbacksSummary  `gorm:"-" json:"active_rollbacks_summary,omitempty" yaml:"active_rollbacks_summary,omitempty" description:"当前有效打回摘要"`
}

func (b *Blueprint) String() string {
	return pretty.ToJSON(b)
}

func (Blueprint) TableName() string {
	return "devops_pipeline_blueprints"
}

// BlueprintSpec 蓝图规格。
type BlueprintSpec struct {
	Namespace     string                         `gorm:"column:namespace;type:varchar(100);index;not null;default:'default'" json:"namespace,omitempty" yaml:"namespace,omitempty" description:"所属空间 code"`
	Name          string                         `gorm:"column:name;type:varchar(200);not null;default:''" json:"name,omitempty" yaml:"name,omitempty" description:"蓝图名称"`
	Description   string                         `gorm:"column:description;type:text" json:"description,omitempty" yaml:"description,omitempty" description:"蓝图描述"`
	Status        BlueprintStatus                `gorm:"column:status;type:varchar(50);index;not null;default:'draft'" json:"status,omitempty" yaml:"status,omitempty" description:"蓝图状态"`
	ScenarioName  string                         `gorm:"column:scenario_name;type:varchar(100);index;not null;default:''" json:"scenario_name,omitempty" yaml:"scenario_name,omitempty" description:"场景名"`
	Catalog       string                         `gorm:"column:catalog;type:varchar(100);not null;default:''" json:"catalog,omitempty" yaml:"catalog,omitempty" description:"目录/分类"`
	InputParams   map[string]any                 `gorm:"column:input_params;type:json;serializer:json" json:"input_params,omitempty" yaml:"input_params,omitempty" description:"场景输入参数"`
	Stages        []string                       `gorm:"column:stages;type:json;serializer:json" json:"stages,omitempty" yaml:"stages,omitempty" description:"阶段 code 列表"`
	StageSpecs    []StageSpec                    `gorm:"column:stage_specs;type:json;serializer:json" json:"stage_specs,omitempty" yaml:"stage_specs,omitempty" description:"阶段核心配置"`
	InputSchema   map[string]any                 `gorm:"column:input_schema;type:json;serializer:json" json:"input_schema,omitempty" yaml:"input_schema,omitempty" description:"场景入参说明"`
	PipelinePlans []*pipeline.RunPipelineRequest `gorm:"column:pipeline_plans;type:json;serializer:json" json:"pipeline_plans,omitempty" yaml:"pipeline_plans,omitempty" description:"流水线计划列表"`
	Stats         map[string]int                 `gorm:"column:stats;type:json;serializer:json" json:"stats,omitempty" yaml:"stats,omitempty" description:"统计计数"`
	CloseReason   string                         `gorm:"column:close_reason;type:varchar(200)" json:"close_reason,omitempty" yaml:"close_reason,omitempty" description:"关单原因码"`
	Outcome       BlueprintOutcome               `gorm:"column:outcome;type:varchar(50);not null;default:''" json:"outcome,omitempty" yaml:"outcome,omitempty" description:"关单结果"`
	CloseNote     string                         `gorm:"column:close_note;type:text" json:"close_note,omitempty" yaml:"close_note,omitempty" description:"关单备注"`
	OutcomeTitle  string                         `gorm:"-" json:"outcome_title,omitempty" yaml:"outcome_title,omitempty" description:"关单结果展示名"`
	CloseAt       *time.Time                     `gorm:"column:close_at" json:"close_at,omitempty" yaml:"close_at,omitempty" description:"关单时间"`
	Labels        map[string]string              `gorm:"column:labels;type:json;serializer:json" json:"labels,omitempty" yaml:"labels,omitempty" description:"标签"`
}

// ApplyBlueprintSpecDefaultsForCreate 创建时默认值与 stages / StageSpecs 同步。
func ApplyBlueprintSpecDefaultsForCreate(spec *BlueprintSpec) {
	if spec == nil {
		return
	}
	applyBlueprintSpecDefaults(spec)
	stages, _ := ResolveStages(spec.InputParams, spec.Stages)
	spec.Stages = stages
	if len(stages) > 0 {
		spec.InputParams = EnsureStagesInInput(spec.InputParams, stages)
	}
	HydrateStageSpecsOnWrite(spec)
}

func applyBlueprintSpecDefaults(spec *BlueprintSpec) {
	if spec == nil {
		return
	}
	spec.Namespace = strings.TrimSpace(spec.Namespace)
	if spec.Namespace == "" {
		spec.Namespace = namespace.DEFAULT_NS_NAME
	}
	if spec.Status == "" {
		spec.Status = STATUS_DRAFT
	}
	if spec.InputParams == nil {
		spec.InputParams = map[string]any{}
	}
	if spec.Stages == nil {
		spec.Stages = []string{}
	}
	if spec.StageSpecs == nil {
		spec.StageSpecs = []StageSpec{}
	}
	if spec.InputSchema == nil {
		spec.InputSchema = map[string]any{}
	}
	if spec.PipelinePlans == nil {
		spec.PipelinePlans = []*pipeline.RunPipelineRequest{}
	}
	if spec.Stats == nil {
		spec.Stats = map[string]int{}
	}
	if spec.Labels == nil {
		spec.Labels = map[string]string{}
	}
}

// EffectiveStages 有效阶段路径。
func (b *Blueprint) EffectiveStages() []string {
	if b == nil {
		return nil
	}
	return b.BlueprintSpec.EffectiveStages()
}

func (s BlueprintSpec) EffectiveStages() []string {
	if len(s.Stages) > 0 {
		return append([]string(nil), s.Stages...)
	}
	if !ScenarioNameEnablesStages(s.ScenarioName) && !HasExplicitStages(s.InputParams) {
		return nil
	}
	stages, err := ParseStagesFromInput(s.InputParams)
	if err != nil || len(stages) == 0 {
		return nil
	}
	return stages
}

// DeriveOutcomeTitle 填充不落库展示字段。
func (b *Blueprint) DeriveOutcomeTitle() {
	if b == nil {
		return
	}
	b.OutcomeTitle = b.Outcome.Title()
}
