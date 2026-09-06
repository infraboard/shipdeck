package blueprint

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

// ResolveOutcomeOnClose 关单时推断 outcome。
// Phase 2：优先按 EntityStageState；MVP：回退到关联流水线终态聚合。
func ResolveOutcomeOnClose(rec *Blueprint, states []*EntityStageState) BlueprintOutcome {
	if rec == nil {
		return OUTCOME_ABORTED
	}
	path := ReleasePathKeys(rec)
	if len(states) > 0 && len(path) > 0 {
		byKey := map[string]*EntityStageState{}
		for _, st := range states {
			if st == nil {
				continue
			}
			byKey[st.Entity+"@"+st.Stage] = st
		}
		allPassed := true
		anyFailed := false
		for _, key := range path {
			st := byKey[key]
			if st == nil {
				allPassed = false
				continue
			}
			switch st.Status {
			case EntityStagePassed:
			case EntityStageFailed:
				anyFailed = true
				allPassed = false
			default:
				allPassed = false
			}
		}
		if allPassed {
			return OUTCOME_SUCCESS
		}
		if anyFailed {
			return OUTCOME_FAILED
		}
		return OUTCOME_ABORTED
	}
	return ResolveOutcomeFromRefPipelines(rec.RefPipelineTasks, MainPlanCount(rec))
}

// MainPlanCount 发布路径主计划数（不含 admission）。
func MainPlanCount(rec *Blueprint) int {
	if rec == nil {
		return 0
	}
	if path := ReleasePathKeys(rec); len(path) > 0 {
		return len(path)
	}
	n := 0
	for _, p := range rec.PipelinePlans {
		if p == nil {
			continue
		}
		if isAdmissionRunRequest(p) {
			continue
		}
		n++
	}
	return n
}

func isAdmissionRunRequest(p *pipeline.RunPipelineRequest) bool {
	if p == nil {
		return false
	}
	key := PlanKeyFromRunRequest(p)
	if IsAdmissionPlanKey(key) {
		return true
	}
	if p.Labels != nil && strings.TrimSpace(p.Labels[LabelBlueprintPlanRole]) == PlanRoleAdmission {
		return true
	}
	return false
}

func isAdmissionPipelineTask(t *pipeline.PipelineTask) bool {
	if t == nil {
		return false
	}
	key := PlanKeyFromPipelineTask(t)
	if IsAdmissionPlanKey(key) {
		return true
	}
	if t.Labels != nil && strings.TrimSpace(t.Labels[LabelBlueprintPlanRole]) == PlanRoleAdmission {
		return true
	}
	return false
}

// ResolveOutcomeFromRefPipelines MVP：仅按主计划（entity@stage）判定；admission 失败记入 failed。
// mainPlanCount 为期望的主计划数（见 MainPlanCount），不含 -admission。
func ResolveOutcomeFromRefPipelines(tasks []*pipeline.PipelineTask, mainPlanCount int) BlueprintOutcome {
	if len(tasks) == 0 {
		return OUTCOME_ABORTED
	}
	latest := map[string]*pipeline.PipelineTask{}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		key := PlanKeyFromPipelineTask(t)
		if key == "" {
			continue
		}
		prev := latest[key]
		if prev == nil || t.StartAt.After(prev.StartAt) {
			latest[key] = t
		}
	}

	mainLatest := map[string]*pipeline.PipelineTask{}
	anyFailed := false
	for key, t := range latest {
		if t.Status == pipeline.STATUS_FAILED {
			anyFailed = true
		}
		if isAdmissionPipelineTask(t) || IsAdmissionPlanKey(key) {
			continue
		}
		mainLatest[key] = t
	}

	if mainPlanCount > 0 && len(mainLatest) < mainPlanCount {
		if anyFailed {
			return OUTCOME_FAILED
		}
		return OUTCOME_ABORTED
	}

	allSuccess := true
	for _, t := range mainLatest {
		switch t.Status {
		case pipeline.STATUS_SUCCESS:
		case pipeline.STATUS_FAILED:
			anyFailed = true
			allSuccess = false
		default:
			allSuccess = false
		}
	}
	// admission 或主计划失败优先于 success（主计划齐且无失败才算发布成功）
	if anyFailed {
		return OUTCOME_FAILED
	}
	if allSuccess && len(mainLatest) > 0 {
		return OUTCOME_SUCCESS
	}
	return OUTCOME_ABORTED
}

// ReleasePathKeys 发布路径上的 entity@stage 键（按 EffectiveStages × apps）。
func ReleasePathKeys(rec *Blueprint) []string {
	if rec == nil {
		return nil
	}
	stages := rec.EffectiveStages()
	if len(stages) == 0 {
		return nil
	}
	apps := appsFromInput(rec.InputParams)
	if len(apps) == 0 {
		// 回退：从 plans 的 entity/stage labels 收集
		seen := map[string]struct{}{}
		var out []string
		for _, p := range rec.PipelinePlans {
			if p == nil || p.Labels == nil {
				continue
			}
			if strings.TrimSpace(p.Labels[LabelBlueprintPlanRole]) == PlanRoleAdmission {
				continue
			}
			e := strings.TrimSpace(p.Labels[LabelBlueprintEntity])
			st := strings.TrimSpace(p.Labels[LabelBlueprintStage])
			if e == "" || st == "" {
				continue
			}
			key := e + "@" + st
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, key)
		}
		return out
	}
	out := make([]string, 0, len(apps)*len(stages))
	for _, app := range apps {
		for _, st := range stages {
			out = append(out, BuildPlanKey(app, st, false))
		}
	}
	return out
}

func appsFromInput(input map[string]any) []string {
	if input == nil {
		return nil
	}
	raw, ok := input["apps"]
	if !ok || raw == nil {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, elem := range list {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		name := StringParam(m, "app_name")
		if name == "" {
			name = StringParam(m, "app_id")
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// AggregateRunStats 从关联流水线聚合 stats。
func AggregateRunStats(tasks []*pipeline.PipelineTask) map[string]int {
	stats := map[string]int{
		"total": 0, "success": 0, "failed": 0, "running": 0, "pending": 0, "canceled": 0,
	}
	latest := map[string]*pipeline.PipelineTask{}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		key := PlanKeyFromPipelineTask(t)
		if key == "" {
			key = t.Id
		}
		prev := latest[key]
		if prev == nil || t.StartAt.After(prev.StartAt) {
			latest[key] = t
		}
	}
	for _, t := range latest {
		stats["total"]++
		switch t.Status {
		case pipeline.STATUS_SUCCESS:
			stats["success"]++
		case pipeline.STATUS_FAILED:
			stats["failed"]++
		case pipeline.STATUS_RUNNING:
			stats["running"]++
		case pipeline.STATUS_PENDDING:
			stats["pending"]++
		case pipeline.STATUS_CANCELED:
			stats["canceled"]++
		}
	}
	return stats
}

// DeriveBlueprintStatusFromStats 由 stats 推导蓝图状态（未关闭时）。
func DeriveBlueprintStatusFromStats(stats map[string]int, closed bool) BlueprintStatus {
	if closed {
		return STATUS_CLOSED
	}
	if stats == nil {
		return STATUS_DRAFT
	}
	if stats["running"] > 0 || stats["pending"] > 0 {
		return STATUS_RUNNING
	}
	if stats["total"] == 0 {
		return STATUS_DRAFT
	}
	return STATUS_RUNNING
}
