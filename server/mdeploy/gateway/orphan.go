package gateway

import "strings"

// RouteLiveIndex 环境内「仍活着」的泳道绑定索引，用于判定纳管路由是否孤儿。
//
// 两个维度都要有（真实误判代价 ✓）：`byLane` 回答"这条泳道还在不在" ✓；
// `byService` 回答"这个服务还有没有活着的单元" ✓ —— 缺后者时，
// **没有 lane 标签**的路由（入口 / 单槽服务，平台本来就写不出 lane ✗）会被一律判成孤儿 ✗，
// 实测把**线上正式入口** `demo-shop-web-prod` / `demo-worker-prod` 都标成孤儿 ✗（见 `APISIX_K8S_MIGRATION.md` §4.10③ ✓）。
type RouteLiveIndex struct {
	byLane    map[string]map[string]struct{}
	byService map[string]struct{}
}

// LiveUnitRef 构造索引所需的最小单元视图（避免 gateway 测试依赖 deploy_unit 全量模型）。
type LiveUnitRef struct {
	LaneId    string
	ServiceId string
	// Live=false 表示删除中等不应再算「泳道仍在」的单元。
	Live bool
}

// BuildRouteLiveIndex 从单元引用构建索引。
func BuildRouteLiveIndex(units []LiveUnitRef) RouteLiveIndex {
	idx := RouteLiveIndex{
		byLane:    map[string]map[string]struct{}{},
		byService: map[string]struct{}{},
	}
	for _, u := range units {
		if !u.Live {
			continue
		}
		sid := strings.TrimSpace(u.ServiceId)
		if sid != "" {
			idx.byService[sid] = struct{}{}
		}
		lid := strings.TrimSpace(u.LaneId)
		if lid == "" {
			continue
		}
		set, ok := idx.byLane[lid]
		if !ok {
			set = map[string]struct{}{}
			idx.byLane[lid] = set
		}
		set[sid] = struct{}{}
	}
	return idx
}

// HasLive 环境内是否仍有单元承载该泳道。
// - serviceID 非空：必须同服务仍有单元（避免跨服务假活）
// - serviceID 空：任意同泳道单元即可（兼容旧路由缺 service label）
func (idx RouteLiveIndex) HasLive(laneID, serviceID string) bool {
	laneID = strings.TrimSpace(laneID)
	if laneID == "" || idx.byLane == nil {
		return false
	}
	services, ok := idx.byLane[laneID]
	if !ok || len(services) == 0 {
		return false
	}
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return true
	}
	_, ok = services[serviceID]
	return ok
}

// HasLiveService 该服务在环境内是否仍存在存活单元（不看泳道）。
func (idx RouteLiveIndex) HasLiveService(serviceID string) bool {
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" || idx.byService == nil {
		return false
	}
	_, ok := idx.byService[serviceID]
	return ok
}

// IsOrphanManagedRoute 纳管路由孤儿判定：
// - 非纳管：永非孤儿
// - 纳管且有 lane 标签：环境内该泳道**同服务**无存活单元才是孤儿（保持既有语义 ✓）
// - 纳管但缺 lane 标签：**不能**一律当孤儿 ✗ —— 入口 / 单槽服务的路由本来就可能没有泳道 ✓
//   ⇒ 有 service 标签时按"服务是否还活着"左连 ✓（避免误判线上正式入口 ✗）；
//   两个标签都空才是**真连不上** ✓（只有它才是不问服务、可判定为孤儿的形态 ✓）。
func IsOrphanManagedRoute(managed bool, laneID, serviceID string, live RouteLiveIndex) bool {
	if !managed {
		return false
	}
	laneID = strings.TrimSpace(laneID)
	if laneID == "" {
		serviceID = strings.TrimSpace(serviceID)
		if serviceID == "" {
			return true
		}
		return !live.HasLiveService(serviceID)
	}
	return !live.HasLive(laneID, serviceID)
}
