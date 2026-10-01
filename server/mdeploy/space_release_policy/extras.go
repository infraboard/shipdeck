package spacereleasepolicy

import (
	"strings"
)

// Extra keys（兼容迁移；新写路径不再使用）。
const (
	ExtraKeyDefaultPromoteTemplateID   = "apprelease.default_promote_template_id"
	ExtraKeyAllowedChangeRefPatterns   = "apprelease.allowed_change_ref_patterns"
	ExtraKeyRequireCriticalSodDisjoint = "apprelease.require_critical_sod_disjoint"
	ExtraKeyAllowAutoBatchRemediation  = "apprelease.allow_auto_batch_remediation"
	ExtraKeyApprovalProvider           = "apprelease.approval_provider"
	ExtraKeyApprovalWebhookSecret      = "apprelease.approval_webhook_secret"
	ExtraKeyApprovalWebhookHintURL     = "apprelease.approval_webhook_hint_url"
	ExtraKeyNotifyWebhookURL           = "apprelease.notify_webhook_url"
)

// AllExtraKeys 迁移后应从 Namespace.Extras 删除的键。
func AllExtraKeys() []string {
	return []string{
		ExtraKeyDefaultPromoteTemplateID,
		ExtraKeyAllowedChangeRefPatterns,
		ExtraKeyRequireCriticalSodDisjoint,
		ExtraKeyAllowAutoBatchRemediation,
		ExtraKeyApprovalProvider,
		ExtraKeyApprovalWebhookSecret,
		ExtraKeyApprovalWebhookHintURL,
		ExtraKeyNotifyWebhookURL,
	}
}

func parseTruthy(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on", "y":
		return true
	default:
		return false
	}
}

// SpecFromExtras 从 Namespace.Extras 构建策略（无键则默认）。
func SpecFromExtras(extras map[string]string) SpaceReleasePolicySpec {
	spec := SpaceReleasePolicySpec{
		ApprovalProvider:          "builtin",
		AllowedChangeRefPatterns:  []string{},
		AllowAutoBatchRemediation: true,
	}
	if extras == nil {
		return spec
	}
	spec.DefaultPromoteTemplateID = strings.TrimSpace(extras[ExtraKeyDefaultPromoteTemplateID])
	rawPatterns := strings.TrimSpace(extras[ExtraKeyAllowedChangeRefPatterns])
	if rawPatterns != "" {
		for _, line := range strings.Split(rawPatterns, "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line != "" {
				spec.AllowedChangeRefPatterns = append(spec.AllowedChangeRefPatterns, line)
			}
		}
	}
	spec.RequireCriticalSodDisjoint = parseTruthy(extras[ExtraKeyRequireCriticalSodDisjoint])
	if raw, ok := extras[ExtraKeyAllowAutoBatchRemediation]; ok && strings.TrimSpace(raw) != "" {
		spec.AllowAutoBatchRemediation = parseTruthy(raw)
	}
	provider := strings.ToLower(strings.TrimSpace(extras[ExtraKeyApprovalProvider]))
	if provider == "webhook" {
		spec.ApprovalProvider = "webhook"
	}
	spec.ApprovalWebhookSecret = strings.TrimSpace(extras[ExtraKeyApprovalWebhookSecret])
	spec.ApprovalWebhookHintURL = strings.TrimSpace(extras[ExtraKeyApprovalWebhookHintURL])
	spec.NotifyWebhookURL = strings.TrimSpace(extras[ExtraKeyNotifyWebhookURL])
	return spec
}

// ExtrasHasReleasePolicy 是否含任一发版相关 extras（用于决定是否迁移）。
func ExtrasHasReleasePolicy(extras map[string]string) bool {
	if extras == nil {
		return false
	}
	for _, k := range AllExtraKeys() {
		if strings.TrimSpace(extras[k]) != "" {
			return true
		}
	}
	return false
}

// StripReleaseExtras 删除发版相关键（原地）。
func StripReleaseExtras(extras map[string]string) map[string]string {
	if extras == nil {
		return map[string]string{}
	}
	out := map[string]string{}
	for k, v := range extras {
		skip := false
		for _, ek := range AllExtraKeys() {
			if k == ek {
				skip = true
				break
			}
		}
		if !skip {
			out[k] = v
		}
	}
	return out
}
