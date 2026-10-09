package impl

import (
	"context"
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// mountAdmitPlugins 把 shipdeck-admit 挂到每条仍要生效的规则所在入口路由上。
// 没有要生效的规则时返回空。挂不上时返回给操作者看的原因，并放开同步锁。
func (i *GatewayServiceImpl) mountAdmitPlugins(ctx context.Context, gatewayID, namespace string) string {
	var rules []gateway.AdmitRule
	if err := datasource.DBFromCtx(ctx).Where("gateway_id = ?", gatewayID).Find(&rules).Error; err != nil {
		return "读取白名单规则失败，插件挂不上去"
	}
	seen := map[string]struct{}{}
	var routes []string
	for _, rule := range rules {
		routeID := strings.TrimSpace(rule.RouteId)
		if rule.Desired != gateway.AdmitDesiredActive || rule.DeletedAt != nil || routeID == "" {
			continue
		}
		if _, ok := seen[routeID]; ok {
			continue
		}
		seen[routeID] = struct{}{}
		routes = append(routes, routeID)
	}
	if len(routes) == 0 {
		return ""
	}
	base := strings.TrimRight(strings.TrimSpace(traffic.GetConfig().Apisix.AdmitCallbackBase), "/")
	if base == "" {
		return "已发起同步，但还没有配置数据面回调地址，插件无法拉取快照。状态会停在未生效"
	}
	// A16 ✓：绝不用 `hashed:` 落库占位去挂插件 —— 数据面按它做 Bearer 必然鉴权失败 ✗，
	// 白名单会静默停在未生效 ✗。这里在**挂载前**拒绝，并给出可操作的补救 ✓。
	if traffic.IsHashedAdmitCallbackToken(traffic.GetConfig().Apisix.AdmitCallbackToken) {
		return "已发起同步，但数据面回调令牌是 hashed: 落库占位（不是明文 PAT），插件无法鉴权拉取快照，状态会停在未生效。请在 MDEPLOY_ADMIT_CALLBACK_TOKEN 填**明文 PAT**（见 OPEN_ITEMS A16）"
	}
	var cfg gateway.AdmitConfig
	_ = datasource.DBFromCtx(ctx).Where("gateway_id = ?", gatewayID).First(&cfg).Error
	var problems []string
	for _, routeID := range routes {
		if err := mountAdmitRoute(ctx, namespace, gatewayID, routeID, &cfg, base); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		return strings.Join(problems, "；")
	}
	if strings.TrimSpace(traffic.GetConfig().Apisix.AdmitCallbackToken) == "" {
		return "插件已挂到入口路由。回调令牌还没配置，数据面拉取会鉴权失败，状态会停在未生效"
	}
	return ""
}

func mountAdmitRoute(ctx context.Context, namespace, gatewayID, routeID string, cfg *gateway.AdmitConfig, base string) error {
	unit, err := resolveAdmitUnit(ctx, namespace, routeID)
	if err != nil {
		return err
	}
	if unit == nil {
		return fmt.Errorf("入口路由 %s 还没有正式部署单元，白名单插件挂不上去", routeID)
	}
	return traffic.GetService().InstallAdmitPlugin(ctx, &traffic.InstallAdmitPluginRequest{
		Namespace:     namespace,
		ServiceId:     unit.ServiceId,
		EnvironmentId: unit.EnvironmentId,
		LaneId:        unit.LaneId,
		DeployUnitId:  unit.Id,
		Plugin:        admitPluginConf(base, gatewayID, routeID, cfg),
	})
}

// resolveAdmitUnit 按规则记下的入口路由 id 找回正式入口单元。
// 写规则用的是 ServingEntryRouteID（gateway_ref 优先 → lane_id → 单槽正式自己的名字），这里必须同一口径：
// 先按 lane_id 找（泳道入口），再按 traffic_binding.gateway_ref 找（无泳道的正式入口）。
// 只按 lane_id 找会让后者解析成空，插件挂不上、名单永远停在未生效。
func resolveAdmitUnit(ctx context.Context, namespace, routeID string) (*deployunit.DeployUnit, error) {
	unit, err := queryAdmitUnit(ctx, namespace, routeID, true)
	if err != nil || unit != nil {
		return unit, err
	}
	unit, err = queryAdmitUnit(ctx, namespace, routeID, false)
	if err != nil || unit != nil {
		return unit, err
	}
	// 单槽正式单元：记录里 gateway_ref / lane_id 都可能是空的，路由 id 就是**单元名** ✓
	//（`ServingEntryRouteID` 第 3 档 ✓）⇒ 这里必须能按名字找回来 ✓，否则插件挂到空路由上 ✗。
	return queryAdmitUnitByName(ctx, namespace, routeID)
}

func queryAdmitUnitByName(ctx context.Context, namespace, name string) (*deployunit.DeployUnit, error) {
	if strings.TrimSpace(name) == "" {
		return nil, nil
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.PageSize = 100
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	for _, u := range set.Items {
		if u != nil && strings.EqualFold(strings.TrimSpace(u.Name), strings.TrimSpace(name)) {
			if serving := deployunit.PickServingUnit([]*deployunit.DeployUnit{u}); serving != nil {
				return serving, nil
			}
			return nil, nil
		}
	}
	return nil, nil
}

func queryAdmitUnit(ctx context.Context, namespace, routeID string, byLane bool) (*deployunit.DeployUnit, error) {
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.PageSize = 20
	if byLane {
		q.LaneId = routeID
	} else {
		q.GatewayRef = routeID
	}
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return nil, err
	}
	if set == nil {
		return nil, nil
	}
	return deployunit.PickServingUnit(set.Items), nil
}

func admitPluginConf(base, gatewayID, routeID string, cfg *gateway.AdmitConfig) map[string]any {
	conf := map[string]any{
		"route_id":     routeID,
		"gateway_id":   gatewayID,
		"snapshot_uri": base + "/gateway/" + gatewayID + "/admit/snapshot",
		"ack_uri":      base + "/gateway/" + gatewayID + "/admit/ack",
	}
	if tok := strings.TrimSpace(traffic.GetConfig().Apisix.AdmitCallbackToken); tok != "" {
		conf["token"] = tok
	}
	if cfg == nil {
		return conf
	}
	if cfg.Mode == gateway.AdmitModeJWT && strings.TrimSpace(cfg.JwksUri) != "" {
		conf["jwks_uri"] = strings.TrimSpace(cfg.JwksUri)
	}
	if cfg.Mode == gateway.AdmitModeUserCenter {
		if uri := strings.TrimSpace(cfg.DirectoryUri); uri != "" {
			conf["directory_uri"] = uri
		}
		if tok := strings.TrimSpace(cfg.DirectoryToken); tok != "" {
			conf["directory_token"] = tok
		}
	}
	return conf
}
