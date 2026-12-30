package impl

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type findingFirstSeenKey struct {
	fingerprint string
	version     string
}

// recordFindingFirstSeen 在 snapshot 成功索引后记录 fingerprint 的首见 / 最近出现时间。
// observedAt 用 evidence.recorded_at（不是索引时间），所以先索引旧证据也能得到更早的首见时间。
// 这是辅助追溯，失败只由调用方记日志，不影响质量门禁结论。
func (i *ArtifactServiceImpl) recordFindingFirstSeen(ctx context.Context, snap *artifact.ArtifactFindingSnapshot, observedAt time.Time) error {
	if snap == nil || len(snap.Findings) == 0 {
		return nil
	}
	if snap.Namespace == "" || snap.ServiceId == "" || snap.EnvironmentId == "" {
		return nil
	}
	if observedAt.IsZero() {
		observedAt = snap.IndexedAt
	}
	if observedAt.IsZero() {
		observedAt = time.Now()
	}

	unique := map[findingFirstSeenKey]bool{}
	for _, f := range snap.Findings {
		if f.Fingerprint == "" {
			continue
		}
		unique[findingFirstSeenKey{f.Fingerprint, f.FingerprintVersion}] = true
	}
	if len(unique) == 0 {
		return nil
	}

	db := datasource.DBFromCtx(ctx)
	rows := make([]*artifact.ArtifactFindingFirstSeen, 0)
	if err := db.Where(
		"namespace = ? AND service_id = ? AND environment_id = ? AND kind = ?",
		snap.Namespace, snap.ServiceId, snap.EnvironmentId, string(snap.Kind),
	).Find(&rows).Error; err != nil {
		return err
	}
	existing := map[findingFirstSeenKey]*artifact.ArtifactFindingFirstSeen{}
	for _, row := range rows {
		existing[findingFirstSeenKey{row.Fingerprint, row.FingerprintVersion}] = row
	}

	now := time.Now()
	newRows := make([]*artifact.ArtifactFindingFirstSeen, 0)
	for key := range unique {
		if row, ok := existing[key]; ok {
			changed := false
			if observedAt.Before(row.FirstSeenAt) {
				row.FirstSeenAt = observedAt
				changed = true
			}
			if observedAt.After(row.LastSeenAt) {
				row.LastSeenAt = observedAt
				changed = true
			}
			if changed {
				if err := db.Model(row).Updates(map[string]any{
					"first_seen_at": row.FirstSeenAt,
					"last_seen_at":  row.LastSeenAt,
				}).Error; err != nil {
					return err
				}
			}
			continue
		}
		newRows = append(newRows, &artifact.ArtifactFindingFirstSeen{
			Id:                 uuid.NewString(),
			Namespace:          snap.Namespace,
			ServiceId:          snap.ServiceId,
			EnvironmentId:      snap.EnvironmentId,
			Kind:               snap.Kind,
			FingerprintVersion: key.version,
			Fingerprint:        key.fingerprint,
			FirstSeenAt:        observedAt,
			LastSeenAt:         observedAt,
			CreateAt:           now,
		})
	}
	if len(newRows) > 0 {
		if err := db.CreateInBatches(newRows, 200).Error; err != nil {
			return err
		}
	}
	return nil
}

// findingFirstSeenTimes 返回 scope 下 fingerprint → 最早发现时间，供 baseline entries 展示。
func (i *ArtifactServiceImpl) findingFirstSeenTimes(ctx context.Context, namespace, serviceID, environmentID string, kind artifact.EVIDENCE_KIND) (map[findingFirstSeenKey]time.Time, error) {
	var rows []artifact.ArtifactFindingFirstSeen
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND kind = ?",
			namespace, serviceID, environmentID, string(kind)).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[findingFirstSeenKey]time.Time, len(rows))
	for _, row := range rows {
		out[findingFirstSeenKey{row.Fingerprint, row.FingerprintVersion}] = row.FirstSeenAt
	}
	return out, nil
}

func firstSeenForEntry(times map[findingFirstSeenKey]time.Time, e artifact.FindingBaselineEntry) *time.Time {
	if times == nil {
		return nil
	}
	key := findingFirstSeenKey{strings.TrimSpace(e.Fingerprint), strings.TrimSpace(e.FingerprintVersion)}
	t, ok := times[key]
	if !ok || t.IsZero() {
		return nil
	}
	return &t
}
