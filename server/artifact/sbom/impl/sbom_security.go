package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactassessment "github.com/infraboard/shipdeck/server/artifact/assessment"
)

// QueryArtifactSBOMSecurity 组合现有 SBOM 组件索引、最新 finding snapshot 与 SBOM evidence hash。
// 只读；不懒创建 snapshot。没有 snapshot 时显式返回 unassessed，不能把无匹配当作安全。
func (i *ServiceImpl) QueryArtifactSBOMSecurity(
	ctx context.Context,
	in *artifact.QueryArtifactSBOMSecurityRequest,
) (*artifact.ArtifactSBOMSecurityView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var art artifact.AppArtifact
	if err := db.Where("namespace = ? AND id = ?", in.Namespace, in.ArtifactId).First(&art).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
		}
		return nil, err
	}
	hits, err := i.QuerySBOMComponents(ctx, &artifact.QuerySBOMComponentsRequest{
		Namespace: in.Namespace, ArtifactId: art.Id, Limit: 500,
	})
	if err != nil {
		return nil, err
	}

	view := &artifact.ArtifactSBOMSecurityView{
		ArtifactId: art.Id, Digest: art.Digest, ComponentCount: hits.Total,
		Components: make([]*artifact.ArtifactSBOMComponentSecurity, 0, len(hits.Items)),
		Warnings:   make([]string, 0, 4),
	}
	if hits.Total > len(hits.Items) {
		view.Warnings = append(view.Warnings,
			"SBOM 组件超过当前返回上限 500 条，安全结论仅覆盖返回的组件")
	}

	// 最新 SBOM evidence 的原始内容 hash（没有绑定值就明说缺失，不伪造）。
	var sbomEv artifact.SbomEvidence
	if err := db.Where("namespace = ? AND artifact_id = ? AND status = ?", in.Namespace, art.Id, artifact.EVIDENCE_STATUS_SUCCEEDED).
		Order("recorded_at DESC").First(&sbomEv).Error; err == nil {
		view.SBOMEvidenceId = sbomEv.Id
		view.Format = sbomEv.Format
		view.SBOMSha256 = sbomEv.SBOMSha256
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 每种成功 snapshot kind 只取最新一条；旧快照不用于“当前”结论。
	var snapshots []artifact.ArtifactFindingSnapshot
	if err := db.Where("namespace = ? AND artifact_id = ? AND status = ? AND kind IN ?",
		in.Namespace, art.Id, artifact.FINDING_SNAPSHOT_SUCCEEDED,
		[]artifact.EVIDENCE_KIND{artifact.EVIDENCE_SCA, artifact.EVIDENCE_IMAGE_SCAN}).
		Order("recorded_at DESC, indexed_at DESC").Find(&snapshots).Error; err != nil {
		return nil, err
	}
	latestByKind := map[artifact.EVIDENCE_KIND]artifact.ArtifactFindingSnapshot{}
	for _, snap := range snapshots {
		if _, ok := latestByKind[snap.Kind]; !ok {
			latestByKind[snap.Kind] = snap
		}
	}
	latest := make([]artifact.ArtifactFindingSnapshot, 0, len(latestByKind))
	for _, kind := range []artifact.EVIDENCE_KIND{artifact.EVIDENCE_IMAGE_SCAN, artifact.EVIDENCE_SCA} {
		if snap, ok := latestByKind[kind]; ok {
			latest = append(latest, snap)
			view.FindingSnapshots = append(view.FindingSnapshots, &artifact.SBOMFindingSnapshotRef{
				EvidenceId: snap.EvidenceId, Kind: snap.Kind, Tool: snap.Tool, RecordedAt: snap.RecordedAt,
			})
		}
	}

	now := time.Now()
	// 通过 Assessment 子域 Service 读取人工安全评估；SBOM 不直接读 disposition 表。
	dispositionSet, err := artifactassessment.GetService().QuerySBOMDispositions(ctx, &artifact.QuerySBOMDispositionsRequest{
		Namespace: in.Namespace, ArtifactId: art.Id,
	})
	if err != nil {
		return nil, err
	}
	dispositions := dispositionSet.Items
	dispositionByFinding := map[string]*artifact.ArtifactSBOMFindingDisposition{}
	for idx := range dispositions {
		if _, ok := dispositionByFinding[dispositions[idx].FindingFingerprint]; !ok {
			dispositionByFinding[dispositions[idx].FindingFingerprint] = dispositions[idx]
		}
	}

	componentValues := make([]artifact.SBOMComponent, 0, len(hits.Items))
	for _, hit := range hits.Items {
		c := artifact.ArtifactSBOMComponentSecurity{SBOMComponent: hit.SBOMComponent}
		seenFinding := map[string]struct{}{}
		rawFindings := make([]artifact.Finding, 0)
		for _, snap := range latest {
			for _, f := range snap.Findings {
				if !artifact.FindingMatchesSBOMComponent(f, hit.SBOMComponent) {
					continue
				}
				key := f.Fingerprint + "\x00" + string(f.Kind) + "\x00" + f.RuleId + "\x00" + f.InstalledVersion
				if _, ok := seenFinding[key]; ok {
					continue
				}
				seenFinding[key] = struct{}{}
				rawFindings = append(rawFindings, f)
				fv := artifact.ArtifactSBOMFindingView{Finding: f}
				fv.EffectiveVerdict, _ = artifact.SBOMVerdictForFindings([]artifact.Finding{f})
				if disp := dispositionByFinding[f.Fingerprint]; disp != nil {
					d := *disp
					fv.Disposition = &d
					if disp.IsActive(now) {
						fv.EffectiveVerdict = string(disp.Decision)
					}
				}
				c.Findings = append(c.Findings, fv)
			}
		}
		if len(latest) == 0 {
			c.Verdict = artifact.SBOM_COMPONENT_VERDICT_UNASSESSED
		} else {
			c.Verdict, c.HighestSeverity = artifact.SBOMVerdictForFindings(rawFindings)
		}
		c.EffectiveVerdict = effectiveSBOMComponentVerdict(c.Verdict, c.Findings)
		view.Summary.Total++
		switch c.Verdict {
		case artifact.SBOM_COMPONENT_VERDICT_VULNERABLE:
			view.Summary.Vulnerable++
		case artifact.SBOM_COMPONENT_VERDICT_ATTENTION:
			view.Summary.Attention++
		case artifact.SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING:
			view.Summary.NoKnownFinding++
		default:
			view.Summary.Unassessed++
		}
		view.Components = append(view.Components, &c)
		componentValues = append(componentValues, hit.SBOMComponent)
	}
	view.ComponentsSha256 = artifact.SBOMComponentsSHA256(componentValues)

	switch {
	case view.Summary.Total == 0:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_NO_COMPONENTS
	case len(latest) == 0:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_UNASSESSED
	case view.Summary.Vulnerable > 0:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_VULNERABLE
	case view.Summary.Attention > 0:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_ATTENTION
	case view.Summary.Unassessed > 0:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_PARTIALLY_ASSESSED
	default:
		view.Conclusion = artifact.SBOM_VIEW_CONCLUSION_NO_KNOWN_FINDING
	}
	if len(latest) == 0 {
		view.Warnings = append(view.Warnings,
			"没有成功的 SCA/image_scan finding snapshot，组件安全结论均为未评估；无结果不代表安全")
	} else {
		view.Warnings = append(view.Warnings,
			"安全结论仅基于最新 SCA/image_scan finding snapshot 的 package/version 匹配；未发现不代表无漏洞")
	}
	if view.SBOMSha256 == "" {
		view.Warnings = append(view.Warnings,
			"SBOM 未绑定 sbom_sha256；无法校验原报告内容是否被替换")
	}
	sort.Slice(view.Components, func(a, b int) bool {
		ca, cb := view.Components[a], view.Components[b]
		return strings.Join([]string{ca.Name, ca.Version, ca.Purl}, "\x00") <
			strings.Join([]string{cb.Name, cb.Version, cb.Purl}, "\x00")
	})
	return view, nil
}

// effectiveSBOMComponentVerdict 在保留原始 verdict 的同时计算处置后的聚合结论。
// 仅 active 的 disposition 会影响 finding 的 EffectiveVerdict；pending/expired/revoked 不生效。
func effectiveSBOMComponentVerdict(raw string, findings []artifact.ArtifactSBOMFindingView) string {
	if raw == artifact.SBOM_COMPONENT_VERDICT_UNASSESSED || raw == artifact.SBOM_COMPONENT_VERDICT_NO_KNOWN_FINDING {
		return raw
	}
	if len(findings) == 0 {
		return raw
	}
	hasAttention, hasWarn, allNotAffected := false, false, true
	for _, f := range findings {
		switch f.EffectiveVerdict {
		case artifact.SBOM_COMPONENT_VERDICT_VULNERABLE:
			return artifact.SBOM_COMPONENT_VERDICT_VULNERABLE
		case artifact.SBOM_COMPONENT_VERDICT_ATTENTION:
			hasAttention = true
		case artifact.SBOM_COMPONENT_VERDICT_WARN:
			hasWarn = true
		case artifact.SBOM_COMPONENT_VERDICT_NOT_AFFECTED:
		default:
			hasAttention = true
		}
		if f.EffectiveVerdict != artifact.SBOM_COMPONENT_VERDICT_NOT_AFFECTED {
			allNotAffected = false
		}
	}
	if hasAttention {
		return artifact.SBOM_COMPONENT_VERDICT_ATTENTION
	}
	if hasWarn {
		return artifact.SBOM_COMPONENT_VERDICT_WARN
	}
	if allNotAffected {
		return artifact.SBOM_COMPONENT_VERDICT_NOT_AFFECTED
	}
	return raw
}
