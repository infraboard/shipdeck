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
		reason := evaluateRule(rule, latest[string(rule.Kind)])
		kindResults = append(kindResults, reason)
		if !reason.Passed {
			profilePass = false
		}
	}
	return profilePass, kindResults
}

func evaluateRule(rule QualityRule, ev *EvidenceSummary) QualityEvalReason {
	kind := rule.Kind
	r := QualityEvalReason{Kind: kind, Passed: true}

	if ev == nil || ev.Status != EVIDENCE_STATUS_SUCCEEDED {
		if rule.Require {
			r.Passed = false
			if ev == nil {
				r.Message = "缺少证据"
				r.Expected = "require=true"
				r.Actual = "missing"
			} else {
				r.Message = "证据未成功"
				r.Expected = "status=succeeded"
				r.Actual = string(ev.Status)
			}
		} else if ev == nil {
			r.Message = "未上报（非强制）"
			r.Actual = "missing"
		} else {
			r.Message = "证据未成功（非强制）"
			r.Actual = string(ev.Status)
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
				failReason(&r, "failed 超限", fmt.Sprintf("%d", failed), fmt.Sprintf("<=%d", *rule.MaxFailed))
			}
		}
		if rule.MinPassRate != nil {
			rate := metricFloat(m, "pass_rate")
			if rate < *rule.MinPassRate {
				failReason(&r, "pass_rate 不足", fmt.Sprintf("%.4f", rate), fmt.Sprintf(">=%.4f", *rule.MinPassRate))
			}
		}
	case EVIDENCE_COVERAGE:
		if rule.MinLineRate != nil {
			rate := metricFloat(m, "line_rate")
			if rate < *rule.MinLineRate {
				failReason(&r, "line_rate 不足", fmt.Sprintf("%.4f", rate), fmt.Sprintf(">=%.4f", *rule.MinLineRate))
			}
		}
		if rule.MinBranchRate != nil {
			rate := metricFloat(m, "branch_rate")
			if rate < *rule.MinBranchRate {
				failReason(&r, "branch_rate 不足", fmt.Sprintf("%.4f", rate), fmt.Sprintf(">=%.4f", *rule.MinBranchRate))
			}
		}
		if rule.MinDiffRate != nil {
			rate := metricFloat(m, "diff_rate")
			if rate < *rule.MinDiffRate {
				failReason(&r, "diff_rate 不足", fmt.Sprintf("%.4f", rate), fmt.Sprintf(">=%.4f", *rule.MinDiffRate))
			}
		}
	case EVIDENCE_CODE_QUALITY:
		if rule.MinScore != nil {
			score := metricFloat(m, "score")
			if score < *rule.MinScore {
				failReason(&r, "score 不足", fmt.Sprintf("%.0f", score), fmt.Sprintf(">=%.0f", *rule.MinScore))
			}
		}
		if rule.MinRating != "" {
			rating := metricString(m, "rating")
			if ratingRank(rating) < ratingRank(rule.MinRating) {
				failReason(&r, "rating 不足", rating, ">="+rule.MinRating)
			}
		}
		if rule.RequireGatePassed {
			gate := strings.ToLower(metricString(m, "gate_status"))
			if gate != "passed" && gate != "ok" && gate != "pass" {
				failReason(&r, "quality gate 未通过", gate, "passed")
			}
		}
	case EVIDENCE_SAST, EVIDENCE_SCA, EVIDENCE_IMAGE_SCAN:
		if rule.MaxCritical != nil {
			v := metricInt(m, "critical")
			if v > *rule.MaxCritical {
				failReason(&r, "critical 超限", fmt.Sprintf("%d", v), fmt.Sprintf("<=%d", *rule.MaxCritical))
			}
		}
		if rule.MaxHigh != nil {
			v := metricInt(m, "high")
			if v > *rule.MaxHigh {
				failReason(&r, "high 超限", fmt.Sprintf("%d", v), fmt.Sprintf("<=%d", *rule.MaxHigh))
			}
		}
	case EVIDENCE_SBOM:
		// 默认存在性即过（Require 已在上方处理）
	case EVIDENCE_SIGNATURE:
		if rule.RequireGatePassed {
			if !metricBool(m, "verified") {
				failReason(&r, "签名未通过校验", "verified=false", "verified=true")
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
		r.Message = r.Message + "; " + msg
	}
	if r.Actual == "" {
		r.Actual = actual
	} else {
		r.Actual = r.Actual + ", " + actual
	}
	if r.Expected == "" {
		r.Expected = expected
	} else {
		r.Expected = r.Expected + ", " + expected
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
