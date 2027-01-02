package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// IndexArtifactSBOM 读取制品最新成功 sbom evidence 的报告，重建该制品的组件索引。
// 它只替换已成功解析的索引；解析失败时保留旧索引并返回 error。
func (i *ServiceImpl) IndexArtifactSBOM(ctx context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var art artifact.AppArtifact
	aq := db.Where("id = ?", in.ArtifactId)
	if in.Namespace != "" {
		aq = aq.Where("namespace = ?", in.Namespace)
	}
	if err := aq.First(&art).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
		}
		return nil, err
	}
	var pluginEv artifact.PluginEvidence
	perr := db.Where("artifact_id = ? AND `schema` = ? AND status = ?", art.Id, artifact.SBOMComponentsSchema, artifact.EVIDENCE_STATUS_SUCCEEDED).
		Order("recorded_at DESC").First(&pluginEv).Error
	if perr == gorm.ErrRecordNotFound {
		return nil, exception.NewBadRequest("no successful SBOM components plugin evidence; register manifest and run the shipdeck-sbom-components Job first")
	}
	if perr != nil {
		return nil, perr
	}
	components, ok := artifact.SBOMComponentsFromPluginMetrics(pluginEv.Metrics)
	if !ok {
		return nil, exception.NewBadRequest("SBOM components plugin evidence has no valid components metric")
	}
	return i.replaceSBOMComponents(ctx, &art, pluginEv.Id, components)
}

// normalizeSBOMComponentList trims fields and deduplicates by canonical identity.
// Same identity within one artifact becomes one component link; hashes are unioned.
func normalizeSBOMComponentList(components []artifact.SBOMComponent) []artifact.SBOMComponent {
	out := make([]artifact.SBOMComponent, 0, len(components))
	index := map[string]int{}
	for _, raw := range components {
		c := raw
		c.Name = strings.TrimSpace(c.Name)
		c.Version = strings.TrimSpace(c.Version)
		c.Type = strings.TrimSpace(c.Type)
		c.Purl = strings.TrimSpace(c.Purl)
		c.Supplier = strings.TrimSpace(c.Supplier)
		if c.Name == "" {
			continue
		}
		identity := artifact.SBOMComponentIdentityHash(c)
		if idx, ok := index[identity]; ok {
			out[idx].Hashes = mergeSBOMHashes(out[idx].Hashes, c.Hashes)
			if out[idx].Supplier == "" {
				out[idx].Supplier = c.Supplier
			}
			continue
		}
		c.Hashes = mergeSBOMHashes(nil, c.Hashes)
		index[identity] = len(out)
		out = append(out, c)
	}
	return out
}

func mergeSBOMHashes(a, b []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(a)+len(b))
	for _, h := range append(append([]string{}, a...), b...) {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		if _, ok := seen[h]; ok {
			continue
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// replaceSBOMComponents 在事务里 upsert 组件主数据，并重建该 artifact 的关联。
func (i *ServiceImpl) replaceSBOMComponents(ctx context.Context, art *artifact.AppArtifact, evidenceID string, components []artifact.SBOMComponent) (*artifact.SBOMIndexResult, error) {
	unique := normalizeSBOMComponentList(components)
	now := time.Now()
	db := datasource.DBFromCtx(ctx)
	hashes := make([]string, 0, len(unique))
	for _, c := range unique {
		hashes = append(hashes, artifact.SBOMComponentIdentityHash(c))
	}
	mastersByHash := map[string]*artifact.SBOMComponentMaster{}

	err := db.Transaction(func(tx *gorm.DB) error {
		if len(hashes) > 0 {
			var existing []*artifact.SBOMComponentMaster
			if err := tx.Where("identity_hash IN ?", hashes).Find(&existing).Error; err != nil {
				return err
			}
			for _, m := range existing {
				mastersByHash[m.IdentityHash] = m
			}
		}
		newMasters := make([]*artifact.SBOMComponentMaster, 0)
		for idx, c := range unique {
			h := hashes[idx]
			if _, ok := mastersByHash[h]; ok {
				continue
			}
			m := &artifact.SBOMComponentMaster{
				Id: uuid.NewString(), IdentityHash: h, Purl: c.Purl, Name: c.Name, Version: c.Version,
				Type: c.Type, Supplier: c.Supplier, Hashes: c.Hashes, FirstSeenAt: now, LastSeenAt: now,
				CreateAt: now, UpdateAt: now,
			}
			mastersByHash[h] = m
			newMasters = append(newMasters, m)
		}
		if len(newMasters) > 0 {
			if err := tx.CreateInBatches(newMasters, 200).Error; err != nil {
				return err
			}
		}
		if len(hashes) > 0 {
			if err := tx.Model(&artifact.SBOMComponentMaster{}).Where("identity_hash IN ?", hashes).
				Updates(map[string]any{"last_seen_at": now, "update_at": now}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("artifact_id = ?", art.Id).Delete(&artifact.ArtifactSBOMComponentLink{}).Error; err != nil {
			return err
		}
		if len(unique) == 0 {
			return nil
		}
		links := make([]*artifact.ArtifactSBOMComponentLink, 0, len(unique))
		for idx := range unique {
			links = append(links, &artifact.ArtifactSBOMComponentLink{
				Id: uuid.NewString(), Namespace: art.Namespace, ArtifactId: art.Id, ArtifactDigest: art.Digest,
				ComponentId: mastersByHash[hashes[idx]].Id, EvidenceId: evidenceID, IndexedAt: now,
			})
		}
		return tx.CreateInBatches(links, 200).Error
	})
	if err != nil {
		return nil, err
	}
	return &artifact.SBOMIndexResult{ArtifactId: art.Id, EvidenceId: evidenceID, ComponentCount: len(unique)}, nil
}

type sbomComponentJoinRow struct {
	// ComponentId：规范化组件主数据 Id。
	ComponentId string `gorm:"column:component_id"`
	// Namespace：所属空间 code。
	Namespace string `gorm:"column:namespace"`
	// ArtifactId：所属 artifact Id。
	ArtifactId string `gorm:"column:artifact_id"`
	// ArtifactDigest：所属 artifact 的 digest。
	ArtifactDigest string `gorm:"column:artifact_digest"`
	// EvidenceId：关联的 evidence Id。
	EvidenceId string `gorm:"column:evidence_id"`
	// ComponentName：组件名称。
	ComponentName string `gorm:"column:component_name"`
	// Version：版本。
	Version string `gorm:"column:version"`
	// Type：类型。
	Type string `gorm:"column:type"`
	// Purl：Package URL。
	Purl string `gorm:"column:purl"`
	// Supplier：供应商。
	Supplier string `gorm:"column:supplier"`
	// Hashes：组件哈希列表。
	Hashes []string `gorm:"column:hashes;serializer:json"`
	// ArtifactName：制品名称。
	ArtifactName string `gorm:"column:artifact_name"`
	// Repository：制品仓库路径。
	Repository string `gorm:"column:repository"`
	// Tag：镜像 tag / 版本标签。
	Tag string `gorm:"column:tag"`
	// ServiceId：服务 Id。
	ServiceId string `gorm:"column:service_id"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `gorm:"column:environment_id"`
}

// QuerySBOMComponents 按名称、版本、purl、artifact 等条件查询 SBOM 组件命中。
func (i *ServiceImpl) QuerySBOMComponents(ctx context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	q := db.Table("mflow_artifact_sbom_component_links AS l").
		Joins("JOIN mflow_sbom_components AS c ON c.id = l.component_id").
		Joins("JOIN mflow_app_artifacts AS a ON a.id = l.artifact_id AND a.namespace = l.namespace").
		Where("l.namespace = ?", in.Namespace)
	if in.Name != "" {
		q = q.Where("c.name = ?", in.Name)
	}
	if in.Version != "" {
		q = q.Where("c.version = ?", in.Version)
	}
	if in.Purl != "" {
		q = q.Where("c.purl = ?", in.Purl)
	}
	if in.ServiceId != "" {
		q = q.Where("a.service_id = ?", in.ServiceId)
	}
	if in.EnvironmentId != "" {
		q = q.Where("a.environment_id = ?", in.EnvironmentId)
	}
	if in.ArtifactId != "" {
		q = q.Where("l.artifact_id = ?", in.ArtifactId)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	rows := make([]sbomComponentJoinRow, 0)
	if err := q.Session(&gorm.Session{}).
		Select(`l.namespace, l.artifact_id, l.artifact_digest, l.evidence_id,
			c.id AS component_id, c.name AS component_name, c.version, c.type, c.purl, c.supplier, c.hashes,
			a.name AS artifact_name, a.repository, a.tag, a.service_id, a.environment_id`).
		Order("c.name ASC, c.version ASC, l.artifact_id ASC").
		Limit(in.Limit).Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]*artifact.SBOMComponentHit, 0, len(rows))
	for _, r := range rows {
		items = append(items, &artifact.SBOMComponentHit{
			ComponentId: r.ComponentId,
			ArtifactId:  r.ArtifactId, ArtifactName: r.ArtifactName, Digest: r.ArtifactDigest,
			Repository: r.Repository, Tag: r.Tag, ServiceId: r.ServiceId, EnvironmentId: r.EnvironmentId,
			Namespace: r.Namespace, EvidenceId: r.EvidenceId,
			SBOMComponent: artifact.SBOMComponent{
				Name: r.ComponentName, Version: r.Version, Type: r.Type, Purl: r.Purl, Supplier: r.Supplier, Hashes: r.Hashes,
			},
		})
	}
	return &artifact.SBOMComponentHitSet{Total: int(total), Items: items}, nil
}

// BackfillLegacySBOMComponents migrates legacy artifact×component rows into
// canonical component master + link rows once per artifact. It is idempotent:
// artifacts that already have normalized links are skipped.
func BackfillLegacySBOMComponents(ctx context.Context) error {
	db := datasource.DBFromCtx(ctx)
	var legacy []*artifact.ArtifactSBOMComponent
	if err := db.Where("artifact_id <> ''").Find(&legacy).Error; err != nil {
		return err
	}
	if len(legacy) == 0 {
		return nil
	}
	artifactIDs := make([]string, 0)
	seenArtifact := map[string]struct{}{}
	for _, row := range legacy {
		if _, ok := seenArtifact[row.ArtifactId]; !ok {
			seenArtifact[row.ArtifactId] = struct{}{}
			artifactIDs = append(artifactIDs, row.ArtifactId)
		}
	}
	var linkedIDs []string
	if err := db.Model(&artifact.ArtifactSBOMComponentLink{}).
		Where("artifact_id IN ?", artifactIDs).Distinct().Pluck("artifact_id", &linkedIDs).Error; err != nil {
		return err
	}
	already := map[string]struct{}{}
	for _, id := range linkedIDs {
		already[id] = struct{}{}
	}
	missing := make([]string, 0)
	for _, id := range artifactIDs {
		if _, ok := already[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	var arts []*artifact.AppArtifact
	if err := db.Where("id IN ?", missing).Find(&arts).Error; err != nil {
		return err
	}
	artByID := map[string]*artifact.AppArtifact{}
	for _, art := range arts {
		artByID[art.Id] = art
	}
	group := map[string][]artifact.SBOMComponent{}
	evidence := map[string]string{}
	for _, row := range legacy {
		if _, ok := artByID[row.ArtifactId]; !ok {
			continue
		}
		group[row.ArtifactId] = append(group[row.ArtifactId], artifact.SBOMComponent{
			Name: row.ComponentName, Version: row.Version, Type: row.Type, Purl: row.Purl,
			Supplier: row.Supplier, Hashes: row.Hashes,
		})
		if evidence[row.ArtifactId] == "" {
			evidence[row.ArtifactId] = row.EvidenceId
		}
	}
	svc := &ServiceImpl{}
	for _, id := range missing {
		art := artByID[id]
		if art == nil {
			continue
		}
		if _, err := svc.replaceSBOMComponents(ctx, art, evidence[id], group[id]); err != nil {
			return err
		}
	}
	return nil
}
