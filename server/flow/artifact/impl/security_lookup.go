package impl

import (
	"context"
	"sort"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"

	"github.com/infraboard/shipdeck/server/flow/artifact"
)

// QueryArtifactsByVulnerability 只读查询已成功索引的 finding snapshot。
// 注意：不会懒生成 snapshot，未索引的 evidence 不会出现在结果中（由 API 响应 warning 明示）。
func (i *ArtifactServiceImpl) QueryArtifactsByVulnerability(
	ctx context.Context,
	in *artifact.QueryArtifactsByVulnerabilityRequest,
) (*artifact.ArtifactVulnerabilityMatchSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var snapshots []artifact.ArtifactFindingSnapshot
	if err := db.Where(
		"namespace = ? AND status = ? AND kind IN ?",
		in.Namespace, artifact.FINDING_SNAPSHOT_SUCCEEDED,
		[]artifact.EVIDENCE_KIND{artifact.EVIDENCE_SCA, artifact.EVIDENCE_IMAGE_SCAN},
	).Order("indexed_at DESC").Find(&snapshots).Error; err != nil {
		return nil, err
	}

	matches := make(map[string]*artifact.ArtifactVulnerabilityMatch)
	for _, snapshot := range snapshots {
		if _, exists := matches[snapshot.ArtifactId]; exists {
			continue
		}
		hit := false
		for _, finding := range snapshot.Findings {
			if artifact.FindingMatchesVulnerability(finding, in.VulnerabilityId) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		matches[snapshot.ArtifactId] = &artifact.ArtifactVulnerabilityMatch{
			ArtifactId:    snapshot.ArtifactId,
			ServiceId:     snapshot.ServiceId,
			EnvironmentId: snapshot.EnvironmentId,
			EvidenceId:    snapshot.EvidenceId,
			EvidenceKind:  snapshot.Kind,
			Tool:          snapshot.Tool,
		}
	}
	if len(matches) == 0 {
		return &artifact.ArtifactVulnerabilityMatchSet{Items: []*artifact.ArtifactVulnerabilityMatch{}}, nil
	}

	ids := make([]string, 0, len(matches))
	for id := range matches {
		ids = append(ids, id)
	}
	var artifacts []*artifact.AppArtifact
	if err := db.Where("namespace = ? AND id IN ?", in.Namespace, ids).Find(&artifacts).Error; err != nil {
		return nil, err
	}
	for _, art := range artifacts {
		if match := matches[art.Id]; match != nil {
			match.Digest = art.Digest
			if match.ServiceId == "" {
				match.ServiceId = art.ServiceId
			}
			if match.EnvironmentId == "" {
				match.EnvironmentId = art.EnvironmentId
			}
		}
	}
	items := make([]*artifact.ArtifactVulnerabilityMatch, 0, len(matches))
	for _, match := range matches {
		items = append(items, match)
	}
	sort.Slice(items, func(a, b int) bool { return items[a].ArtifactId < items[b].ArtifactId })
	return &artifact.ArtifactVulnerabilityMatchSet{Total: len(items), Items: items}, nil
}
