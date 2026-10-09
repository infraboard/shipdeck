package releasesession

import "strings"

// ComputeAvailableActions 根据会话类型与进度计算当前可执行动作（非强制顺序，UI 指引）
func ComputeAvailableActions(sess *ReleaseSession) []SESSION_ACTION {
	if sess == nil || !sess.Status.IsActive() {
		return nil
	}
	phase := strings.ToLower(strings.TrimSpace(sess.ReleasePhase))
	if phase == "formal" && !FormalModeChosen(string(sess.SessionType)) {
		return nil
	}
	out := []SESSION_ACTION{
		ACTION_DEPLOY_ROLL,
		ACTION_DEPLOY_CONFIG_ONLY,
		ACTION_ACK_VERIFY,
		ACTION_COMPLETE,
		ACTION_SYNC_LIVE, // 所有活跃会话：页面自动刷新 / 手动兜底统一入口
	}
	switch sess.SessionType {
	case SESSION_BLUE_GREEN:
		// deploy.scale：蓝绿容量 +N/-N（仅扩缩）；首次对侧落地仍用 deploy.roll
		out = append(out, ACTION_DEPLOY_SCALE, ACTION_SWITCH_TRAFFIC, ACTION_SYNC_CAPACITY_WEIGHTS, ACTION_SYNC_UNIT_RUNTIME)
	case SESSION_GRAY:
		if phase == "gray" {
			out = append(out, ACTION_APPLY_WHITELIST)
			if sess.Progress.GrayVerified {
				out = append(out, ACTION_PROMOTE_WEIGHT)
			}
		}
	case SESSION_CANARY:
		out = append(out, ACTION_PROMOTE_WEIGHT)
	case SESSION_SLOT_ROLLOUT:
		// 灰度（A/B 双槽交替）：放量到 100% + 收旧槽。
		out = append(out, ACTION_PROMOTE_WEIGHT, ACTION_DEPLOY_SCALE)
	case SESSION_SEQUENTIAL:
		out = append(out, ACTION_DEPLOY_CONTINUE_BATCH)
	default:
		// direct：可继续批次（若最近 deploy 为 sequential 且 paused）
		if len(sess.Progress.DeployIds) > 0 {
			out = append(out, ACTION_DEPLOY_CONTINUE_BATCH)
		}
	}
	if shouldOfferSyncGatewayTag(sess) {
		out = append(out, ACTION_SYNC_GATEWAY_TAG)
	}
	return dedupeActions(out)
}

// shouldOfferSyncGatewayTag 无条件盖标已停用。新会话不再提供这个动作。
func shouldOfferSyncGatewayTag(_ *ReleaseSession) bool {
	return false
}

func dedupeActions(in []SESSION_ACTION) []SESSION_ACTION {
	seen := map[SESSION_ACTION]bool{}
	out := make([]SESSION_ACTION, 0, len(in))
	for _, a := range in {
		if seen[a] {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	return out
}
