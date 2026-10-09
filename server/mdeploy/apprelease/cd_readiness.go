package apprelease

import "strings"

const (
	BlockerMissingUnit          = "missing_unit"
	BlockerLaneIncomplete       = "lane_incomplete"
	BlockerTrafficUnbound       = "traffic_unbound"
	BlockerNoArtifact           = "no_artifact"
	BlockerGateBlock            = "gate_block"
	BlockerAdmissionRequired    = "admission_required"
	BlockerSessionTypeAmbiguous = "session_type_ambiguous"
	BlockerShapeSessionMismatch = "shape_session_mismatch"
	BlockerAccessUnbound        = "access_unbound"
)

type CDCode struct {
	Code string `json:"code"`
}

type CDUnitBrief struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Shape     string `json:"shape"`
	Slot      string `json:"slot,omitempty"`
	Lane      string `json:"lane,omitempty"`
	Integrity bool   `json:"integrity"`
}

type CDArtifactBrief struct {
	Id     string `json:"id"`
	Tag    string `json:"tag,omitempty"`
	Digest string `json:"digest,omitempty"`
}

type CDGateResult struct {
	Blocked bool   `json:"blocked"`
	OnFail  string `json:"on_fail,omitempty"`
}

type CDReadinessRow struct {
	ServiceId           string           `json:"service_id"`
	EnvironmentId       string           `json:"environment_id"`
	Units               []CDUnitBrief    `json:"units"`
	AllowedSessionTypes []string         `json:"allowed_session_types"`
	Blockers            []CDCode         `json:"blockers"`
	Warnings            []CDCode         `json:"warnings"`
	LatestArtifact      *CDArtifactBrief `json:"latest_artifact,omitempty"`
	GateResult          *CDGateResult    `json:"gate_result,omitempty"`
}

type CDReadinessSnapshot struct {
	Units               []CDUnitBrief
	LaneComplete        bool
	NeedsTraffic        bool
	TrafficBound        bool
	HasArtifact         bool
	GateBlock           bool
	AdmissionRequired   bool
	IntendedSessionType string
	Shape               string
	AccessUnbound       bool
	LatestArtifact      *CDArtifactBrief
	GateResult          *CDGateResult
}

func AssessCDReadiness(serviceID, envID string, snap CDReadinessSnapshot) CDReadinessRow {
	row := CDReadinessRow{
		ServiceId:      serviceID,
		EnvironmentId:  envID,
		Units:          snap.Units,
		LatestArtifact: snap.LatestArtifact,
		GateResult:     snap.GateResult,
	}
	if len(snap.Units) == 0 {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerMissingUnit})
		return row
	}
	shape := strings.ToLower(strings.TrimSpace(snap.Shape))
	intended := strings.ToLower(strings.TrimSpace(snap.IntendedSessionType))
	switch shape {
	case "blue_green":
		row.AllowedSessionTypes = []string{"blue_green"}
	case "gray":
		// 灰度档案正式可选直发；不伪装成金丝雀。歧义时前端弹窗选。
		row.AllowedSessionTypes = []string{"direct"}
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerSessionTypeAmbiguous})
	case "multi_slot":
		if intended == "canary" {
			row.AllowedSessionTypes = []string{"canary"}
		} else if intended == "slot_rollout" {
			row.AllowedSessionTypes = []string{"slot_rollout"}
		} else {
			// intended 为空（含历史 gray）：双槽默认「灰度」(slot_rollout)，其次「金丝雀」。
			// 开会话即定型，不再留空等进正式再选。
			row.AllowedSessionTypes = []string{"slot_rollout", "canary"}
		}
	default:
		row.AllowedSessionTypes = []string{"direct"}
	}

	if snap.NeedsTraffic && !snap.LaneComplete {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerLaneIncomplete})
	}
	if snap.NeedsTraffic && !snap.TrafficBound {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerTrafficUnbound})
	}
	if !snap.HasArtifact {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerNoArtifact})
	}
	if snap.GateBlock {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerGateBlock})
	}
	if snap.AdmissionRequired {
		row.Blockers = append(row.Blockers, CDCode{Code: BlockerAdmissionRequired})
	}
	if snap.AccessUnbound {
		row.Warnings = append(row.Warnings, CDCode{Code: BlockerAccessUnbound})
	}
	return row
}

type VisibleEnvironment struct {
	Id              string `json:"id"`
	Name            string `json:"name"`
	DisplayName     string `json:"display_name,omitempty"`
	EnvType         string `json:"env_type"`
	RequireApproval bool   `json:"require_approval"`
	GateEnabled     bool   `json:"gate_enabled"`
	OnFail          string `json:"on_fail"`
}

type VisibleEnvironmentSet struct {
	Items []VisibleEnvironment `json:"items"`
}

type CDReadinessSet struct {
	Items []CDReadinessRow `json:"items"`
}
