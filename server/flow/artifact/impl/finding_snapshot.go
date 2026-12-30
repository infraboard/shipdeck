package impl

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

const findingReportMaxBytes = 12 << 20

// ensureFindingSnapshot 按 evidence 懒加载 finding 快照。解析或报告错误不返回硬错误：
// 调用方根据 status 决定是否应用 baseline；门禁评估不能因报告不可读而失败。
func (i *ArtifactServiceImpl) ensureFindingSnapshot(ctx context.Context, evidenceID string) (*artifact.ArtifactFindingSnapshot, error) {
	evidenceID = strings.TrimSpace(evidenceID)
	if evidenceID == "" {
		return nil, exception.NewBadRequest("evidence_id is required")
	}
	db := datasource.DBFromCtx(ctx)
	var existing artifact.ArtifactFindingSnapshot
	if err := db.Where("evidence_id = ?", evidenceID).First(&existing).Error; err == nil {
		return &existing, nil
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	row, err := i.loadEvidenceMetaByID(ctx, evidenceID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	snap := &artifact.ArtifactFindingSnapshot{
		EvidenceId:    row.Meta.Id,
		Namespace:     row.Meta.Namespace,
		ArtifactId:    row.Meta.ArtifactId,
		ServiceId:     row.Meta.ServiceId,
		EnvironmentId: "", // 环境从证据所关联的制品补齐，保证 baseline 作用范围一致。
		Kind:          row.Kind,
		Tool:          row.Meta.Tool,
		RecordedAt:    row.Meta.RecordedAt,
		CreateAt:      now,
		IndexedAt:     now,
	}
	if art, e := i.DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(row.Meta.ArtifactId)); e == nil && art != nil {
		snap.EnvironmentId = art.EnvironmentId
	}
	if row.Kind != artifact.EVIDENCE_SAST && row.Kind != artifact.EVIDENCE_SCA && row.Kind != artifact.EVIDENCE_IMAGE_SCAN {
		snap.Status = artifact.FINDING_SNAPSHOT_UNSUPPORTED
		snap.Error = "finding snapshot currently supports sast, sca and image_scan only"
		if err := db.Save(snap).Error; err != nil {
			return nil, err
		}
		return snap, nil
	}

	// Job 插件优先：finding normalizer 提交结构化 findings + schema；核心只计算指纹和判断 baseline。
	if schema := artifact.FindingsSchemaForKind(row.Kind); schema != "" {
		var pev artifact.PluginEvidence
		perr := db.Where("artifact_id = ? AND schema = ? AND status = ? AND recorded_at >= ?",
			row.Meta.ArtifactId, schema, artifact.EVIDENCE_STATUS_SUCCEEDED, row.Meta.RecordedAt).
			Order("recorded_at DESC").First(&pev).Error
		if perr == nil {
			if findings, ok := artifact.FindingsFromPluginMetrics(row.Kind, pev.Metrics); ok {
				snap.Tool = pev.Tool
				snap.Findings = findings
				snap.Status = artifact.FINDING_SNAPSHOT_SUCCEEDED
				for idx := range snap.Findings {
					snap.Findings[idx].Code = ""
				}
				if err := db.Save(snap).Error; err != nil {
					return nil, err
				}
				if err := i.recordFindingFirstSeen(ctx, snap, snap.RecordedAt); err != nil && i.log != nil {
					i.log.Warn().Err(err).Str("evidence_id", snap.EvidenceId).Msg("record finding first seen failed")
				}
				return snap, nil
			}
		}
		if perr != nil && perr != gorm.ErrRecordNotFound {
			return nil, perr
		}
	}

	// 兼容 fallback：未运行 finding normalizer Job 的旧证据仍读报告。
	body, _, _, _, reportErr := i.OpenEvidenceReport(ctx, evidenceID)
	if reportErr != nil {
		snap.Status = artifact.FINDING_SNAPSHOT_ERROR
		snap.Error = truncateSnapshotError(reportErr)
		snap.Findings = []artifact.Finding{}
		if err := db.Save(snap).Error; err != nil {
			return nil, err
		}
		return snap, nil
	}
	defer body.Close()

	raw, readErr := io.ReadAll(io.LimitReader(body, findingReportMaxBytes))
	if readErr != nil {
		snap.Status = artifact.FINDING_SNAPSHOT_ERROR
		snap.Error = "read evidence report: " + truncateSnapshotError(readErr)
		snap.Findings = []artifact.Finding{}
		if err := db.Save(snap).Error; err != nil {
			return nil, err
		}
		return snap, nil
	}
	findings, ok := artifact.ParseFindingsReport(row.Kind, row.Meta.Tool, string(raw))
	if !ok {
		snap.Status = artifact.FINDING_SNAPSHOT_UNSUPPORTED
		snap.Error = "report has no parseable sast/sca findings data"
		snap.Findings = []artifact.Finding{}
		if err := db.Save(snap).Error; err != nil {
			return nil, err
		}
		return snap, nil
	}
	for idx := range findings {
		findings[idx].Code = "" // 不持久化源码片段，只存指纹与定位元数据。
	}
	snap.Status = artifact.FINDING_SNAPSHOT_SUCCEEDED
	snap.Findings = findings
	if err := db.Save(snap).Error; err != nil {
		return nil, err
	}
	if err := i.recordFindingFirstSeen(ctx, snap, snap.RecordedAt); err != nil && i.log != nil {
		i.log.Warn().Err(err).Str("evidence_id", snap.EvidenceId).Msg("record finding first seen failed")
	}
	return snap, nil
}

func truncateSnapshotError(err error) string {
	if err == nil {
		return ""
	}
	s := strings.TrimSpace(err.Error())
	if len(s) > 700 {
		s = s[:700]
	}
	return s
}
