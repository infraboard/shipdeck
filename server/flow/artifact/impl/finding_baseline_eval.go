package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

// applyFindingBaselines 将有 active baseline 的 sast / sca 证据的有效计数替换为“未接受的新增数量”。
// 失败（无快照、解析失败、计数明显不足）时不减少原计数，并在摘要 warning 中说明。
func (i *ArtifactServiceImpl) applyFindingBaselines(
	ctx context.Context,
	art *artifact.AppArtifact,
	envID string,
	latest map[string]*artifact.EvidenceSummary,
	now time.Time,
) (map[string]*artifact.EvidenceSummary, []artifact.FindingBaselineSummary, map[artifact.EVIDENCE_KIND]artifact.FindingBaselineSummary, error) {
	effective := make(map[string]*artifact.EvidenceSummary, len(latest))
	for k, v := range latest {
		effective[k] = v
	}
	summaries := make([]artifact.FindingBaselineSummary, 0, 2)
	applied := map[artifact.EVIDENCE_KIND]artifact.FindingBaselineSummary{}

	for _, kind := range []artifact.EVIDENCE_KIND{artifact.EVIDENCE_SAST, artifact.EVIDENCE_SCA, artifact.EVIDENCE_IMAGE_SCAN} {
		baseline, err := i.activeFindingBaseline(ctx, art.Namespace, art.ServiceId, envID, kind, now)
		if err != nil {
			return nil, nil, nil, err
		}
		if baseline == nil {
			continue
		}
		summary := artifact.FindingBaselineSummary{
			Kind:       kind,
			BaselineId: baseline.Id,
			Owner:      baseline.Owner,
			ExpiresAt:  &baseline.ExpiresAt,
		}
		ev := latest[string(kind)]
		if ev == nil || ev.Status != artifact.EVIDENCE_STATUS_SUCCEEDED {
			summary.Warning = "没有可用的成功证据，baseline 未应用"
			summaries = append(summaries, summary)
			continue
		}
		snap, serr := i.ensureFindingSnapshot(ctx, ev.Id)
		if serr != nil {
			return nil, nil, nil, serr
		}
		if snap.Status != artifact.FINDING_SNAPSHOT_SUCCEEDED {
			summary.Warning = strings.TrimSpace(snap.Error)
			if summary.Warning == "" {
				summary.Warning = "finding 快照不可用，baseline 未应用"
			}
			summaries = append(summaries, summary)
			continue
		}

		snapCritical, snapHigh := countFindingSeverity(snap.Findings)
		evCritical := qualityMetricInt(ev.Metrics, "critical")
		evHigh := qualityMetricInt(ev.Metrics, "high")
		// 快照明显少了 finding：不把“解析不全”当成“没有新问题”。
		if snapCritical < evCritical || snapHigh < evHigh {
			summary.Warning = fmt.Sprintf("finding 快照数量少于证据计数（%d/%d vs %d/%d），baseline 未应用",
				snapCritical, snapHigh, evCritical, evHigh)
			summaries = append(summaries, summary)
			continue
		}

		var oldestSeen *time.Time
		for _, entry := range baseline.Entries {
			if entry.FirstSeenAt == nil {
				continue
			}
			t := *entry.FirstSeenAt
			if oldestSeen == nil || t.Before(*oldestSeen) {
				oldestSeen = &t
			}
		}
		summary.OldestFirstSeenAt = oldestSeen
		delta := artifact.CompareFindingsToBaseline(snap.Findings, baseline, now)
		summary.Accepted = delta.Accepted
		summary.New = delta.New
		summary.NewCritical = delta.NewCritical
		summary.NewHigh = delta.NewHigh
		summaries = append(summaries, summary)
		applied[kind] = summary

		clone := *ev
		metrics := make(map[string]any, len(ev.Metrics))
		for k, v := range ev.Metrics {
			metrics[k] = v
		}
		metrics["critical"] = delta.NewCritical
		metrics["high"] = delta.NewHigh
		clone.Metrics = metrics
		effective[string(kind)] = &clone
	}
	return effective, summaries, applied, nil
}

func countFindingSeverity(findings []artifact.Finding) (critical, high int) {
	for _, f := range findings {
		switch strings.ToUpper(strings.TrimSpace(f.Severity)) {
		case "CRITICAL":
			critical++
		case "HIGH":
			high++
		}
	}
	return critical, high
}

func qualityMetricInt(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	default:
		var i int
		_, _ = fmt.Sscanf(fmt.Sprint(n), "%d", &i)
		return i
	}
}
