package policy

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"gorm.io/gorm"
)

// expandPluginLatest keeps the existing per plugin_name+schema latest views
// required by ArtifactQualityProfile plugin rules. It reads only the public
// plugin-evidence table; policy does not call Evidence impl.
func (i *ServiceImpl) expandPluginLatest(ctx context.Context, art *artifact.AppArtifact, latest map[string]*artifact.EvidenceSummary) {
	if art == nil || latest == nil {
		return
	}
	rows := policyPluginEvidence(datasource.DBFromCtx(ctx), art)
	for _, ev := range rows {
		name := strings.TrimSpace(fmt.Sprint(ev.Metrics["plugin_name"]))
		schema := strings.TrimSpace(fmt.Sprint(ev.Metrics["schema"]))
		if name == "" || schema == "" {
			continue
		}
		key := "plugin:" + name + ":" + schema
		if _, exists := latest[key]; !exists {
			latest[key] = ev
		}
	}
}

func policyPluginEvidence(db *gorm.DB, art *artifact.AppArtifact) []*artifact.EvidenceSummary {
	parts := []string{"artifact_id = ?"}
	args := []any{art.Id}
	if d := strings.TrimSpace(art.Digest); d != "" {
		parts = append(parts, "digest = ?")
		args = append(args, d)
	}
	if b := strings.TrimSpace(art.BuildId); b != "" {
		parts = append(parts, "build_id = ?")
		args = append(args, b)
	}
	var rows []artifact.PluginEvidence
	_ = db.Model(&artifact.PluginEvidence{}).
		Where("("+strings.Join(parts, " OR ")+")", args...).
		Where("status = ?", artifact.EVIDENCE_STATUS_SUCCEEDED).
		Order("recorded_at DESC").Limit(1000).Find(&rows).Error
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for idx := range rows {
		e := &rows[idx]
		metrics := make(map[string]any, len(e.Metrics)+3)
		for k, v := range e.Metrics {
			metrics[k] = v
		}
		metrics["plugin_name"] = e.PluginName
		metrics["plugin_version"] = e.PluginVersion
		metrics["schema"] = e.Schema
		if e.FindingsRef != "" {
			metrics["findings_ref"] = e.FindingsRef
		}
		out = append(out, &artifact.EvidenceSummary{
			Kind: artifact.EVIDENCE_PLUGIN, Id: e.Id, Digest: e.Digest, ArtifactId: e.ArtifactId,
			BuildId: e.BuildId, PipelineTaskId: e.PipelineTaskId, ServiceId: e.ServiceId,
			Namespace: e.Namespace, Tool: e.Tool, Status: e.Status, Summary: e.Summary,
			ReportURI: e.ReportURI, RawRef: e.RawRef, HasReport: strings.TrimSpace(e.RawRef) != "" || strings.TrimSpace(e.ReportURI) != "",
			RecordedAt: e.RecordedAt, Metrics: metrics,
		})
	}
	return out
}
