package template

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

const (
	ExtraPlatformS1Deny       = "platform_s1_deny"
	ExtraPlatformS1DenyReason = "platform_s1_deny_reason"
	ExtraPlatformS1Minted     = "platform_s1_minted"
	ExtraPlatformS1ExpiresAt  = "platform_s1_expires_at"

	defaultTokenBrokerTTL = 15 * time.Minute
)

// CollectPlatformCIBrokerKinds 步骤绑定的平台 CI 换票类型。
func CollectPlatformCIBrokerKinds(t *task.Task) []TokenBrokerKind {
	if t == nil {
		return nil
	}
	seen := map[TokenBrokerKind]struct{}{}
	var out []TokenBrokerKind
	add := func(k TokenBrokerKind) {
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	for _, name := range CollectStepSecretBindings(t) {
		switch strings.TrimSpace(name) {
		case secret.PlatformCISecretRegistry:
			add(TokenBrokerRegistry)
		case secret.PlatformCISecretDevOpsAPIToken:
			add(TokenBrokerDevOpsAPI)
		}
	}
	return out
}

// ApplyS1TokenBrokerGate 平台合格步骤须能换到约定凭据；失败则撤销平台资格（回退本机或失败）。
func ApplyS1TokenBrokerGate(ctx context.Context, tasks []*task.Task, runtimeNS, taskID string, broker TokenBroker) error {
	if broker == nil {
		broker = DefaultTokenBroker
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
		delete(t.Extras, ExtraPlatformS1Deny)
		delete(t.Extras, ExtraPlatformS1DenyReason)
		delete(t.Extras, ExtraPlatformS1Minted)
		delete(t.Extras, ExtraPlatformS1ExpiresAt)

		kinds := CollectPlatformCIBrokerKinds(t)
		if len(kinds) == 0 {
			continue
		}
		tid := strings.TrimSpace(taskID)
		if tid == "" {
			tid = strings.TrimSpace(t.Id)
		}
		var lastExp time.Time
		for _, kind := range kinds {
			res, err := broker.Mint(ctx, &TokenBrokerMintRequest{
				Kind:      kind,
				RuntimeNS: ns,
				TaskID:    tid,
				TTL:       defaultTokenBrokerTTL,
				Scopes:    []string{string(kind)},
			})
			if err != nil {
				clearPlatformStamp(t)
				t.Extras[ExtraPlatformS1Deny] = "true"
				t.Extras[ExtraPlatformS1DenyReason] = fmt.Sprintf(
					"平台 CI 凭据换票失败（%s）：%s；请先开通平台 CI 或改用本空间 Runner",
					kind, err.Error(),
				)
				break
			}
			if res != nil && res.ExpiresAt.After(lastExp) {
				lastExp = res.ExpiresAt
			}
		}
		if TaskStampedPlatformEligible(t) && !lastExp.IsZero() {
			t.Extras[ExtraPlatformS1Minted] = "true"
			t.Extras[ExtraPlatformS1ExpiresAt] = lastExp.UTC().Format(time.RFC3339)
		}
	}
	return nil
}
