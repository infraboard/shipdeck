package impl

import (
	"context"
	"strings"

	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
)

const windowBlockedFallback = "当前不在变更窗口内，暂不能调整运行态"

func isWindowGuardedAction(action instanceops.Action) bool {
	switch action {
	case instanceops.ActionScale, instanceops.ActionRestart, instanceops.ActionStop:
		return true
	default:
		return false
	}
}

func applyChangeWindowGuard(items []instanceops.ActionItem, blocked bool, reason string) []instanceops.ActionItem {
	if !blocked {
		return items
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = windowBlockedFallback
	}
	for i := range items {
		if !isWindowGuardedAction(items[i].Action) || items[i].Disabled {
			continue
		}
		items[i].Disabled = true
		items[i].Reason = reason
	}
	return items
}

func unitChangeBlockedByWindow(ctx context.Context, unit *deployunit.DeployUnit) (bool, string) {
	if unit == nil || strings.TrimSpace(unit.Id) == "" {
		return false, ""
	}
	res, err := deploycontrol.GetService().Evaluate(ctx, &deploycontrol.EvaluateRequest{
		Namespace:     unit.Namespace,
		DeployUnitId:  unit.Id,
		EnvironmentId: unit.EnvironmentId,
		Source:        deploycontrol.DEPLOY_SOURCE_OPERATE,
	})
	if err != nil {
		return true, "变更窗口预检失败，暂不能调整运行态"
	}
	if res != nil && !res.Allowed {
		reason := strings.TrimSpace(res.Reason)
		if reason == "" {
			reason = windowBlockedFallback
		}
		return true, reason
	}
	return false, ""
}
