package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type memberSpec struct {
	ServiceID   string `json:"service_id" description:"服务 Id"`
	LaneID      string `json:"lane_id" description:"泳道 Id"`
	Order       int    `json:"order,omitempty"`
	Phase       string `json:"phase,omitempty"`
	ArtifactTag string `json:"artifact_tag,omitempty" description:"制品标签"`
}

func parseMembersJSON(raw string) ([]memberSpec, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("members_json is required")
	}
	var members []memberSpec
	if err := json.Unmarshal([]byte(raw), &members); err != nil {
		return nil, fmt.Errorf("members_json: %w", err)
	}
	seen := map[string]struct{}{}
	for i, m := range members {
		m.ServiceID = strings.TrimSpace(m.ServiceID)
		m.LaneID = strings.TrimSpace(m.LaneID)
		if m.ServiceID == "" {
			return nil, fmt.Errorf("members[%d].service_id is required", i)
		}
		if m.LaneID == "" {
			return nil, fmt.Errorf("members[%d].lane_id is required", i)
		}
		key := m.ServiceID + "\x00" + m.LaneID
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("duplicate member: service_id=%s lane_id=%s", m.ServiceID, m.LaneID)
		}
		seen[key] = struct{}{}
		members[i] = m
	}
	return members, nil
}
