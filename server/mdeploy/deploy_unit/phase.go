package deployunit

import "strings"

// UNIT_PHASE 部署单元运行态（跨平台统一抽象，对齐 K8s Deployment / Argo Health 等行业实践）。
// 与 UNIT_STATUS（管理态：启用/停用/删除中）正交：管理态控制「是否允许运维」，运行态描述「目标侧观测结果」。
type UNIT_PHASE string

func (p UNIT_PHASE) String() string { return string(p) }

const (
	// 仅有配置定义，尚未成功部署过（创建默认；对齐「创建 ≠ 部署」）
	PHASE_PENDING UNIT_PHASE = "pending"
	// 首次发布或滚动升级进行中（≈ Deployment Progressing）
	PHASE_DEPLOYING UNIT_PHASE = "deploying"
	// 期望副本就绪、服务正常可用（≈ Available / Healthy）
	PHASE_RUNNING UNIT_PHASE = "running"
	// 回滚发布进行中
	PHASE_ROLLING_BACK UNIT_PHASE = "rolling_back"
	// 发布门禁/金丝雀等待人工推进（≈ Paused）
	PHASE_PAUSED UNIT_PHASE = "paused"
	// 降级运行：仍有可用副本承接流量，但未达期望或新版本失败后旧版本兜底（≈ Degraded）
	PHASE_DEGRADED UNIT_PHASE = "degraded"
	// 部署失败且基本不可用（无就绪副本 / 故障失败）
	PHASE_FAILED UNIT_PHASE = "failed"
	// 已停止：期望/实际副本为 0，但目标侧工作负载对象仍在（K8s：Deployment replicas=0）
	PHASE_STOPPED UNIT_PHASE = "stopped"
	// 已释放：目标侧工作负载对象已删除（K8s：Deployment 都不存在）；部署单元与部署记录仍保留
	PHASE_RELEASED UNIT_PHASE = "released"
	// 管理挂起：对应管理态停用，不再纳入常规发布观测
	PHASE_SUSPENDED UNIT_PHASE = "suspended"
	// 无法观测或状态未映射
	PHASE_UNKNOWN UNIT_PHASE = "unknown"
)

var knownPhases = map[UNIT_PHASE]struct{}{
	PHASE_PENDING:      {},
	PHASE_DEPLOYING:    {},
	PHASE_RUNNING:      {},
	PHASE_ROLLING_BACK: {},
	PHASE_PAUSED:       {},
	PHASE_DEGRADED:     {},
	PHASE_FAILED:       {},
	PHASE_STOPPED:      {},
	PHASE_RELEASED:     {},
	PHASE_SUSPENDED:    {},
	PHASE_UNKNOWN:      {},
}

// NormalizePhase 规范化运行态；空或未识别 → unknown。
func NormalizePhase(raw string) UNIT_PHASE {
	p := UNIT_PHASE(strings.ToLower(strings.TrimSpace(raw)))
	if p == "" {
		return PHASE_UNKNOWN
	}
	// 历史别名：scaled_down → stopped
	if p == "scaled_down" {
		p = PHASE_STOPPED
	}
	if _, ok := knownPhases[p]; ok {
		return p
	}
	return PHASE_UNKNOWN
}

// ValidPhase 是否已登记（含 unknown）。
func ValidPhase(p UNIT_PHASE) bool {
	_, ok := knownPhases[NormalizePhase(string(p))]
	return ok
}

// DerivePhaseFromReplicas 根据副本就绪情况推导稳态运行态（无进行中的发布时）。
// desired=0 且曾部署过 → 已停止（对象仍在）；从未部署 → 待部署。
// 「已释放」仅在目标侧对象删除时由 MarkReleased 显式写入，不由此函数推导。
func DerivePhaseFromReplicas(ready, desired int, hadSuccessfulDeploy bool) UNIT_PHASE {
	if desired <= 0 {
		if hadSuccessfulDeploy {
			return PHASE_STOPPED
		}
		return PHASE_PENDING
	}
	if ready <= 0 {
		if hadSuccessfulDeploy {
			return PHASE_FAILED
		}
		return PHASE_PENDING
	}
	if ready < desired {
		return PHASE_DEGRADED
	}
	return PHASE_RUNNING
}
