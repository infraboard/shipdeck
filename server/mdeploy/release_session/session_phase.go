package releasesession

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// NextRequiredPhase 抄下的阶段列表里，当前阶段的下一步。列表里没有下一步时返回空。
func NextRequiredPhase(phases []string, current string) string {
	cur := strings.ToLower(strings.TrimSpace(current))
	for i, phase := range phases {
		if strings.EqualFold(strings.TrimSpace(phase), cur) && i+1 < len(phases) {
			return strings.ToLower(strings.TrimSpace(phases[i+1]))
		}
	}
	return ""
}

// ContinueAfterPhase 这一阶段做完之后会话去哪。
// 列表里有下一步就用下一步。预发和灰度不是会话的结束：列表没写出下一步时仍进入正式，主版本在正式阶段发。
// 只有正式没有下一步，这时才可以关闭会话。
func ContinueAfterPhase(phases []string, current string) string {
	cur := strings.ToLower(strings.TrimSpace(current))
	if next := NextRequiredPhase(phases, cur); next != "" {
		return next
	}
	switch cur {
	case "pre", "gray":
		return "formal"
	default:
		return ""
	}
}

// RejectStandaloneGray 灰度只作为会话阶段出现，不能当成一种发布方式单独新建。
func RejectStandaloneGray(sessionType SESSION_TYPE, releasePhase string) error {
	if sessionType != SESSION_GRAY {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(releasePhase), "gray") {
		return nil
	}
	return exception.NewBadRequest("灰度是会话阶段，不能单独新建。请在发版单里按策略走灰度阶段")
}

// PreSlotReady 预发结束线：本场已有成功部署，或预发槽上已经是本场制品。
func PreSlotReady(sawSessionSuccess bool, unitArtifactID, wantArtifactID string) bool {
	if sawSessionSuccess {
		return true
	}
	want := strings.TrimSpace(wantArtifactID)
	return want != "" && want == strings.TrimSpace(unitArtifactID)
}

// SessionScopeIDs 创建会话时的范围：直发/逐台钉部署单元、不带泳道；金丝雀/蓝绿/灰度钉泳道、不带单元。
// 预发阶段 SessionType=direct，但正式槽可能是 A/B（有 serving lane_id）。两者同时写入会被校验拒绝。
func SessionScopeIDs(sessionType SESSION_TYPE, deployUnitID, laneID string) (unitID, outLane string) {
	unitID = strings.TrimSpace(deployUnitID)
	outLane = strings.TrimSpace(laneID)
	switch sessionType {
	case SESSION_DIRECT, SESSION_SEQUENTIAL:
		return unitID, ""
	default:
		return "", outLane
	}
}

// FormalModeChosen 正式方式是否已经选定。空和灰度都不算正式方式。
func FormalModeChosen(formalType string) bool {
	switch SESSION_TYPE(strings.TrimSpace(formalType)) {
	case "", SESSION_GRAY:
		return false
	default:
		return true
	}
}

// PhaseSessionType 阶段对应的执行类型。正式阶段用开执行时记下的正式方式。
func PhaseSessionType(phase, formalType string) SESSION_TYPE {
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "pre":
		return SESSION_DIRECT
	case "gray":
		return SESSION_GRAY
	default:
		formal := SESSION_TYPE(strings.TrimSpace(formalType))
		if formal == "" || formal == SESSION_GRAY {
			return SESSION_DIRECT
		}
		return formal
	}
}

// HasFinishedPhase 当前阶段结束线是否已经记下。
func HasFinishedPhase(finished []string, phase string) bool {
	phase = strings.ToLower(strings.TrimSpace(phase))
	for _, item := range finished {
		if strings.EqualFold(strings.TrimSpace(item), phase) {
			return true
		}
	}
	return false
}
