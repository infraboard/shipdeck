package finding

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// ensureFindingSnapshot 按 evidence 懒加载 finding 快照。解析或报告错误不返回硬错误：
// 调用方根据 status 决定是否应用 baseline；门禁评估不能因报告不可读而失败。
func (i *ServiceImpl) EnsureFindingSnapshot(ctx context.Context, ev *artifact.EvidenceSummary) (*artifact.ArtifactFindingSnapshot, error) {
	if ev == nil || strings.TrimSpace(ev.Id) == "" {
		return nil, exception.NewBadRequest("evidence is required")
	}
	db := datasource.DBFromCtx(ctx)
	var existing artifact.ArtifactFindingSnapshot
	if err := db.Where("evidence_id = ?", ev.Id).First(&existing).Error; err == nil {
		return &existing, nil
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	now := time.Now()
	snap := &artifact.ArtifactFindingSnapshot{
		EvidenceId: ev.Id, Namespace: ev.Namespace, ArtifactId: ev.ArtifactId, ServiceId: ev.ServiceId,
		EnvironmentId: "", Kind: ev.Kind, Tool: ev.Tool, RecordedAt: ev.RecordedAt, CreateAt: now, IndexedAt: now,
	}
	var art artifact.AppArtifact
	if e := db.Where("id = ? AND namespace = ?", ev.ArtifactId, ev.Namespace).First(&art).Error; e == nil {
		snap.EnvironmentId = art.EnvironmentId
		if snap.Namespace == "" {
			snap.Namespace = art.Namespace
		}
	}
	if ev.Kind != artifact.EVIDENCE_SAST && ev.Kind != artifact.EVIDENCE_SCA && ev.Kind != artifact.EVIDENCE_IMAGE_SCAN {
		snap.Status = artifact.FINDING_SNAPSHOT_UNSUPPORTED
		snap.Error = "finding snapshot currently supports sast, sca and image_scan only"
		if err := db.Save(snap).Error; err != nil {
			return nil, err
		}
		return snap, nil
	}

	// Job 插件优先：finding normalizer 提交结构化 findings + schema；核心只计算指纹和判断 baseline。
	if schema := artifact.FindingsSchemaForKind(ev.Kind); schema != "" {
		var pev artifact.PluginEvidence
		perr := db.Where("artifact_id = ? AND `schema` = ? AND status = ? AND recorded_at >= ?",
			ev.ArtifactId, schema, artifact.EVIDENCE_STATUS_SUCCEEDED, ev.RecordedAt).
			Order("recorded_at DESC").First(&pev).Error
		if perr == nil {
			if findings, ok := artifact.FindingsFromPluginMetrics(ev.Kind, pev.Metrics); ok {
				snap.Tool = pev.Tool
				snap.Findings = findings
				snap.Status = artifact.FINDING_SNAPSHOT_SUCCEEDED
				for idx := range snap.Findings {
					snap.Findings[idx].Code = ""
				}
				if err := db.Save(snap).Error; err != nil {
					return nil, err
				}
				_ = i.RecordFindingFirstSeen(ctx, snap, snap.RecordedAt)
				return snap, nil
			}
		}
		if perr != nil && perr != gorm.ErrRecordNotFound {
			return nil, perr
		}
	}

	snap.Status = artifact.FINDING_SNAPSHOT_ERROR
	snap.Error = "no successful finding normalizer plugin evidence; run finding_normalizer Job first"
	snap.Findings = []artifact.Finding{}
	return snap, nil
}
