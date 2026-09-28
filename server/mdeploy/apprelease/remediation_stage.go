package apprelease

// ApplyRemediationCompleteToStage 补救办结后让阶段离开 rolling_back。
// 落地 §4.8.4：rolling_back → failed，并清空 execution_ref，避免同环境锁与 open-execution 409。
// 无单独 remediation_completed 枚举。返回是否改写了阶段。
func ApplyRemediationCompleteToStage(stage *ReleaseStage) bool {
	if stage == nil {
		return false
	}
	changed := false
	if stage.Status == STAGE_STATUS_ROLLING_BACK {
		stage.Status = STAGE_STATUS_FAILED
		changed = true
	}
	if stage.ExecutionRef != nil {
		stage.ExecutionRef = nil
		changed = true
	}
	return changed
}
