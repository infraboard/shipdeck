package impl

import (
	"context"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
)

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
	target := strings.TrimSpace(acc.GatewayCheckURL)
	viaProbe := true
	if target == "" {
		target, viaProbe = deployunit.SelectGatewayCheck(acc.URL, route, acc.ProbePath)
	}
	resolved, err := deployunit.ApplyGatewayCheckURLAllowHost(target, route, in.URL, acc.Host)
	if err != nil {
		return &deployunit.GatewayCheckResult{Message: err.Error(), URL: target, Route: route}, nil
	}
	if strings.TrimSpace(in.URL) != "" {
		viaProbe = false
	}
	target = resolved
	out := deployunit.ExecuteGatewayCheckCall(ctx, deployunit.GatewayCheckCall{
		URL: target, Host: acc.Host, ViaProbe: viaProbe,
		HeaderName: in.HeaderName, HeaderValue: in.HeaderValue,
		Method: in.Method, Body: in.Body,
	})
	out.Route = route
	deployunit.AnnotateGatewayCheck(unit, &out)
	if strings.TrimSpace(unit.LaneId) != "" && out.Note == "" {
		out.Note = "只验证本单元发布到网关上的这一条路由，不检查同泳道的其它服务"
	}
	return &out, nil
}
