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

// AdoptReleaseProgram 正式波次把预发、灰度留下的会话并进全链路。
func (i *ReleaseProgramServiceImpl) AdoptReleaseProgram(ctx context.Context, in *releaseprogram.AdoptReleaseProgramRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if len(in.Members) < 2 {
		return nil, exception.NewBadRequest("全链路至少需要 2 个还要发布的服务")
	}
	spec := releaseprogram.CreateReleaseProgramRequest{
		Name:                     in.Name,
		CreateReleaseProgramSpec: in.CreateReleaseProgramSpec,
	}
	spec.Normalize()
	if strings.TrimSpace(spec.Namespace) == "" || strings.TrimSpace(spec.EnvironmentId) == "" {
		return nil, exception.NewBadRequest("namespace and environment_id are required")
	}
	if !discovery.SessionTypesWithReleaseTag(spec.SessionType) {
		return nil, exception.NewBadRequest("session_type must be canary, gray, or blue_green")
	}
	duSvc := deployunit.GetService()
	program := releaseprogram.NewReleaseProgram(spec.CreateReleaseProgramSpec)
	if name := strings.TrimSpace(in.Name); name != "" {
		program.Name = name
	}
	program.ReleaseTag = discovery.GenerateReleaseTag(program.Id)

	var adopted []*releasesession.ReleaseSession
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		members := make([]releaseprogram.ProgramMember, 0, len(in.Members))
		for _, specMember := range in.Members {
			var sess releasesession.ReleaseSession
			err := tx.Where("id = ? AND namespace = ?", strings.TrimSpace(specMember.SessionId), spec.Namespace).First(&sess).Error
			if err != nil {
				return exception.NewBadRequest("找不到要并入的发布会话 %s", specMember.SessionId)
			}
			if !sess.Status.IsActive() {
				return exception.NewBadRequest("服务 %s 的会话已经结束，不能并入全链路", specMember.ServiceId)
			}
			if sess.ServiceId != specMember.ServiceId || sess.EnvironmentId != spec.EnvironmentId {
				return exception.NewBadRequest("会话 %s 不属于这次要发布的服务和环境", sess.Id)
			}
			if !strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "formal") {
				return exception.NewBadRequest("全链路只在正式阶段。请先在各自会话里走完预发和灰度")
			}
			if id := strings.TrimSpace(sess.ProgramID()); id != "" {
				return exception.NewBadRequest("服务 %s 已经在全链路里", specMember.ServiceId)
			}
			laneID := strings.TrimSpace(sess.LaneId)
			if laneID == "" {
				return exception.NewBadRequest("服务 %s 没有泳道，不能并入全链路", specMember.ServiceId)
			}
			if want := strings.TrimSpace(specMember.LaneId); want != "" && want != laneID {
				return exception.NewBadRequest("全链路沿用服务 %s 预发、灰度时的泳道", specMember.ServiceId)
			}
			units, err := queryLaneUnits(ctx, duSvc, spec.Namespace, specMember.ServiceId, spec.EnvironmentId, laneID)
			if err != nil {
				return err
			}
			if err := releaseprogram.ValidateMemberLaneUnits(spec.SessionType, units); err != nil {
				return err
			}
			sess.SessionType = spec.SessionType
			sess.Progress.FormalSessionType = string(spec.SessionType)
			sess.Progress.ReleaseProgramId = program.Id
			sess.Progress.ReleaseTag = program.ReleaseTag
			sess.Message = "已并入全链路"
			sess.Progress.PhaseHint = sess.Message
			if sess.SessionType != releasesession.SESSION_DIRECT && sess.SessionType != releasesession.SESSION_SEQUENTIAL {
				sess.DeployUnitId = ""
			}
			if err := tx.Save(&sess).Error; err != nil {
				return err
			}
			copied := sess
			adopted = append(adopted, &copied)
			members = append(members, releaseprogram.ProgramMember{
				ServiceId:   specMember.ServiceId,
				LaneId:      laneID,
				SessionId:   sess.Id,
				Order:       specMember.Order,
				Phase:       specMember.Phase,
				ArtifactTag: specMember.ArtifactTag,
			})
		}
		program.Members = members
		if err := releaseprogram.ValidateEntryMember(program.EntryServiceId, program.EntryLaneId, memberSpecs(members)); err != nil {
			return err
		}
		return tx.Create(program).Error
	})
	if err != nil {
		return nil, err
	}
	i.linkProgramToPipelineTask(ctx, program)
	return i.buildDetail(program, adopted), nil
}

func memberSpecs(members []releaseprogram.ProgramMember) []releaseprogram.ProgramMemberSpec {
	out := make([]releaseprogram.ProgramMemberSpec, 0, len(members))
	for _, member := range members {
		out = append(out, releaseprogram.ProgramMemberSpec{
			ServiceId: member.ServiceId,
			LaneId:    member.LaneId,
			Order:     member.Order,
			Phase:     member.Phase,
		})
	}
	return out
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
	if err := i.validateMembersForProgramComplete(ctx, program, detail.Members, in.Force); err != nil {
		return nil, err
	}
	if err := i.retireProgramAdmit(ctx, program); err != nil {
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
	if err := i.retireProgramAdmit(ctx, program); err != nil {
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
	return nil, exception.NewBadRequest("染色名单不再写在全链路上。请保存网关白名单规则")
}

func (i *ReleaseProgramServiceImpl) SyncEntryGateway(ctx context.Context, in *releaseprogram.SyncEntryGatewayRequest) (*releaseprogram.ReleaseProgramDetail, error) {
	return nil, exception.NewBadRequest("插件同步尚未接通，规则保持未生效。名单保存在网关清单里")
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
	return i.attachEntryAdmit(ctx, i.buildDetail(program, sessions)), nil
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
