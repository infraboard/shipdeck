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
	target, viaProbe := deployunit.SelectGatewayCheck(acc.URL, route, acc.ProbePath)
	out := deployunit.ExecuteGatewayCheck(ctx, target, acc.Host, viaProbe)
	out.Route = route
	if strings.TrimSpace(unit.LaneId) != "" {
		out.Note = "只验证本单元发布到网关上的这一条路由，不检查同泳道的其它服务"
	}
	return &out, nil
}
