package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// QueryArtifactAnalytics 查询空间制品质量分析结果。
func (i *ArtifactServiceImpl) QueryArtifactAnalytics(ctx context.Context, in *artifact.QueryArtifactAnalyticsRequest) (*artifact.ArtifactAnalytics, error) {
	if in == nil {
		in = &artifact.QueryArtifactAnalyticsRequest{}
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	now := time.Now()
	window := in.NormalizedWindow()
	since := in.Since(now)
	db := datasource.DBFromCtx(ctx)

	out := &artifact.ArtifactAnalytics{
		Window:       window,
		EvalStatuses: artifact.EmptyEvalStatuses(),
		MissingKinds: artifact.EmptyMissingKinds(),
		VulnHist:     artifact.EmptyVulnHist(),
		FailServices: []*artifact.AnalyticsService{},
		VulnServices: []*artifact.AnalyticsService{},
	}

	availQ := db.Model(&artifact.AppArtifact{}).Where("namespace = ? AND status = ?", ns, artifact.STATUS_AVAILABLE)
	if err := availQ.Count(&out.AvailableCount).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&artifact.AppArtifact{}).
		Where("namespace = ? AND create_at >= ?", ns, since).
		Count(&out.WindowRegistered).Error; err != nil {
		return nil, err
	}

	var rows []*artifact.AppArtifact
	if err := db.Where("namespace = ? AND status = ?", ns, artifact.STATUS_AVAILABLE).
		Order("pinned DESC, create_at DESC").
		Limit(artifact.AnalyticsSampleCap).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	if out.AvailableCount > int64(artifact.AnalyticsSampleCap) {
		out.Capped = true
	}

	latest := artifact.LatestPerDeployTarget(rows)
	out.LatestCount = len(latest)

	if len(latest) > 0 {
		names := i.serviceNames(ctx, latest)
		failBy := map[string]*artifact.AnalyticsService{}
		vulnBy := map[string]*artifact.AnalyticsService{}
		pass := 0

		for _, row := range latest {
			eval, err := i.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
				ArtifactId: row.Id,
				Namespace:  ns,
			})
			if err != nil || eval == nil {
				continue
			}
			artifact.BumpEvalStatus(out.EvalStatuses, eval.Result)
			if eval.Result == artifact.QUALITY_EVAL_PASS {
				pass++
			}
			for _, kr := range eval.KindResults {
				k := string(kr.Kind)
				missing := kr.Actual == "未上报"
				artifact.BumpMissing(out.MissingKinds, k, missing)
			}
			svc := strings.TrimSpace(row.ServiceId)
			if svc == "" {
				continue
			}
			st := failBy[svc]
			if st == nil {
				st = &artifact.AnalyticsService{ServiceId: svc, ServiceName: names[svc]}
				failBy[svc] = st
			}
			st.Total++
			if eval.Result == artifact.QUALITY_EVAL_FAIL {
				st.FailCount++
			}
			if eval.Result == artifact.QUALITY_EVAL_WARN {
				st.WarnCount++
			}

			crit, high := vulnFromEval(eval)
			if crit > 0 || high > 0 {
				vs := vulnBy[svc]
				if vs == nil {
					vs = &artifact.AnalyticsService{ServiceId: svc, ServiceName: names[svc]}
					vulnBy[svc] = vs
				}
				vs.Critical += crit
				vs.High += high
			}
		}

		if out.LatestCount > 0 {
			out.PassRate = float64(pass) / float64(out.LatestCount)
		}
		out.FailServices = topFailServices(failBy, 8)
		out.VulnServices = topVulnServices(vulnBy, 8)
	}

	if err := fillWindowVulnHist(db, ns, since, out); err != nil {
		return nil, err
	}
	return out, nil
}

func fillWindowVulnHist(db *gorm.DB, ns string, since time.Time, out *artifact.ArtifactAnalytics) error {
	if out == nil {
		return nil
	}
	if len(out.VulnHist) == 0 {
		out.VulnHist = artifact.EmptyVulnHist()
	}
	type sevRow struct {
		// Digest：内容摘要 digest。
		Digest string
		// ArtifactId：所属 artifact Id。
		ArtifactId string
		// Critical：严重级 finding 数。
		Critical int
		// High：高危 finding 数。
		High int
	}
	load := func(table string) ([]sevRow, error) {
		var rows []sevRow
		err := db.Table(table).
			Select("digest, artifact_id, critical, high").
			Where("namespace = ? AND status = ? AND recorded_at >= ?", ns, artifact.EVIDENCE_STATUS_SUCCEEDED, since).
			Order("recorded_at DESC").
			Limit(artifact.AnalyticsEvidenceCap).
			Find(&rows).Error
		return rows, err
	}
	sca, err := load("mflow_artifact_scas")
	if err != nil {
		return err
	}
	img, err := load("mflow_artifact_image_scans")
	if err != nil {
		return err
	}
	byDigest := map[string][2]int{}
	fold := func(rows []sevRow) {
		seen := map[string]struct{}{}
		for _, row := range rows {
			k := strings.TrimSpace(row.Digest)
			if k == "" {
				k = strings.TrimSpace(row.ArtifactId)
			}
			if k == "" {
				continue
			}
			if _, ok := seen[k]; ok {
				continue
			}
			seen[k] = struct{}{}
			cur := byDigest[k]
			if row.Critical > cur[0] {
				cur[0] = row.Critical
			}
			if row.High > cur[1] {
				cur[1] = row.High
			}
			byDigest[k] = cur
		}
	}
	fold(sca)
	fold(img)
	if len(sca) >= artifact.AnalyticsEvidenceCap || len(img) >= artifact.AnalyticsEvidenceCap {
		out.Capped = true
	}
	out.WindowScans = int64(len(byDigest))
	for _, sev := range byDigest {
		if sev[0] > 0 {
			out.WindowCritical++
		}
		artifact.BumpVulnHist(out.VulnHist, artifact.VulnHistKind(sev[0]))
	}
	return nil
}

func (i *ArtifactServiceImpl) serviceNames(ctx context.Context, items []*artifact.AppArtifact) map[string]string {
	ids := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		id := strings.TrimSpace(item.ServiceId)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	out := map[string]string{}
	if len(ids) == 0 {
		return out
	}
	type row struct {
		// Id：资源 Id。
		Id string
		// Name：名称。
		Name string
	}
	var rows []row
	_ = datasource.DBFromCtx(ctx).Table("mflow_services").Select("id, name").Where("id IN ?", ids).Find(&rows)
	for _, r := range rows {
		out[r.Id] = r.Name
	}
	return out
}

func vulnFromEval(eval *artifact.ArtifactQualityEval) (critical, high int) {
	if eval == nil {
		return 0, 0
	}
	for _, kr := range eval.KindResults {
		if kr.Kind != artifact.EVIDENCE_SCA && kr.Kind != artifact.EVIDENCE_IMAGE_SCAN {
			continue
		}
		if n := countBefore(kr.Actual, "严重"); n > critical {
			critical = n
		}
		if n := countBefore(kr.Actual, "高危"); n > high {
			high = n
		}
	}
	return critical, high
}

func countBefore(actual, needle string) int {
	s := strings.TrimSpace(actual)
	idx := strings.Index(s, needle)
	if idx <= 0 {
		return 0
	}
	n := 0
	found := false
	for i := 0; i < idx; i++ {
		ch := s[i]
		if ch >= '0' && ch <= '9' {
			n = n*10 + int(ch-'0')
			found = true
			continue
		}
		if found {
			break
		}
	}
	if !found {
		return 0
	}
	return n
}

func topFailServices(m map[string]*artifact.AnalyticsService, n int) []*artifact.AnalyticsService {
	out := make([]*artifact.AnalyticsService, 0, len(m))
	for _, row := range m {
		if row != nil && (row.FailCount > 0 || row.WarnCount > 0) {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].FailCount != out[j].FailCount {
			return out[i].FailCount > out[j].FailCount
		}
		if out[i].WarnCount != out[j].WarnCount {
			return out[i].WarnCount > out[j].WarnCount
		}
		return out[i].ServiceId < out[j].ServiceId
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func topVulnServices(m map[string]*artifact.AnalyticsService, n int) []*artifact.AnalyticsService {
	out := make([]*artifact.AnalyticsService, 0, len(m))
	for _, row := range m {
		if row != nil && (row.Critical > 0 || row.High > 0) {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Critical != out[j].Critical {
			return out[i].Critical > out[j].Critical
		}
		if out[i].High != out[j].High {
			return out[i].High > out[j].High
		}
		return out[i].ServiceId < out[j].ServiceId
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}
