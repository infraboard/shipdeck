package impl

import (
	"context"

	"github.com/infraboard/mcube/v2/exception"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// RedeployDeployUnit 把部署单元的**当前期望态**重新下发一遍（重建工作负载 + Service）。
//
// 入口归属与两条不变量见 `servicedeploy.BuildRedeploySpec` ✓ —— 本方法**只做三件事** ✓：
// 取单元 ✓ → 组装规格（纯函数 ✓）→ 交给**唯一**部署实现 ✓。**不写第二份部署逻辑** ✗。
//
// 有意**不**做的事：
//   - 不碰会话 / 不推进会话阶段 ✓（重下发不是发布 ✓）；
//   - 不改容量 ✓（不设 `ScaleOnly` ✓，也不改 `desired_replicas` ✓）；
//   - 不换制品 ✓（纯函数里制品字段原样抄自单元 ✓）。
//
// 并发保护 ✓：同一单元已有在途部署时由 `CreateServiceDeploy` 的
// `requireNoActiveDeployOnUnit` 拒（409）✓ —— **不在这里重复判一遍** ✗（A36 的既有唯一判据 ✓）。
func (i *ServiceDeployServiceImpl) RedeployDeployUnit(ctx context.Context, in *servicedeploy.RedeployDeployUnitRequest) (*servicedeploy.ServiceDeploy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, &deployunit.DescribeDeployUnitRequest{
		DeployUnitId: in.DeployUnitId,
		Namespace:    in.Namespace,
	})
	if err != nil {
		return nil, err
	}

	spec, err := servicedeploy.BuildRedeploySpec(unit, in.Reason, in.CreateBy)
	if err != nil {
		return nil, err
	}
	return i.CreateServiceDeploy(ctx, &servicedeploy.CreateServiceDeployRequest{CreateServiceDeploySpec: spec})
}
