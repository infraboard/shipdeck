package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

// ReconcileDataPlane 按**账本**把本网关下的正式 / 预发数据面重渲染一遍（A40 ✓，A4 的网关面对账器 ✓）。
//
// 为什么要有这个入口 ✗：`promote_weight` / `switch` / 挂 admit 插件都会**顺带**重渲染 ✓，
// 但三者都带**别的副作用** ✗（改权重 / 改准入）⇒ 当"账本已经收敛、数据面还没跟上"时，
// 没有任何入口能把数据面对齐 ✓（真实代价：`devops-server-pre-release` 记录层已是
// `…default.svc:80` ✓，数据面却一直停在旧地址 ✗）。
//
// 幂等 ✓、非破坏 ✓：调用的是与写路径**同一个** `ensureServing` / `EnsurePreRelease` ✓
//（保留已调好的节点权重 ✓，只增删账本差异 ✓）；**不改**权重 / 准入 / 灰度 ✓。
//
// 逐条泳道独立执行 ✓：一条失败**不阻断**其它泳道 ✓（否则一个坏预发会挡住全部收敛 ✗），
// 每条的结果都带人话原因 ✓（纪律：不能只看 HTTP 200 ✗）。
func (i *GatewayServiceImpl) ReconcileDataPlane(ctx context.Context, in *gateway.DataPlaneReconcileRequest) (*gateway.DataPlaneReconcileResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.FacilityId == "" {
		return nil, exception.NewBadRequest("facility_id is required")
	}
	fac, err := i.requireGateway(ctx, in.FacilityId, in.Namespace)
	if err != nil {
		return nil, err
	}

	// 只对账「真的落到这套网关」的单元 ✓ —— 与删除拦截 / usage 同源 ✓（`bindingsOf` ✓）。
	bindings, err := i.bindingsOf(ctx, fac)
	if err != nil {
		return nil, err
	}
	bound := make(map[string]struct{}, len(bindings))
	for _, b := range bindings {
		bound[b.DeployUnitId] = struct{}{}
	}

	units, err := i.envUnits(ctx, fac.EnvironmentId)
	if err != nil {
		return nil, err
	}

	// 归并：refs 保证与 units 同序 ✓（PlanReconcileLanes 的顺序即首次出现 ✓）；
	// groupUnits 供派发时取回该泳道的完整单元集合 ✓。
	refs := make([]gateway.ReconcileLaneRef, 0, len(units))
	groupUnits := map[string][]*deployunit.DeployUnit{}
	for _, u := range units {
		if u == nil {
			continue
		}
		if _, ok := bound[u.Id]; !ok {
			continue
		}
		refs = append(refs, gateway.ReconcileLaneRef{
			ServiceId:  u.ServiceId,
			LaneId:     u.LaneId,
			Serving:    isServingSlot(u),
			PreRelease: deployunit.IsPreReleaseUnit(u),
		})
		key := reconcileGroupKey(u.ServiceId, u.LaneId)
		groupUnits[key] = append(groupUnits[key], u)
	}

	lanes := gateway.PlanReconcileLanes(refs, in.LaneId)
	out := &gateway.DataPlaneReconcileResult{
		GatewayId:     fac.Id,
		EnvironmentId: fac.EnvironmentId,
		LaneFilter:    in.LaneId,
		Items:         make([]gateway.DataPlaneReconcileItem, 0, len(lanes)),
	}
	for _, lane := range lanes {
		group := groupUnits[reconcileGroupKey(lane.ServiceId, lane.LaneId)]
		rc := traffic.BuildRouteContext(namespaceOf(group), lane.ServiceId, fac.EnvironmentId, lane.LaneId, group)
		// 隐式依赖的单元没有钉网关 ⇒ 必须在这里**钉实**，否则 `pickGateway` 的选中结果
		// 就是"环境内唯一 shared"，与"我们要对账的这套网关"不一定同源 ✗（多套 shared 时会打错网关 ✗）。
		if strings.TrimSpace(rc.GatewayFacilityRef) == "" {
			rc.GatewayFacilityRef = fac.Id
		}
		routeID, _ := traffic.RouteID(rc)

		if lane.SkipReason != "" {
			out.Items = append(out.Items, gateway.DataPlaneReconcileItem{
				ServiceId: lane.ServiceId,
				LaneId:    lane.LaneId,
				RouteId:   routeID,
				Action:    "skip",
				Message:   lane.SkipReason,
			})
		}
		if lane.EnsurePreRelease {
			// 预发**逐单元**重渲染 ✓ —— 与写路径 `ensurePreReleaseBackendOnRead` 完全同构 ✓
			//（它也是拿单个 unit 建 RouteContext ✓）：预发路由 id = lane_id ✓，
			// 节点取**该单元**的 backend_ref ✓，不能把整个泳道的单元混在一起交给 `findPreUnit` 去猜 ✗。
			for _, u := range group {
				if !deployunit.IsPreReleaseUnit(u) {
					continue
				}
				unitRC := traffic.BuildRouteContext(u.Namespace, u.ServiceId, fac.EnvironmentId, u.LaneId,
					[]*deployunit.DeployUnit{u})
				if strings.TrimSpace(unitRC.GatewayFacilityRef) == "" {
					unitRC.GatewayFacilityRef = fac.Id
				}
				// 盖标必须与写路径同源 ✓（`ensurePreReleaseBackendOnRead` 也做这一步 ✓）：
				// ReleaseTag 为空会让 `ensurePreRoute` 走进"清插件"分支 ✗。
				unitRC.ReleaseTag = apprelease.LookupPreChainTag(ctx, u.Namespace, u.ServiceId, fac.EnvironmentId)
				unitRouteID, _ := traffic.RouteID(unitRC)
				out.Items = append(out.Items, runReconcileStep(ctx, unitRC, unitRouteID, "ensure_pre_release", traffic.ExecuteEnsurePreRelease))
			}
		}
		if lane.EnsureServing {
			// 账本里还没有入口路由（正式槽没开暴露 / 缺 gateway_ref）⇒ **不是数据面问题** ✗，
			// 是账本缺入口 ✓ ⇒ 报人话原因并**跳过**（不要拿 RouteID 的原始报错当"对账失败" ✗）。
			if _, err := traffic.RouteID(rc); err != nil {
				reason := deployunit.ServingEntryRouteProblem(group)
				if reason == "" {
					reason = err.Error()
				}
				out.Items = append(out.Items, gateway.DataPlaneReconcileItem{
					ServiceId: lane.ServiceId,
					LaneId:    lane.LaneId,
					Action:    "skip",
					Message:   reason,
				})
			} else {
				out.Items = append(out.Items, runReconcileStep(ctx, rc, routeID, "ensure_serving", traffic.ExecuteEnsureServing))
			}
		}
	}
	for _, it := range out.Items {
		switch {
		case it.Action == "skip":
			out.Skipped++
		case it.OK:
			out.Succeeded++
		default:
			out.Failed++
		}
	}
	out.Total = len(out.Items)
	return out, nil
}

// runReconcileStep 执行一步对账并落成明细（错误转人话 ✓，不外抛 ✗ —— 逐条泳道独立 ✓）。
func runReconcileStep(ctx context.Context, rc *traffic.RouteContext, routeID, action string, exec func(context.Context, *traffic.RouteContext) error) gateway.DataPlaneReconcileItem {
	item := gateway.DataPlaneReconcileItem{
		ServiceId: rc.ServiceId,
		LaneId:    rc.LaneId,
		RouteId:   routeID,
		Action:    action,
	}
	if err := exec(ctx, rc); err != nil {
		item.Message = err.Error()
		return item
	}
	item.OK = true
	return item
}

// reconcileGroupKey 与 `PlanReconcileLanes` 的分组键**完全一致** ✓（同 service + lane ✓）。
func reconcileGroupKey(serviceID, laneID string) string {
	return strings.TrimSpace(serviceID) + "\x00" + strings.TrimSpace(laneID)
}

// isServingSlot 与 traffic 侧 serving 判据同口径 ✓：排除灰度 / 预发，其余都算正式槽 ✓。
func isServingSlot(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	return !deployunit.IsPreReleaseUnit(u) && !deployunit.IsGrayUnit(u)
}

// namespaceOf 取组内第一个非空命名空间（多槽同泳道必然同空间 ✓）。
func namespaceOf(units []*deployunit.DeployUnit) string {
	for _, u := range units {
		if u == nil {
			continue
		}
		if ns := strings.TrimSpace(u.Namespace); ns != "" {
			return ns
		}
	}
	return ""
}
