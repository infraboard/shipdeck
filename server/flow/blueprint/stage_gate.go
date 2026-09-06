package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

// StageGateResult 门禁结果。
type StageGateResult struct {
	Blocked bool
	Reason  string
}

// ValidateStageGate 校验是否允许 Run 指定 plan。
// 有 EntityStageStates 时走推进态；否则回退流水线终态（MVP）。
func ValidateStageGate(rec *Blueprint, planKey string) StageGateResult {
	if rec == nil {
		return StageGateResult{Blocked: true, Reason: "blueprint is nil"}
	}
	if len(rec.EntityStageStates) > 0 {
		return ValidateStageGateWithStates(rec, planKey, rec.EntityStageStates)
	}
	return validateStageGateFromPipelines(rec, planKey)
}

// ValidateStageGateWithStates Phase 2：上一阶段须 passed；主 plan 须准入 passed（若配置了准入计划）。
func ValidateStageGateWithStates(rec *Blueprint, planKey string, states []*EntityStageState) StageGateResult {
	if rec == nil {
		return StageGateResult{Blocked: true, Reason: "blueprint is nil"}
	}
	planKey = strings.TrimSpace(planKey)
	plan := rec.PipelinePlanByKey(planKey)
	if plan == nil {
		return StageGateResult{Blocked: true, Reason: fmt.Sprintf("未找到 plan_key=%s", planKey)}
	}
	entity := strings.TrimSpace(plan.Labels[LabelBlueprintEntity])
	stage := strings.TrimSpace(plan.Labels[LabelBlueprintStage])
	role := strings.TrimSpace(plan.Labels[LabelBlueprintPlanRole])
	if role == "" {
		role = PlanRoleMain
	}
	stages := rec.EffectiveStages()
	byKey := indexEntityStageStates(states)

	if role == PlanRoleAdmission || IsAdmissionPlanKey(planKey) {
		return checkPreviousStageEntityPassed(entity, stage, stages, byKey)
	}

	st := byKey[entity+"@"+stage]
	if st != nil {
		switch st.Status {
		case EntityStagePassed, EntityStageRolledBack:
			return StageGateResult{Blocked: true, Reason: fmt.Sprintf("阶段「%s」当前状态为 %s，不能重复执行", StageTitle(stage), st.Status)}
		}
	}

	admKey := BuildPlanKey(entity, stage, true)
	if admPlan := rec.PipelinePlanByKey(admKey); admPlan != nil {
		if st == nil || st.AdmissionStatus != AdmissionPassed {
			return StageGateResult{
				Blocked: true,
				Reason:  fmt.Sprintf("须先完成准入流水线（%s）", admKey),
			}
		}
	}

	return checkPreviousStageEntityPassed(entity, stage, stages, byKey)
}

func validateStageGateFromPipelines(rec *Blueprint, planKey string) StageGateResult {
	planKey = strings.TrimSpace(planKey)
	plan := rec.PipelinePlanByKey(planKey)
	if plan == nil {
		return StageGateResult{Blocked: true, Reason: fmt.Sprintf("未找到 plan_key=%s", planKey)}
	}
	entity := strings.TrimSpace(plan.Labels[LabelBlueprintEntity])
	stage := strings.TrimSpace(plan.Labels[LabelBlueprintStage])
	role := strings.TrimSpace(plan.Labels[LabelBlueprintPlanRole])
	if role == "" {
		role = PlanRoleMain
	}

	stages := rec.EffectiveStages()
	indexed := rec.IndexRefPipelineTasksByPlanKey(nil)

	if role == PlanRoleAdmission || IsAdmissionPlanKey(planKey) {
		return checkPreviousStagePassed(entity, stage, stages, indexed)
	}

	admKey := BuildPlanKey(entity, stage, true)
	if admPlan := rec.PipelinePlanByKey(admKey); admPlan != nil {
		admRun := indexed[admKey]
		if admRun == nil || admRun.Status != pipeline.STATUS_SUCCESS {
			return StageGateResult{
				Blocked: true,
				Reason:  fmt.Sprintf("须先完成准入流水线（%s）", admKey),
			}
		}
	}

	return checkPreviousStagePassed(entity, stage, stages, indexed)
}

func indexEntityStageStates(states []*EntityStageState) map[string]*EntityStageState {
	out := map[string]*EntityStageState{}
	for _, st := range states {
		if st == nil {
			continue
		}
		out[st.Entity+"@"+st.Stage] = st
	}
	return out
}

func checkPreviousStageEntityPassed(entity, stage string, stages []string, byKey map[string]*EntityStageState) StageGateResult {
	prev := PreviousStageAmong(stage, stages)
	if prev == "" || entity == "" {
		return StageGateResult{}
	}
	st := byKey[entity+"@"+prev]
	if st == nil || st.Status != EntityStagePassed {
		return StageGateResult{
			Blocked: true,
			Reason:  fmt.Sprintf("须先确认完成「%s」后，才能开始「%s」", StageTitle(prev), StageTitle(stage)),
		}
	}
	return StageGateResult{}
}

func checkPreviousStagePassed(entity, stage string, stages []string, indexed map[string]*pipeline.PipelineTask) StageGateResult {
	prev := PreviousStageAmong(stage, stages)
	if prev == "" || entity == "" {
		return StageGateResult{}
	}
	prevKey := BuildPlanKey(entity, prev, false)
	run := indexed[prevKey]
	if run == nil || run.Status != pipeline.STATUS_SUCCESS {
		return StageGateResult{
			Blocked: true,
			Reason:  fmt.Sprintf("须先完成「%s」后，才能开始「%s」", StageTitle(prev), StageTitle(stage)),
		}
	}
	return StageGateResult{}
}

// IsAdmissionPlanKey 是否准入 plan_key。
func IsAdmissionPlanKey(planKey string) bool {
	return strings.HasSuffix(strings.TrimSpace(planKey), "-admission")
}

// BuildPlanRunPreview 构造执行前预览（参数 + 门禁 + 准入/待确认）。
func BuildPlanRunPreview(rec *Blueprint, planKey string) (*PlanRunPreview, error) {
	if rec == nil {
		return nil, fmt.Errorf("blueprint is nil")
	}
	plan := rec.PipelinePlanByKey(planKey)
	if plan == nil {
		return nil, fmt.Errorf("未找到 plan_key=%s", planKey)
	}
	gate := ValidateStageGate(rec, planKey)
	indexed := rec.IndexRefPipelineTasksByPlanKey(nil)
	entity := ""
	stage := ""
	role := PlanRoleMain
	if plan.Labels != nil {
		entity = strings.TrimSpace(plan.Labels[LabelBlueprintEntity])
		stage = strings.TrimSpace(plan.Labels[LabelBlueprintStage])
		if r := strings.TrimSpace(plan.Labels[LabelBlueprintPlanRole]); r != "" {
			role = r
		}
	}

	admissionBlocked := false
	awaitingConfirm := false
	byState := indexEntityStageStates(rec.EntityStageStates)
	st := byState[entity+"@"+stage]

	if role != PlanRoleAdmission && !IsAdmissionPlanKey(planKey) && entity != "" && stage != "" {
		admKey := BuildPlanKey(entity, stage, true)
		if admPlan := rec.PipelinePlanByKey(admKey); admPlan != nil {
			if st != nil {
				admissionBlocked = st.AdmissionStatus != AdmissionPassed
			} else {
				admRun := indexed[admKey]
				if admRun == nil || admRun.Status != pipeline.STATUS_SUCCESS {
					admissionBlocked = true
				}
			}
		}
	}

	if role != PlanRoleAdmission && !IsAdmissionPlanKey(planKey) {
		if st != nil {
			awaitingConfirm = st.Status == EntityStageAwaitingConfirm
		} else if run := indexed[planKey]; run != nil && run.Status == pipeline.STATUS_SUCCESS {
			// 无推进态时：主计划已成功且尚未关单 → 视为待确认
			if rec.Status != STATUS_CLOSED {
				awaitingConfirm = true
			}
		}
	}

	missing := missingPlanParams(plan)
	out := &PlanRunPreview{
		PlanKey:          planKey,
		TemplateId:       plan.TemplateId,
		Namespace:        rec.Namespace,
		Params:           plan.Params.ToMap(),
		Labels:           plan.Labels,
		GateBlocked:      gate.Blocked,
		GateReason:       gate.Reason,
		AdmissionBlocked: admissionBlocked,
		AwaitingConfirm:  awaitingConfirm,
		MissingParams:    missing,
		Ready:            !gate.Blocked && len(missing) == 0,
	}
	return out, nil
}

func missingPlanParams(plan *pipeline.RunPipelineRequest) []string {
	if plan == nil {
		return []string{"plan"}
	}
	var missing []string
	if strings.TrimSpace(plan.TemplateId) == "" {
		missing = append(missing, "template_id")
	}
	for _, name := range []string{"app_id", "env_name"} {
		if PlanParamValue(plan, name) == "" {
			missing = append(missing, name)
		}
	}
	return missing
}
