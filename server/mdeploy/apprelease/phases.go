package apprelease

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// PhasePlan 空间发版策略里，某环境类型开哪几步。正式由规范化补上。
type PhasePlan struct {
	EnvType string
	Phases  []string
}

// DefaultReleasePhases 没单独配时：生产是预发、灰度、正式，其余只有正式。
func DefaultReleasePhases(envType string) []string {
	if strings.EqualFold(strings.TrimSpace(envType), "prod") {
		return []string{string(RELEASE_PHASE_PRE), string(RELEASE_PHASE_GRAY), string(RELEASE_PHASE_FORMAL)}
	}
	return []string{string(RELEASE_PHASE_FORMAL)}
}

// NormalizeReleasePhases 只留预发、灰度、正式，正式一定在最后。热修不读策略，只有正式。
func NormalizeReleasePhases(raw []string, hotfix bool) ([]string, error) {
	if hotfix {
		return []string{string(RELEASE_PHASE_FORMAL)}, nil
	}
	seen := map[string]struct{}{}
	for _, item := range raw {
		key := strings.ToLower(strings.TrimSpace(item))
		if key == "" {
			continue
		}
		switch RELEASE_PHASE(key) {
		case RELEASE_PHASE_PRE, RELEASE_PHASE_GRAY, RELEASE_PHASE_FORMAL:
			seen[key] = struct{}{}
		default:
			return nil, exception.NewBadRequest("发布阶段只能是预发、灰度或正式")
		}
	}
	out := make([]string, 0, 3)
	for _, key := range []string{string(RELEASE_PHASE_PRE), string(RELEASE_PHASE_GRAY), string(RELEASE_PHASE_FORMAL)} {
		if _, ok := seen[key]; ok || key == string(RELEASE_PHASE_FORMAL) {
			out = append(out, key)
		}
	}
	return out, nil
}

// EffectiveReleasePhases 创建环境时抄下的列表。策略没写这种环境类型，用默认。
func EffectiveReleasePhases(profile PATH_PROFILE, envType string, plans []PhasePlan) ([]string, error) {
	if profile == PATH_PROFILE_HOTFIX {
		return NormalizeReleasePhases(nil, true)
	}
	envType = strings.ToLower(strings.TrimSpace(envType))
	for _, plan := range plans {
		if strings.EqualFold(strings.TrimSpace(plan.EnvType), envType) {
			return NormalizeReleasePhases(plan.Phases, false)
		}
	}
	return NormalizeReleasePhases(DefaultReleasePhases(envType), false)
}

// TracksForPhase 预发不预填。灰度固定一条端到端。正式在测试环境用 §4.6.3，其它环境不预填。
func TracksForPhase(profile PATH_PROFILE, envType, phase string, maxCriticality string, located map[string]bool) []ReleaseStageTrack {
	switch RELEASE_PHASE(strings.ToLower(strings.TrimSpace(phase))) {
	case RELEASE_PHASE_GRAY:
		return []ReleaseStageTrack{{
			TrackKey: string(TRACK_KEY_E2E),
			Step:     TRACK_STEP_GRAY,
			Required: trackLocated(located, TRACK_KEY_E2E),
			Status:   TRACK_STATUS_PENDING,
		}}
	case RELEASE_PHASE_FORMAL:
		tracks := DefaultTracksForEnv(profile, envType, maxCriticality, located)
		for i := range tracks {
			tracks[i].Step = TRACK_STEP_FORMAL
		}
		return tracks
	default:
		return nil
	}
}

// CurrentReleasePhase 第一个还没发布完成的阶段。都完成了就指向正式。
func CurrentReleasePhase(stage *ReleaseStage) *ReleasePhase {
	if stage == nil || len(stage.Phases) == 0 {
		return nil
	}
	var formal *ReleasePhase
	for i := range stage.Phases {
		ph := &stage.Phases[i]
		if ph.Phase == string(RELEASE_PHASE_FORMAL) {
			formal = ph
		}
		if ph.Status != STAGE_STATUS_VERIFIED && ph.Status != STAGE_STATUS_PASSED && ph.Status != STAGE_STATUS_SKIPPED {
			return ph
		}
	}
	if formal != nil {
		return formal
	}
	return &stage.Phases[len(stage.Phases)-1]
}

// FindReleasePhase 按 pre|gray|formal 找。找不到返回 nil。
func FindReleasePhase(stage *ReleaseStage, phase string) *ReleasePhase {
	if stage == nil {
		return nil
	}
	phase = strings.ToLower(strings.TrimSpace(phase))
	for i := range stage.Phases {
		if stage.Phases[i].Phase == phase {
			return &stage.Phases[i]
		}
	}
	return nil
}

// ClosedReleaseRemediationError 已结束的发版单不再新开「回上一版」。
// 进行中可以开。草稿还没发布。已经开始的补救不走这里，成员回滚和完成补救仍可收尾。
func ClosedReleaseRemediationError(status RELEASE_STATUS) error {
	switch status {
	case RELEASE_STATUS_IN_PROGRESS:
		return nil
	case RELEASE_STATUS_DRAFT:
		return exception.NewBadRequest("草稿还没发布，不能回上一版")
	default:
		return exception.NewBadRequest("发版单已结束，不能再从本单回上一版。要回到上一版，请新建发版单")
	}
}

// FormalPublishReady 正式阶段的办结线：直发即可；金丝雀要到 100%；蓝绿和灰度档案要已经切到主流量槽。
// 灰度阶段的办结不走这里，只看白名单。灰度会话出现在正式阶段时，办结线是主流量已切走。
func FormalPublishReady(sessionType string, weight int, activeSlot string) error {
	switch strings.ToLower(strings.TrimSpace(sessionType)) {
	case "canary":
		if weight < 100 {
			return exception.NewBadRequest("正式阶段还在放量。金丝雀权重到 100%% 后才能办结，验证才会打到主流量")
		}
	case "blue_green", "gray":
		if strings.TrimSpace(activeSlot) == "" {
			return exception.NewBadRequest("正式阶段还没切主流量。切到新版本槽后才能办结")
		}
	}
	return nil
}

// GrayPublishReady 灰度阶段的办结线：选定用户已经打到候选。办结本身不切主流量。
func GrayPublishReady(whitelistApplied bool) error {
	if whitelistApplied {
		return nil
	}
	return exception.NewBadRequest("选定用户还没打到候选。先做白名单，再办结。办结不切主流量")
}

// EarlierPhasesReady 打开后面的阶段前，前面每个阶段的必选验证都要过。
func EarlierPhasesReady(stage *ReleaseStage, phase string) error {
	if stage == nil {
		return nil
	}
	phase = strings.ToLower(strings.TrimSpace(phase))
	for i := range stage.Phases {
		ph := &stage.Phases[i]
		if ph.Phase == phase {
			return nil
		}
		if err := assertRequiredTrackSlice(ph.Tracks, PhaseLabel(ph.Phase)); err != nil {
			return err
		}
	}
	return nil
}

// PhaseLabel 界面用词。
func PhaseLabel(phase string) string {
	switch RELEASE_PHASE(strings.ToLower(strings.TrimSpace(phase))) {
	case RELEASE_PHASE_PRE:
		return "预发"
	case RELEASE_PHASE_GRAY:
		return "灰度"
	default:
		return "正式"
	}
}
