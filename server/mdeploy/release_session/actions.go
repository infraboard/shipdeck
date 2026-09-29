package releasesession

import "strings"

// ComputeAvailableActions 根据会话类型与进度计算当前可执行动作（非强制顺序，UI 指引）
func ComputeAvailableActions(sess *ReleaseSession) []SESSION_ACTION {
	if sess == nil || !sess.Status.IsActive() {
		return nil
	}
	out := []SESSION_ACTION{
		ACTION_DEPLOY_ROLL,
		ACTION_DEPLOY_CONFIG_ONLY,
		ACTION_ACK_VERIFY,
		ACTION_COMPLETE,
	}
	switch sess.SessionType {
	case SESSION_BLUE_GREEN:
		out = append(out, ACTION_SWITCH_TRAFFIC)
	case SESSION_GRAY:
		out = append(out, ACTION_SWITCH_TRAFFIC, ACTION_APPLY_WHITELIST)
	case SESSION_CANARY:
		out = append(out, ACTION_PROMOTE_WEIGHT)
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

func shouldOfferSyncGatewayTag(sess *ReleaseSession) bool {
	if sess == nil || !sess.Status.IsActive() {
		return false
	}
	if !sessionTypesWithReleaseTag(sess.SessionType) {
		return false
	}
	if sess.ProgramID() != "" {
		return false
	}
	return strings.TrimSpace(sess.Progress.ReleaseTag) != "" && strings.TrimSpace(sess.LaneId) != ""
}

func sessionTypesWithReleaseTag(t SESSION_TYPE) bool {
	switch t {
	case SESSION_CANARY, SESSION_GRAY, SESSION_BLUE_GREEN:
		return true
	default:
		return false
	}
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
