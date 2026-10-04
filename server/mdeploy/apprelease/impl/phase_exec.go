package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func prepareOpenPhase(ctx context.Context, rel *apprelease.ApplicationRelease, stage *apprelease.ReleaseStage, in *apprelease.OpenExecutionRequest) (*apprelease.ReleasePhase, error) {
	if stage == nil || len(stage.Phases) == 0 {
		return nil, nil
	}
	current := apprelease.CurrentReleasePhase(stage)
	if current == nil {
		return nil, exception.NewBadRequest("这个环境没有可发布的阶段")
	}
	key := strings.ToLower(strings.TrimSpace(in.ReleasePhase))
	if key == "" {
		key = current.Phase
	}
	if key != current.Phase {
		return nil, exception.NewBadRequest("请先完成%s", apprelease.PhaseLabel(current.Phase))
	}
	phase := apprelease.FindReleasePhase(stage, key)
	if phase == nil {
		return nil, exception.NewBadRequest("没有这个发布阶段")
	}
	if in.ExecutionMode == apprelease.EXECUTION_MODE_FULL_LINK && phase.Phase == string(apprelease.RELEASE_PHASE_PRE) {
		return nil, exception.NewBadRequest("预发只走直发，不走开全链路")
	}
	if err := apprelease.EarlierPhasesReady(stage, phase.Phase); err != nil {
		return nil, err
	}
	if in.ExecutionMode == apprelease.EXECUTION_MODE_SINGLE {
		serviceID := strings.TrimSpace(in.ServiceId)
		if serviceID == "" && len(rel.Members) == 1 {
			serviceID = rel.Members[0].ServiceId
		}
		if phase.Phase == string(apprelease.RELEASE_PHASE_PRE) && serviceID != "" {
			if _, reason := preReleaseUnitID(ctx, rel.Namespace, serviceID, stage.EnvironmentId); reason != "" {
				return nil, exception.NewBadRequest("%s", reason)
			}
		}
	}
	return phase, nil
}

func assertRolloutPath(stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, fullLink bool) error {
	if phase == nil {
		return apprelease.AssertOneRolloutPath(stage, fullLink)
	}
	view := &apprelease.ReleaseStage{
		ExecutionRef: phase.ExecutionRef,
		Bindings:     make([]apprelease.ServiceBinding, 0, len(phase.Members)),
	}
	for _, m := range phase.Members {
		view.Bindings = append(view.Bindings, apprelease.ServiceBinding{
			ServiceId: m.ServiceId,
			SessionId: m.SessionId,
		})
	}
	if err := apprelease.AssertOneRolloutPath(view, fullLink); err != nil {
		return exception.NewBadRequest("%s：%s", apprelease.PhaseLabel(phase.Phase), err.Error())
	}
	return nil
}

func rememberPhaseSession(stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, serviceID, sessionID, unitID string, ref *apprelease.ExecutionRef) {
	if phase == nil {
		return
	}
	phase.Status = apprelease.STAGE_STATUS_RELEASING
	if phase.Rollout == "" {
		phase.Rollout = string(apprelease.EXECUTION_MODE_SINGLE)
	}
	copied := apprelease.ExecutionRef{}
	if ref != nil {
		copied = *ref
	}
	phase.ExecutionRef = &copied
	for i := range phase.Members {
		if phase.Members[i].ServiceId != serviceID {
			continue
		}
		phase.Members[i].SessionId = sessionID
		if unitID != "" {
			phase.Members[i].DeployUnitId = unitID
		}
		phase.Members[i].BlockReason = ""
		return
	}
	_ = stage
}

func tracksForRun(stage *apprelease.ReleaseStage, phaseKey string) (*apprelease.ReleasePhase, []apprelease.ReleaseStageTrack, error) {
	if stage == nil || len(stage.Phases) == 0 {
		return nil, stage.Tracks, nil
	}
	key := strings.ToLower(strings.TrimSpace(phaseKey))
	var phase *apprelease.ReleasePhase
	if key == "" {
		phase = apprelease.CurrentReleasePhase(stage)
	} else {
		phase = apprelease.FindReleasePhase(stage, key)
	}
	if phase == nil {
		return nil, nil, exception.NewBadRequest("没有这个发布阶段")
	}
	return phase, phase.Tracks, nil
}

func storeTrack(stage *apprelease.ReleaseStage, phase *apprelease.ReleasePhase, idx int, track apprelease.ReleaseStageTrack) {
	if phase != nil {
		phase.Tracks[idx] = track
		return
	}
	stage.Tracks[idx] = track
}

func preparePhaseForOpen(
	ctx context.Context,
	namespace string,
	phase *apprelease.ReleasePhase,
	force bool,
	targetServiceID string,
	fullLink bool,
) (abandonedSession, abandonedProgram string, err error) {
	if phase == nil {
		return "", "", nil
	}
	programID := ""
	if phase.ExecutionRef != nil {
		programID = strings.TrimSpace(phase.ExecutionRef.ReleaseProgramId)
	}
	if fullLink {
		if programID == "" {
			return "", "", nil
		}
		if !force {
			return "", "", exception.NewConflict("这个阶段已有全链路 %s。办结它，或强制重开", programID)
		}
		phase.ExecutionRef = nil
		return "", programID, nil
	}
	targetServiceID = strings.TrimSpace(targetServiceID)
	existing := ""
	for _, m := range phase.Members {
		if m.ServiceId == targetServiceID {
			existing = strings.TrimSpace(m.SessionId)
			break
		}
	}
	if existing == "" {
		return "", "", nil
	}
	// 终态会话只是上一轮指针：新一轮去发布应自动让路，不必用户再点「强制重开」。
	if !force && !sessionPointerBlocksOpen(ctx, namespace, existing) {
		force = true
	}
	if !force {
		return "", "", exception.NewConflict("这个服务在%s已经开过发布。办结会话，或强制重开", apprelease.PhaseLabel(phase.Phase))
	}
	for i := range phase.Members {
		if phase.Members[i].ServiceId == targetServiceID {
			phase.Members[i].SessionId = ""
			phase.Members[i].Status = ""
		}
	}
	return existing, "", nil
}

// sessionPointerBlocksOpen 仅活跃会话挡住新开；终态会话指针可被新一轮盖掉。
// 查不到会话服务时保守挡住（避免误开双会话）；会话 Id 已不存在则不挡。
func sessionPointerBlocksOpen(ctx context.Context, namespace, sessionID string) bool {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return false
	}
	svc, ok := safeReleaseSessionService()
	if !ok || svc == nil {
		return true
	}
	sess, err := svc.DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
		ReleaseSessionId: sessionID,
		Namespace:        namespace,
	})
	if err != nil || sess == nil {
		return false
	}
	return sess.Status.IsActive()
}

func safeReleaseSessionService() (svc releasesession.Service, ok bool) {
	defer func() {
		if recover() != nil {
			svc, ok = nil, false
		}
	}()
	svc = releasesession.GetService()
	ok = svc != nil
	return svc, ok
}

func phaseKey(phase *apprelease.ReleasePhase) string {
	if phase == nil {
		return ""
	}
	return phase.Phase
}

func siblingActiveReleasePhase(ctx context.Context, namespace, releaseID, envID string) string {
	releaseID = strings.TrimSpace(releaseID)
	envID = strings.TrimSpace(envID)
	if releaseID == "" || envID == "" {
		return ""
	}
	q := datasource.DBFromCtx(ctx).Where("application_release_id = ? AND environment_id = ?", releaseID, envID)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []releasesession.ReleaseSession
	if err := q.Find(&rows).Error; err != nil {
		return ""
	}
	picked := ""
	min := 99
	for i := range rows {
		sess := rows[i]
		if !sess.Status.IsActive() {
			continue
		}
		phase := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
		rank := -1
		switch phase {
		case string(apprelease.RELEASE_PHASE_PRE):
			rank = 0
		case string(apprelease.RELEASE_PHASE_GRAY):
			rank = 1
		case string(apprelease.RELEASE_PHASE_FORMAL):
			rank = 2
		}
		if rank >= 0 && rank < min {
			min = rank
			picked = phase
		}
	}
	return picked
}

func preReleaseUnitID(ctx context.Context, namespace, serviceID, environmentID string) (string, string) {
	_, units, err := findDeployUnitsForMember(ctx, deployunit.GetService(), namespace, serviceID, environmentID)
	if err != nil {
		return "", "还查不到这个服务的部署单元"
	}
	for _, unit := range units {
		if unit == nil {
			continue
		}
		if unit.ReleaseShape == deployunit.SHAPE_PRE_RELEASE || unit.SlotRole == deployunit.SLOT_PRE_RELEASE {
			return unit.Id, ""
		}
	}
	return "", "没有预发槽。预发不会打到旁边这些正式槽上，请先在发版单点「初始化发布槽」"
}

func grayUnitID(ctx context.Context, namespace, serviceID, environmentID string) (string, string) {
	_, units, err := findDeployUnitsForMember(ctx, deployunit.GetService(), namespace, serviceID, environmentID)
	if err != nil {
		return "", "还查不到这个服务的部署单元"
	}
	if unit := deployunit.FindGrayUnit(units); unit != nil {
		return unit.Id, ""
	}
	return "", "没有灰度槽。请先在发版单点「初始化发布槽」"
}

func executionRefMatches(ref *apprelease.ExecutionRef, sessionID, programID string) bool {
	if ref == nil {
		return false
	}
	if programID != "" && strings.TrimSpace(ref.ReleaseProgramId) == programID {
		return true
	}
	return sessionID != "" && strings.TrimSpace(ref.ReleaseSessionId) == sessionID
}

func phaseExecutionMatches(stage *apprelease.ReleaseStage, sessionID, programID string) bool {
	if stage == nil {
		return false
	}
	for i := range stage.Phases {
		if executionRefMatches(stage.Phases[i].ExecutionRef, sessionID, programID) {
			return true
		}
		if sessionID == "" {
			continue
		}
		for _, m := range stage.Phases[i].Members {
			if m.SessionId == sessionID {
				return true
			}
		}
	}
	return false
}

func markPhaseTerminal(stage *apprelease.ReleaseStage, sessionID, programID string, success bool) bool {
	if stage == nil {
		return false
	}
	var phase *apprelease.ReleasePhase
	for i := range stage.Phases {
		ref := stage.Phases[i].ExecutionRef
		if ref == nil {
			continue
		}
		if programID != "" && strings.TrimSpace(ref.ReleaseProgramId) == programID {
			phase = &stage.Phases[i]
			break
		}
		if sessionID != "" && strings.TrimSpace(ref.ReleaseSessionId) == sessionID {
			phase = &stage.Phases[i]
			break
		}
		if sessionID != "" {
			for j := range stage.Phases[i].Members {
				if stage.Phases[i].Members[j].SessionId == sessionID {
					phase = &stage.Phases[i]
					break
				}
			}
		}
		if phase != nil {
			break
		}
	}
	if phase == nil {
		return false
	}
	status := "done"
	if !success {
		status = "failed"
		phase.Status = apprelease.STAGE_STATUS_FAILED
	}
	if programID != "" {
		for i := range phase.Members {
			if phase.Members[i].SessionId != "" {
				phase.Members[i].Status = status
			}
		}
	} else {
		for i := range phase.Members {
			if phase.Members[i].SessionId == sessionID {
				phase.Members[i].Status = status
			}
		}
	}
	if success && phaseMembersDone(phase) {
		phase.Status = apprelease.STAGE_STATUS_VERIFIED
		if phase.Phase == string(apprelease.RELEASE_PHASE_FORMAL) || allPhasesVerified(stage) {
			now := time.Now()
			stage.Status = apprelease.STAGE_STATUS_VERIFIED
			stage.VerifiedAt = &now
		} else if stage.Status != apprelease.STAGE_STATUS_VERIFIED {
			stage.Status = apprelease.STAGE_STATUS_RELEASING
		}
	}
	return true
}

func phaseMembersDone(phase *apprelease.ReleasePhase) bool {
	if phase == nil || len(phase.Members) == 0 {
		return false
	}
	for _, m := range phase.Members {
		if strings.TrimSpace(m.BlockReason) != "" || m.Status != "done" {
			return false
		}
	}
	return true
}

func allPhasesVerified(stage *apprelease.ReleaseStage) bool {
	if stage == nil || len(stage.Phases) == 0 {
		return false
	}
	for _, ph := range stage.Phases {
		if ph.Status != apprelease.STAGE_STATUS_VERIFIED && ph.Status != apprelease.STAGE_STATUS_PASSED {
			return false
		}
	}
	return true
}

func (i *ApplicationReleaseServiceImpl) releaseFinishedGraySlots(ctx context.Context, namespace string, stage *apprelease.ReleaseStage, operator string) {
	gray := apprelease.FindReleasePhase(stage, string(apprelease.RELEASE_PHASE_GRAY))
	if gray == nil {
		return
	}
	svc := releasesession.GetService()
	if svc == nil {
		return
	}
	for _, m := range gray.Members {
		if strings.TrimSpace(m.SessionId) == "" {
			continue
		}
		_ = svc.ReleaseHeldGrayUnit(ctx, namespace, m.SessionId, operator)
	}
}

func (i *ApplicationReleaseServiceImpl) annotatePhaseUnits(ctx context.Context, rel *apprelease.ApplicationRelease) {
	if rel == nil {
		return
	}
	for si := range rel.Stages {
		stage := &rel.Stages[si]
		for pi := range stage.Phases {
			ph := &stage.Phases[pi]
			if ph.Phase != string(apprelease.RELEASE_PHASE_PRE) {
				continue
			}
			for mi := range ph.Members {
				m := &ph.Members[mi]
				if m.Status == "done" {
					m.BlockReason = ""
					continue
				}
				unitID, reason := preReleaseUnitID(ctx, rel.Namespace, m.ServiceId, stage.EnvironmentId)
				m.BlockReason = reason
				if unitID != "" {
					m.DeployUnitId = unitID
				}
			}
		}
	}
}
