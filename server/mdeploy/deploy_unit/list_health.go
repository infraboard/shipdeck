package deployunit

import "strings"

// ListHealthFromStored 列表用健康：由已落库运行态 + 就绪数推导，不打集群。
// 与 live Observe 不是同一句话；值班扫一眼够用，详情仍以观测为准。
func ListHealthFromStored(unit *DeployUnit) WorkloadHealth {
	if unit == nil {
		return WORKLOAD_HEALTH_UNKNOWN
	}
	switch NormalizePhase(string(unit.Phase)) {
	case PHASE_PENDING, PHASE_RELEASED, PHASE_STOPPED, PHASE_SUSPENDED:
		return WORKLOAD_HEALTH_ABSENT
	case PHASE_FAILED:
		return WORKLOAD_HEALTH_FAILED
	case PHASE_DEGRADED:
		return WORKLOAD_HEALTH_DEGRADED
	case PHASE_DEPLOYING, PHASE_ROLLING_BACK, PHASE_PAUSED:
		return WORKLOAD_HEALTH_PROGRESSING
	case PHASE_RUNNING:
		if unit.DesiredReplicas > 0 && unit.ReadyReplicas < unit.DesiredReplicas {
			return WORKLOAD_HEALTH_DEGRADED
		}
		return WORKLOAD_HEALTH_HEALTHY
	default:
		return WORKLOAD_HEALTH_UNKNOWN
	}
}

// IsUnhealthyStored 列表「仅不健康」：降级 / 失败 / 未知（含运行中就绪不足）。
// 不含待部署、已停止、已释放、发布中（那些不是值班着火）。
func IsUnhealthyStored(unit *DeployUnit) bool {
	switch ListHealthFromStored(unit) {
	case WORKLOAD_HEALTH_DEGRADED, WORKLOAD_HEALTH_FAILED, WORKLOAD_HEALTH_UNKNOWN:
		return true
	default:
		return false
	}
}

// UnhealthyListPhases 列表 unhealthy=true 的明确 phase（impl 另 OR running 就绪不足、空 phase）。
func UnhealthyListPhases() []UNIT_PHASE {
	return []UNIT_PHASE{PHASE_DEGRADED, PHASE_FAILED, PHASE_UNKNOWN}
}

// NeedsLaneRemediation 蓝绿 / 金丝雀 / 多槽：版本回滚须伴随恢复基线切流（单元 RollbackDeployUnit 适配器内做）；无 Diff 不是版本回滚。
func NeedsLaneRemediation(unit *DeployUnit) bool {
	if unit == nil {
		return false
	}
	switch unit.ReleaseShape {
	case SHAPE_BLUE_GREEN, SHAPE_MULTI_SLOT, SHAPE_GRAY:
		return true
	}
	if strings.TrimSpace(unit.LaneId) == "" {
		return false
	}
	if unit.LaneIntegrity != nil && len(unit.LaneIntegrity.SiblingIds) > 1 {
		return true
	}
	return false
}

// SupportsRollback 该 platform/kind 是否已适配版本回滚（权威：DeployUnitCatalog.RollbackSupport）。
// value 形如 "k8s/deployment"；"vm/*" 表示该平台全部形态。
func SupportsRollback(platform PLATFORM, kind UNIT_KIND) bool {
	p := strings.TrimSpace(string(platform))
	k := strings.TrimSpace(string(kind))
	if p == "" {
		return false
	}
	exact := p + "/" + k
	wildcard := p + "/*"
	for _, opt := range DefaultDeployUnitCatalog().RollbackSupport {
		if opt == nil {
			continue
		}
		v := strings.TrimSpace(opt.Value)
		if v == exact || v == wildcard {
			return true
		}
	}
	return false
}

// UnitSupportsRollback 部署单元是否可走 RollbackDeployUnit。
func UnitSupportsRollback(unit *DeployUnit) bool {
	if unit == nil {
		return false
	}
	return SupportsRollback(unit.Platform, unit.Kind)
}
