package gateway

import "strings"

// OrphanView 一个资源参与孤儿判定的最小视图（纯数据 ✓，便于单测 ✓，与 `LiveUnitRef` 同法 ✓）。
type OrphanView struct {
	Id        string
	Name      string
	Managed   bool
	LaneId    string
	ServiceId string
}

// OrphanSelection 一条被判为孤儿的资源，以及是否因**安全兜底**而保留。
type OrphanSelection struct {
	Id     string
	Name   string
	Reason string
	// Held=true 表示判据说它是孤儿，但**账本能推出这条 id**（在用入口/泳道/灰度）⇒ 保留不删 ✓。
	Held bool
}

// SelectOrphanRoutes 选出**可以删**的孤儿路由（纯函数 ✓）。
//
// 三层判据（缺一不可 ✓）：
//  1. 纳管（`managed-by=mdeploy`）✓ —— 人工建的对象永不碰 ✓；
//  2. `IsOrphanManagedRoute` 左连账本失败 ✓；
//  3. **不在兜底集合里** ✓ —— 账本仍能推出这条 id 就保留 ✓（宁可漏删 ✗ 也不能误删 ✓）。
//
// `laneFilter` 非空时只选该泳道的（先小范围试 ✓）。
func SelectOrphanRoutes(views []OrphanView, live RouteLiveIndex, keep map[string]struct{}, laneFilter string) []OrphanSelection {
	laneFilter = strings.TrimSpace(laneFilter)
	out := make([]OrphanSelection, 0, len(views))
	for _, v := range views {
		id := strings.TrimSpace(v.Id)
		if id == "" || !v.Managed {
			continue
		}
		laneID := strings.TrimSpace(v.LaneId)
		if laneFilter != "" && laneID != laneFilter {
			continue
		}
		svcID := strings.TrimSpace(v.ServiceId)
		if !IsOrphanManagedRoute(true, laneID, svcID, live) {
			continue
		}
		sel := OrphanSelection{
			Id:     id,
			Name:   v.Name,
			Reason: "纳管路由，账本里左连不到存活单元（lane=" + dashIfEmpty(laneID) + " service=" + dashIfEmpty(svcID) + "）",
		}
		if _, ok := keep[id]; ok {
			sel.Held = true
			sel.Reason += "；但账本仍能推出该入口/泳道路由，按安全兜底保留"
		}
		out = append(out, sel)
	}
	return out
}

// SelectOrphanUpstreams 选出**可以删**的孤儿上游（纯函数 ✓）。
//
// 判据：纳管 ✓ + **没有任何路由引用**（`refCounts[id]==0` ✓）+ 不在兜底集合里 ✓。
// `refCounts` 用**计数**传进来 ✓：同一次清理里删掉一条路由后调用方会减一 ✓，
// 只有"引用它的路由都删光了"才轮到删上游 ✓。
func SelectOrphanUpstreams(views []OrphanView, refCounts map[string]int, keep map[string]struct{}, laneFilter string) []OrphanSelection {
	laneFilter = strings.TrimSpace(laneFilter)
	out := make([]OrphanSelection, 0, len(views))
	for _, v := range views {
		id := strings.TrimSpace(v.Id)
		if id == "" || !v.Managed {
			continue
		}
		if refCounts[id] > 0 {
			continue
		}
		laneID := strings.TrimSpace(v.LaneId)
		if laneFilter != "" && laneID != laneFilter {
			continue
		}
		sel := OrphanSelection{
			Id:     id,
			Name:   v.Name,
			Reason: "纳管上游，没有任何路由引用它",
		}
		if _, ok := keep[id]; ok {
			sel.Held = true
			sel.Reason += "；但账本仍能推出该路由/上游 id，按安全兜底保留"
		}
		out = append(out, sel)
	}
	return out
}

func dashIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
