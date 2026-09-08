package template

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

const (
	// ExtraPlatformS2Deny Expand 打标：因 L3+ Secret 拒绝平台 Runner
	ExtraPlatformS2Deny       = "platform_s2_deny"
	ExtraPlatformS2DenyReason = "platform_s2_deny_reason"
)

// SecretSecurityLevelResolver 解析步骤绑定 Secret 的有效安全等级（引用看目标）。
type SecretSecurityLevelResolver func(ctx context.Context, namespace, secretName string) (secret.SECURITY_LEVEL, error)

// DefaultSecretSecurityLevelResolver 走 secret 服务 Peek。
func DefaultSecretSecurityLevelResolver(ctx context.Context, ns, secretName string) (secret.SECURITY_LEVEL, error) {
	return secret.GetService().PeekSecretSecurityLevel(ctx, ns, secretName)
}

// ApplyS2PlatformDeny 对已打 platform_eligible 的步骤做 S2：含 L3+/L4 Secret 则撤销平台资格并写文案。
func ApplyS2PlatformDeny(ctx context.Context, tasks []*task.Task, runtimeNS string, resolve SecretSecurityLevelResolver) error {
	if resolve == nil {
		resolve = DefaultSecretSecurityLevelResolver
	}
	ns := strings.TrimSpace(runtimeNS)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	for _, t := range tasks {
		if t == nil || !TaskStampedPlatformEligible(t) {
			continue
		}
		t.InitEmbeddedFields()
		if t.Extras == nil {
			t.Extras = map[string]string{}
		}
		delete(t.Extras, ExtraPlatformS2Deny)
		delete(t.Extras, ExtraPlatformS2DenyReason)

		for _, name := range CollectStepSecretBindings(t) {
			level, err := resolve(ctx, ns, name)
			if err != nil {
				return err
			}
			if !secret.DeniesPlatformRunner(level) {
				continue
			}
			clearPlatformStamp(t)
			t.Extras[ExtraPlatformS2Deny] = "true"
			t.Extras[ExtraPlatformS2DenyReason] = fmt.Sprintf(
				"步骤含 %s Secret「%s」，不可使用平台 CI Runner，请改用本空间 Runner 或降低密级",
				strings.ToUpper(string(secret.NormalizeSecurityLevel(level))), name,
			)
			break
		}
	}
	return nil
}

// TaskPlatformS2Denied Expand 后是否因 S2 被拒平台 Runner。
func TaskPlatformS2Denied(t *task.Task) bool {
	if t == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(t.Extras[ExtraPlatformS2Deny]), "true")
}

// TaskPlatformS2DenyReason 拒用文案。
func TaskPlatformS2DenyReason(t *task.Task) string {
	if t == nil {
		return ""
	}
	return strings.TrimSpace(t.Extras[ExtraPlatformS2DenyReason])
}
