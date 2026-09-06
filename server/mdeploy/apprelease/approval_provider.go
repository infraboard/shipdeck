package apprelease

import (
	"context"
	"strings"

	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	"github.com/infraboard/mcube/v2/exception"
)

// ExtraKeyApprovalProvider 兼容旧 extras。
const ExtraKeyApprovalProvider = spacereleasepolicy.ExtraKeyApprovalProvider

// ExtraKeyApprovalWebhookSecret 兼容旧 extras。
const ExtraKeyApprovalWebhookSecret = spacereleasepolicy.ExtraKeyApprovalWebhookSecret

// ExtraKeyApprovalWebhookHintURL 兼容旧 extras。
const ExtraKeyApprovalWebhookHintURL = spacereleasepolicy.ExtraKeyApprovalWebhookHintURL

// NormalizeApprovalProvider 空/未知回落 builtin。
func NormalizeApprovalProvider(raw string) APPROVAL_PROVIDER {
	switch APPROVAL_PROVIDER(strings.ToLower(strings.TrimSpace(raw))) {
	case APPROVAL_PROVIDER_WEBHOOK:
		return APPROVAL_PROVIDER_WEBHOOK
	default:
		return APPROVAL_PROVIDER_BUILTIN
	}
}

// ApprovalProviderFromExtras 读取空间审批通道（兼容）。
func ApprovalProviderFromExtras(extras map[string]string) APPROVAL_PROVIDER {
	if extras == nil {
		return APPROVAL_PROVIDER_BUILTIN
	}
	return NormalizeApprovalProvider(extras[ExtraKeyApprovalProvider])
}

// ApprovalWebhookSecretFromExtras 读取 webhook 密钥（兼容）。
func ApprovalWebhookSecretFromExtras(extras map[string]string) string {
	if extras == nil {
		return ""
	}
	return strings.TrimSpace(extras[ExtraKeyApprovalWebhookSecret])
}

// ApprovalWebhookHintURLFromExtras 读取可选 hint URL（兼容）。
func ApprovalWebhookHintURLFromExtras(extras map[string]string) string {
	if extras == nil {
		return ""
	}
	return strings.TrimSpace(extras[ExtraKeyApprovalWebhookHintURL])
}

// ResolveApprovalProviderSettings 加载空间审批 Provider 配置（策略表优先）。
func ResolveApprovalProviderSettings(ctx context.Context, nsCode string) (provider APPROVAL_PROVIDER, secret, hintURL string, err error) {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	provider = NormalizeApprovalProvider(p.ApprovalProvider)
	secret = strings.TrimSpace(p.ApprovalWebhookSecret)
	hintURL = strings.TrimSpace(p.ApprovalWebhookHintURL)
	return provider, secret, hintURL, nil
}

// AssertWebhookProviderReady webhook 模式必须配置 secret。
func AssertWebhookProviderReady(provider APPROVAL_PROVIDER, secret string) error {
	if provider != APPROVAL_PROVIDER_WEBHOOK {
		return nil
	}
	if strings.TrimSpace(secret) == "" {
		return exception.NewBadRequest(
			"approval provider=webhook requires space release policy approval_webhook_secret",
		)
	}
	return nil
}

// MatchWebhookSecret 常量时间比较（长度不等直接失败）。
func MatchWebhookSecret(expected, got string) bool {
	expected = strings.TrimSpace(expected)
	got = strings.TrimSpace(got)
	if expected == "" || got == "" {
		return false
	}
	if len(expected) != len(got) {
		return false
	}
	var v byte
	for i := 0; i < len(expected); i++ {
		v |= expected[i] ^ got[i]
	}
	return v == 0
}
