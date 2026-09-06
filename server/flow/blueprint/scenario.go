package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/exception"
)

const ScenarioMultiApp = "multi_app"

// BuiltinScenarios MVP 内置场景。
func BuiltinScenarios() []*ScenarioInfo {
	c := DefaultMultiAppContract()
	return []*ScenarioInfo{
		{
			Name:           ScenarioMultiApp,
			Title:          "多应用发布",
			Description:    "按 apps × stages 展开流水线计划，逐条执行；可配准入模板",
			SupportsStages: true,
			Contract:       c,
		},
	}
}

// ExpandScenarioPlans 按场景将 input 展开为 pipeline_plans（含可选 admission）。
func ExpandScenarioPlans(ns, scenario string, input map[string]any) ([]*pipeline.RunPipelineRequest, error) {
	scenario = strings.TrimSpace(scenario)
	if scenario == "" {
		scenario = ScenarioMultiApp
	}
	contract := ContractForScenario(scenario)
	if err := ValidateAdmissionTemplates(contract, input); err != nil {
		return nil, err
	}
	return expandMultiAppPlans(ns, scenario, input, contract)
}

// ValidateAdmissionTemplates 按契约校验 admission_templates（仅对实际发布路径中的 stage）。
func ValidateAdmissionTemplates(c ScenarioContract, input map[string]any) error {
	if input == nil {
		input = map[string]any{}
	}
	stages, _ := ParseStagesFromInput(input)
	if len(stages) == 0 {
		stages = append([]string(nil), c.Stages...)
	}
	inPath := map[string]struct{}{}
	for _, s := range stages {
		inPath[strings.TrimSpace(s)] = struct{}{}
	}
	for stage, pol := range c.StageAdmissionPolicy {
		if _, ok := inPath[stage]; !ok {
			continue
		}
		tpl := admissionTemplateForStage(input, stage)
		if pol.Required && tpl == "" {
			return exception.NewBadRequest("阶段「%s」须配置 admission_templates.%s", StageTitle(stage), stage)
		}
		if !pol.Enabled && tpl != "" {
			return exception.NewBadRequest("阶段「%s」不允许配置准入模板", StageTitle(stage))
		}
	}
	return nil
}

func admissionTemplateForStage(input map[string]any, stage string) string {
	raw, ok := input["admission_templates"]
	if !ok || raw == nil {
		return ""
	}
	switch tm := raw.(type) {
	case map[string]any:
		return StringParam(tm, stage)
	case map[string]string:
		return strings.TrimSpace(tm[stage])
	default:
		return ""
	}
}

func expandMultiAppPlans(ns, scenario string, input map[string]any, contract ScenarioContract) ([]*pipeline.RunPipelineRequest, error) {
	drafts, err := ExpandPlansFromPreview(ns, scenario, input)
	if err != nil {
		return nil, err
	}
	out := make([]*pipeline.RunPipelineRequest, 0, len(drafts)*2)
	for _, d := range drafts {
		if d == nil {
			continue
		}
		main := draftToRunRequest(ns, scenario, d, PlanRoleMain, d.TemplateID, d.PlanKey)
		out = append(out, main)

		admTpl := ""
		if appAdm := admissionTemplateFromApp(input, d.AppID, d.Stage); appAdm != "" {
			admTpl = appAdm
		} else {
			admTpl = admissionTemplateForStage(input, d.Stage)
		}
		if admTpl == "" {
			continue
		}
		if pol, ok := contract.StageAdmissionPolicy[d.Stage]; ok && !pol.Enabled {
			continue
		}
		admKey := BuildPlanKey(d.Entity, d.Stage, true)
		admDraft := *d
		admDraft.PlanKey = admKey
		admDraft.TemplateID = admTpl
		out = append(out, draftToRunRequest(ns, scenario, &admDraft, PlanRoleAdmission, admTpl, admKey))
	}
	if err := NormalizePipelinePlans(out); err != nil {
		return nil, err
	}
	ApplyScenarioLabelToPlans(out, scenario)
	return out, nil
}

func admissionTemplateFromApp(input map[string]any, appID, stage string) string {
	raw, ok := input["apps"]
	if !ok || raw == nil {
		return ""
	}
	list, ok := raw.([]any)
	if !ok {
		return ""
	}
	for _, elem := range list {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		if StringParam(m, "app_id") != appID {
			continue
		}
		if nested, ok := m["admission_templates"]; ok && nested != nil {
			switch tm := nested.(type) {
			case map[string]any:
				if v := StringParam(tm, stage); v != "" {
					return v
				}
			case map[string]string:
				if v := strings.TrimSpace(tm[stage]); v != "" {
					return v
				}
			}
		}
	}
	return ""
}

func draftToRunRequest(ns, scenario string, d *pipelineRunPlanDraft, role, templateID, planKey string) *pipeline.RunPipelineRequest {
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = ns
	req.TemplateId = templateID
	req.Description = planKey
	req.Labels = ApplyStageLabelsWithRole(map[string]string{
		LabelBlueprintScenario: scenario,
	}, d.Entity, d.Stage, role)
	req.Labels[LabelBlueprintPlanKey] = planKey
	params := pipeline.PipelineRunParams{}
	if d.AppID != "" {
		params = append(params, &pipeline.PipelineRunParam{Name: "app_id", Value: d.AppID})
	}
	if d.Entity != "" {
		params = append(params, &pipeline.PipelineRunParam{Name: "app_name", Value: d.Entity})
	}
	if d.GitBranch != "" {
		params = append(params, &pipeline.PipelineRunParam{Name: "git_branch", Value: d.GitBranch})
	}
	if d.EnvName != "" {
		params = append(params, &pipeline.PipelineRunParam{Name: "env_name", Value: d.EnvName})
	}
	if d.Stage != "" {
		params = append(params, &pipeline.PipelineRunParam{Name: "stage", Value: d.Stage})
	}
	req.Params = params
	req.BlueprintPlanKey = planKey
	return req
}

// TemplateSupportsScenario 模板是否声明支持场景。
func TemplateSupportsScenario(scenarios []string, scenario string) bool {
	scenario = strings.TrimSpace(scenario)
	if scenario == "" {
		return false
	}
	if len(scenarios) == 0 {
		return false
	}
	for _, s := range scenarios {
		if strings.TrimSpace(s) == scenario || strings.TrimSpace(s) == "*" {
			return true
		}
	}
	return false
}

// ValidateBlueprintTemplateDryRun 校验模板场景适配（领域级，供 impl 调用）。
func ValidateBlueprintTemplateDryRun(scenario string, templateScenarios []string) error {
	if !TemplateSupportsScenario(templateScenarios, scenario) {
		return fmt.Errorf("模板未声明支持场景 %q（blueprint_scenarios）", scenario)
	}
	return nil
}
