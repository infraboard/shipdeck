package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// holdForNextPhase 还有下一步时不办结会话。抄了阶段列表时，全体结束当前阶段且必选轨已过，才一起进入下一步。
// 没抄列表的旧会话，预发或灰度做完只把这一场推进到正式，不拿别的服务来卡，也不关单。
// held 为 true 表示调用方应直接返回当前会话。
func (i *ReleaseSessionServiceImpl) holdForNextPhase(ctx context.Context, sess *releasesession.ReleaseSession, operator string) (bool, error) {
	if sess == nil {
		return false, nil
	}
	current := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	next := releasesession.ContinueAfterPhase(sess.Progress.RequiredPhases, current)
	if next == "" {
		// 没有下一步 = 不再有"进不了下一阶段"这件事，清掉阻塞原因，别留一条过期提示。
		sess.Progress.BlockReason = ""
		return false, nil
	}
	if !releasesession.HasFinishedPhase(sess.Progress.FinishedPhases, current) {
		sess.Progress.FinishedPhases = append(sess.Progress.FinishedPhases, current)
	}
	if len(sess.Progress.RequiredPhases) == 0 {
		return i.advanceOneSession(ctx, sess, next, operator)
	}
	reason, ready, err := i.phaseWaveReady(ctx, sess, current)
	if err != nil {
		return false, err
	}
	if !ready {
		sess.Message = reason
		sess.Progress.PhaseHint = reason
		// 把"为什么进不了下一阶段"单独记下来：PhaseHint 会被灰度槽清理等例行步骤覆盖，
		// 只留它的话用户就看不到真正卡点（详见 SessionProgress.BlockReason 注释）。
		sess.Progress.BlockReason = reason
		if err := i.saveSession(ctx, sess); err != nil {
			return false, err
		}
		return true, nil
	}
	if err := i.advanceReleaseWave(ctx, sess, current, next, operator); err != nil {
		return false, err
	}
	return true, nil
}

func (i *ReleaseSessionServiceImpl) advanceOneSession(ctx context.Context, sess *releasesession.ReleaseSession, next, operator string) (bool, error) {
	// 进正式前按正式槽档案补正式方式：老会话（建单时没记方式）在这里也能定下来，
	// 不因为档案其实早就能定型而卡在「正式方式还未选择」。
	if next == "formal" {
		i.fillFormalModeFromUnits(ctx, sess)
	}
	applyNextPhase(sess, next)
	i.backfillSessionLane(ctx, sess)
	if next == "gray" {
		if err := i.provisionGrayValidationSlot(ctx, sess, operator); err != nil {
			return false, err
		}
		return true, nil
	}
	if err := i.saveSession(ctx, sess); err != nil {
		return false, err
	}
	return true, nil
}

func (i *ReleaseSessionServiceImpl) phaseWaveReady(ctx context.Context, sess *releasesession.ReleaseSession, current string) (string, bool, error) {
	if blocked := requiredTrackBlock(i.stageTracks(ctx, sess), current); blocked != "" {
		return fmt.Sprintf("%s的必选验证还没过（%s）", phaseLabel(current), blocked), false, nil
	}
	sessions, err := i.sessionsForReleaseEnv(ctx, sess)
	if err != nil {
		return "", false, err
	}
	members, artifacts, err := i.releaseMemberArtifacts(ctx, sess)
	if err != nil {
		return "", false, err
	}
	done := 0
	for _, memberID := range members {
		found := sessionForService(sessions, memberID)
		if found == nil {
			if servingArtifactMatches(ctx, sess.Namespace, memberID, sess.EnvironmentId, artifacts[memberID]) {
				done++
				continue
			}
			return fmt.Sprintf("等待其他服务完成%s（%d/%d）", phaseLabel(current), done, len(members)), false, nil
		}
		if strings.EqualFold(found.ReleasePhase, current) &&
			!releasesession.HasFinishedPhase(finishedIncluding(found, sess), current) {
			return fmt.Sprintf("等待其他服务完成%s（%d/%d）", phaseLabel(current), done, len(members)), false, nil
		}
		done++
	}
	return "", true, nil
}

func (i *ReleaseSessionServiceImpl) advanceReleaseWave(ctx context.Context, currentSess *releasesession.ReleaseSession, current, next, operator string) error {
	sessions, err := i.sessionsForReleaseEnv(ctx, currentSess)
	if err != nil {
		return err
	}
	if !releasesession.HasFinishedPhase(currentSess.Progress.FinishedPhases, current) {
		currentSess.Progress.FinishedPhases = append(currentSess.Progress.FinishedPhases, current)
	}
	for idx := range sessions {
		sess := &sessions[idx]
		if sess.Id == currentSess.Id {
			sess = currentSess
		}
		if !sess.Status.IsActive() || !strings.EqualFold(sess.ReleasePhase, current) {
			continue
		}
		if next == "formal" {
			i.fillFormalModeFromUnits(ctx, sess)
		}
		applyNextPhase(sess, next)
		i.backfillSessionLane(ctx, sess)
		if next == "gray" {
			if err := i.provisionGrayValidationSlot(ctx, sess, operator); err != nil {
				return err
			}
			continue
		}
		if err := i.saveSession(ctx, sess); err != nil {
			return err
		}
	}
	return nil
}

// closeGrayAsFormal 灰度会话在主版本槽已经承接全部流量时直接办结：把它落成「正式已办结」的字段。
//
// 为什么必须落到正式（✗→✓）：这种会话**实际已经把正式那一步做完了** —— 新版本已经是线上版本
// （mainCutoverReady 已确认主版本槽跑的是本场制品且承接 100% 流量），阶段却还停在 gray ⇒
//
//	发版单那一行显示「灰度白名单验证」，阶段判定被它拖回 gray（后续所有人看到"还没进正式"）✗；
//	会话详情按灰度链路解释 —— 白名单规则早已删除，诊断只会说"尚未在数据面生效"✗。
//
// 真实踩到：演示商城 2026-10-08 的 shop-api（会话已办结、线上已是本场版本，记录停在灰度）。
//
// 字段只走 applyNextPhase 这一个入口（与正常推进写同一套 ✓），再补"验证已通过"这一笔。
func closeGrayAsFormal(sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	current := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	if !releasesession.HasFinishedPhase(sess.Progress.FinishedPhases, current) {
		sess.Progress.FinishedPhases = append(sess.Progress.FinishedPhases, current)
	}
	applyNextPhase(sess, string(apprelease.RELEASE_PHASE_FORMAL))
	// 这一步的"验证"= 灰度白名单验证已过 + 主版本槽承接全量流量。
	sess.Progress.Verified = true
	sess.Progress.PhaseHint = releasesession.PhaseHintVerified
}

func applyNextPhase(sess *releasesession.ReleaseSession, next string) {
	leaving := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	sess.ReleasePhase = next
	sess.Progress.Verified = false
	// 已经推进到下一阶段 = 原来的阻塞解除了，清掉原因（空 = 当前没有阻塞）。
	sess.Progress.BlockReason = ""
	if next == "formal" && !releasesession.FormalModeChosen(sess.Progress.FormalSessionType) {
		sess.SessionType = ""
		sess.DeployUnitId = ""
		sess.Message = releasesession.MessageFormalModeUnset
		sess.Progress.PhaseHint = sess.Message
		rotateReleaseTagAfterPhase(sess, leaving, next)
		return
	}
	sess.SessionType = releasesession.PhaseSessionType(next, sess.Progress.FormalSessionType)
	if sess.SessionType != releasesession.SESSION_DIRECT && sess.SessionType != releasesession.SESSION_SEQUENTIAL {
		sess.DeployUnitId = ""
	}
	sess.Message = "已进入" + phaseLabel(next)
	sess.Progress.PhaseHint = sess.Message
	rotateReleaseTagAfterPhase(sess, leaving, next)
}

func rotateReleaseTagAfterPhase(sess *releasesession.ReleaseSession, from, to string) {
	if sess == nil || !strings.EqualFold(strings.TrimSpace(from), string(apprelease.RELEASE_PHASE_PRE)) {
		return
	}
	_ = to
	if discovery.SessionTypesWithReleaseTag(sess.SessionType) {
		// 轮换也必须是**发版单级统一**的：各会话各自随机轮换会让标记再次分叉，
		// 所以这里同样用「归属 + 目标阶段」确定性生成。
		scope := discovery.ReleaseTagScope(sess.Id, sess.Progress.ReleaseProgramId)
		sess.Progress.ReleaseTag = discovery.GenerateReleaseTagForScope(scope, to)
		return
	}
	sess.Progress.ReleaseTag = ""
}

func (i *ReleaseSessionServiceImpl) sessionsForReleaseEnv(ctx context.Context, sess *releasesession.ReleaseSession) ([]releasesession.ReleaseSession, error) {
	var rows []releasesession.ReleaseSession
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND application_release_id = ? AND environment_id = ?",
			sess.Namespace, sess.ApplicationReleaseId, sess.EnvironmentId).
		Find(&rows).Error
	return rows, err
}

func (i *ReleaseSessionServiceImpl) releaseMemberArtifacts(ctx context.Context, sess *releasesession.ReleaseSession) ([]string, map[string]string, error) {
	var rel apprelease.ApplicationRelease
	err := datasource.DBFromCtx(ctx).Where("id = ?", sess.ApplicationReleaseId).First(&rel).Error
	if err != nil {
		return nil, nil, err
	}
	artifacts := map[string]string{}
	for _, stage := range rel.Stages {
		if stage.EnvironmentId != sess.EnvironmentId && stage.StageKey != sess.EnvironmentId {
			continue
		}
		for _, binding := range stage.Bindings {
			if id := strings.TrimSpace(binding.ArtifactId); id != "" {
				artifacts[binding.ServiceId] = id
			}
		}
	}
	ids := make([]string, 0, len(rel.Members))
	for _, member := range rel.Members {
		if id := strings.TrimSpace(member.ServiceId); id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return []string{sess.ServiceId}, artifacts, nil
	}
	return ids, artifacts, nil
}

func servingArtifactMatches(ctx context.Context, namespace, serviceID, environmentID, want string) bool {
	want = strings.TrimSpace(want)
	serviceID = strings.TrimSpace(serviceID)
	if want == "" || serviceID == "" {
		return false
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.ServiceId = serviceID
	q.EnvironmentId = environmentID
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 {
		return false
	}
	unit := deployunit.PickTrafficUnit(set.Items)
	if unit == nil {
		return false
	}
	dq := servicedeploy.NewQueryServiceDeployRequest()
	dq.Namespace = namespace
	dq.DeployUnitId = unit.Id
	dq.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
	dq.PageSize = 20
	deploys, err := servicedeploy.GetService().QueryServiceDeploy(ctx, dq)
	if err == nil && deploys != nil {
		if id := servicedeploy.LatestImageArtifactID(deploys.Items); id != "" {
			return id == want
		}
	}
	return strings.TrimSpace(unit.WorkloadSpec.ArtifactId) == want
}

func (i *ReleaseSessionServiceImpl) stageTracks(ctx context.Context, sess *releasesession.ReleaseSession) []apprelease.ReleaseStageTrack {
	var rel apprelease.ApplicationRelease
	if err := datasource.DBFromCtx(ctx).Where("id = ?", sess.ApplicationReleaseId).First(&rel).Error; err != nil {
		return nil
	}
	for _, stage := range rel.Stages {
		if stage.EnvironmentId == sess.EnvironmentId || stage.StageKey == sess.EnvironmentId {
			return stage.Tracks
		}
	}
	return nil
}

func requiredTrackBlock(tracks []apprelease.ReleaseStageTrack, phase string) string {
	phase = strings.ToLower(strings.TrimSpace(phase))
	for _, track := range tracks {
		if !track.Required || strings.ToLower(string(track.Step)) != phase {
			continue
		}
		switch track.Status {
		case apprelease.TRACK_STATUS_PASSED, apprelease.TRACK_STATUS_SKIPPED:
			continue
		default:
			if track.Label != "" {
				return track.Label
			}
			return track.TrackKey
		}
	}
	return ""
}

func sessionForService(rows []releasesession.ReleaseSession, serviceID string) *releasesession.ReleaseSession {
	for i := range rows {
		if rows[i].ServiceId == serviceID && rows[i].Status.IsActive() {
			return &rows[i]
		}
	}
	return nil
}

func finishedIncluding(row, current *releasesession.ReleaseSession) []string {
	if row != nil && current != nil && row.Id == current.Id {
		return current.Progress.FinishedPhases
	}
	if row == nil {
		return nil
	}
	return row.Progress.FinishedPhases
}

// mainCutoverReady 灰度白名单验证之后，多槽泳道的**主版本槽**已是本场制品且承接全部流量。
// 主槽按语义化角色解析（金丝雀 = stable；灰度滚动 = slot_a），不再硬编码 slot_a。
// 没有标准双槽时 hasPair 为 false，调用方仍按阶段推进。
func (i *ReleaseSessionServiceImpl) mainCutoverReady(ctx context.Context, sess *releasesession.ReleaseSession) (ready bool, hasPair bool, reason string, err error) {
	if sess == nil || strings.TrimSpace(sess.LaneId) == "" {
		return false, false, "", nil
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = sess.Namespace
	q.ServiceId = sess.ServiceId
	q.EnvironmentId = sess.EnvironmentId
	q.LaneId = sess.LaneId
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return false, false, "", err
	}
	var main *deployunit.DeployUnit
	if set != nil {
		main = deployunit.MultiSlotMainUnit(set.Items)
	}
	if main == nil {
		return false, false, "", nil
	}
	name := strings.TrimSpace(main.Name)
	if name == "" {
		name = string(main.SlotRole)
	}
	if !unitArtifactIs(ctx, sess.Namespace, main, sess.ArtifactId) {
		return false, true, fmt.Sprintf("新版本槽「%s」还不是本场版本。先把本场版本部署到空闲槽（蓝绿：对侧 +N），再切流量观察，全部切到新版本后才是发布成功", name), nil
	}
	weight := 0
	obs, oerr := mtraffic.GetService().ObserveTraffic(ctx, &mtraffic.ObserveTrafficRequest{
		Namespace:     sess.Namespace,
		ServiceId:     sess.ServiceId,
		EnvironmentId: sess.EnvironmentId,
		LaneId:        sess.LaneId,
	})
	if oerr == nil && obs != nil {
		weight = obs.Weights[string(main.SlotRole)]
	}
	if weight < 100 {
		return false, true, fmt.Sprintf("主版本槽「%s」当前流量 %d%%。切流量并观察，直到它承接全部流量，再发布成功", name, weight), nil
	}
	return true, true, "", nil
}

func unitArtifactIs(ctx context.Context, namespace string, unit *deployunit.DeployUnit, want string) bool {
	want = strings.TrimSpace(want)
	if unit == nil || want == "" {
		return false
	}
	if strings.TrimSpace(unit.WorkloadSpec.ArtifactId) == want {
		return true
	}
	dq := servicedeploy.NewQueryServiceDeployRequest()
	dq.Namespace = namespace
	dq.DeployUnitId = unit.Id
	dq.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
	dq.PageSize = 20
	deploys, err := servicedeploy.GetService().QueryServiceDeploy(ctx, dq)
	if err != nil || deploys == nil {
		return false
	}
	return servicedeploy.LatestImageArtifactID(deploys.Items) == want
}

func phaseLabel(phase string) string {
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "pre":
		return "预发"
	case "gray":
		// gray 是发布**阶段**：灰度白名单验证（与正式方式「灰度滚动」区分）
		return "灰度白名单验证"
	case "formal":
		return "正式"
	default:
		return phase
	}
}
