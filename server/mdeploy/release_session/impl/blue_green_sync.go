package impl

import (
	"context"
	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

func (i *ReleaseSessionServiceImpl) SyncBlueGreenWeightsAfterDeploy(ctx context.Context, namespace, releaseSessionID, operator string) error {
	return i.syncBlueGreenWeights(ctx, namespace, releaseSessionID, operator, false)
}

// syncBlueGreenRuntimeOnce 同步两侧实例 Ready/Desired 与权重，返回部分失败明细（不写会话）。
func (i *ReleaseSessionServiceImpl) syncBlueGreenRuntimeOnce(ctx context.Context, sess *releasesession.ReleaseSession, operator string) []string {
	if sess == nil {
		return nil
	}
	units, err := i.listLaneUnits(ctx, sess)
	if err != nil {
		return []string{err.Error()}
	}
	var syncErrs []string
	for _, u := range units {
		if u == nil || strings.TrimSpace(u.Id) == "" {
			continue
		}
		_, err := serviceinstance.GetService().SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: u.Id,
			Namespace:    sess.Namespace,
			Operator:     operator,
		})
		if err != nil {
			syncErrs = append(syncErrs, u.Name+": "+err.Error())
			i.log.Warn().Err(err).Str("unit_id", u.Id).Msg("sync unit runtime failed")
		}
	}
	if err := i.syncBlueGreenWeights(ctx, sess.Namespace, sess.Id, operator, true); err != nil {
		syncErrs = append(syncErrs, "权重: "+err.Error())
	}
	return syncErrs
}

// syncLaneUnitInstances 同步泳道内各单元的运行态实例，返回部分失败明细（不写会话）。
// 与蓝绿的 syncBlueGreenRuntimeOnce 区别：这里不按 Ready 纠偏网关权重（放量由用户动作驱动）。
func (i *ReleaseSessionServiceImpl) syncLaneUnitInstances(ctx context.Context, sess *releasesession.ReleaseSession, operator string) []string {
	if sess == nil {
		return nil
	}
	units, err := i.listLaneUnits(ctx, sess)
	if err != nil {
		return []string{err.Error()}
	}
	var syncErrs []string
	for _, u := range units {
		if u == nil || strings.TrimSpace(u.Id) == "" {
			continue
		}
		if _, err := serviceinstance.GetService().SyncServiceInstances(ctx, &serviceinstance.SyncServiceInstancesRequest{
			DeployUnitId: u.Id,
			Namespace:    sess.Namespace,
			Operator:     operator,
		}); err != nil {
			syncErrs = append(syncErrs, u.Name+": "+err.Error())
			i.log.Warn().Err(err).Str("unit_id", u.Id).Msg("sync unit runtime failed")
		}
	}
	return syncErrs
}

// actionSyncUnitRuntime 从集群拉取两侧实例 Ready，回写单元副本摘要，再按 Ready 同步网关权重。
// 手动兜底入口：部分失败时返回 BadRequest。自动轮询走 sync_live（soft-fail）。
func (i *ReleaseSessionServiceImpl) actionSyncUnitRuntime(ctx context.Context, sess *releasesession.ReleaseSession, operator string) error {
	if sess == nil {
		return exception.NewBadRequest("session is required")
	}
	if sess.SessionType != releasesession.SESSION_BLUE_GREEN {
		return exception.NewBadRequest("sync_unit_runtime 仅用于蓝绿分批会话")
	}
	syncErrs := i.syncBlueGreenRuntimeOnce(ctx, sess, operator)
	refreshed, _ := i.getByID(ctx, sess.Id, sess.Namespace)
	if refreshed != nil {
		refreshed.Progress.LastAction = string(releasesession.ACTION_SYNC_UNIT_RUNTIME)
		if len(syncErrs) > 0 {
			refreshed.Message = "同步运行态部分失败：" + strings.Join(syncErrs, "; ")
		} else {
			refreshed.Message = "已同步泳道单元运行态：按期望纠偏集群副本，回写 Ready/Desired，并按 Ready 更新网关权重"
		}
		_ = i.saveSession(ctx, refreshed)
	}
	if len(syncErrs) > 0 {
		return exception.NewBadRequest("同步运行态未完全成功：%s", strings.Join(syncErrs, "; "))
	}
	return nil
}

func (i *ReleaseSessionServiceImpl) syncBlueGreenWeights(ctx context.Context, namespace, releaseSessionID, operator string, force bool) error {
	sid := strings.TrimSpace(releaseSessionID)
	if sid == "" {
		return nil
	}
	sess, err := i.getByID(ctx, sid, namespace)
	if err != nil || sess == nil {
		return nil
	}
	if !sess.Status.IsActive() || sess.SessionType != releasesession.SESSION_BLUE_GREEN {
		return nil
	}
	// 会话可能建在预发阶段（direct，不带泳道）后才推进到蓝绿：先按正式槽补齐泳道。
	lane, err := i.sessionServingLane(ctx, sess)
	if err != nil {
		i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("解析会话泳道失败，跳过蓝绿权重同步")
		return nil
	}
	if lane == "" {
		return nil
	}
	units, _ := i.listLaneUnits(ctx, sess)
	releasesession.EnsureBaselinePrimary(sess, units)
	primaryHint := releasesession.CapacityPrimaryHint(sess)
	primary, opposite := mtraffic.PickBlueGreenSides(units, primaryHint, "")
	if primary == nil || opposite == nil {
		return nil
	}
	wOpp, wPri := mtraffic.BlueGreenWeightsFromReady(opposite.ReadyReplicas, primary.ReadyReplicas)
	hint := releasesession.BlueGreenCapacityHint(opposite.ReadyReplicas, primary.ReadyReplicas, wOpp, wPri)
	if !force && sess.Progress.PhaseHint == hint && sess.Progress.LastAction == "sync_capacity_weights" {
		_ = i.saveSession(ctx, sess)
		return nil
	}

	top, err := mtraffic.GetService().SyncBlueGreenFromReady(ctx, &mtraffic.SyncBlueGreenFromReadyRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           lane,
		PrimarySlotRole:  primaryHint,
		ReleaseSessionId: sess.Id,
		Operator:         operator,
		Remark:           "sync capacity weights from ready",
	})
	if err != nil {
		i.log.Warn().Err(err).Str("session_id", sess.Id).Msg("blue_green auto weight sync failed")
		sess.Message = "按副本同步网关权重失败：" + err.Error()
		_ = i.saveSession(ctx, sess)
		return err
	}
	if top == nil {
		return nil
	}
	sess.Progress.TrafficOpIds = append(sess.Progress.TrafficOpIds, top.Id)
	sess.Progress.LastAction = "sync_capacity_weights"
	fresh, _ := i.listLaneUnits(ctx, sess)
	if len(fresh) > 0 {
		units = fresh
		primary, opposite = mtraffic.PickBlueGreenSides(units, primaryHint, "")
	}
	if opposite != nil && primary != nil {
		wOpp, wPri = mtraffic.BlueGreenWeightsFromReady(opposite.ReadyReplicas, primary.ReadyReplicas)
		sess.Progress.PhaseHint = releasesession.BlueGreenCapacityHint(opposite.ReadyReplicas, primary.ReadyReplicas, wOpp, wPri)
		prevActive := strings.TrimSpace(sess.Progress.ActiveSlotRole)
		switch {
		case wOpp > wPri:
			sess.Progress.ActiveSlotRole = string(opposite.SlotRole)
		case wOpp < wPri:
			sess.Progress.ActiveSlotRole = string(primary.SlotRole)
		default:
			if prevActive == "" {
				sess.Progress.ActiveSlotRole = string(primary.SlotRole)
			}
		}
	} else {
		sess.Progress.PhaseHint = top.Message
	}
	sess.Message = sess.Progress.PhaseHint
	_ = i.saveSession(ctx, sess)
	return nil
}
