package impl

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

const sbomReportMaxBytes = 12 << 20

// IndexArtifactSBOM 读取制品最新成功 sbom evidence 的报告，重建该制品的组件索引。
// 它只替换已成功解析的索引；解析失败时保留旧索引并返回 error。
func (i *ArtifactServiceImpl) IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	art, err := i.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
		ArtifactId: in.ArtifactId,
		Namespace:  in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	// 插件优先：Job 插件按 schema 提交归一化 components；核心不再要求读原报告解析。
	var pluginEv artifact.PluginEvidence
	perr := datasource.DBFromCtx(ctx).
		Where("artifact_id = ? AND schema = ? AND status = ?", art.Id, artifact.SBOMComponentsSchema, artifact.EVIDENCE_STATUS_SUCCEEDED).
		Order("recorded_at DESC").First(&pluginEv).Error
	if perr == nil {
		if components, ok := artifact.SBOMComponentsFromPluginMetrics(pluginEv.Metrics); ok {
			return i.replaceSBOMComponents(ctx, art, pluginEv.Id, components)
		}
	}
	if perr != nil && perr != gorm.ErrRecordNotFound {
		return nil, perr
	}

	bundle, err := i.ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: art.Id,
		Namespace:  art.Namespace,
	})
	if err != nil {
		return nil, err
	}
	ev := bundle.Latest[string(artifact.EVIDENCE_SBOM)]
	if ev == nil || ev.Status != artifact.EVIDENCE_STATUS_SUCCEEDED {
		return nil, exception.NewBadRequest("artifact has no successful sbom evidence")
	}

	body, _, _, _, err := i.OpenEvidenceReport(ctx, ev.Id)
	if err != nil {
		return nil, exception.NewBadRequest("open sbom report: %s", err.Error())
	}
	defer body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(body, sbomReportMaxBytes))
	if readErr != nil {
		return nil, exception.NewInternalServerError("read sbom report: %s", readErr.Error())
	}
	components, ok := artifact.ParseSBOMComponents(string(raw))
	if !ok {
		return nil, exception.NewBadRequest("sbom report has no parseable components; need sbom-data, CycloneDX or SPDX JSON")
	}

	return i.replaceSBOMComponents(ctx, art, ev.Id, components)
}

// replaceSBOMComponents 在事务里替换某制品的组件索引；调用方已经确认 components 解析成功。
func (i *ArtifactServiceImpl) replaceSBOMComponents(ctx context.Context, art *artifact.AppArtifact, evidenceID string, components []artifact.SBOMComponent) (*artifact.SBOMIndexResult, error) {
	now := time.Now()
	rows := make([]*artifact.ArtifactSBOMComponent, 0, len(components))
	for _, c := range components {
		rows = append(rows, &artifact.ArtifactSBOMComponent{
			Id:            uuid.NewString(),
			Namespace:     art.Namespace,
			ServiceId:     art.ServiceId,
			EnvironmentId: art.EnvironmentId,
			ArtifactId:    art.Id,
			Digest:        art.Digest,
			EvidenceId:    evidenceID,
			ComponentName: c.Name,
			Version:       c.Version,
			Type:          c.Type,
			Purl:          c.Purl,
			Supplier:      c.Supplier,
			Hashes:        c.Hashes,
			IndexedAt:     now,
		})
	}
	err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("artifact_id = ?", art.Id).Delete(&artifact.ArtifactSBOMComponent{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.CreateInBatches(rows, 200).Error
	})
	if err != nil {
		return nil, err
	}
	return &artifact.SBOMIndexResult{ArtifactId: art.Id, EvidenceId: evidenceID, ComponentCount: len(rows)}, nil
}

func (i *ArtifactServiceImpl) QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	q := db.Model(&artifact.ArtifactSBOMComponent{}).Where("namespace = ?", in.Namespace)
	if in.Name != "" {
		q = q.Where("component_name = ?", in.Name)
	}
	if in.Version != "" {
		q = q.Where("version = ?", in.Version)
	}
	if in.Purl != "" {
		q = q.Where("purl = ?", in.Purl)
	}
	if in.ServiceId != "" {
		q = q.Where("service_id = ?", in.ServiceId)
	}
	if in.EnvironmentId != "" {
		q = q.Where("environment_id = ?", in.EnvironmentId)
	}
	if in.ArtifactId != "" {
		q = q.Where("artifact_id = ?", in.ArtifactId)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	rows := make([]*artifact.ArtifactSBOMComponent, 0)
	if err := q.Session(&gorm.Session{}).
		Order("component_name ASC, version ASC, artifact_id ASC").
		Limit(in.Limit).Find(&rows).Error; err != nil {
		return nil, err
	}

	artifactIDs := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for _, row := range rows {
		if !seen[row.ArtifactId] {
			seen[row.ArtifactId] = true
			artifactIDs = append(artifactIDs, row.ArtifactId)
		}
	}
	arts := make(map[string]*artifact.AppArtifact)
	if len(artifactIDs) > 0 {
		var list []*artifact.AppArtifact
		if err := db.Where("id IN ?", artifactIDs).Find(&list).Error; err != nil {
			return nil, err
		}
		for _, a := range list {
			arts[a.Id] = a
		}
	}

	items := make([]*artifact.SBOMComponentHit, 0, len(rows))
	for _, row := range rows {
		hit := &artifact.SBOMComponentHit{
			ArtifactId:    row.ArtifactId,
			Digest:        row.Digest,
			ServiceId:     row.ServiceId,
			EnvironmentId: row.EnvironmentId,
			Namespace:     row.Namespace,
			EvidenceId:    row.EvidenceId,
			SBOMComponent: artifact.SBOMComponent{
				Name:     row.ComponentName,
				Version:  row.Version,
				Type:     row.Type,
				Purl:     row.Purl,
				Supplier: row.Supplier,
				Hashes:   row.Hashes,
			},
		}
		if a := arts[row.ArtifactId]; a != nil {
			hit.ArtifactName = a.Name
			hit.Repository = a.Repository
			hit.Tag = a.Tag
		}
		items = append(items, hit)
	}
	return &artifact.SBOMComponentHitSet{Total: int(total), Items: items}, nil
}
