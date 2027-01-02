package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *ArtifactServiceImpl) ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := i.bindReportEvidenceScope(ctx, in); err != nil {
		return nil, err
	}
	if in.Kind == artifact.EVIDENCE_PLUGIN {
		if err := i.validatePluginEvidence(ctx, in); err != nil {
			return nil, err
		}
	}
	if in.Kind == artifact.EVIDENCE_PROVENANCE {
		if in.SubjectDigest == "" {
			in.SubjectDigest = in.Digest
		}
		if in.SubjectDigest != "" && in.Digest != "" && in.SubjectDigest != in.Digest {
			return nil, exception.NewBadRequest("provenance subject_digest does not match artifact digest")
		}
	}

	db := datasource.DBFromCtx(ctx)
	switch in.Kind {
	case artifact.EVIDENCE_UNIT_TEST:
		row := &artifact.UnitTestEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Total, row.Passed, row.Failed, row.Skipped = in.Total, in.Passed, in.Failed, in.Skipped
		row.PassRate, row.DurationMs = in.PassRate, in.DurationMs
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeUnitTest(row), in.Reports)
	case artifact.EVIDENCE_COVERAGE:
		row := &artifact.CoverageEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.LineRate, row.BranchRate, row.DiffRate = in.LineRate, in.BranchRate, in.DiffRate
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeCoverage(row), in.Reports)
	case artifact.EVIDENCE_CODE_QUALITY:
		row := &artifact.CodeQualityEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Score, row.Rating, row.GateStatus = in.Score, in.Rating, in.GateStatus
		row.SmellCount, row.DuplicationPct, row.Dimensions = in.SmellCount, in.DuplicationPct, in.Dimensions
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeCodeQuality(row), in.Reports)
	case artifact.EVIDENCE_SAST:
		row := &artifact.SastEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Critical, row.High, row.Medium, row.Low = in.Critical, in.High, in.Medium, in.Low
		row.FindingsCount = in.FindingsCount
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeSast(row), in.Reports)
	case artifact.EVIDENCE_SCA:
		row := &artifact.ScaEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Critical, row.High, row.Medium, row.Low = in.Critical, in.High, in.Medium, in.Low
		row.ComponentCount = in.ComponentCount
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeSca(row), in.Reports)
	case artifact.EVIDENCE_IMAGE_SCAN:
		row := &artifact.ImageScanEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Critical, row.High, row.Medium, row.Low = in.Critical, in.High, in.Medium, in.Low
		row.TargetImage = in.TargetImage
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeImageScan(row), in.Reports)
	case artifact.EVIDENCE_SBOM:
		row := &artifact.SbomEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Format = in.Format
		row.ComponentCount = in.ComponentCount
		row.SBOMSha256 = in.SBOMSha256
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeSbom(row), in.Reports)
	case artifact.EVIDENCE_SIGNATURE:
		row := &artifact.SignatureEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Scheme, row.Identity = in.Scheme, in.Identity
		if in.Verified != nil {
			row.Verified = *in.Verified
		}
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeSignature(row), in.Reports)
	case artifact.EVIDENCE_PROVENANCE:
		row := &artifact.ProvenanceEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.SubjectDigest, row.PredicateType = in.SubjectDigest, in.PredicateType
		row.BuilderId, row.BuildType = in.BuilderId, in.BuildType
		row.Materials = in.Materials
		if in.Verified != nil {
			row.Verified = *in.Verified
		}
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeProvenance(row), in.Reports)
	case artifact.EVIDENCE_IAC_PLAN:
		row := &artifact.IacPlanEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.Critical, row.High, row.Medium, row.Low = in.Critical, in.High, in.Medium, in.Low
		row.FindingsCount, row.PlanDigest, row.Target = in.FindingsCount, in.PlanDigest, in.Target
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeIacPlan(row), in.Reports)
	case artifact.EVIDENCE_PLUGIN:
		row := &artifact.PluginEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.PluginName, row.PluginVersion = in.PluginName, in.PluginVersion
		row.Schema, row.Metrics, row.FindingsRef = in.Schema, in.PluginMetrics, in.FindingsRef
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		out, err := finishEvidence(db, summarizePluginEvidence(row), in.Reports)
		if err == nil && in.Schema == artifact.SBOMComponentsSchema && row.ArtifactId != "" {
			if _, ierr := i.IndexArtifactSBOM(ctx, &artifact.IndexArtifactSBOMRequest{
				ArtifactId: row.ArtifactId,
				Namespace:  row.Namespace,
			}); ierr != nil && i.log != nil {
				i.log.Warn().Err(ierr).Str("artifact_id", row.ArtifactId).Msg("index sbom components from plugin evidence failed")
			}
		}
		return out, err
	case artifact.EVIDENCE_MISC:
		row := &artifact.MiscEvidence{}
		in.ApplyMeta(&row.EvidenceMeta)
		row.MiscKind, row.Title, row.Payload = in.MiscKind, in.Title, in.Payload
		if err := upsertEvidence(db, row, row.Id, in.IdempotencyKey, in.Reports); err != nil {
			return nil, err
		}
		return finishEvidence(db, summarizeMisc(row), in.Reports)
	default:
		return nil, exception.NewBadRequest("unsupported kind")
	}
}

func upsertEvidence(db *gorm.DB, row any, evidenceID, idempotencyKey string, reports []artifact.EvidenceReportInput) error {
	key := strings.TrimSpace(idempotencyKey)
	evidenceID = strings.TrimSpace(evidenceID)
	return db.Transaction(func(tx *gorm.DB) error {
		if key != "" {
			table := ""
			if namer, ok := row.(interface{ TableName() string }); ok {
				table = strings.TrimSpace(namer.TableName())
			}
			if !safeEvidenceTable(table) {
				return exception.NewBadRequest("evidence table missing")
			}
			// 不用 Model(row)：row 已带新主键，GORM 会把它并进 WHERE，旧行和旧报告删不掉。
			var oldIDs []string
			if err := tx.Table(table).Where("idempotency_key = ?", key).Pluck("id", &oldIDs).Error; err != nil {
				return err
			}
			if err := tx.Exec("DELETE FROM `"+table+"` WHERE idempotency_key = ?", key).Error; err != nil {
				return err
			}
			if len(oldIDs) > 0 {
				if err := tx.Where("evidence_id IN ?", oldIDs).Delete(&artifact.EvidenceReport{}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Create(row).Error; err != nil {
			return err
		}
		return writeEvidenceReports(tx, evidenceID, reports)
	})
}

func finishEvidence(db *gorm.DB, summary *artifact.EvidenceSummary, _ []artifact.EvidenceReportInput) (*artifact.EvidenceSummary, error) {
	if summary == nil {
		return nil, exception.NewBadRequest("evidence summary missing")
	}
	if err := loadEvidenceReports(db, []*artifact.EvidenceSummary{summary}); err != nil {
		return nil, err
	}
	return summary, nil
}

func safeEvidenceTable(name string) bool {
	if !strings.HasPrefix(name, "mflow_artifact_") || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && r != '_' {
			return false
		}
	}
	return true
}

func writeEvidenceReports(db *gorm.DB, evidenceID string, in []artifact.EvidenceReportInput) error {
	evidenceID = strings.TrimSpace(evidenceID)
	if evidenceID == "" || db == nil {
		return nil
	}
	if err := db.Where("evidence_id = ?", evidenceID).Delete(&artifact.EvidenceReport{}).Error; err != nil {
		return err
	}
	if len(in) == 0 {
		return nil
	}
	rows := make([]artifact.EvidenceReport, 0, len(in))
	for _, rep := range in {
		rows = append(rows, artifact.EvidenceReport{
			Id:         artifact.NewEvidenceReportID(),
			EvidenceId: evidenceID,
			Name:       rep.Name,
			Title:      rep.Title,
			Sort:       rep.Sort,
			RawRef:     rep.RawRef,
		})
	}
	return db.Create(&rows).Error
}

func loadEvidenceReports(db *gorm.DB, items []*artifact.EvidenceSummary) error {
	if db == nil || len(items) == 0 {
		return nil
	}
	ids := make([]string, 0, len(items))
	for _, s := range items {
		if s != nil && s.Id != "" {
			ids = append(ids, s.Id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var rows []artifact.EvidenceReport
	if err := db.Where("evidence_id IN ?", ids).Order("sort_order ASC, name ASC").Find(&rows).Error; err != nil {
		return err
	}
	by := map[string][]artifact.EvidenceReport{}
	for _, row := range rows {
		by[row.EvidenceId] = append(by[row.EvidenceId], row)
	}
	for _, s := range items {
		if s == nil {
			continue
		}
		reps := by[s.Id]
		if len(reps) == 0 {
			if ref := strings.TrimSpace(s.RawRef); ref != "" {
				s.Reports = []artifact.EvidenceReport{{Title: "报告", RawRef: ref}}
			}
			continue
		}
		s.Reports = reps
		s.HasReport = true
		if ref := strings.TrimSpace(reps[0].RawRef); ref != "" {
			s.RawRef = ref
		}
	}
	return nil
}

func (i *ArtifactServiceImpl) ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error) {
	if in == nil || strings.TrimSpace(in.ArtifactId) == "" {
		return nil, exception.NewBadRequest("artifact_id is required")
	}
	art, err := i.DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(in.ArtifactId))
	if err != nil {
		return nil, err
	}
	if in.Namespace != "" && art.Namespace != "" && art.Namespace != in.Namespace {
		return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
	}

	bundle := &artifact.ArtifactEvidenceBundle{
		ArtifactId: art.Id,
		Digest:     art.Digest,
		BuildId:    art.BuildId,
		Latest:     map[string]*artifact.EvidenceSummary{},
		Items:      []*artifact.EvidenceSummary{},
	}

	db := datasource.DBFromCtx(ctx)

	// Latest：每 kind 先取最新 succeeded（不受「最近 N 条任意状态」窗口影响）
	putLatest := func(rows []*artifact.EvidenceSummary) {
		for _, s := range rows {
			if s == nil {
				continue
			}
			key := string(s.Kind)
			if _, ok := bundle.Latest[key]; !ok {
				bundle.Latest[key] = s
			}
		}
	}
	putLatest(listAllEvidenceKinds(db, art, 1, true))
	// 无成功记录时回落任意最新，便于详情展示「证据未成功」
	putLatest(listAllEvidenceKinds(db, art, 1, false))

	if in.History {
		hist := listAllEvidenceKinds(db, art, 20, false)
		bundle.Items = hist
	} else {
		for _, s := range bundle.Latest {
			bundle.Items = append(bundle.Items, s)
		}
	}
	ptrs := make([]*artifact.EvidenceSummary, 0, len(bundle.Items)+len(bundle.Latest))
	seen := map[*artifact.EvidenceSummary]struct{}{}
	add := func(s *artifact.EvidenceSummary) {
		if s == nil {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		ptrs = append(ptrs, s)
	}
	for _, s := range bundle.Items {
		add(s)
	}
	for _, s := range bundle.Latest {
		add(s)
	}
	if err := loadEvidenceReports(db, ptrs); err != nil {
		return nil, err
	}
	return bundle, nil
}

func listAllEvidenceKinds(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	out := []*artifact.EvidenceSummary{}
	out = append(out, listUnitTests(db, art, limit, succeededOnly)...)
	out = append(out, listCoverage(db, art, limit, succeededOnly)...)
	out = append(out, listCodeQuality(db, art, limit, succeededOnly)...)
	out = append(out, listSast(db, art, limit, succeededOnly)...)
	out = append(out, listSca(db, art, limit, succeededOnly)...)
	out = append(out, listImageScan(db, art, limit, succeededOnly)...)
	out = append(out, listSbom(db, art, limit, succeededOnly)...)
	out = append(out, listSignature(db, art, limit, succeededOnly)...)
	out = append(out, listProvenance(db, art, limit, succeededOnly)...)
	out = append(out, listIacPlan(db, art, limit, succeededOnly)...)
	out = append(out, listPluginEvidence(db, art, limit, succeededOnly)...)
	out = append(out, listMisc(db, art, limit, succeededOnly)...)
	return out
}

func scopeByArtifact(db *gorm.DB, art *artifact.AppArtifact) *gorm.DB {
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
	return db.Where("("+strings.Join(parts, " OR ")+")", args...).Order("recorded_at DESC")
}

func scopeEvidence(db *gorm.DB, art *artifact.AppArtifact, succeededOnly bool) *gorm.DB {
	q := scopeByArtifact(db, art)
	if succeededOnly {
		q = q.Where("status = ?", artifact.EVIDENCE_STATUS_SUCCEEDED)
	}
	return q
}

// bindReportEvidenceScope 校验 artifact/service 属于请求 namespace，并回填 digest/build/service。
func (i *ArtifactServiceImpl) bindReportEvidenceScope(ctx context.Context, in *artifact.ReportEvidenceRequest) error {
	if in == nil {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	if aid := strings.TrimSpace(in.ArtifactId); aid != "" {
		art, err := i.DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(aid))
		if err != nil {
			return err
		}
		if in.Namespace != "" && art.Namespace != "" && art.Namespace != in.Namespace {
			return exception.NewNotFound("artifact %s not found", aid)
		}
		if in.Digest != "" && art.Digest != "" && in.Digest != art.Digest {
			return exception.NewBadRequest("digest does not match artifact")
		}
		if in.Digest == "" {
			in.Digest = art.Digest
		}
		if in.BuildId == "" {
			in.BuildId = art.BuildId
		}
		if in.ServiceId == "" {
			in.ServiceId = art.ServiceId
		}
		if in.Namespace == "" {
			in.Namespace = art.Namespace
		}
	}
	if sid := strings.TrimSpace(in.ServiceId); sid != "" {
		var svc application.AppService
		q := db.Where("id = ?", sid)
		if in.Namespace != "" {
			q = q.Where("namespace = ?", in.Namespace)
		}
		if err := q.First(&svc).Error; err != nil {
			return exception.NewBadRequest("service_id not found in namespace")
		}
	}
	return nil
}

func listUnitTests(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.UnitTestEvidence
	scopeEvidence(db.Model(&artifact.UnitTestEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeUnitTest(&rows[i]))
	}
	return out
}

func listCoverage(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.CoverageEvidence
	scopeEvidence(db.Model(&artifact.CoverageEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeCoverage(&rows[i]))
	}
	return out
}

func listCodeQuality(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.CodeQualityEvidence
	scopeEvidence(db.Model(&artifact.CodeQualityEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeCodeQuality(&rows[i]))
	}
	return out
}

func listSast(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.SastEvidence
	scopeEvidence(db.Model(&artifact.SastEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeSast(&rows[i]))
	}
	return out
}

func listSca(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.ScaEvidence
	scopeEvidence(db.Model(&artifact.ScaEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeSca(&rows[i]))
	}
	return out
}

func listImageScan(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.ImageScanEvidence
	scopeEvidence(db.Model(&artifact.ImageScanEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeImageScan(&rows[i]))
	}
	return out
}

func listSbom(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.SbomEvidence
	scopeEvidence(db.Model(&artifact.SbomEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeSbom(&rows[i]))
	}
	return out
}

func listSignature(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.SignatureEvidence
	scopeEvidence(db.Model(&artifact.SignatureEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeSignature(&rows[i]))
	}
	return out
}

func listProvenance(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.ProvenanceEvidence
	scopeEvidence(db.Model(&artifact.ProvenanceEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeProvenance(&rows[i]))
	}
	return out
}

func listIacPlan(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.IacPlanEvidence
	scopeEvidence(db.Model(&artifact.IacPlanEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeIacPlan(&rows[i]))
	}
	return out
}

func listPluginEvidence(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.PluginEvidence
	scopeEvidence(db.Model(&artifact.PluginEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizePluginEvidence(&rows[i]))
	}
	return out
}

func listMisc(db *gorm.DB, art *artifact.AppArtifact, limit int, succeededOnly bool) []*artifact.EvidenceSummary {
	var rows []artifact.MiscEvidence
	scopeEvidence(db.Model(&artifact.MiscEvidence{}), art, succeededOnly).Limit(limit).Find(&rows)
	out := make([]*artifact.EvidenceSummary, 0, len(rows))
	for i := range rows {
		out = append(out, summarizeMisc(&rows[i]))
	}
	return out
}

func baseSummary(kind artifact.EVIDENCE_KIND, m artifact.EvidenceMeta, metrics map[string]any) *artifact.EvidenceSummary {
	return &artifact.EvidenceSummary{
		Kind:           kind,
		Id:             m.Id,
		Digest:         m.Digest,
		ArtifactId:     m.ArtifactId,
		BuildId:        m.BuildId,
		PipelineTaskId: m.PipelineTaskId,
		Namespace:      m.Namespace,
		Tool:           m.Tool,
		Status:         m.Status,
		Summary:        m.Summary,
		ReportURI:      m.ReportURI,
		RawRef:         m.RawRef,
		HasReport:      strings.TrimSpace(m.RawRef) != "" || strings.TrimSpace(m.ReportURI) != "",
		RecordedAt:     m.RecordedAt,
		Metrics:        metrics,
	}
}

func summarizeUnitTest(e *artifact.UnitTestEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_UNIT_TEST, e.EvidenceMeta, map[string]any{
		"total": e.Total, "passed": e.Passed, "failed": e.Failed, "skipped": e.Skipped,
		"pass_rate": e.PassRate, "duration_ms": e.DurationMs,
	})
}

func summarizeCoverage(e *artifact.CoverageEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_COVERAGE, e.EvidenceMeta, map[string]any{
		"line_rate": e.LineRate, "branch_rate": e.BranchRate, "diff_rate": e.DiffRate,
	})
}

func summarizeCodeQuality(e *artifact.CodeQualityEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_CODE_QUALITY, e.EvidenceMeta, map[string]any{
		"score": e.Score, "rating": e.Rating, "gate_status": e.GateStatus,
		"smell_count": e.SmellCount, "duplication_pct": e.DuplicationPct,
	})
}

func summarizeSast(e *artifact.SastEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_SAST, e.EvidenceMeta, map[string]any{
		"critical": e.Critical, "high": e.High, "medium": e.Medium, "low": e.Low,
		"findings_count": e.FindingsCount,
	})
}

func summarizeSca(e *artifact.ScaEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_SCA, e.EvidenceMeta, map[string]any{
		"critical": e.Critical, "high": e.High, "medium": e.Medium, "low": e.Low,
		"component_count": e.ComponentCount,
	})
}

func summarizeImageScan(e *artifact.ImageScanEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_IMAGE_SCAN, e.EvidenceMeta, map[string]any{
		"critical": e.Critical, "high": e.High, "medium": e.Medium, "low": e.Low,
		"target_image": e.TargetImage,
	})
}

func summarizeSbom(e *artifact.SbomEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_SBOM, e.EvidenceMeta, map[string]any{
		"format": e.Format, "component_count": e.ComponentCount, "sbom_sha256": e.SBOMSha256,
	})
}

func summarizeSignature(e *artifact.SignatureEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_SIGNATURE, e.EvidenceMeta, map[string]any{
		"scheme": e.Scheme, "identity": e.Identity, "verified": e.Verified,
	})
}

func summarizeProvenance(e *artifact.ProvenanceEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_PROVENANCE, e.EvidenceMeta, map[string]any{
		"subject_digest": e.SubjectDigest, "predicate_type": e.PredicateType,
		"builder_id": e.BuilderId, "build_type": e.BuildType,
		"materials": e.Materials, "verified": e.Verified,
	})
}

func summarizeIacPlan(e *artifact.IacPlanEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_IAC_PLAN, e.EvidenceMeta, map[string]any{
		"critical": e.Critical, "high": e.High, "medium": e.Medium, "low": e.Low,
		"findings_count": e.FindingsCount, "plan_digest": e.PlanDigest, "target": e.Target,
	})
}

func summarizePluginEvidence(e *artifact.PluginEvidence) *artifact.EvidenceSummary {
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
	return baseSummary(artifact.EVIDENCE_PLUGIN, e.EvidenceMeta, metrics)
}

func summarizeMisc(e *artifact.MiscEvidence) *artifact.EvidenceSummary {
	return baseSummary(artifact.EVIDENCE_MISC, e.EvidenceMeta, map[string]any{
		"misc_kind": e.MiscKind, "title": e.Title, "payload": e.Payload,
	})
}

// deleteEvidenceForArtifact 删除制品时清理关联证据：
// 1) 按 artifact_id；2) 若 digest 全局已无 AppArtifact 引用，再按 digest 清内容级证据。
func (i *ArtifactServiceImpl) deleteEvidenceForArtifact(ctx context.Context, art *artifact.AppArtifact) {
	if art == nil {
		return
	}
	db := datasource.DBFromCtx(ctx)
	if art.Id != "" {
		i.deleteEvidenceWhere(db, "artifact_id = ?", art.Id)
		// 派生索引/快照不依赖外键级联；删制品时必须一起清理，避免 SBOM 反查 / snapshot 残留孤儿行。
		_ = db.Where("artifact_id = ?", art.Id).Delete(&artifact.ArtifactSBOMComponent{}).Error
		_ = db.Where("artifact_id = ?", art.Id).Delete(&artifact.ArtifactSBOMComponentLink{}).Error
		_ = db.Where("artifact_id = ?", art.Id).Delete(&artifact.ArtifactFindingSnapshot{}).Error
	}
	dig := strings.TrimSpace(art.Digest)
	if dig == "" {
		return
	}
	if i.digestStillReferenced(ctx, dig) {
		return
	}
	i.deleteEvidenceWhere(db, "digest = ?", dig)
}

func (i *ArtifactServiceImpl) digestStillReferenced(ctx context.Context, digest string) bool {
	if strings.TrimSpace(digest) == "" {
		return false
	}
	var n int64
	_ = datasource.DBFromCtx(ctx).Model(&artifact.AppArtifact{}).
		Where("digest = ?", digest).Limit(1).Count(&n).Error
	return n > 0
}

func (i *ArtifactServiceImpl) deleteEvidenceWhere(db *gorm.DB, query string, args ...any) int {
	if db == nil {
		return 0
	}
	total := 0
	models := []any{
		&artifact.UnitTestEvidence{},
		&artifact.CoverageEvidence{},
		&artifact.CodeQualityEvidence{},
		&artifact.SastEvidence{},
		&artifact.ScaEvidence{},
		&artifact.ImageScanEvidence{},
		&artifact.SbomEvidence{},
		&artifact.SignatureEvidence{},
		&artifact.ProvenanceEvidence{},
		&artifact.IacPlanEvidence{},
		&artifact.PluginEvidence{},
		&artifact.MiscEvidence{},
	}
	for _, m := range models {
		var ids []string
		_ = db.Model(m).Where(query, args...).Pluck("id", &ids).Error
		if len(ids) > 0 {
			_ = db.Where("evidence_id IN ?", ids).Delete(&artifact.EvidenceReport{}).Error
		}
		res := db.Where(query, args...).Delete(m)
		if res.Error == nil {
			total += int(res.RowsAffected)
		}
	}
	return total
}

// hardDeleteArtifactRow 物理删除制品行并清理证据（保留策略 / 显式删除共用）。
func (i *ArtifactServiceImpl) hardDeleteArtifactRow(ctx context.Context, art *artifact.AppArtifact) {
	if art == nil || art.Id == "" {
		return
	}
	_ = datasource.DBFromCtx(ctx).Where("id = ?", art.Id).Delete(&artifact.AppArtifact{}).Error
	i.deleteEvidenceForArtifact(ctx, art)
}

// gcOrphanEvidence 清扫孤儿证据：
// - artifact_id 非空但制品已不存在；
// - digest 非空且全局无任何 AppArtifact 引用该 digest。
func (i *ArtifactServiceImpl) gcOrphanEvidence(ctx context.Context, dryRun bool) (int, error) {
	db := datasource.DBFromCtx(ctx)
	models := []any{
		&artifact.UnitTestEvidence{},
		&artifact.CoverageEvidence{},
		&artifact.CodeQualityEvidence{},
		&artifact.SastEvidence{},
		&artifact.ScaEvidence{},
		&artifact.ImageScanEvidence{},
		&artifact.SbomEvidence{},
		&artifact.SignatureEvidence{},
		&artifact.ProvenanceEvidence{},
		&artifact.IacPlanEvidence{},
		&artifact.PluginEvidence{},
		&artifact.MiscEvidence{},
	}

	orphanCond := `(
		(artifact_id <> '' AND artifact_id IS NOT NULL AND artifact_id NOT IN (SELECT id FROM mflow_app_artifacts))
		OR
		(digest <> '' AND digest IS NOT NULL AND digest NOT IN (SELECT digest FROM mflow_app_artifacts WHERE digest <> '' AND digest IS NOT NULL))
	)`

	total := 0
	for _, m := range models {
		if dryRun {
			var n int64
			if err := db.Model(m).Where(orphanCond).Count(&n).Error; err != nil {
				return total, err
			}
			total += int(n)
			continue
		}
		var ids []string
		if err := db.Model(m).Where(orphanCond).Pluck("id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) > 0 {
			if err := db.Where("evidence_id IN ?", ids).Delete(&artifact.EvidenceReport{}).Error; err != nil {
				return total, err
			}
		}
		res := db.Where(orphanCond).Delete(m)
		if res.Error != nil {
			return total, res.Error
		}
		total += int(res.RowsAffected)
	}
	orphanDerived := `artifact_id <> '' AND artifact_id IS NOT NULL AND artifact_id NOT IN (SELECT id FROM mflow_app_artifacts)`
	if dryRun {
		for _, m := range []any{&artifact.ArtifactSBOMComponent{}, &artifact.ArtifactSBOMComponentLink{}, &artifact.ArtifactFindingSnapshot{}} {
			var n int64
			if err := db.Model(m).Where(orphanDerived).Count(&n).Error; err != nil {
				return total, err
			}
			total += int(n)
		}
		return total, nil
	}
	for _, m := range []any{&artifact.ArtifactSBOMComponent{}, &artifact.ArtifactSBOMComponentLink{}, &artifact.ArtifactFindingSnapshot{}} {
		res := db.Where(orphanDerived).Delete(m)
		if res.Error != nil {
			return total, res.Error
		}
		total += int(res.RowsAffected)
	}
	return total, nil
}
