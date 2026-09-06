package blueprint

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

// SyncEntityStageStateFromRun 按单次流水线终态更新推进态。
// states 为当前蓝图全部推进态；找不到则追加一条。返回是否变更。
func SyncEntityStageStateFromRun(states []*EntityStageState, p *pipeline.PipelineTask, blueprintID string, completionManual bool) ([]*EntityStageState, bool) {
	if p == nil || !p.IsComplete() {
		return states, false
	}
	planKey := PlanKeyFromPipelineTask(p)
	entity := ""
	stage := ""
	role := PlanRoleMain
	if p.Labels != nil {
		entity = strings.TrimSpace(p.Labels[LabelBlueprintEntity])
		stage = strings.TrimSpace(p.Labels[LabelBlueprintStage])
		if r := strings.TrimSpace(p.Labels[LabelBlueprintPlanRole]); r != "" {
			role = r
		}
	}
	if entity == "" || stage == "" {
		return states, false
	}
	if role == PlanRoleAdmission || IsAdmissionPlanKey(planKey) {
		return syncAdmissionRun(states, p, blueprintID, entity, stage, planKey)
	}
	return syncMainRun(states, p, blueprintID, entity, stage, planKey, completionManual)
}

// MarkEntityStageRunning Run 发起时将推进态置为 running / admission pending。
func MarkEntityStageRunning(states []*EntityStageState, blueprintID, entity, stage, planKey, ns string, admission bool) ([]*EntityStageState, bool) {
	st, states := upsertState(states, blueprintID, entity, stage, ns)
	now := time.Now()
	st.UpdateAt = &now
	if admission {
		st.AdmissionStatus = AdmissionPending
		st.AdmissionPlanKey = planKey
		return states, true
	}
	st.Status = EntityStageRunning
	st.ActivePlanKey = planKey
	return states, true
}

func syncAdmissionRun(states []*EntityStageState, p *pipeline.PipelineTask, blueprintID, entity, stage, planKey string) ([]*EntityStageState, bool) {
	st, states := upsertState(states, blueprintID, entity, stage, p.Namespace)
	st.AdmissionPlanKey = planKey
	st.AdmissionRunID = p.Id
	now := time.Now()
	st.UpdateAt = &now
	switch p.Status {
	case pipeline.STATUS_SUCCESS:
		st.AdmissionStatus = AdmissionPassed
		st.AdmissionPassedAt = &now
		if st.Status == "" || st.Status == EntityStageFailed {
			st.Status = EntityStageNotStarted
		}
	case pipeline.STATUS_FAILED, pipeline.STATUS_CANCELED:
		st.AdmissionStatus = AdmissionFailed
		st.Status = EntityStageFailed
	}
	return states, true
}

func syncMainRun(states []*EntityStageState, p *pipeline.PipelineTask, blueprintID, entity, stage, planKey string, completionManual bool) ([]*EntityStageState, bool) {
	st, states := upsertState(states, blueprintID, entity, stage, p.Namespace)
	st.ActivePlanKey = planKey
	st.ActiveRunID = p.Id
	now := time.Now()
	st.UpdateAt = &now
	switch p.Status {
	case pipeline.STATUS_SUCCESS:
		st.LastSuccessRunID = p.Id
		st.LastSuccessAt = &now
		if completionManual {
			st.Status = EntityStageAwaitingConfirm
		} else {
			st.Status = EntityStagePassed
		}
		states = recoverDownstreamAfterPassed(states, entity, stage)
	case pipeline.STATUS_FAILED, pipeline.STATUS_CANCELED:
		if st.Status == EntityStageNeedsReverify {
			// 保持待重新验证
		} else {
			st.Status = EntityStageFailed
		}
	}
	return states, true
}

func recoverDownstreamAfterPassed(states []*EntityStageState, entity, passedStage string) []*EntityStageState {
	// 简化：同 entity 下 status=rolled_back 的 stage 恢复 not_started
	_ = passedStage
	for _, st := range states {
		if st == nil || st.Entity != entity {
			continue
		}
		if st.Status == EntityStageRolledBack {
			st.Status = EntityStageNotStarted
		}
	}
	return states
}

func upsertState(states []*EntityStageState, blueprintID, entity, stage, ns string) (*EntityStageState, []*EntityStageState) {
	for _, st := range states {
		if st != nil && st.Entity == entity && st.Stage == stage {
			if strings.TrimSpace(st.Namespace) == "" {
				st.Namespace = ns
			}
			if strings.TrimSpace(st.BlueprintID) == "" {
				st.BlueprintID = blueprintID
			}
			return st, states
		}
	}
	st := &EntityStageState{
		BlueprintID:     blueprintID,
		Entity:          entity,
		Stage:           stage,
		Namespace:       ns,
		Generation:      1,
		Status:          EntityStageNotStarted,
		AdmissionStatus: AdmissionNone,
	}
	return st, append(states, st)
}

// CompletionManual 契约是否 manual 确认完成。
func CompletionManual(contract ScenarioContract) bool {
	if contract.StageCompletionDefault == nil {
		return true
	}
	mode := strings.TrimSpace(contract.StageCompletionDefault.Mode)
	return mode == "" || mode == "manual"
}

// ApplyTerminalEventToBlueprint MVP：用关联流水线重算 Stats/Status（不强制 EntityStageState）。
func ApplyTerminalEventToBlueprint(rec *Blueprint, refs []*pipeline.PipelineTask) {
	if rec == nil {
		return
	}
	rec.RefPipelineTasks = refs
	rec.Stats = AggregateRunStats(refs)
	if rec.Status == STATUS_CLOSED {
		rec.DeriveOutcomeTitle()
		return
	}
	rec.Status = DeriveBlueprintStatusFromStats(rec.Stats, false)
}
