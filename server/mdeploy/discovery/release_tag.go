package discovery

import (
	"fmt"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// SessionTypesWithReleaseTag 创建会话时自动生成 release_tag 的类型。
func SessionTypesWithReleaseTag(t releasesession.SESSION_TYPE) bool {
	switch t {
	case releasesession.SESSION_CANARY, releasesession.SESSION_GRAY, releasesession.SESSION_BLUE_GREEN:
		return true
	default:
		return false
	}
}

// GenerateReleaseTag 生成会话级染色主键。
func GenerateReleaseTag(sessionID string) string {
	id := strings.TrimSpace(sessionID)
	if len(id) > 8 {
		id = id[:8]
	}
	if id == "" {
		id = "sess"
	}
	return fmt.Sprintf("rs-%s-%d", id, time.Now().Unix())
}

// ResolveReleaseTagForUnit 决定某次部署应注入的 MDEPLOY_RELEASE_TAG。
func ResolveReleaseTagForUnit(sess *releasesession.ReleaseSession, unit *deployunit.DeployUnit) string {
	if unit == nil {
		return StableReleaseTag
	}
	if sess == nil || !sess.Status.IsActive() {
		return StableReleaseTag
	}
	tag := strings.TrimSpace(sess.Progress.ReleaseTag)
	if tag == "" {
		return StableReleaseTag
	}
	if shouldCarryReleaseTag(sess, unit) {
		return tag
	}
	return StableReleaseTag
}

func shouldCarryReleaseTag(sess *releasesession.ReleaseSession, unit *deployunit.DeployUnit) bool {
	if sess == nil || unit == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(sess.ReleasePhase), "pre") {
		return deployunit.IsPreReleaseUnit(unit)
	}
	switch sess.SessionType {
	case releasesession.SESSION_CANARY:
		return unit.SlotRole == deployunit.SLOT_B
	case releasesession.SESSION_GRAY:
		if uid := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId); uid != "" && uid == unit.Id {
			return true
		}
		return unit.SlotRole == deployunit.SLOT_GRAY
	default:
		return false
	}
}
