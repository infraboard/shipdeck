package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	apprelease "github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

// RollbackReleaseSession 办结后回到开场基线（路径 B）。
func (i *ReleaseSessionServiceImpl) RollbackReleaseSession(
	ctx context.Context,
	in *releasesession.RollbackReleaseSessionRequest,
) (*releasesession.ReleaseSession, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	sess, err := i.getByID(ctx, in.ReleaseSessionId, in.Namespace)
	if err != nil {
		return nil, err
	}
	i.pinBaselineServiceDeploy(ctx, sess)
	// 误标 rolled_back 但接流相对基线仍有 Diff：降为 rollback_failed，允许同一会话重试路径 B。
	if sess.Status == releasesession.SESSION_STATUS_ROLLED_BACK {
		if demoted, derr := i.demoteRolledBackIfResidualDiff(ctx, sess); derr != nil {
			return nil, derr
		} else if !demoted {
			return nil, exception.NewBadRequest("本场已回滚")
		}
	}
	i.applyRollbackGate(ctx, sess)
	if !sess.RollbackAvailable {
		reason := strings.TrimSpace(sess.RollbackBlockReason)
		if reason == "" {
			reason = "当前会话不可回滚"
		}
		return nil, exception.NewBadRequest("%s", reason)
	}
	if err := i.assertNotBlockedByRemediation(ctx, sess, strings.TrimSpace(in.Remark)); err != nil {
		return nil, err
	}

	now := time.Now()
	sess.Status = releasesession.SESSION_STATUS_ROLLING_BACK
	sess.UpdateAt = &now
	sess.Progress.LastAction = "rollback"
	sess.Progress.PhaseHint = "办结后回滚中"
	if remark := strings.TrimSpace(in.Remark); remark != "" {
		sess.Message = remark
	} else {
		sess.Message = "办结后回滚中"
	}
	_ = sess.Progress.AddProcessEvent("rollback_started", "开始办结后回滚", "回到开场基线", now)
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}

	operator := strings.TrimSpace(in.Operator)
	// 回滚也是"关闭"的一种 ⇒ 同样把验证类资源收干净（幂等：办结时已回收过就是 no-op）。
	i.reclaimSessionResources(ctx, sess, operator, "rollback")
	if err := i.runPostCompleteRollback(ctx, sess, operator); err != nil {
		sess.Status = releasesession.SESSION_STATUS_ROLLBACK_FAILED
		sess.Message = err.Error()
		sess.Progress.PhaseHint = "办结后回滚失败"
		_ = sess.Progress.AddProcessEvent("rollback_failed", "办结后回滚失败", err.Error(), time.Now())
		_ = i.saveSession(ctx, sess)
		return i.enrichSessionDetail(ctx, sess), err
	}

	sess.Status = releasesession.SESSION_STATUS_ROLLED_BACK
	sess.Message = "已回滚到开场基线"
	sess.Progress.PhaseHint = "已回滚到开场基线"
	sess.Progress.CanaryWeight = 0
	if b := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole); b != "" {
		sess.Progress.ActiveSlotRole = b
	}
	_ = sess.Progress.AddProcessEvent("rollback_done", "办结后回滚完成", "已回到开场基线", time.Now())
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	return i.enrichSessionDetail(ctx, sess), nil
}

func (i *ReleaseSessionServiceImpl) runPostCompleteRollback(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	operator string,
) error {
	if sess == nil {
		return nil
	}
	// 蓝绿：先逆收容量（扩回基线侧），再切流。办结后对侧常已缩到 0，
	// 若先切流会因 backend 不可达被探针拒绝（本地 host.docker.internal:pf 尤甚）。
	if sess.SessionType == releasesession.SESSION_BLUE_GREEN {
		if err := i.rollbackBlueGreenCapacity(ctx, sess, operator); err != nil {
			_ = sess.Progress.AddProcessEvent(
				"rollback_capacity_skipped",
				"容量未完全收回",
				err.Error(),
				time.Now(),
			)
		}
	}

	needsTraffic := needsAbortTrafficRestore(sess) ||
		sess.SessionType == releasesession.SESSION_CANARY ||
		sess.SessionType == releasesession.SESSION_BLUE_GREEN ||
		sess.SessionType == releasesession.SESSION_SLOT_ROLLOUT ||
		sess.SessionType == releasesession.SESSION_GRAY
	if needsTraffic {
		if err := i.restoreServingOnAbort(ctx, sess, operator, "rollback"); err != nil {
			return err
		}
	}

	baselineID := strings.TrimSpace(sess.Progress.BaselineServiceDeployId)
	if baselineID == "" {
		return nil // 只切流已够；无换版目标
	}
	baseline, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: baselineID,
		Namespace:       sess.Namespace,
	})
	if err != nil {
		return exception.NewBadRequest("基线部署不可用：%s", err.Error())
	}
	hasDiff, err := sessionHasVersionDiff(ctx, sess, baseline)
	if err != nil {
		return err
	}
	if !hasDiff {
		return nil
	}
	target, err := resolveSessionRollbackTarget(ctx, sess, baseline)
	if err != nil {
		return err
	}
	unitID := strings.TrimSpace(target.DeployUnitId)
	if unitID == "" {
		unitID = strings.TrimSpace(sess.DeployUnitId)
	}
	if unitID == "" {
		return exception.NewBadRequest("无法解析回滚部署单元")
	}
	// 目标仍在旁路槽且该槽已是基线版：只靠切流收口。切流后仍 Diff 说明接流槽无同制品可回。
	serving := servingTrafficUnit(ctx, sess.Namespace, strings.TrimSpace(sess.ServiceId), strings.TrimSpace(sess.EnvironmentId))
	if serving != nil && unitID != serving.Id {
		stillDiff, derr := sessionHasVersionDiff(ctx, sess, baseline)
		if derr != nil {
			return derr
		}
		if stillDiff {
			return exception.NewBadRequest(
				"接流槽相对基线仍有 Diff，且接流槽没有同制品可回退部署（基线在旁路槽）。请确认基线切流已成功，或先在接流槽落地基线制品",
			)
		}
		return nil
	}
	deploy, err := servicedeploy.GetService().RollbackDeployUnit(ctx, &servicedeploy.RollbackDeployUnitRequest{
		DeployUnitId:       unitID,
		ToServiceDeployId:  target.Id,
		Reason:             fmt.Sprintf("release_session=%s post_complete_rollback", sess.Id),
		Namespace:          sess.Namespace,
		CreateBy:           operator,
		ReleaseSessionId:   sess.Id,
		SkipTrafficRestore: true, // 上面已 RestoreBaselineServing
	})
	if err != nil {
		return err
	}
	if deploy != nil && strings.TrimSpace(deploy.Id) != "" {
		sess.Progress.DeployIds = append(sess.Progress.DeployIds, deploy.Id)
		deploy, err = waitRollbackDeployTerminal(ctx, sess.Namespace, deploy.Id)
		if err != nil {
			return err
		}
		if deploy != nil && deploy.Status != servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS &&
			!(deploy.Status == servicedeploy.DEPLOY_STATUS_SUCCESS && deploy.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK) {
			msg := strings.TrimSpace(deploy.Message)
			if msg == "" {
				msg = string(deploy.Status)
			}
			return exception.NewBadRequest("回滚部署未成功：%s", msg)
		}
	}
	return nil
}

// rollbackBlueGreenCapacity 办结后尽量把容量收回开场信封（S3）。
// 对侧缩到 0；基线侧尽量恢复到开场 B。
func (i *ReleaseSessionServiceImpl) rollbackBlueGreenCapacity(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	operator string,
) error {
	if sess == nil || sess.SessionType != releasesession.SESSION_BLUE_GREEN {
		return nil
	}
	units, err := i.listLaneUnits(ctx, sess)
	if err != nil {
		return err
	}
	baselineRole := deployunit.SLOT_ROLE(strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole))
	if baselineRole == "" {
		return exception.NewBadRequest("本场未记录蓝绿开场主侧")
	}
	var baselineUnit, oppositeUnit *deployunit.DeployUnit
	for _, u := range units {
		if u == nil {
			continue
		}
		if u.SlotRole == baselineRole {
			baselineUnit = u
		} else {
			oppositeUnit = u
		}
	}
	b := sess.Progress.BaselinePrimaryReplicas
	if b <= 0 && baselineUnit != nil {
		b = baselineUnit.DesiredReplicas
	}
	scaleUnit := func(unit *deployunit.DeployUnit, replicas int, remark string) error {
		if unit == nil || unit.DesiredReplicas == replicas {
			return nil
		}
		if _, err := deployunit.GetService().SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
			DeployUnitId: unit.Id,
			Namespace:    sess.Namespace,
			Replicas:     replicas,
			UpdateBy:     operator,
		}); err != nil {
			return err
		}
		if _, err := servicedeploy.GetService().CreateServiceDeploy(ctx, &servicedeploy.CreateServiceDeployRequest{
			CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{
				Namespace:        sess.Namespace,
				DeployUnitId:     unit.Id,
				CreateBy:         operator,
				ScaleOnly:        true,
				ReleaseSessionId: sess.Id,
				Remark:           remark,
				DeploySource:     "rollback",
			},
		}); err != nil {
			return err
		}
		return nil
	}
	if oppositeUnit != nil && oppositeUnit.DesiredReplicas > 0 {
		if err := scaleUnit(oppositeUnit, 0, fmt.Sprintf("release_session=%s rollback scale opposite to 0", sess.Id)); err != nil {
			return fmt.Errorf("缩对侧失败: %w", err)
		}
	}
	if baselineUnit != nil && b > 0 && baselineUnit.DesiredReplicas < b {
		if err := scaleUnit(baselineUnit, b, fmt.Sprintf("release_session=%s rollback restore baseline replicas=%d", sess.Id, b)); err != nil {
			return fmt.Errorf("恢复基线侧容量失败: %w", err)
		}
	}
	_ = sess.Progress.AddProcessEvent("rollback_capacity", "已逆收蓝绿容量", fmt.Sprintf("对侧→0，基线侧→%d", b), time.Now())
	return nil
}

// sessionHasVersionDiff 相对基线是否仍有制品 Diff。
// 必须以接流槽线上制品为准：双槽时旁路槽常已是基线版，只看 baseline.DeployUnitId 会误判无 Diff。
func sessionHasVersionDiff(ctx context.Context, sess *releasesession.ReleaseSession, baseline *servicedeploy.ServiceDeploy) (bool, error) {
	if baseline == nil {
		return true, nil
	}
	want := strings.TrimSpace(baseline.ArtifactId)
	if want == "" {
		return true, nil
	}
	live, known := sessionServingLiveArtifact(ctx, sess, baseline)
	return versionDiffAgainstLive(live, want, known), nil
}

// versionDiffAgainstLive 接流槽 live 相对基线制品：读不到 live 视为有 Diff（禁止乐观收口）。
func versionDiffAgainstLive(liveArtifactID, baselineArtifactID string, liveKnown bool) bool {
	baselineArtifactID = strings.TrimSpace(baselineArtifactID)
	if baselineArtifactID == "" {
		return true
	}
	if !liveKnown || strings.TrimSpace(liveArtifactID) == "" {
		return true
	}
	return strings.TrimSpace(liveArtifactID) != baselineArtifactID
}

func sessionServingLiveArtifact(ctx context.Context, sess *releasesession.ReleaseSession, baseline *servicedeploy.ServiceDeploy) (live string, known bool) {
	namespace := ""
	serviceID := ""
	envID := ""
	if sess != nil {
		namespace = strings.TrimSpace(sess.Namespace)
		serviceID = strings.TrimSpace(sess.ServiceId)
		envID = strings.TrimSpace(sess.EnvironmentId)
	}
	if baseline != nil {
		if namespace == "" {
			namespace = strings.TrimSpace(baseline.Namespace)
		}
		if serviceID == "" {
			serviceID = strings.TrimSpace(baseline.ServiceId)
		}
		if envID == "" {
			envID = strings.TrimSpace(baseline.EnvironmentId)
		}
	}
	if serviceID != "" && envID != "" {
		if id := servingLiveArtifactID(ctx, namespace, serviceID, envID); id != "" {
			return id, true
		}
		// 接流槽查得到单元但读不到制品：仍算 known=false → 有 Diff
		if servingTrafficUnit(ctx, namespace, serviceID, envID) != nil {
			return "", false
		}
	}
	// 无服务维度时退回基线槽最近成功部署（单槽直发）
	if baseline == nil || strings.TrimSpace(baseline.DeployUnitId) == "" {
		return "", false
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = baseline.DeployUnitId
	q.PageSize = 30
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil || set == nil {
		return "", false
	}
	for _, item := range set.Items {
		if item == nil || !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
			continue
		}
		if id := strings.TrimSpace(item.ArtifactId); id != "" {
			return id, true
		}
	}
	return "", false
}

func servingTrafficUnit(ctx context.Context, namespace, serviceID, environmentID string) *deployunit.DeployUnit {
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.ServiceId = serviceID
	q.EnvironmentId = environmentID
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 {
		return nil
	}
	return deployunit.PickTrafficUnit(set.Items)
}

func servingLiveArtifactID(ctx context.Context, namespace, serviceID, environmentID string) string {
	unit := servingTrafficUnit(ctx, namespace, serviceID, environmentID)
	if unit == nil {
		return ""
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = unit.Id
	q.PageSize = 30
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err == nil && set != nil {
		for _, item := range set.Items {
			if item == nil || !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
				continue
			}
			if id := strings.TrimSpace(item.ArtifactId); id != "" {
				return id
			}
		}
	}
	return strings.TrimSpace(unit.WorkloadSpec.ArtifactId)
}

// resolveSessionRollbackTarget 基线若在旁路槽，尽量改打接流槽上同制品的成功部署（与发版单 formalRollback 同构）。
func resolveSessionRollbackTarget(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	baseline *servicedeploy.ServiceDeploy,
) (*servicedeploy.ServiceDeploy, error) {
	if baseline == nil {
		return nil, exception.NewBadRequest("回滚缺少基线部署")
	}
	namespace := strings.TrimSpace(sess.Namespace)
	serviceID := strings.TrimSpace(sess.ServiceId)
	envID := strings.TrimSpace(sess.EnvironmentId)
	if serviceID == "" {
		serviceID = strings.TrimSpace(baseline.ServiceId)
	}
	if envID == "" {
		envID = strings.TrimSpace(baseline.EnvironmentId)
	}
	if serviceID == "" || envID == "" {
		return baseline, nil
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.ServiceId = serviceID
	q.EnvironmentId = envID
	q.PageSize = 50
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return baseline, nil
	}
	traffic := deployunit.PickTrafficUnit(set.Items)
	needRemap := traffic != nil && strings.TrimSpace(traffic.Id) != "" && traffic.Id != baseline.DeployUnitId
	if !needRemap {
		unit, uerr := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
			DeployUnitId: baseline.DeployUnitId,
			Namespace:    namespace,
		})
		if uerr == nil && unit != nil && deployunit.IsRollbackSideUnit(unit) {
			needRemap = true
		}
	}
	if !needRemap || traffic == nil {
		return baseline, nil
	}
	dq := servicedeploy.NewQueryServiceDeployRequest()
	dq.Namespace = namespace
	dq.DeployUnitId = traffic.Id
	dq.PageSize = 30
	dset, err := servicedeploy.GetService().QueryServiceDeploy(ctx, dq)
	if err != nil {
		return nil, err
	}
	want := strings.TrimSpace(baseline.ArtifactId)
	if dset != nil {
		for _, item := range dset.Items {
			if item == nil || want == "" || !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
				continue
			}
			if strings.TrimSpace(item.ArtifactId) == want {
				return item, nil
			}
		}
	}
	return baseline, nil
}

// waitRollbackDeployTerminal 短轮询 Sync，避免 Create 后立刻标 rolled_back、部署随后 rollback_failed。
func waitRollbackDeployTerminal(ctx context.Context, namespace, deployID string) (*servicedeploy.ServiceDeploy, error) {
	deployID = strings.TrimSpace(deployID)
	if deployID == "" {
		return nil, nil
	}
	sdSvc := servicedeploy.GetService()
	var last *servicedeploy.ServiceDeploy
	for attempt := 0; attempt < 20; attempt++ {
		dep, err := sdSvc.DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: deployID,
			Namespace:       namespace,
		})
		if err != nil {
			return last, err
		}
		last = dep
		if dep != nil && dep.Status.IsInFlight() {
			synced, serr := sdSvc.SyncServiceDeploy(ctx, &servicedeploy.SyncServiceDeployRequest{
				ServiceDeployId: deployID,
				Namespace:       namespace,
			})
			if serr == nil && synced != nil {
				last = synced
				dep = synced
			}
		}
		if dep != nil && !dep.Status.IsInFlight() {
			return dep, nil
		}
		select {
		case <-ctx.Done():
			return last, ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
	if last != nil && last.Status.IsInFlight() {
		msg := strings.TrimSpace(last.Message)
		if msg == "" {
			msg = string(last.Status)
		}
		return last, exception.NewBadRequest("回滚部署仍在进行：%s；请稍后在本场会话重试", msg)
	}
	return last, nil
}

func (i *ReleaseSessionServiceImpl) pinBaselineServiceDeploy(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil || strings.TrimSpace(sess.Progress.BaselineServiceDeployId) != "" {
		return
	}
	id := i.resolveBaselineServiceDeployID(ctx, sess)
	if id == "" {
		return
	}
	sess.Progress.BaselineServiceDeployId = id
	_ = i.saveSession(ctx, sess)
}

// demoteRolledBackIfResidualDiff 接流槽相对开场基线仍有制品 Diff 时，把误标的 rolled_back 降为 rollback_failed。
// 返回 demoted=true 表示已降级、可继续 POST rollback。
func (i *ReleaseSessionServiceImpl) demoteRolledBackIfResidualDiff(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
) (bool, error) {
	if sess == nil || sess.Status != releasesession.SESSION_STATUS_ROLLED_BACK {
		return false, nil
	}
	baselineID := i.resolveBaselineServiceDeployID(ctx, sess)
	if baselineID == "" {
		return false, nil
	}
	sess.Progress.BaselineServiceDeployId = baselineID
	baseline, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: baselineID,
		Namespace:       sess.Namespace,
	})
	if err != nil {
		return false, exception.NewBadRequest("基线部署不可用：%s", err.Error())
	}
	hasDiff, err := sessionHasVersionDiff(ctx, sess, baseline)
	if err != nil {
		return false, err
	}
	if !hasDiff {
		return false, nil
	}
	now := time.Now()
	sess.Status = releasesession.SESSION_STATUS_ROLLBACK_FAILED
	sess.UpdateAt = &now
	sess.Message = "接流槽相对开场基线仍有 Diff，已重开回滚"
	sess.Progress.PhaseHint = "办结后回滚失败（残差 Diff）"
	_ = sess.Progress.AddProcessEvent(
		"rollback_reopened",
		"回滚未真正收口",
		"接流槽制品仍相对基线有 Diff，降为 rollback_failed 以便重试",
		now,
	)
	if err := i.saveSession(ctx, sess); err != nil {
		return false, err
	}
	return true, nil
}

func (i *ReleaseSessionServiceImpl) resolveBaselineServiceDeployID(ctx context.Context, sess *releasesession.ReleaseSession) string {
	if sess == nil {
		return ""
	}
	if id := strings.TrimSpace(sess.Progress.BaselineServiceDeployId); id != "" {
		return id
	}
	rid := strings.TrimSpace(sess.ApplicationReleaseId)
	if rid == "" {
		return ""
	}
	rel, err := sessionReleaseForBaselineCached(ctx, rid, sess.Namespace)
	if err != nil || rel == nil {
		return ""
	}
	svc := strings.TrimSpace(sess.ServiceId)
	env := strings.TrimSpace(sess.EnvironmentId)
	for _, st := range rel.Stages {
		if env != "" && strings.TrimSpace(st.EnvironmentId) != env {
			continue
		}
		if st.Baseline == nil {
			continue
		}
		for _, m := range st.Baseline.Members {
			if strings.TrimSpace(m.ServiceId) == svc {
				if id := strings.TrimSpace(m.BaselineServiceDeployId); id != "" {
					return id
				}
			}
		}
	}
	return ""
}

// sessionReleaseForBaselineCached 同一读请求内多个会话共用同一发版单的基线信息，
// 不重复读整张 ApplicationRelease；reqcache 只在读入口打开，写路径仍直查。
func sessionReleaseForBaselineCached(ctx context.Context, id, namespace string) (*apprelease.ApplicationRelease, error) {
	id = strings.TrimSpace(id)
	namespace = strings.TrimSpace(namespace)
	return reqcache.Memo(ctx, sessionReleaseForBaselineCacheKey(id, namespace), func() (*apprelease.ApplicationRelease, error) {
		var rel apprelease.ApplicationRelease
		q := datasource.DBFromCtx(ctx).Where("id = ?", id)
		if namespace != "" {
			q = q.Where("namespace = ?", namespace)
		}
		if err := q.First(&rel).Error; err != nil {
			return nil, err
		}
		return &rel, nil
	})
}

func (i *ReleaseSessionServiceImpl) applyRollbackGate(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	sess.RollbackAvailable = false
	sess.RollbackBlockReason = ""
	if !sess.Status.CanPostCompleteRollback() {
		sess.RollbackBlockReason = sess.Status.RollbackStatusBlockReason()
		return
	}
	baselineID := i.resolveBaselineServiceDeployID(ctx, sess)
	if baselineID == "" {
		trafficOnlyOK := needsAbortTrafficRestore(sess) ||
			sess.SessionType == releasesession.SESSION_CANARY ||
			sess.SessionType == releasesession.SESSION_BLUE_GREEN ||
			sess.SessionType == releasesession.SESSION_SLOT_ROLLOUT ||
			sess.SessionType == releasesession.SESSION_GRAY
		if !trafficOnlyOK {
			sess.RollbackBlockReason = "本场未记录开场基线，请用发版单回上一版或单元页"
			return
		}
	}
	if baselineID != "" {
		sess.Progress.BaselineServiceDeployId = baselineID
	}
	if covered, reason := i.sessionRollbackCovered(ctx, sess); covered {
		sess.RollbackBlockReason = reason
		return
	}
	sess.RollbackAvailable = true
}

func (i *ReleaseSessionServiceImpl) sessionRollbackCovered(ctx context.Context, sess *releasesession.ReleaseSession) (bool, string) {
	if sess == nil {
		return false, ""
	}
	unitID := strings.TrimSpace(sess.DeployUnitId)
	if unitID == "" && strings.TrimSpace(sess.Progress.BaselineServiceDeployId) != "" {
		if d, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
			ServiceDeployId: sess.Progress.BaselineServiceDeployId,
			Namespace:       sess.Namespace,
		}); err == nil && d != nil {
			unitID = strings.TrimSpace(d.DeployUnitId)
		}
	}
	if unitID == "" && strings.TrimSpace(sess.LaneId) != "" {
		units, err := i.listLaneUnits(ctx, sess)
		if err == nil {
			for _, u := range units {
				if u != nil && u.TrafficBinding != nil && u.TrafficBinding.IsActive {
					unitID = u.Id
					break
				}
			}
			if unitID == "" && len(units) > 0 && units[0] != nil {
				unitID = units[0].Id
			}
		}
	}
	if unitID == "" {
		return false, ""
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = sess.Namespace
	q.DeployUnitId = unitID
	q.PageSize = 20
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil || set == nil {
		return false, ""
	}
	for _, d := range set.Items {
		if d == nil || !d.CreateAt.After(sess.CreateAt) {
			continue
		}
		if strings.TrimSpace(d.ReleaseSessionId) == strings.TrimSpace(sess.Id) {
			continue
		}
		// 只有「后续正向成功发布」才算覆盖。
		// 补救/单元产生的 rollback_success 不是下一场发布，否则会把自己踢出路径 B，
		// 导致发版单「回上一版」再也转调不到原会话。
		if d.EffectiveIntent() == servicedeploy.DEPLOY_INTENT_ROLLBACK {
			continue
		}
		if d.Status == servicedeploy.DEPLOY_STATUS_SUCCESS {
			return true, "后续发布已覆盖本场，请用发版单回上一版或单元选版"
		}
	}
	// 更晚的办结会话
	sq := releasesession.NewQueryReleaseSessionRequest()
	sq.Namespace = sess.Namespace
	sq.ServiceId = sess.ServiceId
	sq.EnvironmentId = sess.EnvironmentId
	if lid := strings.TrimSpace(sess.LaneId); lid != "" {
		sq.LaneId = lid
	}
	if unitID != "" && strings.TrimSpace(sess.DeployUnitId) != "" {
		sq.DeployUnitId = sess.DeployUnitId
	}
	sq.PageSize = 20
	sset, err := i.QueryReleaseSession(ctx, sq)
	if err != nil || sset == nil {
		return false, ""
	}
	for _, other := range sset.Items {
		if other == nil || other.Id == sess.Id {
			continue
		}
		if !other.CreateAt.After(sess.CreateAt) {
			continue
		}
		switch other.Status {
		case releasesession.SESSION_STATUS_COMPLETED,
			releasesession.SESSION_STATUS_ROLLING_BACK,
			releasesession.SESSION_STATUS_ROLLED_BACK,
			releasesession.SESSION_STATUS_ROLLBACK_FAILED:
			return true, "后续发布已覆盖本场，请用发版单回上一版或单元选版"
		}
	}
	return false, ""
}

func (i *ReleaseSessionServiceImpl) assertNotBlockedByRemediation(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	remark string,
) error {
	if sess == nil || strings.Contains(remark, "remediation=") {
		return nil
	}
	arID := strings.TrimSpace(sess.ApplicationReleaseId)
	if arID == "" {
		return nil
	}
	var rows []apprelease.ReleaseRemediation
	q := datasource.DBFromCtx(ctx).
		Where("application_release_id = ?", arID).
		Where("status IN ?", []string{
			string(apprelease.REMEDIATION_STATUS_IN_PROGRESS),
			string(apprelease.REMEDIATION_STATUS_PENDING),
		})
	if ns := strings.TrimSpace(sess.Namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Order("create_at desc").Limit(8).Find(&rows).Error; err != nil {
		return nil
	}
	svc := strings.TrimSpace(sess.ServiceId)
	env := strings.TrimSpace(sess.EnvironmentId)
	for _, rem := range rows {
		if env != "" && strings.TrimSpace(rem.EnvironmentId) != "" &&
			strings.TrimSpace(rem.EnvironmentId) != env {
			continue
		}
		for _, m := range rem.Members {
			if strings.TrimSpace(m.ServiceId) == svc {
				return exception.NewConflict("本环境补救进行中，请从发版单「回上一版」继续（避免两边同时点）")
			}
		}
	}
	return nil
}
