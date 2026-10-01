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

// TracksForRequiredPhases 把各会话阶段的默认轨摊平挂到环境上。purpose 记在 Step。
func TracksForRequiredPhases(profile PATH_PROFILE, envType string, phases []string, maxCriticality string, located map[string]bool) []ReleaseStageTrack {
	var tracks []ReleaseStageTrack
	for _, key := range phases {
		tracks = append(tracks, TracksForPhase(profile, envType, key, maxCriticality, located)...)
	}
	return tracks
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

// FormalPublishReady 正式阶段的办结线：直发即可；金丝雀要求权重已收回主槽（0%）；
// 蓝绿和灰度档案要已经切到主流量槽。
// 灰度阶段的办结不走这里，只看白名单。灰度会话出现在正式阶段时，办结线是主流量已切走。
//
// 金丝雀说明：行业常见是「少部分流量验证 → 升主版本槽 → 权重调回 0%」。
// 不要求把金丝雀放到 100% 再切换；权重仍 >0 视为还在放量观察。
func FormalPublishReady(sessionType string, weight int, activeSlot string) error {
	switch strings.ToLower(strings.TrimSpace(sessionType)) {
	case "canary":
		if weight > 0 {
			return exception.NewBadRequest(
				"金丝雀仍在接流（当前权重 %d%%）。请先升级主版本槽到新版本，再把权重调回 0%%，然后发布成功",
				weight,
			)
		}
	case "blue_green", "gray":
		if strings.TrimSpace(activeSlot) == "" {
			return exception.NewBadRequest("正式阶段主流量槽未就绪。蓝绿请先把主侧缩到 0（副本驱动权重会切到对侧），或纠偏切流后再办结")
		}
	}
	return nil
}

// SessionPurposeReady 这一阶段的部署结束线是否已经达到，验证可以打这一用途的入口。
// 已经离开该阶段，或结束线已记下，视为达到。还停在这一阶段时：预发要有部署，灰度要规则已生效且临时槽入口可达。
func SessionPurposeReady(purpose, releasePhase string, finished []string, whitelistApplied bool, deployCount int) error {
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	releasePhase = strings.ToLower(strings.TrimSpace(releasePhase))
	if purpose != string(RELEASE_PHASE_PRE) && purpose != string(RELEASE_PHASE_GRAY) {
		return nil
	}
	if phaseRank(releasePhase) > phaseRank(purpose) || phaseListed(finished, purpose) {
		return nil
	}
	if releasePhase != purpose {
		return exception.NewBadRequest("还有服务没到%s，验证先不跑", PhaseLabel(purpose))
	}
	switch RELEASE_PHASE(purpose) {
	case RELEASE_PHASE_GRAY:
		if !whitelistApplied {
			return GrayPublishReady(false)
		}
	case RELEASE_PHASE_PRE:
		if deployCount <= 0 {
			return exception.NewBadRequest("预发槽还没就绪，验证先不跑")
		}
	}
	return nil
}

func phaseRank(phase string) int {
	switch RELEASE_PHASE(strings.ToLower(strings.TrimSpace(phase))) {
	case RELEASE_PHASE_PRE:
		return 0
	case RELEASE_PHASE_GRAY:
		return 1
	case RELEASE_PHASE_FORMAL:
		return 2
	default:
		return -1
	}
}

func phaseListed(items []string, phase string) bool {
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), phase) {
			return true
		}
	}
	return false
}

// GrayCandidateSessionID 灰度验证打到哪条会话的临时槽。
// 旧单读阶段成员上的会话。新单没有阶段成员时，读环境绑定上的会话。
func GrayCandidateSessionID(stage *ReleaseStage, phase *ReleasePhase, serviceID string) string {
	serviceID = strings.TrimSpace(serviceID)
	if phase != nil {
		for _, member := range phase.Members {
			if strings.TrimSpace(member.ServiceId) == serviceID {
				if id := strings.TrimSpace(member.SessionId); id != "" {
					return id
				}
			}
		}
	}
	if stage != nil {
		if binding := BindingByService(stage.Bindings, serviceID); binding != nil {
			return strings.TrimSpace(binding.SessionId)
		}
	}
	return ""
}

// GrayPublishReady 灰度验证是否已经可以打到临时槽。离开灰度进入正式还要等规则已删除，不看这个标志。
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
