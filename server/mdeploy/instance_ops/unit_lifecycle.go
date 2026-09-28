package instanceops

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// RuntimeWorkload 目标侧是否仍存在可观测工作负载（Deployment / 实例等）。
type RuntimeWorkload struct {
	HasDeployment bool
	InstanceCount int
}

func (w RuntimeWorkload) HasWorkload() bool {
	return w.HasDeployment || w.InstanceCount > 0
}

// EvaluateUnitDelete 删除部署单元的前置条件：先释放（运行态 released），或从未部署（pending 且无工作负载）。
func EvaluateUnitDelete(unit *deployunit.DeployUnit, runtime RuntimeWorkload) (allowed bool, reason string) {
	if unit == nil {
		return false, "部署单元不存在"
	}
	if unit.Status == deployunit.UNIT_STATUS_DELETING {
		return false, "部署单元删除中"
	}
	if runtime.HasWorkload() {
		return false, "目标侧仍存在工作负载或实例，请先执行「释放」"
	}
	phase := deployunit.NormalizePhase(string(unit.Phase))
	switch phase {
	case deployunit.PHASE_RELEASED:
		return true, ""
	case deployunit.PHASE_PENDING:
		return true, ""
	default:
		return false, "请先执行「释放」，运行态为「已释放」后方可删除"
	}
}

// EvaluateUnitRelease 是否允许执行释放。
func EvaluateUnitRelease(unit *deployunit.DeployUnit, runtime RuntimeWorkload) (allowed bool, reason string) {
	if unit == nil {
		return false, "部署单元不存在"
	}
	if unit.Status == deployunit.UNIT_STATUS_DELETING {
		return false, "部署单元删除中"
	}
	phase := deployunit.NormalizePhase(string(unit.Phase))
	if phase == deployunit.PHASE_RELEASED && !runtime.HasWorkload() {
		return false, "当前已为「已释放」状态"
	}
	if !runtime.HasWorkload() && phase != deployunit.PHASE_RELEASED {
		return false, "无可释放的工作负载或实例"
	}
	return true, ""
}

// EvaluateUnitScale 调整副本：与重启/停止相同，目标侧须仍有工作负载。
func EvaluateUnitScale(unit *deployunit.DeployUnit, runtime RuntimeWorkload) (allowed bool, reason string) {
	if unit != nil && unit.Kind != "" && unit.Kind != deployunit.KIND_DEPLOYMENT {
		switch unit.Kind {
		case deployunit.KIND_STATEFULSET:
			return false, "有状态副本请到「部署配置」改实例数量"
		case deployunit.KIND_DAEMONSET:
			return false, "DaemonSet 不按副本扩缩"
		default:
			return false, "当前形态不支持运行面调整副本"
		}
	}
	return EvaluateUnitRestartStop(unit, runtime)
}

// EvaluateUnitRestartStop 重启/停止要求目标侧仍有工作负载，且未处于已释放态。
func EvaluateUnitRestartStop(unit *deployunit.DeployUnit, runtime RuntimeWorkload) (allowed bool, reason string) {
	if unit == nil {
		return false, "部署单元不存在"
	}
	phase := deployunit.NormalizePhase(string(unit.Phase))
	if phase == deployunit.PHASE_RELEASED {
		return false, "已释放，无法执行该操作"
	}
	if !runtime.HasWorkload() {
		return false, "目标侧无工作负载或实例"
	}
	return true, ""
}
