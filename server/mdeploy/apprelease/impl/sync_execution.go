package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
)

func (i *ApplicationReleaseServiceImpl) syncExecutionTerminal(ctx context.Context, in *apprelease.SyncExecutionTerminalRequest) error {
	if in == nil {
		return nil
	}
	rel, err := i.getById(ctx, in.ApplicationReleaseId, in.Namespace)
	if err != nil {
		log.Sub(i.Name()).Warn().Err(err).Msg("sync execution terminal: load release failed")
		return err
	}
	if rel.Status != apprelease.RELEASE_STATUS_IN_PROGRESS {
		return nil
	}

	programID := strings.TrimSpace(in.ReleaseProgramId)
	sessionID := strings.TrimSpace(in.ReleaseSessionId)
	idx := -1
	for j := range rel.Stages {
		if executionRefMatches(rel.Stages[j].ExecutionRef, sessionID, programID) ||
			phaseExecutionMatches(&rel.Stages[j], sessionID, programID) {
			idx = j
			break
		}
	}
	if idx < 0 {
		return nil
	}

	stage := &rel.Stages[idx]
	if stage.Status == apprelease.STAGE_STATUS_PASSED ||
		stage.Status == apprelease.STAGE_STATUS_SKIPPED {
		return nil
	}
	if len(stage.Phases) > 0 {
		if !markPhaseTerminal(stage, sessionID, programID, in.Outcome == apprelease.ExecutionTerminalVerified) {
			return nil
		}
		rel.Stages[idx] = *stage
		rel.CurrentStageKey = stage.StageKey
		touch(rel)
		if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
			log.Sub(i.Name()).Warn().Err(err).Msg("sync execution terminal: save failed")
			return err
		}
		return nil
	}

	switch in.Outcome {
	case apprelease.ExecutionTerminalVerified:
		if stage.Status == apprelease.STAGE_STATUS_VERIFIED ||
			stage.Status == apprelease.STAGE_STATUS_FAILED {
			return nil
		}
		now := time.Now()
		stage.Status = apprelease.STAGE_STATUS_VERIFIED
		stage.VerifiedAt = &now
	case apprelease.ExecutionTerminalFailed:
		if stage.Status == apprelease.STAGE_STATUS_FAILED {
			return nil
		}
		stage.Status = apprelease.STAGE_STATUS_FAILED
	default:
		return nil
	}

	rel.Stages[idx] = *stage
	rel.CurrentStageKey = stage.StageKey
	touch(rel)
	if err := datasource.DBFromCtx(ctx).Where("id = ?", rel.Id).Save(rel).Error; err != nil {
		log.Sub(i.Name()).Warn().Err(err).Msg("sync execution terminal: save failed")
		return err
	}
	apprelease.RecordReleaseEvent(ctx, rel, apprelease.EventTypeStageAdvanced,
		"stage synced from execution: "+string(stage.Status),
		in.Operator,
		map[string]string{
			"stage_key":      stage.StageKey,
			"stage_status":   string(stage.Status),
			"sync_reason":    string(in.Outcome),
			"environment_id": stage.EnvironmentId,
		},
	)
	return nil
}
