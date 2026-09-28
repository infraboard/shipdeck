package airesource

import (
	"fmt"
	"strings"
)

func GrantHintNeed(hint string) string {
	need, ok := strings.CutPrefix(strings.TrimSpace(hint), "needs_purpose=")
	if !ok {
		return ""
	}
	return strings.TrimSpace(need)
}

func PurposeRank(p string) int {
	switch strings.TrimSpace(p) {
	case "L0", "":
		return 0
	case "L1":
		return 1
	case "L2":
		return 2
	case "L2r":
		return 3
	case "Lt":
		return 4
	case "L3":
		return 5
	default:
		return 0
	}
}

// GrantHintWarnings 只出文案，不从检索里藏资源。
func GrantHintWarnings(hits []*Hit, purpose string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, 2)
	for _, h := range hits {
		if h == nil {
			continue
		}
		need := GrantHintNeed(h.GrantHint)
		if need == "" || PurposeRank(purpose) >= PurposeRank(need) {
			continue
		}
		key := h.ID + "|" + need
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		title := strings.TrimSpace(h.Title)
		if title == "" {
			title = h.Kind
		}
		out = append(out, fmt.Sprintf("「%s」建议档位 %s；当前 Key 不够，请回控制台或升档后再执行该技能", title, need))
	}
	return out
}
