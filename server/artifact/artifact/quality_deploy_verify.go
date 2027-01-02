package artifact

import "strings"

// DeployVerifyKinds 生产门禁可以选用的发布验证证据。不进核心六项，默认档位不带这些规则。
func DeployVerifyKinds() []string {
	return []string{"e2e", "integration", "dast", "loadtest"}
}

// IsDeployVerifyKind 判断 kind 是否属于部署验证类 evidence。
func IsDeployVerifyKind(kind string) bool {
	kind = strings.ToLower(strings.TrimSpace(kind))
	for _, item := range DeployVerifyKinds() {
		if item == kind {
			return true
		}
	}
	return false
}

// ValidQualityRuleKind 判断质量规则是否允许使用该 evidence kind。
func ValidQualityRuleKind(kind string) bool {
	return ValidEvidenceKind(kind) || IsDeployVerifyKind(kind)
}

// DeployVerifyRuleHasThreshold 判断一条质量规则是否具有可执行阈值。
func DeployVerifyRuleHasThreshold(rule QualityRule) bool {
	return rule.MaxFailed != nil || rule.MinPassRate != nil ||
		rule.MinLineRate != nil || rule.MinBranchRate != nil || rule.MinDiffRate != nil ||
		rule.MinScore != nil || strings.TrimSpace(rule.MinRating) != "" || rule.RequireGatePassed ||
		rule.MaxCritical != nil || rule.MaxHigh != nil
}

// AcceptDeployVerifyEvidence 生产门禁只认测试或联调环境、正式阶段、公网入口的成功记录。
// 预发、灰度不算。打在候选或预发入口上的记录，即使阶段写成正式，也不算。压测只看状态，不看 p99。
func AcceptDeployVerifyEvidence(targetEnvType, wantKind, status, phase, sourceEnvType, targetMode string) bool {
	if !strings.EqualFold(strings.TrimSpace(targetEnvType), "prod") {
		return false
	}
	if !IsDeployVerifyKind(wantKind) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(status), string(EVIDENCE_STATUS_SUCCEEDED)) {
		return false
	}
	phase = strings.ToLower(strings.TrimSpace(phase))
	if phase == "" || phase == "stage" {
		phase = "formal"
	}
	if phase != "formal" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(targetMode)) {
	case "", "public":
	default:
		return false
	}
	switch strings.ToLower(strings.TrimSpace(sourceEnvType)) {
	case "test", "staging":
		return true
	default:
		return false
	}
}

// ResolveDeployVerifySource 现场环境类型读到了才采用。证据上的类型和现场不一致时不用这条。
// 现场没读到时 resolved 为 false，调用方不能把这条当成通过。
func ResolveDeployVerifySource(snapshot, live string, liveKnown bool) (source string, resolved bool) {
	snapshot = strings.ToLower(strings.TrimSpace(snapshot))
	live = strings.ToLower(strings.TrimSpace(live))
	if !liveKnown {
		return "", false
	}
	if snapshot != "" && snapshot != live {
		return "", true
	}
	if snapshot != "" {
		return snapshot, true
	}
	return live, true
}

// ProfileWithoutDeployVerify 验证轨报告属于发版单阶段，不参与制品质量评估。
func ProfileWithoutDeployVerify(profile *ArtifactQualityProfile) *ArtifactQualityProfile {
	if profile == nil {
		return nil
	}
	out := *profile
	out.Rules = make([]QualityRule, 0, len(profile.Rules))
	for _, rule := range profile.Rules {
		if IsDeployVerifyKind(string(rule.Kind)) {
			continue
		}
		out.Rules = append(out.Rules, rule)
	}
	return &out
}

func deployVerifyMissingMessage(kind string) string {
	label := map[string]string{
		"e2e":         "端到端",
		"integration": "集成",
		"dast":        "安全",
		"loadtest":    "压测",
	}[strings.ToLower(strings.TrimSpace(kind))]
	if label == "" {
		label = kind
	}
	return "还没有测试或集成环境正式阶段的" + label + "证据。预发和灰度不算，压测数字也不当成生产容量"
}
