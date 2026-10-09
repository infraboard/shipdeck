package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	mtraffic "github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

// restoreServingOnAbort 取消/失败关会话前，先把入口收回基线接流。
// 禁止「会话已关、流量仍停在中间态」（如金丝雀/灰度切主 50%）。
// 收回失败则整笔 abort 失败，会话保持活跃以便重试。
func (i *ReleaseSessionServiceImpl) restoreServingOnAbort(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
	operator, reason string,
) error {
	if sess == nil {
		return nil
	}
	// 办结后回滚一律收口；cancel/fail 仍按 needsAbortTrafficRestore 判断，避免纯白名单灰度无谓打网关。
	if strings.TrimSpace(reason) != "rollback" && !needsAbortTrafficRestore(sess) {
		return nil
	}
	baseline := deployunit.SLOT_ROLE(strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole))
	if strings.TrimSpace(string(baseline)) == "" {
		baseline = i.inferBaselineSlotRole(ctx, sess)
		if strings.TrimSpace(string(baseline)) != "" {
			sess.Progress.BaselinePrimarySlotRole = string(baseline)
		}
	}
	remark := fmt.Sprintf("release_session=%s %s restore_serving", sess.Id, strings.TrimSpace(reason))
	top, err := mtraffic.GetService().RestoreBaselineServing(ctx, &mtraffic.RestoreServingRequest{
		Namespace:        sess.Namespace,
		ServiceId:        sess.ServiceId,
		EnvironmentId:    sess.EnvironmentId,
		LaneId:           sess.LaneId,
		BaselineSlotRole: baseline,
		PreferSwitchToBaseline: sess.SessionType == releasesession.SESSION_GRAY ||
			sess.SessionType == releasesession.SESSION_BLUE_GREEN ||
			sess.SessionType == releasesession.SESSION_SLOT_ROLLOUT,
		ReleaseSessionId: sess.Id,
		Operator:         strings.TrimSpace(operator),
		Remark:           remark,
	})
	if err != nil {
		return exception.NewBadRequest("取消前收回基线接流失败：%s。请先调权到 0%% / 切回基线槽后再取消，或稍后重试", err.Error())
	}
	if top != nil && strings.TrimSpace(top.Id) != "" {
		sess.Progress.TrafficOpIds = append(sess.Progress.TrafficOpIds, top.Id)
	}
	sess.Progress.CanaryWeight = 0
	if b := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole); b != "" {
		sess.Progress.ActiveSlotRole = b
	}
	sess.Progress.PhaseHint = "已收回基线接流"
	return nil
}

// needsAbortTrafficRestore 是否可能改过主流量（金丝雀/蓝绿/灰度切主后）。
// 直发与未切主的纯灰度白名单阶段跳过，避免无谓打网关。
func needsAbortTrafficRestore(sess *releasesession.ReleaseSession) bool {
	if sess == nil {
		return false
	}
	if sess.Progress.CanaryWeight > 0 {
		return true
	}
	switch sess.SessionType {
	case releasesession.SESSION_CANARY, releasesession.SESSION_BLUE_GREEN:
		return true
	case releasesession.SESSION_SLOT_ROLLOUT:
		// 灰度（A/B 双槽）：放过量（promote_weight）就要收口；没放过量则无需打网关。
		return len(sess.Progress.TrafficOpIds) > 0
	case releasesession.SESSION_GRAY:
		// 灰度验证后允许 promote_weight 切主；有切流记录或权重偏离才收口
		return sess.Progress.GrayVerified && len(sess.Progress.TrafficOpIds) > 0
	}
	phase := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	if phase == "gray" && sess.Progress.GrayVerified && len(sess.Progress.TrafficOpIds) > 0 {
		return true
	}
	baseline := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole)
	active := strings.TrimSpace(sess.Progress.ActiveSlotRole)
	if baseline != "" && active != "" && baseline != active {
		return true
	}
	return false
}

// inferBaselineSlotRole 开场未钉主侧时，从开场基线部署所在单元槽位推断（灰度/蓝绿切流必需）。
func (i *ReleaseSessionServiceImpl) inferBaselineSlotRole(
	ctx context.Context,
	sess *releasesession.ReleaseSession,
) deployunit.SLOT_ROLE {
	if sess == nil {
		return ""
	}
	baselineID := strings.TrimSpace(sess.Progress.BaselineServiceDeployId)
	if baselineID == "" {
		baselineID = i.resolveBaselineServiceDeployID(ctx, sess)
	}
	if baselineID == "" {
		return ""
	}
	dep, err := servicedeploy.GetService().DescribeServiceDeploy(ctx, &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: baselineID,
		Namespace:       sess.Namespace,
	})
	if err != nil || dep == nil || strings.TrimSpace(dep.DeployUnitId) == "" {
		return ""
	}
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: dep.DeployUnitId,
		Namespace:    sess.Namespace,
	})
	if err != nil || unit == nil {
		return ""
	}
	return unit.SlotRole
}
