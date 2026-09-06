package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// AppPlanPreviewItem 创建前单应用×阶段模板预览。
type AppPlanPreviewItem struct {
	AppID          string `json:"app_id" description:"应用 Id"`
	AppName        string `json:"app_name,omitempty" description:"app name"`
	GitBranch      string `json:"git_branch,omitempty" description:"git branch"`
	Stage          string `json:"stage,omitempty" description:"阶段"`
	EnvName        string `json:"env_name,omitempty" description:"env name"`
	TemplateID     string `json:"template_id,omitempty" description:"template id"`
	PlanKey        string `json:"plan_key,omitempty" description:"plan key"`
	Compatible     bool   `json:"compatible" description:"compatible"`
	BlockingReason string `json:"blocking_reason,omitempty" description:"blocking reason"`
}

// PreviewBlueprintPlansResponse 蓝图计划预览。
type PreviewBlueprintPlansResponse struct {
	Items  []*AppPlanPreviewItem `json:"items" description:"列表项"`
	Stages []string              `json:"stages,omitempty" description:"各阶段计划预览"`
	Ready  bool                  `json:"ready" description:"是否就绪"`
}

// PreviewBlueprintPlans 按 apps × stages 解析模板 ID（MVP：显式配置，不做自动匹配）。
func PreviewBlueprintPlans(scenarioName string, input map[string]any) (*PreviewBlueprintPlansResponse, error) {
	_ = scenarioName
	stages, err := ParseStagesFromInput(input)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	if len(stages) == 0 {
		stages = ReleaseStagesForPublishType(StringParam(input, "publish_type"))
		if len(stages) == 0 {
			stages = append([]string(nil), ReleaseStages...)
		}
	}
	rows, err := previewAppRowsFromInput(input, stages)
	if err != nil {
		return nil, err
	}
	items := make([]*AppPlanPreviewItem, 0, len(rows))
	ready := true
	for _, row := range rows {
		item := &AppPlanPreviewItem{
			AppID:     row.appID,
			AppName:   row.appName,
			GitBranch: row.gitBranch,
			Stage:     row.stage,
			EnvName:   row.envName,
			TemplateID: row.templateID,
			PlanKey:   BuildPlanKey(row.appName, row.stage, false),
		}
		if item.TemplateID == "" {
			item.Compatible = false
			item.BlockingReason = "未配置 template_id（stage_templates / default_templates）"
			ready = false
		} else {
			item.Compatible = true
		}
		items = append(items, item)
	}
	return &PreviewBlueprintPlansResponse{Items: items, Stages: stages, Ready: ready}, nil
}

type previewAppRow struct {
	appID      string
	appName    string
	gitBranch  string
	stage      string
	envName    string
	templateID string
}

func previewAppRowsFromInput(input map[string]any, stageList []string) ([]previewAppRow, error) {
	if input == nil {
		return nil, exception.NewBadRequest("input_params.apps 不能为空")
	}
	raw, ok := input["apps"]
	if !ok || raw == nil {
		return nil, exception.NewBadRequest("input_params.apps 不能为空")
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, exception.NewBadRequest("input_params.apps 须为对象数组")
	}
	if len(list) == 0 {
		return nil, exception.NewBadRequest("input_params.apps 不能为空")
	}

	needDev := StagesNeedDevBranch(stageList)
	out := make([]previewAppRow, 0, len(list)*len(stageList))
	for i, elem := range list {
		m, ok := elem.(map[string]any)
		if !ok {
			return nil, exception.NewBadRequest("input_params.apps[%d] 须为对象", i)
		}
		appID := StringParam(m, "app_id")
		if appID == "" {
			return nil, exception.NewBadRequest("input_params.apps[%d].app_id 必填", i)
		}
		devBranch := StringParam(m, "dev_branch")
		if devBranch == "" {
			devBranch = StringParam(m, "git_branch")
		}
		if devBranch == "" {
			devBranch = StringParam(m, "branch")
		}
		if needDev && devBranch == "" {
			return nil, exception.NewBadRequest("input_params.apps[%d].dev_branch 必填", i)
		}
		testBranch := StringParam(m, "test_branch")
		appName := StringParam(m, "app_name")
		if appName == "" {
			appName = appID
		}

		for _, stage := range stageList {
			branch, ok := previewBranchForStage(devBranch, testBranch, stage)
			if !ok {
				continue
			}
			out = append(out, previewAppRow{
				appID:      appID,
				appName:    appName,
				gitBranch:  branch,
				stage:      stage,
				envName:    EnvForStageFromAppFields(m, stage),
				templateID: resolveTemplateID(m, input, stage),
			})
		}
	}
	return out, nil
}

// EnvForStageFromAppFields 从 apps 项字段解析某 stage 的 env。
func EnvForStageFromAppFields(fields map[string]any, stage string) string {
	if fields == nil {
		return ""
	}
	if f := AppEnvFieldForStage(stage); f != "" {
		if v := StringParam(fields, f); v != "" {
			return v
		}
	}
	return StringParam(fields, "env_name")
}

func resolveTemplateID(app, input map[string]any, stage string) string {
	if v := previewOverrideForStage(app, stage); v != "" {
		return v
	}
	return previewDefaultForStage(input, stage)
}

func previewOverrideForStage(m map[string]any, stage string) string {
	if raw, ok := m["stage_templates"]; ok && raw != nil {
		switch tm := raw.(type) {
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
	return StringParam(m, "template_id")
}

func previewDefaultForStage(input map[string]any, stage string) string {
	if raw, ok := input["default_templates"]; ok && raw != nil {
		switch tm := raw.(type) {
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
	return StringParam(input, "template_id")
}

func previewBranchForStage(devBranch, testBranch, stage string) (string, bool) {
	switch strings.TrimSpace(stage) {
	case StageDev:
		if devBranch == "" {
			return "", false
		}
		return devBranch, true
	case StageTest, StageProd:
		if testBranch == "" {
			return "", false
		}
		return testBranch, true
	default:
		if devBranch != "" {
			return devBranch, true
		}
		if testBranch != "" {
			return testBranch, true
		}
		return "", false
	}
}

// ExpandPlansFromPreview 将预览结果转为待执行 RunPipelineRequest 列表（MVP 场景同步展开）。
func ExpandPlansFromPreview(ns, scenario string, input map[string]any) ([]*pipelineRunPlanDraft, error) {
	prev, err := PreviewBlueprintPlans(scenario, input)
	if err != nil {
		return nil, err
	}
	if !prev.Ready {
		return nil, exception.NewBadRequest("计划预览未就绪：存在未配置模板的应用/阶段")
	}
	out := make([]*pipelineRunPlanDraft, 0, len(prev.Items))
	for _, item := range prev.Items {
		if item == nil || !item.Compatible {
			continue
		}
		out = append(out, &pipelineRunPlanDraft{
			Namespace:  ns,
			Scenario:   scenario,
			PlanKey:    item.PlanKey,
			Entity:     item.AppName,
			Stage:      item.Stage,
			TemplateID: item.TemplateID,
			GitBranch:  item.GitBranch,
			EnvName:    item.EnvName,
			AppID:      item.AppID,
		})
	}
	return out, nil
}

// pipelineRunPlanDraft 内部展开草稿（impl 创建时转为 RunPipelineRequest）。
type pipelineRunPlanDraft struct {
	Namespace  string
	Scenario   string
	PlanKey    string
	Entity     string
	Stage      string
	TemplateID string
	GitBranch  string
	EnvName    string
	AppID      string
}

func (d *pipelineRunPlanDraft) String() string {
	if d == nil {
		return ""
	}
	return fmt.Sprintf("%s template=%s", d.PlanKey, d.TemplateID)
}
