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
// 没有要生效的规则时返回空。挂不上时返回给操作者看的原因，同步锁仍然占着。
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
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.LaneId = routeID
	q.PageSize = 20
	set, err := deployunit.GetService().QueryDeployUnit(ctx, q)
	if err != nil {
		return err
	}
	var unit *deployunit.DeployUnit
	if set != nil {
		for _, item := range set.Items {
			if item == nil {
				continue
			}
			if unit == nil {
				unit = item
			}
			if item.TrafficBinding != nil && item.TrafficBinding.Provider == deployunit.TRAFFIC_PROVIDER_APISIX {
				unit = item
				break
			}
		}
	}
	if unit == nil {
		return fmt.Errorf("泳道 %s 还没有部署单元，白名单插件挂不上去", routeID)
	}
	return traffic.GetService().InstallAdmitPlugin(ctx, &traffic.InstallAdmitPluginRequest{
		Namespace:     namespace,
		ServiceId:     unit.ServiceId,
		EnvironmentId: unit.EnvironmentId,
		LaneId:        routeID,
		Plugin:        admitPluginConf(base, gatewayID, routeID, cfg),
	})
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
