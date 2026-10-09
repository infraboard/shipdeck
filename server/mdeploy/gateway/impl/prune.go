package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

// PruneOrphans 清理**真孤儿**路由 / 上游（`APISIX_K8S_MIGRATION.md` §5.2 ✓）。
//
// 为什么不能按 `routes?orphan=true` 直接删 ✗（真实代价 ✓）：那个布尔曾把
// **线上正式入口** `demo-shop-web-prod` / `demo-worker-prod` 与 6 条**在用** `--gray`
// 路由一起标成孤儿 ✗ ⇒ 照它删会**删掉线上入口** ✗。
//
// 判据（全部在 `SelectOrphanRoutes` / `SelectOrphanUpstreams` 里，纯函数 + 用例 ✓）：
//  1. **纳管标记** ✓：只动 `managed-by=mdeploy` 的对象 ✓（人工建的永不碰 ✓）；
//  2. **左连账本** ✓：`IsOrphanManagedRoute` ✓（已修：缺 lane 但有 service 标签不再误判 ✓）；
//  3. **在用路由兜底集合** ✓：凡是**账本能推出的任何路由 id**（入口 / 泳道 / 灰度 ✓）
//     一概不删 ✓ —— 即使判据漏判，也不会删到在用的那一条 ✓。
//
// ⚠️ 账本视图必须是**全局**的 ✓（见 `globalUnits` ✓）：同一物理 APISIX 被多环境共享 ✓，
// 按本环境建索引会把**别的环境的生产路由**整批误判成孤儿 ✗（实测 13 条 ✗）。
//
// `dry_run` **默认 true** ✓：先出清单人工过一遍，再显式关掉 ✓（删除是不可逆的 ✓）。
func (i *GatewayServiceImpl) PruneOrphans(ctx context.Context, in *gateway.PruneOrphansRequest) (*gateway.PruneOrphansResult, error) {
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
	probe, routes, ups := i.observe(ctx, fac)
	if probe != nil && !probe.Connected {
		return nil, exception.NewBadRequest("网关未连通，无法对账孤儿：%s", strings.TrimSpace(probe.Message))
	}

	units, err := i.globalUnits(ctx)
	if err != nil {
		return nil, err
	}
	live := gateway.BuildRouteLiveIndex(liveRefsOf(units))
	keep := inUseRouteIDs(units)

	out := &gateway.PruneOrphansResult{
		GatewayId:     fac.Id,
		EnvironmentId: fac.EnvironmentId,
		DryRun:        in.EffectiveDryRun(),
		Items:         []gateway.OrphanItem{},
	}

	// 路由引用计数：删掉一条路由后减一 ✓ —— 只有"引用它的路由都删光了"才轮到删上游 ✓。
	refCounts := map[string]int{}
	routeViews := make([]gateway.OrphanView, 0, len(routes))
	for _, r := range routes {
		if up := strings.TrimSpace(r.UpstreamID); up != "" {
			refCounts[up]++
		}
		id := strings.TrimSpace(r.ID)
		if id == "" {
			continue
		}
		routeViews = append(routeViews, gateway.OrphanView{
			Id:        id,
			Name:      r.Name,
			Managed:   gateway.IsManaged(r.Labels),
			LaneId:    gateway.LaneIDFromLabels(r.Labels),
			ServiceId: gateway.ServiceIDFromLabels(r.Labels),
		})
	}

	for _, sel := range gateway.SelectOrphanRoutes(routeViews, live, keep, in.LaneId) {
		out.Items = append(out.Items, i.actOnRoute(ctx, fac, sel, &refCounts, out))
	}

	upViews := make([]gateway.OrphanView, 0, len(ups))
	for _, u := range ups {
		id := strings.TrimSpace(u.ID)
		if id == "" {
			continue
		}
		upViews = append(upViews, gateway.OrphanView{
			Id:      id,
			Name:    u.Name,
			Managed: gateway.IsManaged(u.Labels),
			LaneId:  gateway.LaneIDFromLabels(u.Labels),
		})
	}
	for _, sel := range gateway.SelectOrphanUpstreams(upViews, refCounts, keep, in.LaneId) {
		out.Items = append(out.Items, i.actOnUpstream(ctx, fac, sel, out))
	}

	out.Total = len(out.Items)
	return out, nil
}

// actOnRoute 落地一条路由清理决定；返回要落进明细的条目 ✓（`refCounts` 就地递减 ✓）。
func (i *GatewayServiceImpl) actOnRoute(ctx context.Context, fac *facility.Facility, sel gateway.OrphanSelection, refCounts *map[string]int, out *gateway.PruneOrphansResult) gateway.OrphanItem {
	return i.act(ctx, fac, gateway.OrphanKindRoute, sel, out, func() error {
		route := i.routeByID(ctx, fac, sel.Id)
		if err := i.deleteRoute(ctx, fac, sel.Id); err != nil {
			return err
		}
		if up := strings.TrimSpace(route); up != "" && (*refCounts)[up] > 0 {
			(*refCounts)[up]--
		}
		return nil
	})
}

func (i *GatewayServiceImpl) actOnUpstream(ctx context.Context, fac *facility.Facility, sel gateway.OrphanSelection, out *gateway.PruneOrphansResult) gateway.OrphanItem {
	return i.act(ctx, fac, gateway.OrphanKindUpstream, sel, out, func() error {
		return i.deleteUpstream(ctx, fac, sel.Id)
	})
}

// act 统一的"演练 / 兜底保留 / 真删 / 失败"分支 —— 路由与上游**共用同一套**决策 ✓（不写两遍 ✗）。
func (i *GatewayServiceImpl) act(ctx context.Context, fac *facility.Facility, kind string, sel gateway.OrphanSelection, out *gateway.PruneOrphansResult, doDelete func() error) gateway.OrphanItem {
	item := gateway.OrphanItem{Kind: kind, Id: sel.Id, Name: sel.Name, Reason: sel.Reason}
	switch {
	case sel.Held:
		item.Message = "账本仍能推出该入口/泳道路由，按安全兜底保留（不删）"
	case out.DryRun:
		item.Message = "演练：未删除"
	default:
		if err := doDelete(); err != nil {
			item.Message = "删除失败：" + err.Error()
			out.Failed++
			break
		}
		item.Deleted = true
		out.Deleted++
	}
	return item
}

// deleteRoute / deleteUpstream 每次重解析 Admin 客户端 —— 与写路径同源 ✓
//（`clientFromFacility` ✓：'怎么到达网关'只有一处规则 ✓，这里不自己拼地址 ✗）。
func (i *GatewayServiceImpl) deleteRoute(ctx context.Context, fac *facility.Facility, routeID string) error {
	cli, err := clientFromFacility(ctx, fac)
	if err != nil {
		return err
	}
	defer func() { _ = cli.Close() }()
	return cli.DeleteRoute(ctx, routeID)
}

func (i *GatewayServiceImpl) deleteUpstream(ctx context.Context, fac *facility.Facility, upID string) error {
	cli, err := clientFromFacility(ctx, fac)
	if err != nil {
		return err
	}
	defer func() { _ = cli.Close() }()
	return cli.DeleteUpstream(ctx, upID)
}

// routeByID 取该路由当前指向的上游 id（删完路由后要递减引用计数 ✓）。
func (i *GatewayServiceImpl) routeByID(ctx context.Context, fac *facility.Facility, routeID string) string {
	cli, err := clientFromFacility(ctx, fac)
	if err != nil {
		return ""
	}
	defer func() { _ = cli.Close() }()
	r, err := cli.GetRoute(ctx, routeID)
	if err != nil || r == nil {
		return ""
	}
	return strings.TrimSpace(r.UpstreamID)
}

// liveRefsOf 单元 → 孤儿判据所需的最小视图（与 `ListRoutes` 同口径 ✓，DELETING 不算活 ✓）。
func liveRefsOf(units []*deployunit.DeployUnit) []gateway.LiveUnitRef {
	refs := make([]gateway.LiveUnitRef, 0, len(units))
	for _, u := range units {
		if u == nil {
			continue
		}
		refs = append(refs, gateway.LiveUnitRef{
			LaneId:    u.LaneId,
			ServiceId: u.ServiceId,
			Live:      u.Status != deployunit.UNIT_STATUS_DELETING,
		})
	}
	return refs
}

// inUseRouteIDs 账本里**能推出的所有**路由 id（入口 / 泳道 / 灰度）+
// 单元 traffic_binding 里显式写下的 `gateway_ref` ✓ —— 清理时的**安全兜底集合** ✓。
//
// 宁可少删（漏掉一个孤儿只是脏数据 ✓），也不能多删（删掉在用入口是**线上事故** ✗）。
func inUseRouteIDs(units []*deployunit.DeployUnit) map[string]struct{} {
	out := map[string]struct{}{}
	groups := map[string][]*deployunit.DeployUnit{}
	for _, u := range units {
		if u == nil || u.Status == deployunit.UNIT_STATUS_DELETING {
			continue
		}
		if u.TrafficBinding != nil {
			if ref := strings.TrimSpace(u.TrafficBinding.GatewayRef); ref != "" {
				out[ref] = struct{}{}
			}
		}
		key := strings.TrimSpace(u.ServiceId) + "\x00" + strings.TrimSpace(u.LaneId)
		groups[key] = append(groups[key], u)
	}
	for _, g := range groups {
		rc := traffic.BuildRouteContext(namespaceOf(g), firstServiceID(g), "", firstLaneID(g), g)
		if id, err := traffic.RouteID(rc); err == nil && id != "" {
			out[id] = struct{}{}
			out[traffic.GrayRouteID(id)] = struct{}{}
		}
		if id := deployunit.ServingEntryRouteID(g); id != "" {
			out[id] = struct{}{}
			out[traffic.GrayRouteID(id)] = struct{}{}
		}
	}
	return out
}

func firstServiceID(units []*deployunit.DeployUnit) string {
	for _, u := range units {
		if u != nil && strings.TrimSpace(u.ServiceId) != "" {
			return strings.TrimSpace(u.ServiceId)
		}
	}
	return ""
}

func firstLaneID(units []*deployunit.DeployUnit) string {
	for _, u := range units {
		if u != nil && strings.TrimSpace(u.LaneId) != "" {
			return strings.TrimSpace(u.LaneId)
		}
	}
	return ""
}
