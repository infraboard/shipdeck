package gateway

import "strings"

// RouteLiveIndex 环境内「仍活着」的泳道绑定索引，用于判定纳管路由是否孤儿。
// key = lane_id → 该泳道上仍有部署单元的 service_id 集合。
type RouteLiveIndex struct {
	byLane map[string]map[string]struct{}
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
	idx := RouteLiveIndex{byLane: map[string]map[string]struct{}{}}
	for _, u := range units {
		if !u.Live {
			continue
		}
		lid := strings.TrimSpace(u.LaneId)
		if lid == "" {
			continue
		}
		sid := strings.TrimSpace(u.ServiceId)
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

// IsOrphanManagedRoute 纳管路由孤儿判定：
// - 非纳管：永非孤儿
// - 纳管但缺 lane_id：孤儿（无法左连）
// - 纳管且有 lane：环境内无对应存活 DeployUnit 则孤儿
func IsOrphanManagedRoute(managed bool, laneID, serviceID string, live RouteLiveIndex) bool {
	if !managed {
		return false
	}
	laneID = strings.TrimSpace(laneID)
	if laneID == "" {
		return true
	}
	return !live.HasLive(laneID, serviceID)
}
