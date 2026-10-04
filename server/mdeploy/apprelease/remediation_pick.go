package apprelease

import (
	"strings"
	"time"
)

// PickLatestRemediationPerStage 每阶段取 CreateAt 最新的补救单（同秒则保留先出现的）。
func PickLatestRemediationPerStage(rems []*ReleaseRemediation) map[string]*ReleaseRemediation {
	latest := map[string]*ReleaseRemediation{}
	for _, rem := range rems {
		if rem == nil {
			continue
		}
		key := strings.TrimSpace(rem.StageKey)
		if key == "" {
			continue
		}
		prev, ok := latest[key]
		if !ok || remediationNewer(rem, prev) {
			latest[key] = rem
		}
	}
	return latest
}

func remediationNewer(a, b *ReleaseRemediation) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	at, bt := a.CreateAt, b.CreateAt
	if at.IsZero() && bt.IsZero() {
		return false
	}
	if bt.IsZero() {
		return true
	}
	if at.IsZero() {
		return false
	}
	return at.After(bt)
}

// MergeRollbackDeployID 同阶段同服务在其它补救单上已记的回滚部署 Id（用于链接）。
func MergeRollbackDeployID(rems []*ReleaseRemediation, stageKey, serviceID, current string) string {
	if id := strings.TrimSpace(current); id != "" {
		return id
	}
	stageKey = strings.TrimSpace(stageKey)
	serviceID = strings.TrimSpace(serviceID)
	if stageKey == "" || serviceID == "" {
		return ""
	}
	var best string
	var bestAt time.Time
	for _, rem := range rems {
		if rem == nil || strings.TrimSpace(rem.StageKey) != stageKey {
			continue
		}
		for _, mem := range rem.Members {
			if strings.TrimSpace(mem.ServiceId) != serviceID {
				continue
			}
			id := strings.TrimSpace(mem.ServiceDeployId)
			if id == "" {
				continue
			}
			if best == "" || rem.CreateAt.After(bestAt) {
				best = id
				bestAt = rem.CreateAt
			}
		}
	}
	return best
}
