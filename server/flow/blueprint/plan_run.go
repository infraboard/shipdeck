package blueprint

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func cloneRunPipelineRequest(in *pipeline.RunPipelineRequest) (*pipeline.RunPipelineRequest, error) {
	if in == nil {
		return nil, fmt.Errorf("RunPipelineRequest is nil")
	}
	b, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	out := pipeline.NewRunPipelineRequest()
	if err := json.Unmarshal(b, out); err != nil {
		return nil, err
	}
	return out, nil
}

// BuildPlanRunRequest 构造蓝图计划执行请求（不含权限校验）。
// 写入 Namespace、RefBlueprintId、plan labels；合并 param_overrides。
func BuildPlanRunRequest(rec *Blueprint, planKey string, paramOverrides map[string]any) (*pipeline.RunPipelineRequest, error) {
	if rec == nil {
		return nil, fmt.Errorf("blueprint is nil")
	}
	plan := rec.PipelinePlanByKey(planKey)
	if plan == nil {
		return nil, fmt.Errorf("未找到 plan_key=%s 的计划", planKey)
	}
	runReq, err := cloneRunPipelineRequest(plan)
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(rec.Namespace)
	if ns != "" {
		runReq.Namespace = ns
	}
	runReq.RefBlueprintId = rec.ID
	MergePlanLabelsIntoRun(runReq, rec.ScenarioName)
	if err := ValidateRunEnvParamOverrides(paramOverrides); err != nil {
		return nil, err
	}
	ApplyParamOverridesToRunRequest(runReq, paramOverrides)
	return runReq, nil
}
