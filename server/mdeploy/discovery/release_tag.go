package discovery

import (
	"crypto/sha1"
	"encoding/hex"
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

// ReleaseTagScope 标记的**归属**：发版单优先。
//
// 全链路灰度的前提是"同一发版单内所有服务认同一个标记"；
// 归属取发版单（没有发版单的自由会话才退化为会话本身）——
// 这也让"同一发版单两次发布会话"天然共用标记。
func ReleaseTagScope(sessionId, releaseProgramId string) string {
	if v := strings.TrimSpace(releaseProgramId); v != "" {
		return v
	}
	return strings.TrimSpace(sessionId)
}

// GenerateReleaseTagForScope 按「归属 + 阶段」生成**确定性**标记。
//
// 为什么必须确定性（而不是像 GenerateReleaseTag 那样拼时间戳）：
//  1. 同一发版单内每个服务各生成一次，时间戳必然不同 ⇒ 标记分叉 ⇒
//     "一次 uid 打通全链路"根本不成立（真实现象：api 用 rs-5315652c…，
//     web 用 rs-e8c4a7a1…，两边 `-gray` 路由各认各的）；
//  2. 确定性可复算：排障/自检时按同一输入能算出同一个标记，便于比对。
//
// 为什么把「阶段」作为输入：预发车道与灰度车道**不能共用标记**（阶段推进要轮换）；
// 把阶段变成输入而不是"每次重新随机"，轮换才是**发版单级统一**的 ——
// 否则各会话在预发→灰度时各自轮换，标记照旧分叉。
func GenerateReleaseTagForScope(scope, phase string) string {
	scope = strings.TrimSpace(scope)
	phase = strings.ToLower(strings.TrimSpace(phase))
	if scope == "" {
		scope = "sess"
	}
	short := scope
	if len(short) > 8 {
		short = short[:8]
	}
	sum := sha1.Sum([]byte(scope + "|" + phase))
	return fmt.Sprintf("rs-%s-%s", short, hex.EncodeToString(sum[:])[:8])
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
		// 金丝雀验证槽（语义化角色）才带 release tag；主版本池 stable 不带。
		return unit.SlotRole == deployunit.SLOT_CANARY
	case releasesession.SESSION_GRAY:
		if uid := strings.TrimSpace(sess.Progress.EphemeralGrayUnitId); uid != "" && uid == unit.Id {
			return true
		}
		return unit.SlotRole == deployunit.SLOT_GRAY
	default:
		return false
	}
}
