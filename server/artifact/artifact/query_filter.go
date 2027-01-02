package artifact

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
	"gorm.io/gorm"
)

const (
	// EvalFilterScanCap 门禁结论筛选时最多评估的登记行（新→旧）。
	EvalFilterScanCap = 800
	// AnalyticsSampleCap 分析最多纳入的 available 制品行。
	AnalyticsSampleCap = 1500
	// AnalyticsEvidenceCap 窗口内证据按 recorded_at 新→旧截断。
	AnalyticsEvidenceCap = 5000
)

// EvidenceTable 分型表名，供列表缺检 / 漏洞 SQL 过滤。
func EvidenceTable(kind EVIDENCE_KIND) string {
	switch kind {
	case EVIDENCE_UNIT_TEST:
		return "mflow_artifact_unit_tests"
	case EVIDENCE_COVERAGE:
		return "mflow_artifact_coverage"
	case EVIDENCE_CODE_QUALITY:
		return "mflow_artifact_code_qualities"
	case EVIDENCE_SAST:
		return "mflow_artifact_sasts"
	case EVIDENCE_SCA:
		return "mflow_artifact_scas"
	case EVIDENCE_IMAGE_SCAN:
		return "mflow_artifact_image_scans"
	case EVIDENCE_SBOM:
		return "mflow_artifact_sboms"
	case EVIDENCE_SIGNATURE:
		return "mflow_artifact_signatures"
	case EVIDENCE_PROVENANCE:
		return "mflow_artifact_provenances"
	case EVIDENCE_IAC_PLAN:
		return "mflow_artifact_iac_plans"
	case EVIDENCE_PLUGIN:
		return "mflow_artifact_plugin_evidence"
	case EVIDENCE_MISC:
		return "mflow_artifact_evidence_misc"
	default:
		return ""
	}
}

func evidenceMatchSQL(alias string) string {
	a := strings.TrimSpace(alias)
	if a == "" {
		a = "mflow_app_artifacts"
	}
	return "(" +
		a + ".id = e.artifact_id OR " +
		"(e.digest <> '' AND " + a + ".digest <> '' AND e.digest = " + a + ".digest) OR " +
		"(e.build_id <> '' AND " + a + ".build_id <> '' AND e.build_id = " + a + ".build_id)" +
		")"
}

// ApplyArtifactListSQL 将制品列表的筛选与排序条件应用到查询。
func ApplyArtifactListSQL(query *gorm.DB, in *QueryArtifactRequest) *gorm.DB {
	if in == nil {
		return query
	}
	if since, ok := task.ResolveListSince(in.Window, in.Since, time.Now()); ok {
		query = query.Where("create_at >= ?", since)
	}
	if crit := strings.ToLower(strings.TrimSpace(in.Criticality)); crit != "" && ValidProfileCriticality(crit) {
		query = query.Where(
			`EXISTS (SELECT 1 FROM mflow_services s WHERE s.id = mflow_app_artifacts.service_id AND COALESCE(NULLIF(s.criticality,''), 'medium') = ?)`,
			crit,
		)
	}
	if miss := strings.TrimSpace(in.Missing); miss != "" && ValidEvidenceKind(miss) {
		table := EvidenceTable(EVIDENCE_KIND(miss))
		if table != "" {
			query = query.Where(
				`NOT EXISTS (SELECT 1 FROM `+table+` e WHERE e.status = ? AND `+evidenceMatchSQL("mflow_app_artifacts")+`)`,
				EVIDENCE_STATUS_SUCCEEDED,
			)
		}
	}
	if in.MinCritical > 0 || in.MinHigh > 0 {
		query = applyVulnFloor(query, in.MinCritical, in.MinHigh)
	}
	return query
}

func applyVulnFloor(query *gorm.DB, minCritical, minHigh int) *gorm.DB {
	parts := []string{}
	args := []any{}
	add := func(table string) {
		cond := `EXISTS (SELECT 1 FROM ` + table + ` e WHERE e.status = ? AND ` + evidenceMatchSQL("mflow_app_artifacts")
		args = append(args, EVIDENCE_STATUS_SUCCEEDED)
		if minCritical > 0 && minHigh > 0 {
			cond += ` AND (e.critical >= ? OR e.high >= ?)`
			args = append(args, minCritical, minHigh)
		} else if minCritical > 0 {
			cond += ` AND e.critical >= ?`
			args = append(args, minCritical)
		} else {
			cond += ` AND e.high >= ?`
			args = append(args, minHigh)
		}
		cond += `)`
		parts = append(parts, cond)
	}
	add("mflow_artifact_scas")
	add("mflow_artifact_image_scans")
	return query.Where("("+strings.Join(parts, " OR ")+")", args...)
}

// ValidEvalResult 判断质量门禁评估结果值是否合法。
func ValidEvalResult(v string) bool {
	switch QUALITY_EVAL_RESULT(strings.ToLower(strings.TrimSpace(v))) {
	case QUALITY_EVAL_PASS, QUALITY_EVAL_WARN, QUALITY_EVAL_FAIL, QUALITY_EVAL_OFF:
		return true
	default:
		return false
	}
}

// LatestPerDeployTarget 每个 (service, env) 取钉住优先、否则最新登记。
func LatestPerDeployTarget(items []*AppArtifact) []*AppArtifact {
	type key struct{ svc, env string }
	best := map[key]*AppArtifact{}
	for _, item := range items {
		if item == nil {
			continue
		}
		k := key{svc: strings.TrimSpace(item.ServiceId), env: strings.TrimSpace(item.EnvironmentId)}
		if k.svc == "" || k.env == "" {
			continue
		}
		cur := best[k]
		if cur == nil || artifactNewer(item, cur) {
			best[k] = item
		}
	}
	out := make([]*AppArtifact, 0, len(best))
	for _, item := range best {
		out = append(out, item)
	}
	return out
}

func artifactNewer(a, b *AppArtifact) bool {
	if a.Pinned != b.Pinned {
		return a.Pinned
	}
	return a.CreateAt.After(b.CreateAt)
}
