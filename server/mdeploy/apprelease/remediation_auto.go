package apprelease

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	spacereleasepolicy "github.com/infraboard/shipdeck/server/mdeploy/space_release_policy"

	"github.com/infraboard/mcube/v2/exception"
)

// ExtraKeyAllowAutoBatchRemediation 兼容旧 extras。
const ExtraKeyAllowAutoBatchRemediation = spacereleasepolicy.ExtraKeyAllowAutoBatchRemediation

// AutoBatchAllowedCriticality 允许参与 auto_batch 的最高 criticality（含）。
func AutoBatchAllowedCriticality(c application.SERVICE_CRITICALITY) bool {
	switch application.SERVICE_CRITICALITY(strings.ToLower(strings.TrimSpace(string(c)))) {
	case "", application.CRITICALITY_LOW, application.CRITICALITY_MEDIUM:
		return true
	default:
		return false
	}
}

// AllowAutoBatchRemediationFromExtras 读取空间开关（兼容）。
func AllowAutoBatchRemediationFromExtras(extras map[string]string) bool {
	if extras == nil {
		return false
	}
	return ParseTruthyExtra(extras[ExtraKeyAllowAutoBatchRemediation])
}

// ResolveAllowAutoBatchRemediation 优先空间发版策略表。
func ResolveAllowAutoBatchRemediation(ctx context.Context, nsCode string) (bool, error) {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	return p.AllowAutoBatchRemediation, nil
}

// AssertAutoBatchRemediationAllowed 校验空间开关 + 成员 criticality。
func AssertAutoBatchRemediationAllowed(spaceAllowed bool, criticalities []application.SERVICE_CRITICALITY) error {
	if !spaceAllowed {
		return exception.NewBadRequest(
			"auto_batch remediation is disabled; enable allow_auto_batch_remediation in space release policy first",
		)
	}
	blocked := make([]string, 0)
	for _, c := range criticalities {
		if AutoBatchAllowedCriticality(c) {
			continue
		}
		blocked = append(blocked, string(c))
	}
	if len(blocked) > 0 {
		return exception.NewBadRequest(
			"auto_batch remediation requires all members criticality ≤ medium; found %v — use mode=manual",
			blocked,
		)
	}
	return nil
}
