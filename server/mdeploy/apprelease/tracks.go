package apprelease

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

var knownTrackKeys = map[string]struct{}{
	string(TRACK_KEY_E2E):         {},
	string(TRACK_KEY_LOADTEST):    {},
	string(TRACK_KEY_SECURITY):    {},
	string(TRACK_KEY_INTEGRATION): {},
	string(TRACK_KEY_CUSTOM):      {},
}

// NormalizeStageTracks 规范化轨列表：去空、校验 key、默认 pending；同 key 后者覆盖。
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
			Required:  t.Required,
			Status:    st,
			Label:     strings.TrimSpace(t.Label),
			Note:      strings.TrimSpace(t.Note),
			DecidedBy: strings.TrimSpace(t.DecidedBy),
			DecidedAt: t.DecidedAt,
		}
		if _, exists := byKey[key]; !exists {
			order = append(order, key)
		}
		byKey[key] = item
	}
	out := make([]ReleaseStageTrack, 0, len(order))
	for _, k := range order {
		out = append(out, byKey[k])
	}
	return out, nil
}

// AssertRequiredTracksReady mark_passed 前：required 须 passed|skipped。
func AssertRequiredTracksReady(stage *ReleaseStage) error {
	if stage == nil || len(stage.Tracks) == 0 {
		return nil
	}
	pending := make([]string, 0)
	for _, t := range stage.Tracks {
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
	return exception.NewBadRequest(
		"required verification tracks not ready: %s",
		strings.Join(pending, ", "),
	)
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
// 发版单 members 就是这次要发谁；不能只发其中一个就标环境通过。
func AssertMembersExecuted(stage *ReleaseStage) error {
	n := CountUnopenedBindings(stage)
	if n == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"还有 %d 个服务未开执行，请先在服务行点「去发布」并办结会话",
		n,
	)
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
