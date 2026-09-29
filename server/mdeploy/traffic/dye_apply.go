package traffic

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/infraboard/mcube/v2/exception"
)

// ApplyEntryDye 按染色计划决定这次入口同步盖不盖标。
// policy 为空时保持调用方传入的 tag，并且不装判定插件（会话单独同步仍走这条）。
// 计划已选择时：none 清标，all 只做无条件盖标，match 才装 shipdeck-dye。
func ApplyEntryDye(route *RouteContext, policy *dye.Policy, tag string) (string, error) {
	if route == nil {
		return "", exception.NewBadRequest("route is required")
	}
	if policy == nil {
		return tag, nil
	}
	next := *policy
	next.TagHeader = ReleaseTagHeaderName
	next.TagValue = tag
	next.Normalize()
	switch next.Mode {
	case dye.ModeNone:
		route.Dye = nil
		return "", nil
	case dye.ModeAll:
		route.Dye = nil
		return tag, nil
	case dye.ModeMatch:
		if err := next.Executable(); err != nil {
			return "", err
		}
		if route.Provider != deployunit.TRAFFIC_PROVIDER_APISIX {
			return "", exception.NewBadRequest("入口准入只支持 APISIX 网关")
		}
		route.Dye = &next
		return tag, nil
	default:
		return "", exception.NewBadRequest("还没有选择染色策略")
	}
}
