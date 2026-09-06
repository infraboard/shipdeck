package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/exception"
)

// Plan / PipelineTask Labels。
const (
	LabelBlueprintPlanKey         = "blueprint_plan_key"
	LabelBlueprintScenario        = "blueprint_scenario"
	LabelBlueprintScenarioTaskID  = "blueprint_scenario_task_id"
	LabelBlueprintStage           = "blueprint_stage"
	LabelBlueprintEntity          = "blueprint_entity"
	LabelBlueprintPlanRole        = "blueprint_plan_role"
	LabelResolvedAppType          = "blueprint_resolved_app_type"
	LabelResolvedTemplateName     = "blueprint_resolved_template_name"
	LabelResolvedTemplateSource   = "blueprint_resolved_template_source"
	LabelResolvedTemplateReason   = "blueprint_resolved_template_reason"
	LabelResolvedAppSubType       = "blueprint_resolved_app_sub_type"
	LabelResolvedTemplateError    = "blueprint_resolved_template_error"
)

const (
	PlanRoleMain      = "main"
	PlanRoleAdmission = "admission"
)

// ApplyStageLabels 写入 entity / stage / plan_key（主计划）。
func ApplyStageLabels(labels map[string]string, entity, stage string) map[string]string {
	return ApplyStageLabelsWithRole(labels, entity, stage, PlanRoleMain)
}

// ApplyStageLabelsWithRole 写入 entity / stage / plan_key / plan_role。
func ApplyStageLabelsWithRole(labels map[string]string, entity, stage, role string) map[string]string {
	if labels == nil {
		labels = map[string]string{}
	}
	entity = strings.TrimSpace(entity)
	stage = strings.TrimSpace(stage)
	role = strings.TrimSpace(role)
	if role == "" {
		role = PlanRoleMain
	}
	if entity != "" {
		labels[LabelBlueprintEntity] = entity
	}
	if stage != "" {
		labels[LabelBlueprintStage] = stage
	}
	labels[LabelBlueprintPlanRole] = role
	if entity != "" && stage != "" {
		labels[LabelBlueprintPlanKey] = BuildPlanKey(entity, stage, role == PlanRoleAdmission)
	}
	return labels
}

// NormalizePipelinePlans 校验并补齐每条计划的 blueprint_plan_key（唯一）。
func NormalizePipelinePlans(plans []*pipeline.RunPipelineRequest) error {
	seen := make(map[string]struct{}, len(plans))
	for i, plan := range plans {
		if plan == nil {
			return exception.NewBadRequest("pipeline_plans[%d] 不能为空", i)
		}
		if plan.Labels == nil {
			plan.Labels = map[string]string{}
		}
		key := strings.TrimSpace(plan.Labels[LabelBlueprintPlanKey])
		if key == "" {
			key = inferPlanKeyFromPlan(plan, i)
			plan.Labels[LabelBlueprintPlanKey] = key
		}
		if key == "" {
			return exception.NewBadRequest("pipeline_plans[%d] 缺少 labels.%s", i, LabelBlueprintPlanKey)
		}
		if _, dup := seen[key]; dup {
			return exception.NewBadRequest("pipeline_plans 存在重复的 %s: %s", LabelBlueprintPlanKey, key)
		}
		seen[key] = struct{}{}
		plan.BlueprintPlanKey = key
	}
	return nil
}

// ApplyScenarioLabelToPlans 为每条计划写入 blueprint_scenario。
func ApplyScenarioLabelToPlans(plans []*pipeline.RunPipelineRequest, scenarioName string) {
	scenario := strings.TrimSpace(scenarioName)
	if scenario == "" {
		return
	}
	for _, plan := range plans {
		if plan == nil {
			continue
		}
		if plan.Labels == nil {
			plan.Labels = map[string]string{}
		}
		plan.Labels[LabelBlueprintScenario] = scenario
	}
}

func inferPlanKeyFromPlan(plan *pipeline.RunPipelineRequest, index int) string {
	if plan == nil {
		return ""
	}
	if e := strings.TrimSpace(plan.Labels[LabelBlueprintEntity]); e != "" {
		st := strings.TrimSpace(plan.Labels[LabelBlueprintStage])
		adm := strings.TrimSpace(plan.Labels[LabelBlueprintPlanRole]) == PlanRoleAdmission
		if st != "" {
			return BuildPlanKey(e, st, adm)
		}
		return e
	}
	for _, name := range []string{"app_name", "application", "service"} {
		if v := strings.TrimSpace(PlanParamValue(plan, name)); v != "" {
			return v
		}
	}
	if desc := strings.TrimSpace(plan.Description); desc != "" {
		return desc
	}
	return fmt.Sprintf("plan-%d", index)
}

// PlanParamValue 读取计划参数值（按名，忽略大小写）。
func PlanParamValue(plan *pipeline.RunPipelineRequest, name string) string {
	if plan == nil {
		return ""
	}
	for _, p := range plan.Params {
		if p != nil && strings.EqualFold(strings.TrimSpace(p.Name), name) {
			return strings.TrimSpace(p.Value)
		}
	}
	return ""
}

// PlanKeyFromPipelineTask 从已执行流水线 labels 读取计划键。
func PlanKeyFromPipelineTask(t *pipeline.PipelineTask) string {
	if t == nil || t.RunPipelineRequest == nil || t.Labels == nil {
		return ""
	}
	return strings.TrimSpace(t.Labels[LabelBlueprintPlanKey])
}

// PlanKeyFromRunRequest 从待执行计划 labels 读取计划键。
func PlanKeyFromRunRequest(req *pipeline.RunPipelineRequest) string {
	if req == nil || req.Labels == nil {
		return ""
	}
	return strings.TrimSpace(req.Labels[LabelBlueprintPlanKey])
}

// PipelinePlanByKey 按 blueprint_plan_key 查找计划。
func (b *Blueprint) PipelinePlanByKey(planKey string) *pipeline.RunPipelineRequest {
	if b == nil {
		return nil
	}
	planKey = strings.TrimSpace(planKey)
	for _, plan := range b.PipelinePlans {
		if plan != nil && PlanKeyFromRunRequest(plan) == planKey {
			return plan
		}
	}
	return nil
}

// IndexRefPipelineTasksByPlanKey 将已执行流水线按 plan_key 索引。
// 优先 EntityStageState.active_run_id；否则同 key 取 start_at 最新。
func (b *Blueprint) IndexRefPipelineTasksByPlanKey(stateByKey map[string]*EntityStageState) map[string]*pipeline.PipelineTask {
	out := make(map[string]*pipeline.PipelineTask)
	if b == nil {
		return out
	}
	for _, t := range b.RefPipelineTasks {
		if t == nil {
			continue
		}
		key := PlanKeyFromPipelineTask(t)
		if key == "" {
			continue
		}
		prev, ok := out[key]
		if !ok || pipelineTaskNewer(t, prev) {
			out[key] = t
		}
	}
	if len(stateByKey) == 0 {
		return out
	}
	for key, st := range stateByKey {
		if st == nil || strings.TrimSpace(st.ActiveRunID) == "" {
			continue
		}
		for _, t := range b.RefPipelineTasks {
			if t != nil && t.Id == st.ActiveRunID {
				out[key] = t
				if st.ActivePlanKey != "" {
					out[st.ActivePlanKey] = t
				}
				break
			}
		}
	}
	return out
}

// IndexRefPipelineTasksByPlanKeyLegacy 无推进态时 last-wins。
func (b *Blueprint) IndexRefPipelineTasksByPlanKeyLegacy() map[string]*pipeline.PipelineTask {
	return b.IndexRefPipelineTasksByPlanKey(nil)
}

// SyncBlueprintPlanKeysForDiff 从 labels 回填 BlueprintPlanKey（对比前调用）。
func SyncBlueprintPlanKeysForDiff(plans []*pipeline.RunPipelineRequest) {
	for _, plan := range plans {
		if plan == nil {
			continue
		}
		plan.BlueprintPlanKey = PlanKeyFromRunRequest(plan)
	}
}

func pipelineTaskNewer(a, b *pipeline.PipelineTask) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	return a.StartAt.After(b.StartAt)
}

// MergePlanLabelsIntoRun 执行前确保 labels 含 plan_key 与 scenario。
func MergePlanLabelsIntoRun(plan *pipeline.RunPipelineRequest, scenarioName string) {
	if plan == nil {
		return
	}
	if plan.Labels == nil {
		plan.Labels = map[string]string{}
	}
	if key := PlanKeyFromRunRequest(plan); key != "" {
		plan.Labels[LabelBlueprintPlanKey] = key
		plan.BlueprintPlanKey = key
	}
	if scenario := strings.TrimSpace(scenarioName); scenario != "" {
		plan.Labels[LabelBlueprintScenario] = scenario
	}
}
