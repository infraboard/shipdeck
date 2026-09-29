package apprelease

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

var knownTrackKeys = map[string]struct{}{
	string(TRACK_KEY_FUNCTIONAL):  {},
	string(TRACK_KEY_API):         {},
	string(TRACK_KEY_E2E):         {},
	string(TRACK_KEY_LOADTEST):    {},
	string(TRACK_KEY_SECURITY):    {},
	string(TRACK_KEY_INTEGRATION): {},
	string(TRACK_KEY_CUSTOM):      {},
}

// NormalizeTrackStep 空值视为整段环境。未知值拒绝。
func NormalizeTrackStep(step TRACK_STEP) (TRACK_STEP, error) {
	s := TRACK_STEP(strings.TrimSpace(string(step)))
	switch s {
	case "", TRACK_STEP_STAGE:
		return TRACK_STEP_STAGE, nil
	case TRACK_STEP_GRAY, TRACK_STEP_FORMAL:
		return s, nil
	default:
		return "", exception.NewBadRequest("invalid track step %q", step)
	}
}

// TrackIdentity 同一步里的同一种轨只有一行。灰度与正式可以各有一条 e2e。
func TrackIdentity(step TRACK_STEP, trackKey string) string {
	s, err := NormalizeTrackStep(step)
	if err != nil {
		s = TRACK_STEP_STAGE
	}
	return string(s) + "\n" + strings.TrimSpace(trackKey)
}

// NormalizeStageTracks 规范化轨列表：去空、校验 key 与 step、默认 pending。同一步同 key 后者覆盖。
func NormalizeStageTracks(in []ReleaseStageTrack) ([]ReleaseStageTrack, error) {
	if len(in) == 0 {
		return nil, nil
	}
	byKey := map[string]ReleaseStageTrack{}
	order := make([]string, 0, len(in))
	for _, t := range in {
		key := strings.TrimSpace(t.TrackKey)
		if key == "" {
			return nil, exception.NewBadRequest("track_key is required")
		}
		if _, ok := knownTrackKeys[key]; !ok {
			return nil, exception.NewBadRequest("unknown track_key %q", key)
		}
		step, err := NormalizeTrackStep(t.Step)
		if err != nil {
			return nil, err
		}
		st := TRACK_STATUS(strings.TrimSpace(string(t.Status)))
		switch st {
		case "", TRACK_STATUS_PENDING:
			st = TRACK_STATUS_PENDING
		case TRACK_STATUS_PASSED, TRACK_STATUS_FAILED, TRACK_STATUS_SKIPPED:
		default:
			return nil, exception.NewBadRequest("invalid track status %q", t.Status)
		}
		item := ReleaseStageTrack{
			TrackKey:  key,
			Step:      step,
			Required:  t.Required,
			Status:    st,
			Label:     strings.TrimSpace(t.Label),
			Note:      strings.TrimSpace(t.Note),
			DecidedBy: strings.TrimSpace(t.DecidedBy),
			DecidedAt: t.DecidedAt,
		}
		id := TrackIdentity(step, key)
		if _, exists := byKey[id]; !exists {
			order = append(order, id)
		}
		byKey[id] = item
	}
	out := make([]ReleaseStageTrack, 0, len(order))
	for _, k := range order {
		out = append(out, byKey[k])
	}
	return out, nil
}

// AssertRequiredTracksReady mark_passed 前：required 须 passed|skipped。
// 有发布阶段时，每一阶段自己的轨都要过，上一阶段的通过不算下一阶段。
func AssertRequiredTracksReady(stage *ReleaseStage) error {
	if stage == nil {
		return nil
	}
	if len(stage.Phases) > 0 {
		for i := range stage.Phases {
			if err := assertRequiredTrackSlice(stage.Phases[i].Tracks, PhaseLabel(stage.Phases[i].Phase)); err != nil {
				return err
			}
		}
		return nil
	}
	return assertRequiredTrackSlice(stage.Tracks, "")
}

func assertRequiredTrackSlice(tracks []ReleaseStageTrack, phaseLabel string) error {
	if len(tracks) == 0 {
		return nil
	}
	pending := make([]string, 0)
	for _, t := range tracks {
		if !t.Required {
			continue
		}
		switch t.Status {
		case TRACK_STATUS_PASSED, TRACK_STATUS_SKIPPED:
			continue
		default:
			label := t.Label
			if label == "" {
				label = t.TrackKey
			}
			pending = append(pending, fmt.Sprintf("%s(%s)", label, t.Status))
		}
	}
	if len(pending) == 0 {
		return nil
	}
	msg := "required verification tracks not ready: " + strings.Join(pending, ", ")
	if phaseLabel != "" {
		msg = phaseLabel + "还有验证没完成: " + strings.Join(pending, ", ")
	}
	return exception.NewBadRequest("%s", msg)
}

// CountUnopenedBindings 尚未开执行面（无 session_id）的成员数。
func CountUnopenedBindings(stage *ReleaseStage) int {
	if stage == nil {
		return 0
	}
	n := 0
	for _, b := range stage.Bindings {
		if strings.TrimSpace(b.SessionId) == "" {
			n++
		}
	}
	return n
}

// AssertMembersExecuted mark_passed 前：本阶段已绑定的成员必须都已开执行。
// 有发布阶段时，每一阶段的成员都要发布完成。缺预发单元的成员停住，不能算完成。
func AssertMembersExecuted(stage *ReleaseStage) error {
	if stage != nil && len(stage.Phases) > 0 {
		for _, ph := range stage.Phases {
			label := PhaseLabel(ph.Phase)
			for _, m := range ph.Members {
				if strings.TrimSpace(m.BlockReason) != "" {
					return exception.NewBadRequest("%s：%s", label, m.BlockReason)
				}
				if m.Status != "done" {
					return exception.NewBadRequest("%s还有服务没发布完成", label)
				}
			}
		}
		return nil
	}
	n := CountUnopenedBindings(stage)
	if n == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"还有 %d 个服务未开执行，请先在服务行点「去发布」并办结会话",
		n,
	)
}

// StrictestCriticality 取成员里最高的业务关键级。空值和未知档忽略。
func StrictestCriticality(levels []string) string {
	rank := map[string]int{
		"low":      1,
		"medium":   2,
		"high":     3,
		"critical": 4,
	}
	best, bestRank := "", 0
	for _, raw := range levels {
		level := strings.ToLower(strings.TrimSpace(raw))
		r := rank[level]
		if r > bestRank {
			best, bestRank = level, r
		}
	}
	return best
}

func pendingStageTrack(key TRACK_KEY, required bool) ReleaseStageTrack {
	return ReleaseStageTrack{
		TrackKey: string(key),
		Step:     TRACK_STEP_STAGE,
		Required: required,
		Status:   TRACK_STATUS_PENDING,
	}
}

func trackLocated(located map[string]bool, key TRACK_KEY) bool {
	return located != nil && located[string(key)]
}

// DefaultTracksForEnv 创建阶段时的验证轨。热修、开发、生产、预发不按测试表预填。
// located 表示哪些种类已经配了套件位置；nil 表示都没配（套件位置尚未落地时的调用）。
// 测试环境：配了位置或成员达到核心才出现 E2E / 集成，且必选。接口在有位置或核心时出现，仅核心必选。
// 功能只在配了位置时出现，可选。压测和安全：高且配了位置时可选；核心时必选，没位置也出现。
func DefaultTracksForEnv(pathProfile PATH_PROFILE, envType, maxCriticality string, located map[string]bool) []ReleaseStageTrack {
	if pathProfile == "" {
		pathProfile = PATH_PROFILE_STANDARD
	}
	if pathProfile == PATH_PROFILE_HOTFIX {
		return nil
	}
	if strings.ToLower(strings.TrimSpace(envType)) != "test" {
		return nil
	}
	crit := StrictestCriticality([]string{maxCriticality})
	critical := crit == "critical"
	var tracks []ReleaseStageTrack
	if trackLocated(located, TRACK_KEY_E2E) || critical {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_E2E, true))
	}
	if trackLocated(located, TRACK_KEY_API) || critical {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_API, critical))
	}
	if trackLocated(located, TRACK_KEY_FUNCTIONAL) {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_FUNCTIONAL, false))
	}
	if trackLocated(located, TRACK_KEY_INTEGRATION) || critical {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_INTEGRATION, true))
	}
	if critical || (crit == "high" && trackLocated(located, TRACK_KEY_LOADTEST)) {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_LOADTEST, critical))
	}
	if critical || (crit == "high" && trackLocated(located, TRACK_KEY_SECURITY)) {
		tracks = append(tracks, pendingStageTrack(TRACK_KEY_SECURITY, critical))
	}
	return tracks
}

// ResetStageTracksOnRetreat 打回时清决裁、回 pending。
func ResetStageTracksOnRetreat(tracks []ReleaseStageTrack) []ReleaseStageTrack {
	if len(tracks) == 0 {
		return tracks
	}
	out := make([]ReleaseStageTrack, len(tracks))
	for i, t := range tracks {
		t.Status = TRACK_STATUS_PENDING
		t.DecidedBy = ""
		t.DecidedAt = nil
		out[i] = t
	}
	return out
}

// ApplyTrackDecision 更新单轨决裁。
func ApplyTrackDecision(tracks []ReleaseStageTrack, trackKey string, status TRACK_STATUS, operator, remark string) ([]ReleaseStageTrack, error) {
	key := strings.TrimSpace(trackKey)
	if key == "" {
		return nil, exception.NewBadRequest("track_key is required")
	}
	switch status {
	case TRACK_STATUS_PASSED, TRACK_STATUS_FAILED, TRACK_STATUS_SKIPPED:
	default:
		return nil, exception.NewBadRequest("decide status must be passed|failed|skipped")
	}
	found := false
	out := make([]ReleaseStageTrack, len(tracks))
	copy(out, tracks)
	now := time.Now()
	for i := range out {
		if out[i].TrackKey != key {
			continue
		}
		found = true
		out[i].Status = status
		out[i].DecidedBy = strings.TrimSpace(operator)
		out[i].DecidedAt = &now
		if r := strings.TrimSpace(remark); r != "" {
			out[i].Note = r
		}
		break
	}
	if !found {
		return nil, exception.NewBadRequest("track %q not found on stage", key)
	}
	return out, nil
}
