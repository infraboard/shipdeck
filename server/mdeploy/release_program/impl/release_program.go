package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ReleaseProgramServiceImpl) CreateReleaseProgram(ctx context.Context, in *releaseprogram.CreateReleaseProgramRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	in.ApplyPipelineLinkFields()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	rsSvc := releasesession.GetService()
	duSvc := deployunit.GetService()
	program := releaseprogram.NewReleaseProgram(in.CreateReleaseProgramSpec)
	if name := strings.TrimSpace(in.Name); name != "" {
		program.Name = name
	}
	program.ReleaseTag = discovery.GenerateReleaseTag(program.Id)

	var createdSessions []*releasesession.ReleaseSession
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := datasource.WithTransactionCtx(ctx, tx)
		members := make([]releaseprogram.ProgramMember, 0, len(in.Members))
		for _, spec := range in.Members {
			units, err := queryLaneUnits(txCtx, duSvc, in.Namespace, spec.ServiceId, in.EnvironmentId, spec.LaneId)
			if err != nil {
				return err
			}
			if err := releaseprogram.ValidateMemberLaneUnits(in.SessionType, units); err != nil {
				return err
			}
			artifactTag := strings.TrimSpace(spec.ArtifactTag)
			if artifactTag == "" {
				artifactTag = in.ArtifactTag
			}
			artifactID := strings.TrimSpace(spec.ArtifactId)
			if artifactID == "" {
				artifactID = in.ArtifactId
			}
			sessReq := &releasesession.CreateReleaseSessionRequest{
				CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
					Namespace:            in.Namespace,
					CreateBy:             in.CreateBy,
					ServiceId:            spec.ServiceId,
					EnvironmentId:        in.EnvironmentId,
					SessionType:          in.SessionType,
					LaneId:               spec.LaneId,
					ArtifactId:           artifactID,
					ArtifactRef:          in.ArtifactRef,
					ArtifactTag:          artifactTag,
					Remark:               in.Remark,
					BlueprintRunId:       in.BlueprintRunId,
					ApplicationReleaseId: in.ApplicationReleaseId,
					ReleasePhase:         in.ReleasePhase,
				},
				SharedReleaseTag: program.ReleaseTag,
				ReleaseProgramId: program.Id,
			}
			sess, err := rsSvc.CreateReleaseSession(txCtx, sessReq)
			if err != nil {
				return err
			}
			createdSessions = append(createdSessions, sess)
			members = append(members, releaseprogram.ProgramMember{
				ServiceId:   spec.ServiceId,
				LaneId:      spec.LaneId,
				SessionId:   sess.Id,
				Order:       spec.Order,
				Phase:       spec.Phase,
				ArtifactTag: artifactTag,
			})
		}
		program.Members = members
		return tx.Create(program).Error
	})
	if err != nil {
		return nil, err
	}
	i.linkProgramToPipelineTask(ctx, program)
	return i.buildDetail(program, createdSessions), nil
}

func (i *ReleaseProgramServiceImpl) QueryReleaseProgram(ctx context.Context, in *releaseprogram.QueryReleaseProgramRequest) (*types.Set[*releaseprogram.ReleaseProgramDetail], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if in.PageRequest == nil {
		in.PageRequest = request.NewDefaultPageRequest()
	}
	set := types.New[*releaseprogram.ReleaseProgramDetail]()
	query := datasource.DBFromCtx(ctx).Model(&releaseprogram.ReleaseProgram{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.EnvironmentId); v != "" {
		query = query.Where("environment_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.Status)); v != "" {
		query = query.Where("status = ?", v)
	}
	if v := strings.TrimSpace(in.PipelineTaskId); v != "" {
		query = query.Where("pipeline_task_id = ?", v)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR release_tag LIKE ? OR id LIKE ?", like, like, like)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	var rows []*releaseprogram.ReleaseProgram
	if err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		detail, err := i.loadDetail(ctx, row)
		if err != nil {
			return nil, err
		}
		set.Items = append(set.Items, detail)
	}
	return set, nil
}

func (i *ReleaseProgramServiceImpl) DescribeReleaseProgram(ctx context.Context, in *releaseprogram.DescribeReleaseProgramRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ReleaseProgramId = strings.TrimSpace(in.ReleaseProgramId)
	in.Namespace = strings.TrimSpace(in.Namespace)
	if in.ReleaseProgramId == "" {
		return nil, exception.NewBadRequest("release_program_id is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	return i.loadDetail(ctx, program)
}

func (i *ReleaseProgramServiceImpl) CompleteReleaseProgram(ctx context.Context, in *releaseprogram.CompleteReleaseProgramRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ReleaseProgramId = strings.TrimSpace(in.ReleaseProgramId)
	if in.ReleaseProgramId == "" {
		return nil, exception.NewBadRequest("release_program_id is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if program.Status.IsTerminal() {
		return nil, exception.NewBadRequest("release program already terminal: %s", program.Status)
	}
	detail, err := i.loadDetail(ctx, program)
	if err != nil {
		return nil, err
	}
	if !in.Force &&
		strings.TrimSpace(program.EntryServiceId) != "" &&
		releaseprogram.EntrySessionActive(program, detail.Members) &&
		!releaseprogram.EntryGatewaySynced(program, detail.Members) &&
		dyePlanSelected(program.DyePolicy) {
		if _, err := i.SyncEntryGateway(ctx, &releaseprogram.SyncEntryGatewayRequest{
			ReleaseProgramId: program.Id,
			Namespace:        in.Namespace,
			Operator:         in.Operator,
			Remark:           in.Remark,
		}); err != nil {
			return nil, err
		}
		program, err = i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
		if err != nil {
			return nil, err
		}
		detail, err = i.loadDetail(ctx, program)
		if err != nil {
			return nil, err
		}
	}
	if err := i.validateMembersForProgramComplete(ctx, program, detail.Members, in.Force); err != nil {
		return nil, err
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
			return nil, err
		}
		if !sess.Status.IsActive() {
			continue
		}
		if _, err := rsSvc.CompleteReleaseSession(ctx, &releasesession.CompleteReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        program.Namespace,
			Operator:         in.Operator,
			Remark:           in.Remark,
		}); err != nil {
			return nil, exception.NewBadRequest("complete member session %s failed: %s", sid, err)
		}
	}
	from := program.Status
	now := time.Now()
	program.Status = releaseprogram.PROGRAM_STATUS_COMPLETED
	program.UpdateAt = &now
	if err := i.saveProgramStatusCAS(ctx, program, from); err != nil {
		return nil, err
	}
	i.resumePipelineWait(ctx, program, true)
	i.notifyApplicationRelease(ctx, program, true, in.Operator)
	return i.loadDetail(ctx, program)
}

func (i *ReleaseProgramServiceImpl) CancelReleaseProgram(ctx context.Context, in *releaseprogram.CancelReleaseProgramRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ReleaseProgramId = strings.TrimSpace(in.ReleaseProgramId)
	if in.ReleaseProgramId == "" {
		return nil, exception.NewBadRequest("release_program_id is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if program.Status.IsTerminal() {
		return nil, exception.NewBadRequest("release program already terminal: %s", program.Status)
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
			return nil, err
		}
		if !sess.Status.IsActive() {
			continue
		}
		if _, err := rsSvc.CancelReleaseSession(ctx, &releasesession.CancelReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        program.Namespace,
			Operator:         in.Operator,
			Remark:           in.Remark,
		}); err != nil {
			return nil, exception.NewBadRequest("cancel member session %s failed: %s", sid, err)
		}
	}
	from := program.Status
	now := time.Now()
	program.Status = releaseprogram.PROGRAM_STATUS_CANCELLED
	program.UpdateAt = &now
	if err := i.saveProgramStatusCAS(ctx, program, from); err != nil {
		return nil, err
	}
	i.resumePipelineWait(ctx, program, false)
	i.notifyApplicationRelease(ctx, program, false, in.Operator)
	return i.loadDetail(ctx, program)
}

func (i *ReleaseProgramServiceImpl) UpdateDyePolicy(ctx context.Context, in *releaseprogram.UpdateDyePolicyRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ReleaseProgramId = strings.TrimSpace(in.ReleaseProgramId)
	if in.ReleaseProgramId == "" {
		return nil, exception.NewBadRequest("release_program_id is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if program.Status.IsTerminal() {
		return nil, exception.NewBadRequest("全链路已结束，不能再改准入")
	}
	next := in.Policy
	if in.Clear {
		next = nil
	} else if next == nil {
		return nil, exception.NewBadRequest("还没有选择染色策略")
	} else {
		dye.RetainJWTSecret(program.DyePolicy, next)
		next.Normalize()
		if next.Mode == "" {
			return nil, exception.NewBadRequest("还没有选择染色策略")
		}
		if err := next.ValidateAdmit(); err != nil {
			return nil, err
		}
	}
	now := time.Now()
	program.DyePolicy = next
	program.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Model(program).Select("DyePolicy", "UpdateAt").Updates(program).Error; err != nil {
		return nil, err
	}
	return i.loadDetail(ctx, program)
}

func (i *ReleaseProgramServiceImpl) SyncEntryGateway(ctx context.Context, in *releaseprogram.SyncEntryGatewayRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.ReleaseProgramId = strings.TrimSpace(in.ReleaseProgramId)
	if in.ReleaseProgramId == "" {
		return nil, exception.NewBadRequest("release_program_id is required")
	}
	program, err := i.getByID(ctx, in.ReleaseProgramId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if program.Status.IsTerminal() {
		return nil, exception.NewBadRequest("release program already terminal: %s", program.Status)
	}
	entrySessionID := releaseprogram.FindEntrySessionID(program)
	if entrySessionID == "" {
		return nil, exception.NewBadRequest("entry_service_id and entry_lane_id must be configured on a member")
	}
	if program.DyePolicy == nil {
		return nil, exception.NewBadRequest("还没有选择染色策略")
	}
	policy := *program.DyePolicy
	policy.Normalize()
	if policy.Mode == "" {
		return nil, exception.NewBadRequest("还没有选择染色策略")
	}
	rsSvc := releasesession.GetService()
	if _, err := rsSvc.ExecuteSessionAction(ctx, &releasesession.ExecuteSessionActionRequest{
		ReleaseSessionId: entrySessionID,
		Namespace:        program.Namespace,
		Action:           releasesession.ACTION_SYNC_GATEWAY_TAG,
		Operator:         in.Operator,
		SessionActionSpec: releasesession.SessionActionSpec{
			Remark: in.Remark,
			Dye:    &policy,
		},
	}); err != nil {
		return nil, err
	}
	return i.loadDetail(ctx, program)
}

func (i *ReleaseProgramServiceImpl) getByID(ctx context.Context, id, namespace string) (*releaseprogram.ReleaseProgram, error) {
	out := &releaseprogram.ReleaseProgram{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if namespace != "" {
		query = query.Where("namespace = ?", namespace)
	}
	if err := query.First(out).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("release program %s not found", id)
		}
		return nil, err
	}
	return out, nil
}

func (i *ReleaseProgramServiceImpl) loadDetail(ctx context.Context, program *releaseprogram.ReleaseProgram) (*releaseprogram.ReleaseProgramDetail, error) {
	if program == nil {
		return nil, nil
	}
	rsSvc := releasesession.GetService()
	sessions := make([]*releasesession.ReleaseSession, 0, len(program.Members))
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
			return nil, err
		}
		sessions = append(sessions, sess)
	}
	return i.buildDetail(program, sessions), nil
}

func (i *ReleaseProgramServiceImpl) buildDetail(program *releaseprogram.ReleaseProgram, sessions []*releasesession.ReleaseSession) *releaseprogram.ReleaseProgramDetail {
	sessByID := map[string]*releasesession.ReleaseSession{}
	for _, s := range sessions {
		if s != nil {
			sessByID[s.Id] = s
		}
	}
	members := make([]releaseprogram.ProgramMemberProgress, 0, len(program.Members))
	summary := releaseprogram.ProgramSummary{TotalMembers: len(program.Members)}
	for _, m := range program.Members {
		progress := releaseprogram.ProgramMemberProgress{ProgramMember: m}
		if sess := sessByID[m.SessionId]; sess != nil {
			progress.SessionStatus = sess.Status
			progress.Verified = sess.Progress.Verified
			progress.GatewayTagSynced = sess.Progress.GatewayTagSynced
			progress.MemberStatus = memberStatusFromSession(sess)
		} else {
			progress.MemberStatus = releaseprogram.MEMBER_STATUS_PENDING
		}
		switch progress.MemberStatus {
		case releaseprogram.MEMBER_STATUS_ACTIVE:
			summary.ActiveMembers++
		case releaseprogram.MEMBER_STATUS_VERIFIED:
			summary.VerifiedMembers++
		case releaseprogram.MEMBER_STATUS_COMPLETED:
			summary.CompletedMembers++
		case releaseprogram.MEMBER_STATUS_FAILED:
			summary.FailedMembers++
		case releaseprogram.MEMBER_STATUS_CANCELLED:
			summary.CancelledMembers++
		}
		members = append(members, progress)
	}
	for i := range members {
		blocked, reason := releaseprogram.ComputeOrderBlock(members, members[i])
		members[i].OrderBlocked = blocked
		members[i].OrderBlockReason = reason
		isEntry := program != nil &&
			members[i].ServiceId == program.EntryServiceId &&
			members[i].LaneId == program.EntryLaneId
		members[i].NextHint = releaseprogram.ComputeMemberNextHint(members[i], isEntry)
	}
	if program != nil && program.DyePolicy != nil {
		program.DyePolicy = program.DyePolicy.Redacted()
	}
	summary.EntryGatewaySynced = releaseprogram.EntryGatewaySynced(program, members)
	// 办结门禁只对进行中的 Program 有意义；办结后会清理入口染色，再算 block_reason 会误导前端。
	if program != nil && program.Status == releaseprogram.PROGRAM_STATUS_RUNNING {
		summary.CompleteBlockReason = releaseprogram.ComputeCompleteBlockReason(members, false)
	}
	return &releaseprogram.ReleaseProgramDetail{
		ReleaseProgram: program,
		Members:        members,
		Summary:        summary,
	}
}

func memberStatusFromSession(sess *releasesession.ReleaseSession) releaseprogram.MEMBER_STATUS {
	if sess == nil {
		return releaseprogram.MEMBER_STATUS_ACTIVE
	}
	switch sess.Status {
	case releasesession.SESSION_STATUS_COMPLETED:
		return releaseprogram.MEMBER_STATUS_COMPLETED
	case releasesession.SESSION_STATUS_CANCELLED:
		return releaseprogram.MEMBER_STATUS_CANCELLED
	case releasesession.SESSION_STATUS_FAILED:
		return releaseprogram.MEMBER_STATUS_FAILED
	default:
		if sess.Progress.Verified {
			return releaseprogram.MEMBER_STATUS_VERIFIED
		}
		return releaseprogram.MEMBER_STATUS_ACTIVE
	}
}

func (i *ReleaseProgramServiceImpl) notifyApplicationRelease(
	ctx context.Context,
	program *releaseprogram.ReleaseProgram,
	success bool,
	operator string,
) {
	if program == nil {
		return
	}
	rid := strings.TrimSpace(program.ApplicationReleaseId)
	if rid == "" {
		return
	}
	outcome := apprelease.ExecutionTerminalFailed
	if success {
		outcome = apprelease.ExecutionTerminalVerified
	}
	apprelease.SyncExecutionTerminal(ctx, &apprelease.SyncExecutionTerminalRequest{
		ApplicationReleaseId: rid,
		Namespace:            program.Namespace,
		ReleaseProgramId:     program.Id,
		Outcome:              outcome,
		Operator:             operator,
	})
}

func dyePlanSelected(policy *dye.Policy) bool {
	switch policy.ResolvedMode() {
	case dye.ModeNone, dye.ModeAll, dye.ModeMatch:
		return true
	default:
		return false
	}
}

func queryLaneUnits(
	ctx context.Context,
	duSvc deployunit.Service,
	namespace, serviceID, environmentID, laneID string,
) ([]*deployunit.DeployUnit, error) {
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = strings.TrimSpace(namespace)
	q.ServiceId = strings.TrimSpace(serviceID)
	q.EnvironmentId = strings.TrimSpace(environmentID)
	q.LaneId = strings.TrimSpace(laneID)
	q.PageSize = 500
	set, err := duSvc.QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	return set.Items, nil
}
