package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
)

// queryUnits 服务在环境里的部署单元，laneID 非空时只取该泳道（含灰度/预发槽）。
func (i *ReleaseSessionServiceImpl) queryUnits(ctx context.Context, namespace, serviceID, environmentID, laneID string) ([]*deployunit.DeployUnit, error) {
	req := deployunit.NewQueryDeployUnitRequest()
	req.Namespace = namespace
	req.ServiceId = serviceID
	req.EnvironmentId = environmentID
	req.LaneId = strings.TrimSpace(laneID)
	req.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	return set.Items, nil
}

// queryServiceUnits 服务在环境里的全部部署单元。
func (i *ReleaseSessionServiceImpl) queryServiceUnits(ctx context.Context, namespace, serviceID, environmentID string) ([]*deployunit.DeployUnit, error) {
	return i.queryUnits(ctx, namespace, serviceID, environmentID, "")
}

// sessionServingLane 会话按泳道执行流量动作时用的正式接流泳道（唯一解析入口）。
//
// 会话可以在预发阶段建单（direct：钉部署单元、不带泳道），推进到灰度/正式后才需要泳道；
// 这类会话（以及历史遗留会话）的 lane_id 为空，导致 promote_weight / switch_traffic / 回滚
// 一律报 "lane_id is required"。这里按正式槽补齐并**落库自愈一次**，之后都读会话上的 lane_id。
func (i *ReleaseSessionServiceImpl) sessionServingLane(ctx context.Context, sess *releasesession.ReleaseSession) (string, error) {
	if sess == nil {
		return "", exception.NewBadRequest("会话不存在")
	}
	if lane := strings.TrimSpace(sess.LaneId); lane != "" {
		return lane, nil
	}
	if !releasesession.RequiresSessionLane(sess.SessionType) {
		// 直发/逐台钉部署单元，本就不带泳道。
		return "", nil
	}
	units, err := i.queryServiceUnits(ctx, sess.Namespace, sess.ServiceId, sess.EnvironmentId)
	if err != nil {
		return "", err
	}
	lane := releasesession.SessionServingLane(sess.SessionType, sess.LaneId, units)
	if lane == "" {
		return "", exception.NewBadRequest("会话没有正式接流泳道：请先在发版单初始化发布槽，再执行按泳道的流量动作")
	}
	sess.LaneId = lane
	if err := i.saveSession(ctx, sess); err != nil {
		return "", err
	}
	i.log.Info().Str("session", sess.Id).Str("lane", lane).Msg("会话泳道缺失已按正式槽补齐")
	return lane, nil
}

// backfillSessionLane 补齐会话泳道（不阻断流程）：推进阶段时顺手把账本补正，取不到就留给动作时兜底报错。
func (i *ReleaseSessionServiceImpl) backfillSessionLane(ctx context.Context, sess *releasesession.ReleaseSession) {
	if sess == nil || strings.TrimSpace(sess.LaneId) != "" {
		return
	}
	if !releasesession.RequiresSessionLane(sess.SessionType) {
		return
	}
	units, err := i.queryServiceUnits(ctx, sess.Namespace, sess.ServiceId, sess.EnvironmentId)
	if err != nil {
		i.log.Warn().Err(err).Str("session", sess.Id).Msg("解析会话泳道失败，暂不补齐")
		return
	}
	lane := releasesession.SessionServingLane(sess.SessionType, sess.LaneId, units)
	if lane == "" {
		return
	}
	sess.LaneId = lane
}
