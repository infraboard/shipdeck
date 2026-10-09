package impl

import (
	"context"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"

	"github.com/infraboard/mcube/v2/exception"
)

// gatewayCheckTimeout 与 `ExecuteGatewayCheckCall` 内的 5s 对齐 ✓（两处不一致会让报文与结论互相矛盾 ✗）。
const gatewayCheckTimeout = 5 * time.Second

func (i *DeployUnitServiceImpl) GatewayCheck(ctx context.Context, in *deployunit.GatewayCheckRequest) (*deployunit.GatewayCheckResult, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getById(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	acc := accessForUnit(ctx, unit, nil)
	if reason := deployunit.GatewayCheckBlockReason(acc); reason != "" {
		return &deployunit.GatewayCheckResult{Message: reason}, nil
	}
	route := deployunit.PublishedRouteURI(unit.Exposure, acc.URL)
	// Host 要带哪个由**纯函数**给出 ✓：灰度槽不带克隆来的 `pre.` 域名 ✗（否则测到别的泳道 ✓），
	// 但是**自己**的域名照带 ✓（否则根路由的裸 `/version` 会打到别人 ✗，见 A49 ✓）。
	checkHost := deployunit.GatewayCheckHost(unit, acc)
	// 打哪个地址**只认** `acc.GatewayCheckURL` ✓ —— 它是读路径用**地址来源**（数据面 origin ✓）
	// + 业务 `Host` 派生出来的唯一结果 ✓（`deployunit.ComposeCheckURL` ✓），
	// 这里**不再**自己按 `acc.URL`（展示串 ✗）算一遍 ✗：那会把业务域名当成要连的地址 ✗，
	// 报出假的"网关入口不可达" ✗（真实踩到 ✓，见 A52 ✓）。
	target := strings.TrimSpace(acc.GatewayCheckURL)
	if target == "" {
		return &deployunit.GatewayCheckResult{
			URL: target, Route: deployunit.PublishedRouteURI(unit.Exposure, acc.URL),
			Message: "还没有可测试的访问地址",
		}, nil
	}
	viaProbe := true
	resolved, err := deployunit.ApplyGatewayCheckURLAllowHost(target, route, in.URL, checkHost)
	if err != nil {
		return &deployunit.GatewayCheckResult{Message: err.Error(), URL: target, Route: route}, nil
	}
	if strings.TrimSpace(in.URL) != "" {
		viaProbe = false
	}
	target = resolved
	// **"谁在观测"由网关地址形态决定** ✓（见 `clusterproxy.HTTPClientFor` ✓）：
	// 网关进集群后地址是 `<svc>.<ns>.svc` ✓ ⇒ 平台本机必然解析不了 ✗（真实踩到：
	// 网关明明在线、连通测试却整块报"网关入口不可达" ✗ —— 显示/探测/数据面都在指集群内网关，
	// 只有**传输**还在用平台本机 ✗，见 A43 ✓）。
	client, err := clusterproxy.HTTPClientFor(ctx, unit.EnvironmentId, target, gatewayCheckTimeout)
	if err != nil {
		// 通道判定不出来就**明说** ✗（降级成直连会给出假的"不可达" ✗，比报错更难查 ✗）。
		return &deployunit.GatewayCheckResult{
			URL: target, Route: route,
			Message: "无法确定到该网关的通道：" + err.Error(),
		}, nil
	}
	out := deployunit.ExecuteGatewayCheckCall(ctx, deployunit.GatewayCheckCall{
		URL: target, Host: checkHost, ViaProbe: viaProbe,
		HeaderName: in.HeaderName, HeaderValue: in.HeaderValue,
		Method: in.Method, Body: in.Body,
		Client: client,
	})
	out.Route = route
	deployunit.AnnotateGatewayCheck(unit, &out)
	if strings.TrimSpace(unit.LaneId) != "" && out.Note == "" {
		out.Note = "只验证本单元发布到网关上的这一条路由，不检查同泳道的其它服务"
	}
	return &out, nil
}
