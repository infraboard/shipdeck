package impl

import (
	"context"
	"strings"
	"time"

	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ReleaseProgramServiceImpl) ReconcileProgramStatus(ctx context.Context, programID, namespace string) error {
	programID = strings.TrimSpace(programID)
	if programID == "" {
		return nil
	}
	program, err := i.getByID(ctx, programID, namespace)
	if err != nil {
		return err
	}
	if program.Status.IsTerminal() {
		return nil
	}
	detail, err := i.loadDetail(ctx, program)
	if err != nil {
		return err
	}
	aggregated := releaseprogram.AggregateProgramStatus(detail.Members)
	switch aggregated {
	case releaseprogram.PROGRAM_STATUS_FAILED:
		return i.finalizeProgramStatus(ctx, program, releaseprogram.PROGRAM_STATUS_FAILED, false)
	case releaseprogram.PROGRAM_STATUS_CANCELLED:
		return i.finalizeProgramStatus(ctx, program, releaseprogram.PROGRAM_STATUS_CANCELLED, false)
	case releaseprogram.PROGRAM_STATUS_COMPLETED:
		entryConfigured := strings.TrimSpace(program.EntryServiceId) != ""
		entrySynced := releaseprogram.EntryGatewaySynced(program, detail.Members)
		if reason := releaseprogram.ComputeCompleteBlockReason(detail.Members, false, entryConfigured, entrySynced); reason != "" {
			return nil
		}
		return i.finalizeProgramStatus(ctx, program, releaseprogram.PROGRAM_STATUS_COMPLETED, true)
	default:
		return nil
	}
}

func (i *ReleaseProgramServiceImpl) finalizeProgramStatus(
	ctx context.Context,
	program *releaseprogram.ReleaseProgram,
	target releaseprogram.PROGRAM_STATUS,
	pipelineSuccess bool,
) error {
	if program == nil || program.Status.IsTerminal() {
		return nil
	}
	from := program.Status
	now := time.Now()
	program.Status = target
	program.UpdateAt = &now
	if err := i.saveProgramStatusCAS(ctx, program, from); err != nil {
		return err
	}
	i.resumePipelineWait(ctx, program, pipelineSuccess)
	success := target == releaseprogram.PROGRAM_STATUS_COMPLETED
	i.notifyApplicationRelease(ctx, program, success, "")
	return nil
}

func (i *ReleaseProgramServiceImpl) saveProgramStatusCAS(
	ctx context.Context,
	program *releaseprogram.ReleaseProgram,
	from releaseprogram.PROGRAM_STATUS,
) error {
	res := datasource.DBFromCtx(ctx).Model(&releaseprogram.ReleaseProgram{}).
		Where("id = ? AND status = ?", program.Id, from).
		Updates(map[string]any{
			"status":    program.Status,
			"update_at": program.UpdateAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		fresh, err := i.getByID(ctx, program.Id, program.Namespace)
		if err != nil {
			return err
		}
		*program = *fresh
	}
	return nil
}

func (i *ReleaseProgramServiceImpl) validateMembersForProgramComplete(
	ctx context.Context,
	program *releaseprogram.ReleaseProgram,
	members []releaseprogram.ProgramMemberProgress,
	force bool,
) error {
	if reason := releaseprogram.ComputeCompleteBlockReason(
		members,
		force,
		strings.TrimSpace(program.EntryServiceId) != "",
		releaseprogram.EntryGatewaySynced(program, members),
	); reason != "" {
		return exception.NewBadRequest("%s", reason)
	}
	rsSvc := releasesession.GetService()
	for _, m := range program.Members {
		sid := strings.TrimSpace(m.SessionId)
		if sid == "" {
			continue
		}
		sess, err := rsSvc.DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        program.Namespace,
		})
		if err != nil {
			return err
		}
		if !sess.Status.IsActive() {
			continue
		}
		if !force && !sess.Progress.Verified {
			return exception.NewBadRequest("member session %s not verified", sid)
		}
		if err := rsSvc.ValidateReleaseSessionComplete(ctx, &releasesession.CompleteReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        program.Namespace,
		}); err != nil {
			return err
		}
	}
	return nil
}
