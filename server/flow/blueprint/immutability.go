package blueprint

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/exception"
)

// ApplyBlueprintImmutability 更新蓝图时保留已开始计划的身份字段。
// 规则：
//  1. 始终：已有 ref run 的 plan_key 不可删、不可改 entity/stage/template 身份
//  2. 可选：contract.stage_freeze 命中且该 stage 已开始 → 禁止同 stage 新增 plan
func ApplyBlueprintImmutability(old, next []*pipeline.RunPipelineRequest, startedKeys map[string]struct{}, contract ScenarioContract) ([]*pipeline.RunPipelineRequest, error) {
	if next == nil {
		next = []*pipeline.RunPipelineRequest{}
	}
	if startedKeys == nil {
		startedKeys = map[string]struct{}{}
	}
	oldByKey := map[string]*pipeline.RunPipelineRequest{}
	for _, p := range old {
		if p == nil {
			continue
		}
		k := PlanKeyFromRunRequest(p)
		if k != "" {
			oldByKey[k] = p
		}
	}
	nextByKey := map[string]*pipeline.RunPipelineRequest{}
	for i, p := range next {
		if p == nil {
			return nil, exception.NewBadRequest("pipeline_plans[%d] 不能为空", i)
		}
		k := PlanKeyFromRunRequest(p)
		if k == "" {
			return nil, exception.NewBadRequest("pipeline_plans[%d] 缺少 plan_key", i)
		}
		nextByKey[k] = p
	}
	// 已开始的 plan 必须保留
	for k := range startedKeys {
		if _, ok := nextByKey[k]; !ok {
			op := oldByKey[k]
			if op == nil {
				continue
			}
			next = append(next, op)
			nextByKey[k] = op
		} else {
			// 合并：身份字段以 old 为准
			mergePreserveIdentity(oldByKey[k], nextByKey[k])
		}
	}
	// stage freeze：已开始 stage 禁止新增 plan
	startedStages := map[string]struct{}{}
	for k := range startedKeys {
		if op := oldByKey[k]; op != nil && op.Labels != nil {
			if st := strings.TrimSpace(op.Labels[LabelBlueprintStage]); st != "" {
				startedStages[st] = struct{}{}
			}
		}
	}
	for k, p := range nextByKey {
		if _, started := startedKeys[k]; started {
			continue
		}
		st := ""
		if p.Labels != nil {
			st = strings.TrimSpace(p.Labels[LabelBlueprintStage])
		}
		if st == "" || !StageUsesFreeze(contract, st) {
			continue
		}
		if _, ok := startedStages[st]; ok {
			return nil, exception.NewBadRequest("阶段「%s」已冻结，不能新增计划 %s", StageTitle(st), k)
		}
	}
	if err := NormalizePipelinePlans(next); err != nil {
		return nil, err
	}
	return next, nil
}

func mergePreserveIdentity(old, next *pipeline.RunPipelineRequest) {
	if old == nil || next == nil {
		return
	}
	next.TemplateId = old.TemplateId
	if next.Labels == nil {
		next.Labels = map[string]string{}
	}
	for _, k := range []string{LabelBlueprintPlanKey, LabelBlueprintEntity, LabelBlueprintStage, LabelBlueprintPlanRole, LabelBlueprintScenario} {
		if v := strings.TrimSpace(old.Labels[k]); v != "" {
			next.Labels[k] = v
		}
	}
	next.BlueprintPlanKey = PlanKeyFromRunRequest(next)
	// app_id / git_branch 身份参数保留
	for _, name := range []string{"app_id", "git_branch"} {
		if v := PlanParamValue(old, name); v != "" {
			ApplyParamOverridesToRunRequest(next, map[string]any{name: v})
		}
	}
}

// StartedPlanKeysFromRefs 从已执行流水线推导已开始的 plan_key 集合。
func StartedPlanKeysFromRefs(refs []*pipeline.PipelineTask) map[string]struct{} {
	out := map[string]struct{}{}
	for _, t := range refs {
		if t == nil {
			continue
		}
		if k := PlanKeyFromPipelineTask(t); k != "" {
			out[k] = struct{}{}
		}
	}
	return out
}
