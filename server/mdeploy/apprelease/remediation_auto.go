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

// AssertAutoBatchRemediationAllowed 只看空间是否允许一次回到基线。
// 高 / 核心不在这里拒绝：弹窗确认就是这次回退的确认。
func AssertAutoBatchRemediationAllowed(spaceAllowed bool, _ []application.SERVICE_CRITICALITY) error {
	if !spaceAllowed {
		return exception.NewBadRequest(
			"auto_batch remediation is disabled; enable allow_auto_batch_remediation in space release policy first",
		)
	}
	return nil
}
