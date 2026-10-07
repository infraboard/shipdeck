package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/mdeploy/release_program_notify"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ReleaseSessionServiceImpl) CreateReleaseSession(ctx context.Context, in *releasesession.CreateReleaseSessionRequest) (*releasesession.ReleaseSession, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	if err := releasesession.RejectStandaloneGray(in.SessionType, in.ReleasePhase); err != nil {
		return nil, err
	}
	if err := i.assertNoActiveSessionOnLane(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId, in.SessionType); err != nil {
		return nil, err
	}
	if err := i.assertNoActiveSessionOnServiceScope(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.SessionType, in.LaneId, in.DeployUnitId); err != nil {
		return nil, err
	}
	if du := strings.TrimSpace(in.DeployUnitId); du != "" {
		if err := i.assertDeployUnitMatchesSession(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, du); err != nil {
			return nil, err
		}
		if err := i.assertNoActiveSessionOnUnit(ctx, in.Namespace, du); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(in.LaneId) != "" {
		units, err := i.queryLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
		if err != nil {
			return nil, err
		}
		if err := releasesession.ValidateSessionLane(in.SessionType, units); err != nil {
			return nil, err
		}
	}

	ins := releasesession.NewReleaseSession(in.CreateReleaseSessionSpec)
	if len(in.RequiredPhases) > 0 {
		ins.Progress.RequiredPhases = append([]string(nil), in.RequiredPhases...)
		ins.Progress.FormalSessionType = strings.TrimSpace(in.FormalSessionType)
	}
	// 标记归属：**发版单优先** —— 同一发版单内所有服务必须拿到同一个标记，
	// 否则各服务各认各的 `-gray` 路由，"一次 uid 打通全链路"不成立。
	tagScope := discovery.ReleaseTagScope(ins.Id, in.ReleaseProgramId)
	if tag := strings.TrimSpace(in.SharedReleaseTag); tag != "" {
		ins.Progress.ReleaseTag = tag
	} else if discovery.SessionTypesWithReleaseTag(ins.SessionType) {
		ins.Progress.ReleaseTag = discovery.GenerateReleaseTagForScope(tagScope, "pre")
	}
	rp := strings.TrimSpace(in.ReleaseProgramId)
	if rp != "" {
		ins.Progress.ReleaseProgramId = rp
	}
	if ins.SessionType == releasesession.SESSION_BLUE_GREEN && strings.TrimSpace(ins.LaneId) != "" {
		units, err := i.queryLaneUnits(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.LaneId)
		if err != nil {
			return nil, err
		}
		releasesession.EnsureBaselinePrimary(ins, units)
	}
	if id := i.resolveBaselineServiceDeployID(ctx, ins); id != "" {
		ins.Progress.BaselineServiceDeployId = id
	}
	ins.Message = "等待人工推进下一步"
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	if ins.SessionType == releasesession.SESSION_GRAY {
		if err := i.provisionEphemeralGrayUnit(ctx, ins, in.CreateBy); err != nil {
			_ = datasource.DBFromCtx(ctx).Delete(ins)
			return nil, err
		}
		refreshed, err := i.getByID(ctx, ins.Id, in.Namespace)
		if err != nil {
			return nil, err
		}
		ins = refreshed
	}
	i.linkSessionToPipelineTask(ctx, ins)
	i.refreshUnitSnapshots(ctx, ins)
	if err := i.saveSession(ctx, ins); err != nil {
		return nil, err
	}
	return i.enrichSession(ins), nil
}

func (i *ReleaseSessionServiceImpl) QueryReleaseSession(ctx context.Context, in *releasesession.QueryReleaseSessionRequest) (*types.Set[*releasesession.ReleaseSession], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	set := types.New[*releasesession.ReleaseSession]()
	query := datasource.DBFromCtx(ctx).Model(&releasesession.ReleaseSession{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.ServiceId); v != "" {
		query = query.Where("service_id = ?", v)
	}
	if v := strings.TrimSpace(in.EnvironmentId); v != "" {
		query = query.Where("environment_id = ?", v)
	}
	if v := strings.TrimSpace(in.LaneId); v != "" {
		query = query.Where("lane_id = ?", v)
	}
	if v := strings.TrimSpace(in.DeployUnitId); v != "" {
		query = query.Where("deploy_unit_id = ?", v)
	}
	if v := strings.TrimSpace(in.PipelineTaskId); v != "" {
		query = query.Where("pipeline_task_id = ?", v)
	}
	if v := strings.TrimSpace(string(in.SessionType)); v != "" {
		query = query.Where("session_type = ?", v)
	}
	if in.ActiveOnly {
		query = query.Where("status IN ?", releasesession.ActiveStatusStrings())
	} else if v := strings.TrimSpace(string(in.Status)); v != "" {
		query = query.Where("status = ?", v)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("lane_id LIKE ? OR remark LIKE ? OR id LIKE ?", like, like, like)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		i.enrichSession(item)
	}
	return set, nil
}

func (i *ReleaseSessionServiceImpl) DescribeReleaseSession(ctx context.Context, in *releasesession.DescribeReleaseSessionRequest) (*releasesession.ReleaseSession, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ins, err := i.getByID(ctx, in.ReleaseSessionId, in.Namespace)
	if err != nil {
		return nil, err
	}
	ins = apprelease.RefreshPreSessionReleaseTag(ctx, ins)
	return i.enrichSessionDetail(ctx, ins), nil
}

func (i *ReleaseSessionServiceImpl) ExecuteSessionAction(ctx context.Context, in *releasesession.ExecuteSessionActionRequest) (*releasesession.SessionActionResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	sess, err := i.getByID(ctx, in.ReleaseSessionId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if !sess.Status.IsActive() {
		return nil, exception.NewBadRequest("release session %s is not active", sess.Id)
	}

	out := &releasesession.SessionActionResult{Session: sess}
	switch in.Action {
	case releasesession.ACTION_COMPLETE:
		completed, err := i.CompleteReleaseSession(ctx, &releasesession.CompleteReleaseSessionRequest{
			ReleaseSessionId: sess.Id,
			Namespace:        sess.Namespace,
			Operator:         in.Operator,
			Remark:           in.Remark,
		})
		if err != nil {
			return nil, err
		}
		out.Session = completed
		return out, nil

	case releasesession.ACTION_DEPLOY_ROLL, releasesession.ACTION_DEPLOY_CONFIG_ONLY, releasesession.ACTION_DEPLOY_SCALE:
		deploy, err := i.actionDeployRoll(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.ServiceDeploy = deploy
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_DEPLOY_CONTINUE_BATCH:
		deploy, err := i.actionContinueBatch(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.ServiceDeploy = deploy
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_SWITCH_TRAFFIC:
		top, err := i.actionSwitchTraffic(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.TrafficOp = top
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_PROMOTE_WEIGHT:
		top, err := i.actionPromoteWeight(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.TrafficOp = top
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_APPLY_WHITELIST:
		top, err := i.actionApplyWhitelist(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.TrafficOp = top
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_SYNC_GATEWAY_TAG:
		top, err := i.actionSyncGatewayTag(ctx, sess, in)
		if err != nil {
			return nil, err
		}
		out.TrafficOp = top
		out.Session = i.enrichSessionDetail(ctx, sess)

	case releasesession.ACTION_SYNC_CAPACITY_WEIGHTS:
		if err := i.syncBlueGreenWeights(ctx, sess.Namespace, sess.Id, in.Operator, true); err != nil {
			return nil, err
		}
		refreshed, err := i.getByID(ctx, sess.Id, sess.Namespace)
		if err != nil {
			return nil, err
		}
		out.Session = i.enrichSessionDetail(ctx, refreshed)

	case releasesession.ACTION_SYNC_UNIT_RUNTIME:
		if err := i.actionSyncUnitRuntime(ctx, sess, in.Operator); err != nil {
			return nil, err
		}
		refreshed, err := i.getByID(ctx, sess.Id, sess.Namespace)
		if err != nil {
			return nil, err
		}
		out.Session = i.enrichSessionDetail(ctx, refreshed)

	case releasesession.ACTION_SYNC_LIVE:
		if err := i.actionSyncLive(ctx, sess, in.Operator); err != nil {
			return nil, err
		}
		refreshed, err := i.getByID(ctx, sess.Id, sess.Namespace)
		if err != nil {
			return nil, err
		}
		out.Session = i.enrichSessionDetail(ctx, refreshed)

	case releasesession.ACTION_ACK_VERIFY:
		if strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
			ready := sess.Progress.WhitelistApplied || sess.Progress.AdmitStatus == gateway.AdmitStatusEffective
			if !ready {
				return nil, exception.NewBadRequest("白名单还没生效。先保存规则，等状态变成已生效，并在临时槽测通网关入口，再确认验证")
			}
			sess.Progress.GrayVerified = true
		}
		sess.Progress.Verified = true
		sess.Progress.PhaseHint = "验证已通过"
		sess.Progress.LastAction = string(in.Action)
		sess.Message = "验证已确认"
		ackTitle := "确认验证"
		ackDetail := "验证已通过"
		ackKey := "ack_verify"
		if strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
			ackTitle = "确认验证 · 灰度"
			ackDetail = "灰度验证已通过"
			ackKey = "ack_verify:gray"
		}
		sess.Progress.AddProcessEvent(ackKey, ackTitle, ackDetail, time.Now())
		if err := i.saveSession(ctx, sess); err != nil {
			return nil, err
		}
		out.Session = i.enrichSessionDetail(ctx, sess)

	default:
		return nil, exception.NewBadRequest("unsupported session action: %s", in.Action)
	}
	return out, nil
}

func (i *ReleaseSessionServiceImpl) CompleteReleaseSession(ctx context.Context, in *releasesession.CompleteReleaseSessionRequest) (*releasesession.ReleaseSession, error) {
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
	if !sess.Status.IsActive() {
		return nil, exception.NewBadRequest("release session %s is not active", sess.Id)
	}
	if err := i.assertCanCompleteSession(ctx, sess); err != nil {
		return nil, err
	}
	phaseName := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	if phaseName == string(apprelease.RELEASE_PHASE_PRE) {
		if err := i.assertPrePhaseReady(ctx, sess); err != nil {
			return nil, err
		}
	}
	if phaseName == string(apprelease.RELEASE_PHASE_GRAY) {
		hold, err := i.holdGrayUntilRuleDeleted(ctx, sess)
		if err != nil {
			return nil, err
		}
		if hold {
			return i.enrichSessionDetail(ctx, sess), nil
		}
	}
	closeDespitePhase := false
	if phaseName == string(apprelease.RELEASE_PHASE_GRAY) && sess.Progress.GrayVerified {
		ready, hasPair, reason, err := i.mainCutoverReady(ctx, sess)
		if err != nil {
			return nil, err
		}
		if hasPair && !ready {
			return nil, exception.NewBadRequest("%s", reason)
		}
		closeDespitePhase = hasPair && ready
	}
	if phaseName == string(apprelease.RELEASE_PHASE_FORMAL) {
		if strings.TrimSpace(string(sess.SessionType)) == "" {
			return nil, exception.NewBadRequest("正式方式还没选。请在发版单上点「选择正式方式」，或走全链路")
		}
		if sess.SessionType == releasesession.SESSION_CANARY && !sess.Progress.Verified {
			return nil, exception.NewBadRequest("请先确认验证（金丝雀小流量抽检通过后），再发布成功")
		}
		if err := apprelease.FormalPublishReady(string(sess.SessionType), sess.Progress.CanaryWeight, sess.Progress.ActiveSlotRole); err != nil {
			return nil, err
		}
	}
	if !closeDespitePhase {
		if held, err := i.holdForNextPhase(ctx, sess, strings.TrimSpace(in.Operator)); err != nil {
			return nil, err
		} else if held {
			refreshed, err := i.getByID(ctx, sess.Id, sess.Namespace)
			if err != nil {
				return nil, err
			}
			return i.enrichSessionDetail(ctx, refreshed), nil
		}
	}
	now := time.Now()
	sess.Status = releasesession.SESSION_STATUS_COMPLETED
	sess.UpdateAt = &now
	if remark := strings.TrimSpace(in.Remark); remark != "" {
		sess.Message = remark
	} else {
		sess.Message = "已办结"
	}
	sess.Progress.LastAction = string(releasesession.ACTION_COMPLETE)
	i.refreshUnitSnapshots(ctx, sess)
	i.clearGatewayReleaseTag(ctx, sess, in.Operator)
	if phaseName != string(apprelease.RELEASE_PHASE_GRAY) || closeDespitePhase {
		if err := i.releaseEphemeralGrayUnit(ctx, sess, in.Operator); err != nil {
			return nil, err
		}
	}
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	i.resumePipelineWait(ctx, sess, true)
	i.notifyReleaseProgramIfNeeded(ctx, sess)
	i.notifyApplicationReleaseIfNeeded(ctx, sess, true, in.Operator)
	return i.enrichSessionDetail(ctx, sess), nil
}

func (i *ReleaseSessionServiceImpl) CancelReleaseSession(ctx context.Context, in *releasesession.CancelReleaseSessionRequest) (*releasesession.ReleaseSession, error) {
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
	if !sess.Status.IsActive() {
		return nil, exception.NewBadRequest("release session %s is not active", sess.Id)
	}
	if err := i.restoreServingOnAbort(ctx, sess, in.Operator, "cancel"); err != nil {
		return nil, err
	}
	if _, err := i.markDeleteGrayAdmit(ctx, sess); err != nil {
		return nil, err
	}
	if err := i.clearGrayTagSlot(ctx, sess); err != nil {
		i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("clear gray tag slot failed")
	}
	now := time.Now()
	sess.Status = releasesession.SESSION_STATUS_CANCELLED
	sess.UpdateAt = &now
	if remark := strings.TrimSpace(in.Remark); remark != "" {
		sess.Message = remark
	} else {
		sess.Message = "已取消"
	}
	i.refreshUnitSnapshots(ctx, sess)
	i.clearGatewayReleaseTag(ctx, sess, in.Operator)
	if err := i.releaseEphemeralGrayUnit(ctx, sess, in.Operator); err != nil {
		return nil, err
	}
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	i.resumePipelineWait(ctx, sess, false)
	i.notifyReleaseProgramIfNeeded(ctx, sess)
	i.notifyApplicationReleaseIfNeeded(ctx, sess, false, in.Operator)
	return i.enrichSessionDetail(ctx, sess), nil
}

func (i *ReleaseSessionServiceImpl) FailReleaseSession(ctx context.Context, in *releasesession.FailReleaseSessionRequest) (*releasesession.ReleaseSession, error) {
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
	if !sess.Status.IsActive() {
		return nil, exception.NewBadRequest("release session %s is not active", sess.Id)
	}
	if err := i.restoreServingOnAbort(ctx, sess, in.Operator, "fail"); err != nil {
		return nil, err
	}
	if _, err := i.markDeleteGrayAdmit(ctx, sess); err != nil {
		return nil, err
	}
	if err := i.clearGrayTagSlot(ctx, sess); err != nil {
		i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("clear gray tag slot failed")
	}
	now := time.Now()
	sess.Status = releasesession.SESSION_STATUS_FAILED
	sess.UpdateAt = &now
	if remark := strings.TrimSpace(in.Remark); remark != "" {
		sess.Message = remark
	} else {
		sess.Message = "发布失败"
	}
	sess.Progress.PhaseHint = "发布失败"
	sess.Progress.LastAction = "fail"
	i.refreshUnitSnapshots(ctx, sess)
	i.clearGatewayReleaseTag(ctx, sess, in.Operator)
	if err := i.releaseEphemeralGrayUnit(ctx, sess, in.Operator); err != nil {
		return nil, err
	}
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	i.resumePipelineWait(ctx, sess, false)
	i.notifyReleaseProgramIfNeeded(ctx, sess)
	i.notifyApplicationReleaseIfNeeded(ctx, sess, false, in.Operator)
	return i.enrichSessionDetail(ctx, sess), nil
}

func (i *ReleaseSessionServiceImpl) actionDeployRoll(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*servicedeploy.ServiceDeploy, error) {
	unitID := strings.TrimSpace(in.DeployUnitId)
	if unitID == "" {
		unitID = strings.TrimSpace(sess.DeployUnitId)
	}
	actionName := string(in.Action)
	if actionName == "" {
		actionName = "deploy.roll"
	}
	if unitID == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required for %s", actionName)
	}
	if err := i.assertUnitInSession(ctx, sess, unitID); err != nil {
		return nil, err
	}

	forceScaleOnly := in.Action == releasesession.ACTION_DEPLOY_SCALE
	if forceScaleOnly {
		if sess.SessionType != releasesession.SESSION_BLUE_GREEN {
			return nil, exception.NewBadRequest("deploy.scale 仅用于蓝绿分批会话")
		}
		if in.TargetReplicas == nil {
			return nil, exception.NewBadRequest("target_replicas is required for deploy.scale")
		}
	}

	capacityOnly := false
	var capacityRemark string
	var prevDesired int
	var desiredChanged bool
	if sess.SessionType == releasesession.SESSION_BLUE_GREEN {
		units, err := i.listLaneUnits(ctx, sess)
		if err != nil {
			return nil, err
		}
		releasesession.EnsureBaselinePrimary(sess, units)
		primaryHint := releasesession.CapacityPrimaryHint(sess)
		if in.TargetReplicas != nil {
			if err := releasesession.ValidateBlueGreenCapacityChange(
				units, unitID, *in.TargetReplicas, primaryHint, sess.Progress.BaselinePrimaryReplicas,
			); err != nil {
				return nil, err
			}
			capacityRemark = releasesession.BlueGreenCapacityRemark(units, unitID, *in.TargetReplicas, primaryHint)
			// deploy.scale：永远只改副本。deploy.roll + target：对侧若尚未落地本场制品且正在扩容，才走带制品部署。
			capacityOnly = true
			if !forceScaleOnly && !releasesession.IsBlueGreenPrimaryUnit(units, unitID, primaryHint) {
				var curDesired int
				for _, u := range units {
					if u != nil && u.Id == unitID {
						curDesired = u.DesiredReplicas
						break
					}
				}
				if *in.TargetReplicas > curDesired {
					liveID, _, _, err := i.resolveUnitLiveArtifact(ctx, unitID, sess.Namespace)
					if err != nil {
						return nil, err
					}
					pinned := strings.TrimSpace(sess.ArtifactId)
					if pinned != "" && liveID != pinned {
						capacityOnly = false // 对侧首次升本场版本：部署 + 扩容
					}
				}
			}
		} else if in.Action == releasesession.ACTION_DEPLOY_ROLL &&
			releasesession.IsBlueGreenPrimaryUnit(units, unitID, primaryHint) {
			return nil, exception.NewBadRequest("蓝绿分批：主版本侧只能 -N（须带 target_replicas），不能直接滚动升级本场制品")
		}
		if forceScaleOnly {
			capacityOnly = true
		}
	}

	spec := servicedeploy.CreateServiceDeploySpec{
		Namespace:        sess.Namespace,
		DeployUnitId:     unitID,
		CreateBy:         in.Operator,
		ArtifactId:       firstNonEmpty(in.ArtifactId, sess.ArtifactId),
		ArtifactRef:      firstNonEmpty(in.ArtifactRef, sess.ArtifactRef),
		ArtifactTag:      firstNonEmpty(in.ArtifactTag, sess.ArtifactTag),
		ConfigReleaseNo:  firstConfigReleaseNo(in.ConfigReleaseNo, sess.ConfigReleaseNo),
		Strategy:         in.Strategy,
		StrategySpec:     in.StrategySpec,
		Remark:           firstNonEmpty(in.Remark, capacityRemark),
		BlueprintRunId:   sess.BlueprintRunId,
		ReleaseSessionId: sess.Id,
		ScaleOnly:        capacityOnly,
	}
	if capacityOnly {
		// 纯扩缩：清空制品字段，避免误换镜像 / 误触质量门禁
		spec.ArtifactId = ""
		spec.ArtifactRef = ""
		spec.ArtifactTag = ""
		if strings.TrimSpace(spec.Remark) == "" {
			spec.Remark = capacityRemark
		}
	} else if pinned := strings.TrimSpace(sess.ArtifactId); pinned != "" {
		if got := strings.TrimSpace(in.ArtifactId); got != "" && got != pinned {
			return nil, exception.NewBadRequest("本场制品已由发布会话固定，不能更换")
		}
		spec.ArtifactId = pinned
		if tag := strings.TrimSpace(sess.ArtifactTag); tag != "" {
			spec.ArtifactTag = tag
		}
		if ref := strings.TrimSpace(sess.ArtifactRef); ref != "" {
			spec.ArtifactRef = ref
		}
	}
	if src := strings.TrimSpace(in.DeploySource); src != "" {
		spec.DeploySource = src
	} else if sess.ApplicationReleaseId != "" {
		spec.DeploySource = "application_release"
	} else if sess.BlueprintRunId != "" {
		spec.DeploySource = "blueprint"
	} else {
		spec.DeploySource = "direct"
	}
	spec.BreakglassReason = in.BreakglassReason
	if in.Action == releasesession.ACTION_DEPLOY_CONFIG_ONLY {
		spec.ScaleOnly = false
		spec.ArtifactId = ""
		spec.ArtifactRef = ""
		spec.ArtifactTag = ""
		if spec.ConfigReleaseNo == nil {
			return nil, exception.NewBadRequest("config_release_no is required for deploy.config_only")
		}
	}
	if spec.Strategy == "" {
		if sess.SessionType == releasesession.SESSION_SEQUENTIAL {
			spec.Strategy = servicedeploy.STRATEGY_SEQUENTIAL
		} else {
			spec.Strategy = servicedeploy.STRATEGY_ROLLING
		}
	}

	// 蓝绿容量：先写期望副本，再创建部署；失败则回滚期望。
	if sess.SessionType == releasesession.SESSION_BLUE_GREEN && in.TargetReplicas != nil {
		desc := deployunit.NewDescribeDeployUnitRequest(unitID)
		desc.Namespace = sess.Namespace
		curUnit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
		if err != nil {
			return nil, err
		}
		if curUnit != nil {
			prevDesired = curUnit.DesiredReplicas
		}
		if _, err := deployunit.GetService().SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
			DeployUnitId: unitID,
			Namespace:    sess.Namespace,
			Replicas:     *in.TargetReplicas,
			UpdateBy:     in.Operator,
		}); err != nil {
			return nil, err
		}
		desiredChanged = true
	}

	req := &servicedeploy.CreateServiceDeployRequest{CreateServiceDeploySpec: spec}
	deploy, err := servicedeploy.GetService().CreateServiceDeploy(ctx, req)
	if err != nil {
		if desiredChanged {
			_, _ = deployunit.GetService().SetDesiredReplicas(ctx, &deployunit.SetDesiredReplicasRequest{
				DeployUnitId: unitID,
				Namespace:    sess.Namespace,
				Replicas:     prevDesired,
				UpdateBy:     in.Operator,
			})
		}
		return nil, err
	}

	sess.Progress.DeployIds = append(sess.Progress.DeployIds, deploy.Id)
	sess.Progress.LastAction = string(in.Action)
	if capacityRemark != "" {
		sess.Progress.PhaseHint = capacityRemark
		sess.Message = capacityRemark
	} else {
		sess.Progress.PhaseHint = "已创建部署记录"
		sess.Message = fmt.Sprintf("部署记录 %s 已创建", deploy.Id)
	}
	i.refreshUnitSnapshots(ctx, sess)
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	return deploy, nil
}

// resolveUnitLiveArtifact 缩主侧用：优先工作负载钉死的制品，否则取该单元最近一次成功部署。
func (i *ReleaseSessionServiceImpl) resolveUnitLiveArtifact(ctx context.Context, unitID, namespace string) (artifactID, artifactRef, artifactTag string, err error) {
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil {
		return "", "", "", err
	}
	if unit != nil {
		artifactID = strings.TrimSpace(unit.WorkloadSpec.ArtifactId)
		artifactRef = strings.TrimSpace(unit.WorkloadSpec.ArtifactRef)
		artifactTag = strings.TrimSpace(unit.WorkloadSpec.ArtifactTag)
		if artifactID != "" || artifactTag != "" {
			return artifactID, artifactRef, artifactTag, nil
		}
	}
	q := servicedeploy.NewQueryServiceDeployRequest()
	q.Namespace = namespace
	q.DeployUnitId = unitID
	q.Status = servicedeploy.DEPLOY_STATUS_SUCCESS
	q.PageSize = 5
	set, err := servicedeploy.GetService().QueryServiceDeploy(ctx, q)
	if err != nil {
		return "", "", "", err
	}
	if set != nil {
		for _, d := range set.Items {
			if d == nil {
				continue
			}
			id := strings.TrimSpace(d.ArtifactId)
			tag := strings.TrimSpace(d.ArtifactTag)
			ref := strings.TrimSpace(d.ArtifactRef)
			if id == "" && tag == "" {
				continue
			}
			return id, ref, tag, nil
		}
	}
	return "", "", "", nil
}

func (i *ReleaseSessionServiceImpl) actionContinueBatch(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*servicedeploy.ServiceDeploy, error) {
	deployID := strings.TrimSpace(in.ServiceDeployId)
	if deployID == "" && len(sess.Progress.DeployIds) > 0 {
		deployID = sess.Progress.DeployIds[len(sess.Progress.DeployIds)-1]
	}
	if deployID == "" {
		return nil, exception.NewBadRequest("service_deploy_id is required for deploy.continue_batch")
	}

	deploy, err := servicedeploy.GetService().AdvanceServiceDeploy(ctx, &servicedeploy.AdvanceServiceDeployRequest{
		ServiceDeployId: deployID,
		Namespace:       sess.Namespace,
		Operator:        in.Operator,
		Action:          servicedeploy.ADVANCE_CONTINUE_BATCH,
		Remark:          in.Remark,
	})
	if err != nil {
		return nil, err
	}
	if deploy.ReleaseSessionId != "" && deploy.ReleaseSessionId != sess.Id {
		return nil, exception.NewBadRequest("service_deploy %s does not belong to session %s", deployID, sess.Id)
	}

	sess.Progress.LastAction = string(in.Action)
	sess.Progress.PhaseHint = fmt.Sprintf("批次已推进（%s）", deployID)
	sess.Message = deploy.Message
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	return deploy, nil
}

func (i *ReleaseSessionServiceImpl) actionSwitchTraffic(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*mtraffic.TrafficOp, error) {
	if strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") {
		return nil, exception.NewBadRequest("灰度阶段不切主流量。主版本在正式阶段发，这一步不关闭会话")
	}
	if sess.SessionType != releasesession.SESSION_BLUE_GREEN && sess.SessionType != releasesession.SESSION_GRAY {
		return nil, exception.NewBadRequest("switch_traffic only for blue_green/gray session")
	}
	toRole := in.ToSlotRole
	if toRole == "" {
		return nil, exception.NewBadRequest("to_slot_role is required")
	}
	// 灰度临时槽走白名单旁路，不能作为 serving switch 目标（否则会把主 Upstream 权重切成全 0）。
	if toRole == deployunit.SLOT_GRAY || toRole == deployunit.SLOT_PRE_RELEASE {
		return nil, exception.NewBadRequest("to_slot_role 不能是 gray/pre_release；灰度验证用 apply_whitelist，切流请选 slot_a/slot_b（或 blue/green）")
	}
	top, err := mtraffic.GetService().SwitchTraffic(ctx, &mtraffic.SwitchTrafficRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		ToSlotRole:       toRole,
		ReleaseSessionId: sess.Id,
		Operator:         in.Operator,
		Remark:           in.Remark,
	})
	if err != nil {
		return nil, err
	}
	sess.Progress.TrafficOpIds = append(sess.Progress.TrafficOpIds, top.Id)
	sess.Progress.ActiveSlotRole = string(toRole)
	sess.Progress.LastAction = string(in.Action)
	sess.Progress.PhaseHint = "流量已切至 " + string(toRole)
	sess.Message = top.Message
	i.refreshUnitSnapshots(ctx, sess)
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	return top, nil
}

func (i *ReleaseSessionServiceImpl) actionPromoteWeight(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*mtraffic.TrafficOp, error) {
	grayCutover := strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "gray") && sess.Progress.GrayVerified
	if sess.SessionType != releasesession.SESSION_CANARY && !grayCutover {
		return nil, exception.NewBadRequest("promote_weight only for canary session")
	}
	var weight int
	if in.WeightPercent != nil {
		weight = *in.WeightPercent
		if weight < 0 || weight > 100 {
			return nil, exception.NewBadRequest("weight_percent must be 0..100")
		}
	} else {
		// 未传 weight 时步进 +10%，便于会话连续放量
		weight = sess.Progress.CanaryWeight + 10
		if weight > 100 {
			weight = 100
		}
	}
	top, err := mtraffic.GetService().PromoteWeight(ctx, &mtraffic.PromoteWeightRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		WeightPercent:    weight,
		ReleaseSessionId: sess.Id,
		Operator:         in.Operator,
		Remark:           in.Remark,
	})
	if err != nil {
		return nil, err
	}
	sess.Progress.CanaryWeight = weight
	sess.Progress.TrafficOpIds = append(sess.Progress.TrafficOpIds, top.Id)
	sess.Progress.LastAction = string(in.Action)
	if grayCutover {
		sess.Progress.PhaseHint = fmt.Sprintf("主版本槽流量 %d%%", 100-weight)
	} else {
		sess.Progress.PhaseHint = fmt.Sprintf("金丝雀权重 %d%%", weight)
	}
	sess.Message = top.Message
	i.refreshUnitSnapshots(ctx, sess)
	if err := i.saveSession(ctx, sess); err != nil {
		return nil, err
	}
	return top, nil
}

func (i *ReleaseSessionServiceImpl) actionApplyWhitelist(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*mtraffic.TrafficOp, error) {
	return nil, exception.NewBadRequest("会话里的 UID 白名单已停用。请在灰度阶段把放行值写入网关规则")
}

func (i *ReleaseSessionServiceImpl) actionSyncGatewayTag(ctx context.Context, sess *releasesession.ReleaseSession, in *releasesession.ExecuteSessionActionRequest) (*mtraffic.TrafficOp, error) {
	return nil, exception.NewBadRequest("无条件盖标已停用。命中网关白名单规则后才会写 x-release-tag")
}

func (i *ReleaseSessionServiceImpl) clearGatewayReleaseTag(ctx context.Context, sess *releasesession.ReleaseSession, operator string) {
	if sess == nil || !sess.Progress.GatewayTagSynced || strings.TrimSpace(sess.LaneId) == "" {
		return
	}
	top, err := mtraffic.GetService().SyncGatewayReleaseTag(ctx, &mtraffic.SyncGatewayReleaseTagRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		Clear:            true,
		ReleaseSessionId: sess.Id,
		Operator:         operator,
	})
	if err != nil {
		i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("clear gateway release tag failed")
		return
	}
	if top != nil && top.Executed {
		sess.Progress.GatewayTagSynced = false
	} else if top != nil && !top.Executed {
		sess.Progress.GatewayTagSynced = false
	}
}

func (i *ReleaseSessionServiceImpl) listLaneUnits(ctx context.Context, sess *releasesession.ReleaseSession) ([]*deployunit.DeployUnit, error) {
	if sess == nil {
		return nil, nil
	}
	return i.queryLaneUnits(ctx, sess.Namespace, sess.ServiceId, sess.EnvironmentId, sess.LaneId)
}

func (i *ReleaseSessionServiceImpl) queryLaneUnits(ctx context.Context, namespace, serviceID, environmentID, laneID string) ([]*deployunit.DeployUnit, error) {
	if strings.TrimSpace(laneID) == "" {
		return nil, nil
	}
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = namespace
	req.ServiceId = serviceID
	req.EnvironmentId = environmentID
	req.LaneId = laneID
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	return set.Items, nil
}

func (i *ReleaseSessionServiceImpl) assertUnitInSession(ctx context.Context, sess *releasesession.ReleaseSession, unitID string) error {
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = sess.Namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil {
		return err
	}
	if unit.ServiceId != sess.ServiceId || unit.EnvironmentId != sess.EnvironmentId {
		return exception.NewBadRequest("deploy unit %s does not match session service/environment", unitID)
	}
	if bound := strings.TrimSpace(sess.DeployUnitId); bound != "" && unitID != bound {
		return exception.NewBadRequest("deploy unit %s is not bound to this session (expected %s)", unitID, bound)
	}
	if ephemeral := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId); unitID == ephemeral {
		return nil
	}
	if lane := strings.TrimSpace(sess.LaneId); lane != "" {
		persistent := releasesession.PersistentStandardLaneUnits([]*deployunit.DeployUnit{unit})
		if len(persistent) == 0 {
			// validation / ephemeral lane unit already handled above
			if unit.LaneId != lane && !strings.HasPrefix(unit.LaneId, lane+"-gray-") {
				return exception.NewBadRequest("deploy unit %s is not in session lane scope", unitID)
			}
			return nil
		}
		if unit.LaneId != lane {
			return exception.NewBadRequest("deploy unit %s is not in lane %s", unitID, lane)
		}
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) assertDeployUnitMatchesSession(ctx context.Context, namespace, serviceID, environmentID, unitID string) error {
	desc := deployunit.NewDescribeDeployUnitRequest(unitID)
	desc.Namespace = namespace
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, desc)
	if err != nil {
		return err
	}
	if unit.ServiceId != serviceID || unit.EnvironmentId != environmentID {
		return exception.NewBadRequest("deploy unit %s does not match service/environment", unitID)
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) assertNoActiveSessionOnUnit(ctx context.Context, namespace, unitID string) error {
	unitID = strings.TrimSpace(unitID)
	if unitID == "" {
		return nil
	}
	var count int64
	active := releasesession.ActiveStatusStrings()
	q := datasource.DBFromCtx(ctx).Model(&releasesession.ReleaseSession{}).
		Where("deploy_unit_id = ? AND status IN ?", unitID, active)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("deploy unit %s already has an active direct release session", unitID)
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) assertNoActiveSessionOnLane(ctx context.Context, namespace, serviceID, environmentID, laneID string, sessionType releasesession.SESSION_TYPE) error {
	laneID = strings.TrimSpace(laneID)
	if laneID == "" && sessionType == releasesession.SESSION_DIRECT {
		return nil
	}
	if laneID == "" {
		return nil
	}
	var count int64
	active := releasesession.ActiveStatusStrings()
	q := datasource.DBFromCtx(ctx).Model(&releasesession.ReleaseSession{}).
		Where("lane_id = ? AND status IN ?", laneID, active)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(serviceID); v != "" {
		q = q.Where("service_id = ?", v)
	}
	if v := strings.TrimSpace(environmentID); v != "" {
		q = q.Where("environment_id = ?", v)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("lane %s already has an active release session for this service and environment", laneID)
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) ValidateReleaseSessionComplete(ctx context.Context, in *releasesession.CompleteReleaseSessionRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return exception.NewBadRequest("参数校验错误: %s", err)
	}
	sess, err := i.getByID(ctx, in.ReleaseSessionId, in.Namespace)
	if err != nil {
		return err
	}
	if !sess.Status.IsActive() {
		return nil
	}
	return i.assertCanCompleteSession(ctx, sess)
}

func (i *ReleaseSessionServiceImpl) notifyReleaseProgramIfNeeded(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	programID := strings.TrimSpace(sess.Progress.ReleaseProgramId)
	if programID == "" {
		programID = strings.TrimSpace(sess.Progress.DyeGroupId)
	}
	if programID == "" {
		return
	}
	releaseprogramnotify.Reconcile(ctx, programID, sess.Namespace)
}

// notifyApplicationReleaseIfNeeded 仅独立 Session（非 Program 成员）回写发版单阶段（C4）
func (i *ReleaseSessionServiceImpl) notifyApplicationReleaseIfNeeded(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	success bool,
	operator string,
) {
	if sess == nil {
		return
	}
	rid := strings.TrimSpace(sess.ApplicationReleaseId)
	if rid == "" {
		return
	}
	if strings.TrimSpace(sess.Progress.ReleaseProgramId) != "" ||
		strings.TrimSpace(sess.Progress.DyeGroupId) != "" {
		// Program 办结时统一同步，避免成员 Session 提前把阶段标 verified
		return
	}
	outcome := apprelease.ExecutionTerminalFailed
	if success {
		outcome = apprelease.ExecutionTerminalVerified
	}
	apprelease.SyncExecutionTerminal(ctx, &apprelease.SyncExecutionTerminalRequest{
		ApplicationReleaseId: rid,
		Namespace:            sess.Namespace,
		ReleaseSessionId:     sess.Id,
		Outcome:              outcome,
		Operator:             operator,
	})
}

func (i *ReleaseSessionServiceImpl) getByID(ctx context.Context, id, namespace string) (*releasesession.ReleaseSession, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("release_session_id is required")
	}
	var ins releasesession.ReleaseSession
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(&ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("release session %s not found", id)
		}
		return nil, err
	}
	return &ins, nil
}

func (i *ReleaseSessionServiceImpl) saveSession(ctx context.Context, sess *releasesession.ReleaseSession) error {
	now := time.Now()
	sess.UpdateAt = &now
	return datasource.DBFromCtx(ctx).Where("id = ?", sess.Id).Save(sess).Error
}

func (i *ReleaseSessionServiceImpl) enrichSession(sess *releasesession.ReleaseSession) *releasesession.ReleaseSession {
	if sess == nil {
		return nil
	}
	normalizeSessionProgress(sess)
	sess.AvailableActions = releasesession.ComputeAvailableActions(sess)
	return sess
}

func (i *ReleaseSessionServiceImpl) enrichSessionDetail(ctx context.Context, sess *releasesession.ReleaseSession) *releasesession.ReleaseSession {
	out := i.enrichSession(sess)
	i.hydrateVisibility(ctx, out)
	i.maybeBackfillBlueGreenBaseline(ctx, out)
	i.attachGrayAdmit(ctx, out)
	i.ensureGrayProcessEvents(ctx, out)
	i.pinBaselineServiceDeploy(ctx, out)
	i.applyRollbackGate(ctx, out)
	return out
}

// ensureGrayProcessEvents 把已经发生、但过程里还没有的灰度步骤补上。确认验证早于过程账本时，用规则删除时间往前排。
func (i *ReleaseSessionServiceImpl) ensureGrayProcessEvents(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil || !sess.Progress.GrayVerified {
		return
	}
	rule, _ := i.sessionAdmitRule(ctx, sess)
	ackAt := time.Now()
	deletedAt := time.Time{}
	if rule != nil && rule.DeletedAt != nil && !rule.DeletedAt.IsZero() {
		deletedAt = *rule.DeletedAt
		ackAt = deletedAt.Add(-time.Minute)
	}
	changed := false
	if sess.Progress.AddProcessEvent("whitelist_effective", "白名单已生效", "命中后按标签进入临时槽", ackAt.Add(-time.Minute)) {
		changed = true
	}
	if sess.Progress.AddProcessEvent("ack_verify:gray", "确认验证 · 灰度", "灰度验证已通过", ackAt) {
		changed = true
	}
	if strings.EqualFold(sess.Progress.AdmitStatus, gateway.AdmitStatusDeleted) || (rule != nil && rule.Status == gateway.AdmitStatusDeleted) {
		at := deletedAt
		if at.IsZero() {
			at = time.Now()
		}
		if sess.Progress.AddProcessEvent("whitelist_deleted", "白名单已删除", "带标请求不再进入临时槽", at) {
			changed = true
		}
	}
	if changed {
		_ = i.saveSession(ctx, sess)
	}
}

func (i *ReleaseSessionServiceImpl) maybeBackfillBlueGreenBaseline(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil || sess.SessionType != releasesession.SESSION_BLUE_GREEN || !sess.Status.IsActive() {
		return
	}
	units, err := i.listLaneUnits(ctx, sess)
	if err != nil || len(units) == 0 {
		return
	}
	changed := false
	before := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole)
	if before == "" {
		releasesession.EnsureBaselinePrimary(sess, units)
		changed = strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole) != ""
	}
	if releasesession.ReconcileBaselinePrimary(sess, units) {
		changed = true
	}
	if !changed {
		return
	}
	_ = i.saveSession(ctx, sess)
}

func normalizeSessionProgress(sess *releasesession.ReleaseSession) {
	if sess == nil {
		return
	}
	p := &sess.Progress
	if strings.TrimSpace(p.ReleaseProgramId) == "" {
		p.ReleaseProgramId = strings.TrimSpace(p.DyeGroupId)
	}
	p.DyeGroupId = ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func firstConfigReleaseNo(vals ...*uint64) *uint64 {
	for _, v := range vals {
		if v != nil && *v > 0 {
			return v
		}
	}
	return nil
}
