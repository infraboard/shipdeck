package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/flow/artifact"
)

// expandPluginLatest 把每个 plugin_name + schema 的最新 success evidence 放进 latest map 的额外 key。
// ArtifactEvidenceBundle.Latest 的通用 key 仍只能是 kind=plugin（会互相覆盖），
// 所以 EvaluateQuality 需要这些 per-schema 视图来按 QualityRule.plugin_schema 选择正确证据。
func (i *ArtifactServiceImpl) expandPluginLatest(ctx context.Context, art *artifact.AppArtifact, latest map[string]*artifact.EvidenceSummary) {
	if art == nil || latest == nil {
		return
	}
	rows := listPluginEvidence(datasource.DBFromCtx(ctx), art, 1000, true)
	for _, ev := range rows {
		if ev == nil {
			continue
		}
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
