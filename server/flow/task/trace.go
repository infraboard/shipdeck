package task

import (
	"encoding/json"
	"strings"
	"time"
)

const (
	StatusExtraDispatchTrace = "dispatch_trace"
	maxDispatchHops          = 32
)

type DispatchHop struct {
	Hop        string         `json:"hop"`
	Code       string         `json:"code,omitempty"`
	CorrID     string         `json:"corr_id,omitempty"`
	AgentID    string         `json:"agent_id,omitempty"`
	FromNode   string         `json:"from_node,omitempty"`
	ToNode     string         `json:"to_node,omitempty"`
	Path       string         `json:"path,omitempty"`
	LatencyMS  int64          `json:"latency_ms,omitempty"`
	At         string         `json:"at"`
	Env        string         `json:"env,omitempty"`
	Candidates int            `json:"candidates,omitempty"`
	Filter     map[string]int `json:"filter,omitempty"`
	Algorithm  string         `json:"algorithm,omitempty"`
}

func (t *Task) DispatchHops() []DispatchHop {
	if t == nil || t.StatusExtras == nil {
		return nil
	}
	return parseDispatchHops(t.StatusExtras[StatusExtraDispatchTrace])
}

func (t *Task) AppendDispatchHop(hop DispatchHop) {
	if t == nil {
		return
	}
	if hop.At == "" {
		hop.At = time.Now().UTC().Format(time.RFC3339Nano)
	}
	hops := append(t.DispatchHops(), hop)
	if len(hops) > maxDispatchHops {
		hops = hops[len(hops)-maxDispatchHops:]
	}
	if t.StatusExtras == nil {
		t.StatusExtras = map[string]string{}
	}
	t.StatusExtras[StatusExtraDispatchTrace] = encodeDispatchHops(hops)
}

func hopIdentity(h DispatchHop) string {
	return strings.Join([]string{h.Hop, h.At, h.AgentID, h.CorrID, h.Code, h.Path}, "|")
}

func parseDispatchHops(raw string) []DispatchHop {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var hops []DispatchHop
	if err := json.Unmarshal([]byte(raw), &hops); err != nil {
		return nil
	}
	return hops
}

func encodeDispatchHops(hops []DispatchHop) string {
	if len(hops) == 0 {
		return ""
	}
	if len(hops) > maxDispatchHops {
		hops = hops[len(hops)-maxDispatchHops:]
	}
	b, err := json.Marshal(hops)
	if err != nil {
		return ""
	}
	return string(b)
}

// MergeDispatchTraceJSON 合并两份足迹，避免 Confirm / Result 并发写互相覆盖。
func MergeDispatchTraceJSON(prev, next string) string {
	seen := map[string]struct{}{}
	out := make([]DispatchHop, 0, 8)
	for _, h := range append(parseDispatchHops(prev), parseDispatchHops(next)...) {
		k := hopIdentity(h)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, h)
	}
	return encodeDispatchHops(out)
}
