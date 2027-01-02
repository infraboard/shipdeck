package artifact

import (
	"fmt"
	"strings"
)

// EvaluateAgainstProfile 按档位规则比对证据（不含环境 on_fail 映射）。
// profilePass=false 表示未通过档位阈值。
func EvaluateAgainstProfile(profile *ArtifactQualityProfile, latest map[string]*EvidenceSummary) (profilePass bool, kindResults []QualityEvalReason) {
	if profile == nil {
		return true, nil
	}
	profilePass = true
	for _, rule := range profile.Rules {
		reason := evaluateRule(rule, ruleEvidence(rule, latest))
		kindResults = append(kindResults, reason)
		if !reason.Passed {
			profilePass = false
		}
	}
	return profilePass, kindResults
}

func ruleEvidence(rule QualityRule, latest map[string]*EvidenceSummary) *EvidenceSummary {
	if rule.Kind != EVIDENCE_PLUGIN {
		return latest[string(rule.Kind)]
	}
	for _, ev := range latest {
		if ev == nil || ev.Kind != EVIDENCE_PLUGIN {
			continue
		}
		name := metricString(ev.Metrics, "plugin_name")
		schema := metricString(ev.Metrics, "schema")
		if rule.PluginName != "" && name != rule.PluginName {
			continue
		}
		if rule.PluginSchema != "" && schema != rule.PluginSchema {
			continue
		}
		if rule.PluginName != "" || rule.PluginSchema != "" {
			return ev
		}
	}
	// 指定了 plugin_name/schema 但没有匹配证据：不能退回被别的插件覆盖的通用 plugin key。
	if rule.PluginName != "" || rule.PluginSchema != "" {
		return nil
	}
	return latest[string(rule.Kind)]
}

func evaluateRule(rule QualityRule, ev *EvidenceSummary) QualityEvalReason {
	kind := rule.Kind
	r := QualityEvalReason{Kind: kind, Passed: true}

	if ev == nil || ev.Status != EVIDENCE_STATUS_SUCCEEDED {
		if rule.Require {
			r.Passed = false
			if IsDeployVerifyKind(string(kind)) {
				r.Expected = "测试或集成环境的正式阶段有成功证据"
				if ev != nil && strings.TrimSpace(ev.Summary) != "" {
					r.Message = strings.TrimSpace(ev.Summary)
					r.Actual = r.Message
				} else {
					r.Message = deployVerifyMissingMessage(string(kind))
					r.Actual = "未上报"
				}
				return r
			}
			if ev == nil {
				r.Message = "尚未上报该类证据，请先跑通相关流水线步骤"
				r.Expected = "需要上报"
				r.Actual = "未上报"
			} else {
				r.Message = "证据上报未成功，请到流水线对应步骤查看失败原因"
				r.Expected = "上报成功"
				r.Actual = evidenceStatusLabel(ev.Status)
			}
		} else if ev == nil {
			r.Message = "未上报（本档位不强制）"
			r.Actual = "未上报"
		} else {
			r.Message = "证据上报未成功（本档位不强制）"
			r.Actual = evidenceStatusLabel(ev.Status)
		}
		return r
	}

	if IsDeployVerifyKind(string(kind)) {
		r.Message = "通过"
		r.Actual = strings.TrimSpace(ev.Summary)
		if r.Actual == "" {
			r.Actual = "有成功证据"
		}
		return r
	}

	m := ev.Metrics
	if m == nil {
		m = map[string]any{}
	}

	switch kind {
	case EVIDENCE_UNIT_TEST:
		if rule.MaxFailed != nil {
			failed := metricInt(m, "failed")
			if failed > *rule.MaxFailed {
				failReason(&r,
					"失败用例数超标",
					fmt.Sprintf("%d 个失败", failed),
					fmt.Sprintf("不超过 %d 个", *rule.MaxFailed),
				)
			}
		}
		if rule.MinPassRate != nil {
			rate := metricFloat(m, "pass_rate")
			if rate < *rule.MinPassRate {
				failReason(&r,
					"测试通过率未达标",
					pctLabel(rate),
					"至少 "+pctLabel(*rule.MinPassRate),
				)
			}
		}
	case EVIDENCE_COVERAGE:
		if rule.MinLineRate != nil {
			rate := metricFloat(m, "line_rate")
			if rate < *rule.MinLineRate {
				failReason(&r,
					"全量行覆盖率未达标",
					pctLabel(rate),
					"至少 "+pctLabel(*rule.MinLineRate),
				)
			}
		}
		if rule.MinBranchRate != nil {
			rate := metricFloat(m, "branch_rate")
			if rate < *rule.MinBranchRate {
				failReason(&r,
					"分支覆盖率未达标",
					pctLabel(rate),
					"至少 "+pctLabel(*rule.MinBranchRate),
				)
			}
		}
		if rule.MinDiffRate != nil {
			// 仅当 diff_status=ok（或旧数据：有 base_ref 且 instrumented>0）才按阈值考核；
			// no_base / git_error / no_overlap 时跳过，避免把「未测到」当成 diff_rate=0 误杀。
			st := metricString(m, "diff_status")
			legacyOK := st == "" && metricString(m, "base_ref") != "" && metricInt(m, "diff_instrumented") > 0
			if st == "ok" || legacyOK {
				rate := metricFloat(m, "diff_rate")
				if rate < *rule.MinDiffRate {
					failReason(&r,
						"增量覆盖率未达标",
						pctLabel(rate),
						"至少 "+pctLabel(*rule.MinDiffRate),
					)
				}
			}
		}
	case EVIDENCE_CODE_QUALITY:
		if rule.MinScore != nil {
			score := metricFloat(m, "score")
			if score < *rule.MinScore {
				failReason(&r,
					"代码质量分未达标",
					fmt.Sprintf("%.0f 分", score),
					fmt.Sprintf("至少 %.0f 分", *rule.MinScore),
				)
			}
		}
		if rule.MinRating != "" {
			rating := metricString(m, "rating")
			if ratingRank(rating) < ratingRank(rule.MinRating) {
				cur := strings.ToUpper(strings.TrimSpace(rating))
				if cur == "" {
					cur = "无"
				}
				failReason(&r,
					"代码质量评级未达标",
					cur,
					"不低于 "+strings.ToUpper(rule.MinRating),
				)
			}
		}
		if rule.RequireGatePassed {
			gate := strings.ToLower(metricString(m, "gate_status"))
			if gate != "passed" && gate != "ok" && gate != "pass" {
				label := gate
				if label == "" {
					label = "未知"
				}
				failReason(&r,
					"工具侧门禁未通过",
					label,
					"通过",
				)
			}
		}
	case EVIDENCE_SAST, EVIDENCE_SCA, EVIDENCE_IMAGE_SCAN, EVIDENCE_IAC_PLAN:
		sevNoun := "漏洞"
		if kind == EVIDENCE_SAST {
			sevNoun = "问题"
		}
		if rule.MaxCritical != nil {
			v := metricInt(m, "critical")
			if v > *rule.MaxCritical {
				failReason(&r,
					fmt.Sprintf("严重%s超标", sevNoun),
					fmt.Sprintf("%d 个严重", v),
					fmt.Sprintf("不超过 %d 个", *rule.MaxCritical),
				)
			}
		}
		if rule.MaxHigh != nil {
			v := metricInt(m, "high")
			if v > *rule.MaxHigh {
				failReason(&r,
					fmt.Sprintf("高危%s超标", sevNoun),
					fmt.Sprintf("%d 个高危", v),
					fmt.Sprintf("不超过 %d 个", *rule.MaxHigh),
				)
			}
		}
	case EVIDENCE_SBOM:
		// 默认存在性即过（Require 已在上方处理）
	case EVIDENCE_SIGNATURE:
		if rule.RequireGatePassed {
			if !metricBool(m, "verified") {
				failReason(&r, "镜像签名校验未通过", "未通过", "校验通过")
			}
		}
	case EVIDENCE_PROVENANCE:
		if rule.RequireGatePassed {
			if !metricBool(m, "verified") {
				failReason(&r, "构建来源证明未通过验签", "未通过", "校验通过")
			}
		}
	case EVIDENCE_PLUGIN:
		if rule.PluginName != "" {
			if strings.TrimSpace(metricString(m, "plugin_name")) != rule.PluginName {
				return QualityEvalReason{Kind: kind, Passed: true, Message: "不适用于该插件"}
			}
		}
		if rule.RequireGatePassed {
			if !metricBool(m, "verified") {
				failReason(&r, "插件证据未通过校验", "未通过", "校验通过")
			}
		}
		for _, threshold := range rule.MetricThresholds {
			actual, ok := metricFloatStrict(m, threshold.Metric)
			if !ok {
				failReason(&r, "插件证据缺少指标 "+threshold.Metric, "缺失", "提供指标")
				continue
			}
			passed := compareMetric(actual, threshold.Op, threshold.Value)
			if !passed {
				failReason(&r,
					fmt.Sprintf("插件指标 %s 未达标", threshold.Metric),
					fmt.Sprintf("%g", actual),
					metricThresholdLabel(threshold),
				)
			}
		}
	case EVIDENCE_MISC:
		// 仅存在性（Require 已在上方处理）
	}

	if r.Passed {
		r.Message = "通过"
		r.Actual = ev.Summary
	}
	return r
}

func failReason(r *QualityEvalReason, msg, actual, expected string) {
	r.Passed = false
	if r.Message == "" {
		r.Message = msg
	} else {
		r.Message = r.Message + "；" + msg
	}
	if r.Actual == "" {
		r.Actual = actual
	} else {
		r.Actual = r.Actual + "，" + actual
	}
	if r.Expected == "" {
		r.Expected = expected
	} else {
		r.Expected = r.Expected + "，" + expected
	}
}

func pctLabel(rate float64) string {
	if rate < 0 {
		rate = 0
	}
	pct := rate * 100
	if pct == float64(int(pct)) {
		return fmt.Sprintf("%.0f%%", pct)
	}
	return fmt.Sprintf("%.1f%%", pct)
}

func evidenceStatusLabel(st EVIDENCE_STATUS) string {
	switch st {
	case EVIDENCE_STATUS_SUCCEEDED:
		return "已上报"
	case EVIDENCE_STATUS_FAILED:
		return "执行失败"
	case EVIDENCE_STATUS_ERROR:
		return "错误"
	case EVIDENCE_STATUS_SKIPPED:
		return "跳过"
	default:
		s := strings.TrimSpace(string(st))
		if s == "" {
			return "未知"
		}
		return s
	}
}

func ratingRank(s string) int {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "A":
		return 5
	case "B":
		return 4
	case "C":
		return 3
	case "D":
		return 2
	case "E":
		return 1
	default:
		return 0
	}
}

func metricInt(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	case float32:
		return int(n)
	default:
		var i int
		_, _ = fmt.Sscanf(fmt.Sprint(n), "%d", &i)
		return i
	}
}

func metricFloat(m map[string]any, key string) float64 {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		var f float64
		_, _ = fmt.Sscanf(fmt.Sprint(n), "%f", &f)
		return f
	}
}

func metricString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func metricBool(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		return strings.EqualFold(b, "true") || b == "1"
	default:
		return false
	}
}

// PickSucceededLatest 每 kind 取最新 succeeded 证据。
func PickSucceededLatest(items []*EvidenceSummary) map[string]*EvidenceSummary {
	out := map[string]*EvidenceSummary{}
	for _, s := range items {
		if s == nil || s.Status != EVIDENCE_STATUS_SUCCEEDED {
			continue
		}
		key := string(s.Kind)
		if cur, ok := out[key]; !ok || s.RecordedAt.After(cur.RecordedAt) {
			out[key] = s
		}
	}
	return out
}

func metricFloatStrict(m map[string]any, key string) (float64, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

func compareMetric(actual float64, op string, want float64) bool {
	switch strings.TrimSpace(op) {
	case "gte", ">=":
		return actual >= want
	case "gt", ">":
		return actual > want
	case "lte", "<=":
		return actual <= want
	case "lt", "<":
		return actual < want
	case "eq", "==":
		return actual == want
	case "ne", "!=":
		return actual != want
	default:
		return false
	}
}

func metricThresholdLabel(t QualityMetricThreshold) string {
	op := strings.TrimSpace(t.Op)
	switch op {
	case "gte", ">=":
		op = ">="
	case "gt", ">":
		op = ">"
	case "lte", "<=":
		op = "<="
	case "lt", "<":
		op = "<"
	case "eq", "==":
		op = "="
	case "ne", "!=":
		op = "!="
	}
	return fmt.Sprintf("%s %g", op, t.Value)
}
