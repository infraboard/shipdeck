package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/exception"
)

// AllowedStageParamKeys 打回态可 PATCH 的参数键（不含 global）。
func AllowedStageParamKeys(contract ScenarioContract, stage string) map[string]struct{} {
	stage = strings.TrimSpace(stage)
	out := map[string]struct{}{}
	for _, k := range contract.StageParamKeys[stage] {
		if k = strings.TrimSpace(k); k != "" {
			out[k] = struct{}{}
		}
	}
	for _, k := range contract.PerPlanParamKeys {
		if k = strings.TrimSpace(k); k == "" {
			continue
		}
		// 身份字段不可通过打回 PATCH 改写
		if k == "app_id" || k == "app_name" || k == "stage" {
			continue
		}
		out[k] = struct{}{}
	}
	return out
}

// PatchPlanParams 将 params 写入指定 entity@stage 的主计划（绕过 PUT 不变性）。
func PatchPlanParams(rec *Blueprint, entity, stage string, params map[string]any, allowed map[string]struct{}) error {
	if rec == nil {
		return exception.NewBadRequest("blueprint is nil")
	}
	entity = strings.TrimSpace(entity)
	stage = strings.TrimSpace(stage)
	if entity == "" || stage == "" {
		return exception.NewBadRequest("entity and stage are required")
	}
	planKey := BuildPlanKey(entity, stage, false)
	plan := rec.PipelinePlanByKey(planKey)
	if plan == nil {
		return exception.NewBadRequest("未找到计划 %s", planKey)
	}
	for name, raw := range params {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := allowed[name]; !ok {
			return exception.NewBadRequest("参数「%s」不在阶段「%s」可编辑白名单", name, StageTitle(stage))
		}
		val := strings.TrimSpace(fmt.Sprint(raw))
		if val == "<nil>" {
			val = ""
		}
		setPlanParam(plan, name, val)
		syncInputParamFromPatch(rec, entity, stage, name, val)
	}
	return nil
}

// PatchStageEnvName 更新某 stage 下全部主计划的 env_name，并回写 apps.*.{dev_env|...}。
func PatchStageEnvName(rec *Blueprint, stage, envName string) error {
	if rec == nil {
		return exception.NewBadRequest("blueprint is nil")
	}
	stage = strings.TrimSpace(stage)
	envName = strings.TrimSpace(envName)
	if stage == "" || envName == "" {
		return exception.NewBadRequest("stage and env_name are required")
	}
	updated := 0
	for _, plan := range rec.PipelinePlans {
		if plan == nil || plan.Labels == nil {
			continue
		}
		if strings.TrimSpace(plan.Labels[LabelBlueprintStage]) != stage {
			continue
		}
		if strings.TrimSpace(plan.Labels[LabelBlueprintPlanRole]) == PlanRoleAdmission {
			continue
		}
		setPlanParam(plan, "env_name", envName)
		updated++
	}
	if updated == 0 {
		return exception.NewBadRequest("阶段「%s」下没有可更新的计划", StageTitle(stage))
	}
	field := AppEnvFieldForStage(stage)
	if field == "" || rec.InputParams == nil {
		return nil
	}
	raw, ok := rec.InputParams["apps"]
	if !ok {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	for _, elem := range list {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		m[field] = envName
	}
	return nil
}

func setPlanParam(plan *pipeline.RunPipelineRequest, name, value string) {
	if plan == nil {
		return
	}
	name = strings.TrimSpace(name)
	for _, p := range plan.Params {
		if p != nil && strings.EqualFold(strings.TrimSpace(p.Name), name) {
			p.Value = value
			return
		}
	}
	plan.Params = append(plan.Params, &pipeline.PipelineRunParam{Name: name, Value: value})
}

func syncInputParamFromPatch(rec *Blueprint, entity, stage, name, value string) {
	if rec == nil || rec.InputParams == nil {
		return
	}
	switch name {
	case "git_branch":
		switch stage {
		case StageDev:
			rec.InputParams["dev_branch"] = value
		case StageTest, StageProd:
			rec.InputParams["test_branch"] = value
		}
	case "env_name":
		field := AppEnvFieldForStage(stage)
		if field == "" {
			return
		}
		raw, ok := rec.InputParams["apps"]
		if !ok {
			return
		}
		list, ok := raw.([]any)
		if !ok {
			return
		}
		for _, elem := range list {
			m, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			appName := StringParam(m, "app_name")
			if appName == "" {
				appName = StringParam(m, "app_id")
			}
			if strings.TrimSpace(appName) == entity {
				m[field] = value
			}
		}
	}
}

// AggregateRollbackStats 聚合打回统计。
func AggregateRollbackStats(rollbacks []*StageRollback, items []*StageRollbackItem, states []*EntityStageState, threshold int) *RollbackStats {
	if threshold <= 0 {
		threshold = 3
	}
	stats := &RollbackStats{
		ByFromStage: map[string]int{},
	}
	for _, rb := range rollbacks {
		if rb == nil {
			continue
		}
		stats.TotalEvents++
		if rb.RevokedAt != nil {
			stats.RevokedEvents++
		}
		fs := strings.TrimSpace(rb.FromStage)
		if fs != "" {
			stats.ByFromStage[fs]++
		}
	}
	for _, it := range items {
		if it == nil || it.Revoked || it.UnwoundAt != nil {
			continue
		}
		stats.TotalEntityHits++
	}
	over := []string{}
	for _, st := range states {
		if st == nil {
			continue
		}
		if st.RollbackCount > stats.MaxEntityRollbackCount {
			stats.MaxEntityRollbackCount = st.RollbackCount
		}
		if st.RollbackCount >= threshold {
			over = append(over, st.Entity+"@"+st.Stage)
		}
	}
	stats.EntitiesOverThreshold = over
	return stats
}

// BuildActiveRollbacksSummary 当前未撤销打回摘要。
func BuildActiveRollbacksSummary(rollbacks []*StageRollback) *ActiveRollbacksSummary {
	sum := &ActiveRollbacksSummary{}
	var latest *StageRollback
	for _, rb := range rollbacks {
		if rb == nil || rb.RevokedAt != nil {
			continue
		}
		sum.Count++
		if latest == nil || (rb.CreatedAt != nil && latest.CreatedAt != nil && rb.CreatedAt.After(*latest.CreatedAt)) ||
			(rb.SequenceNo > latest.SequenceNo) {
			latest = rb
		}
	}
	if latest != nil {
		sum.ToStage = latest.ToStage
		sum.LatestRollbackID = latest.ID
	}
	return sum
}

// EntitiesEligibleForRollback 可打回实体：from_stage 已推进过。
func EntitiesEligibleForRollback(states []*EntityStageState, fromStage string, candidates []string) []string {
	fromStage = strings.TrimSpace(fromStage)
	byKey := indexEntityStageStates(states)
	var out []string
	for _, entity := range candidates {
		entity = strings.TrimSpace(entity)
		if entity == "" {
			continue
		}
		st := byKey[entity+"@"+fromStage]
		if st == nil {
			continue
		}
		switch st.Status {
		case EntityStagePassed, EntityStageAwaitingConfirm, EntityStageFailed, EntityStageRunning, EntityStageNeedsReverify:
			out = append(out, entity)
		}
	}
	return out
}

// AllBlueprintEntities 从 input apps / plans 收集实体名。
func AllBlueprintEntities(rec *Blueprint) []string {
	if rec == nil {
		return nil
	}
	apps := appsFromInput(rec.InputParams)
	if len(apps) > 0 {
		return apps
	}
	seen := map[string]struct{}{}
	var out []string
	for _, p := range rec.PipelinePlans {
		if p == nil || p.Labels == nil {
			continue
		}
		e := strings.TrimSpace(p.Labels[LabelBlueprintEntity])
		if e == "" {
			continue
		}
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	return out
}
