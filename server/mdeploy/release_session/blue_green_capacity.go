package releasesession

import (
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic"

	"github.com/infraboard/mcube/v2/exception"
)

func findLaneUnit(units []*deployunit.DeployUnit, unitID string) *deployunit.DeployUnit {
	for _, u := range units {
		if u != nil && u.Id == unitID {
			return u
		}
	}
	return nil
}

// unitCurrentDesired 以 DesiredReplicas 为准（含 0）；0 表示已缩空，不能回落到 Ready。
func unitCurrentDesired(u *deployunit.DeployUnit) int {
	if u == nil {
		return 0
	}
	return u.DesiredReplicas
}

func unitCapacityHeadroom(u *deployunit.DeployUnit) int {
	if u == nil {
		return 0
	}
	if u.DesiredReplicas >= u.ReadyReplicas {
		return u.DesiredReplicas
	}
	return u.ReadyReplicas
}

// unitReadyCapacity 缩主侧合计下界只认 Ready：未就绪的期望副本不能当已承接的容量。
func unitReadyCapacity(u *deployunit.DeployUnit) int {
	if u == nil {
		return 0
	}
	if u.ReadyReplicas < 0 {
		return 0
	}
	return u.ReadyReplicas
}

// OppositeSettled 对侧副本是否已沉降稳定：Ready == Desired（扩满或缩完）。
// 兼容旧名；新代码请用 UnitReplicasSettled。
func OppositeSettled(u *deployunit.DeployUnit) bool {
	return UnitReplicasSettled(u)
}

// UnitReplicasSettled 单侧副本沉降完成：Ready 与 Desired 一致（含双侧为 0）。
func UnitReplicasSettled(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	return u.ReadyReplicas == u.DesiredReplicas
}

func isBlueGreenServingUnit(u *deployunit.DeployUnit) bool {
	if u == nil {
		return false
	}
	switch u.SlotRole {
	case deployunit.SLOT_GRAY, deployunit.SLOT_PRE_RELEASE, "":
		return false
	default:
		return true
	}
}

// CapacityPrimaryHint 蓝绿容量动作用的主侧 hint：优先开场钉死的 baseline，不用当前接流侧。
func CapacityPrimaryHint(sess *ReleaseSession) string {
	if sess == nil {
		return ""
	}
	if role := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole); role != "" {
		return role
	}
	return strings.TrimSpace(sess.Progress.ActiveSlotRole)
}

// EnsureBaselinePrimary 钉死开场主版本侧。已有则不动；中途补钉时优先「未升本场制品」的一侧。
func EnsureBaselinePrimary(sess *ReleaseSession, units []*deployunit.DeployUnit) {
	if sess == nil || sess.SessionType != SESSION_BLUE_GREEN {
		return
	}
	if strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole) != "" {
		return
	}
	pinnedArt := strings.TrimSpace(sess.ArtifactId)
	if pinnedArt != "" {
		for _, u := range units {
			if !isBlueGreenServingUnit(u) {
				continue
			}
			liveArt := strings.TrimSpace(u.WorkloadSpec.ArtifactId)
			if liveArt != "" && liveArt != pinnedArt {
				sess.Progress.BaselinePrimarySlotRole = string(u.SlotRole)
				sess.Progress.BaselinePrimaryReplicas = unitCurrentDesired(u)
				if sess.Progress.BaselinePrimaryReplicas <= 0 {
					sess.Progress.BaselinePrimaryReplicas = u.ReadyReplicas
				}
				if strings.TrimSpace(sess.Progress.ActiveSlotRole) == "" {
					sess.Progress.ActiveSlotRole = string(u.SlotRole)
				}
				return
			}
		}
	}

	activeRole := strings.TrimSpace(sess.Progress.ActiveSlotRole)
	var activeU, otherU *deployunit.DeployUnit
	for _, u := range units {
		if !isBlueGreenServingUnit(u) {
			continue
		}
		if activeRole != "" && string(u.SlotRole) == activeRole {
			activeU = u
			continue
		}
		if otherU == nil {
			otherU = u
		}
	}
	// 中途补钉：权重已翻到接流更多的一侧时，非 active 侧才是开场主侧（正被 -N）
	if activeU != nil && otherU != nil && activeU.ReadyReplicas > otherU.ReadyReplicas {
		sess.Progress.BaselinePrimarySlotRole = string(otherU.SlotRole)
		sess.Progress.BaselinePrimaryReplicas = unitCurrentDesired(otherU)
		if sess.Progress.BaselinePrimaryReplicas <= 0 {
			sess.Progress.BaselinePrimaryReplicas = otherU.ReadyReplicas
		}
		return
	}

	primary, _ := traffic.PickBlueGreenSides(units, activeRole, "")
	if primary == nil {
		return
	}
	sess.Progress.BaselinePrimarySlotRole = string(primary.SlotRole)
	sess.Progress.BaselinePrimaryReplicas = unitCurrentDesired(primary)
	if sess.Progress.BaselinePrimaryReplicas <= 0 {
		sess.Progress.BaselinePrimaryReplicas = primary.ReadyReplicas
	}
	if strings.TrimSpace(sess.Progress.ActiveSlotRole) == "" {
		sess.Progress.ActiveSlotRole = string(primary.SlotRole)
	}
}

// ReconcileBaselinePrimary 纠偏误钉：baseline 已等于接流侧，且该侧已是本场制品、另一侧仍是旧制品 → 钉成了新侧。
// 两侧同制品时不纠偏（开场主侧仍可能接流更多，属正常）。
func ReconcileBaselinePrimary(sess *ReleaseSession, units []*deployunit.DeployUnit) bool {
	if sess == nil || sess.SessionType != SESSION_BLUE_GREEN {
		return false
	}
	baseline := strings.TrimSpace(sess.Progress.BaselinePrimarySlotRole)
	active := strings.TrimSpace(sess.Progress.ActiveSlotRole)
	pinnedArt := strings.TrimSpace(sess.ArtifactId)
	if baseline == "" || active == "" || pinnedArt == "" || baseline != active {
		return false
	}
	primary, opposite := traffic.PickBlueGreenSides(units, baseline, "")
	if primary == nil || opposite == nil {
		return false
	}
	primaryLive := strings.TrimSpace(primary.WorkloadSpec.ArtifactId)
	oppositeLive := strings.TrimSpace(opposite.WorkloadSpec.ArtifactId)
	if primaryLive != pinnedArt || oppositeLive == "" || oppositeLive == pinnedArt {
		return false
	}
	sess.Progress.BaselinePrimarySlotRole = string(opposite.SlotRole)
	if sess.Progress.BaselinePrimaryReplicas <= 0 {
		sess.Progress.BaselinePrimaryReplicas = unitCurrentDesired(opposite)
		if sess.Progress.BaselinePrimaryReplicas <= 0 {
			sess.Progress.BaselinePrimaryReplicas = opposite.ReadyReplicas
		}
	}
	return true
}

// IsBlueGreenPrimaryUnit 单元是否为容量语义上的主版本侧（旧侧）。
func IsBlueGreenPrimaryUnit(units []*deployunit.DeployUnit, unitID, primaryHint string) bool {
	primary, _ := traffic.PickBlueGreenSides(units, primaryHint, "")
	return primary != nil && primary.Id == unitID
}

// IsBlueGreenPrimaryShrink 主版本侧缩容：只改副本、保留旧镜像（不钉本场制品）。
func IsBlueGreenPrimaryShrink(units []*deployunit.DeployUnit, unitID string, targetReplicas int, primaryHint string) bool {
	if !IsBlueGreenPrimaryUnit(units, unitID, primaryHint) {
		return false
	}
	primary, _ := traffic.PickBlueGreenSides(units, primaryHint, "")
	return targetReplicas < unitCurrentDesired(primary)
}

// BlueGreenOppositeCeiling 对侧扩容硬顶：优先开场基线 B；未钉死时回退主侧 headroom。
func BlueGreenOppositeCeiling(baselineReplicas int, primary *deployunit.DeployUnit) int {
	if baselineReplicas > 0 {
		return baselineReplicas
	}
	return unitCapacityHeadroom(primary)
}

// ValidateBlueGreenCapacityChange 蓝绿分批容量门禁：禁扩主侧；
// 任一侧副本未沉降（Ready≠Desired）时禁止继续扩/缩主侧；对侧撤回 -N 允许；
// 缩主侧合计下界按对侧 Ready 计；对侧上界 ≤ B。
func ValidateBlueGreenCapacityChange(units []*deployunit.DeployUnit, unitID string, targetReplicas int, primaryHint string, baselineReplicas int) error {
	if targetReplicas < 0 {
		return exception.NewBadRequest("target_replicas 不能为负数")
	}
	primary, opposite := traffic.PickBlueGreenSides(units, primaryHint, "")
	if primary == nil || opposite == nil {
		return exception.NewBadRequest("蓝绿分批需要主版本侧与对侧两个 serving 槽")
	}
	target := findLaneUnit(units, unitID)
	if target == nil {
		return exception.NewBadRequest("部署单元不在本场泳道内")
	}
	cur := unitCurrentDesired(target)
	expanding := targetReplicas > cur
	shrinking := targetReplicas < cur

	isPrimary := target.Id == primary.Id
	isOpposite := target.Id == opposite.Id

	if isPrimary && expanding {
		return exception.NewBadRequest("蓝绿分批禁止扩容主版本侧（旧侧）。请只对对侧 +N，或对主侧 -N")
	}
	if isPrimary && shrinking && opposite.ReadyReplicas <= 0 {
		return exception.NewBadRequest("对侧尚无 Ready 实例，网关不会把流量分到新版本；禁止先缩主版本侧")
	}
	if isPrimary && shrinking {
		if !UnitReplicasSettled(opposite) {
			return exception.NewBadRequest(
				"对侧副本尚未稳定（Ready %d / Desired %d）。请等待扩容就绪后再缩主侧",
				opposite.ReadyReplicas, opposite.DesiredReplicas,
			)
		}
		if !UnitReplicasSettled(primary) {
			return exception.NewBadRequest(
				"主侧上一批缩容尚未完成（Ready %d / Desired %d）。请等待旧节点降完后再继续 -N",
				primary.ReadyReplicas, primary.DesiredReplicas,
			)
		}
	}
	if isPrimary && shrinking && baselineReplicas > 0 {
		// 合计下界只认对侧 Ready，未就绪副本不能充当已承接容量
		remain := targetReplicas + unitReadyCapacity(opposite)
		if remain < baselineReplicas {
			return exception.NewBadRequest(
				"缩主侧后双侧 Ready 容量约 %d，低于开场基线 %d。请先等待对侧 Ready 或对侧 +N，或减小本批缩减幅度",
				remain, baselineReplicas,
			)
		}
	}
	if isOpposite && expanding {
		if !UnitReplicasSettled(opposite) {
			if opposite.ReadyReplicas > opposite.DesiredReplicas {
				return exception.NewBadRequest(
					"对侧副本尚未缩到位（Ready %d / Desired %d）。请点「同步运行态」把期望推回集群，或等待旧 Pod 退出后再 +N",
					opposite.ReadyReplicas, opposite.DesiredReplicas,
				)
			}
			return exception.NewBadRequest(
				"对侧上一批扩容尚未完成（Ready %d / Desired %d）。请等待就绪后再继续 +N",
				opposite.ReadyReplicas, opposite.DesiredReplicas,
			)
		}
		if !UnitReplicasSettled(primary) {
			if primary.ReadyReplicas > primary.DesiredReplicas {
				return exception.NewBadRequest(
					"主侧缩容尚未完成（Ready %d / Desired %d）。请点「同步运行态」或等待旧节点降完后再对侧 +N",
					primary.ReadyReplicas, primary.DesiredReplicas,
				)
			}
			return exception.NewBadRequest(
				"主侧缩容尚未完成（Ready %d / Desired %d）。请等待旧节点降完后再对侧 +N",
				primary.ReadyReplicas, primary.DesiredReplicas,
			)
		}
		ceiling := BlueGreenOppositeCeiling(baselineReplicas, primary)
		if ceiling > 0 && targetReplicas > ceiling {
			return exception.NewBadRequest(
				"对侧目标副本 %d 超过开场基线上限 %d。蓝绿分批是迁容量不是扩集群；请减小 +N，或先缩主侧后再观察",
				targetReplicas, ceiling,
			)
		}
	}
	// 对侧 -N（撤回本批）在未沉降时也允许，便于回退
	if !isPrimary && !isOpposite {
		return exception.NewBadRequest("蓝绿分批只能对主版本侧或对侧操作")
	}
	return nil
}

// BlueGreenCapacityRemark 写入部署 Remark / Message 的容量动作摘要。
func BlueGreenCapacityRemark(units []*deployunit.DeployUnit, unitID string, targetReplicas int, primaryHint string) string {
	primary, opposite := traffic.PickBlueGreenSides(units, primaryHint, "")
	target := findLaneUnit(units, unitID)
	if target == nil {
		return fmt.Sprintf("蓝绿分批：目标副本 %d", targetReplicas)
	}
	cur := unitCurrentDesired(target)
	name := strings.TrimSpace(target.Name)
	if name == "" {
		name = string(target.SlotRole)
	}
	switch {
	case primary != nil && target.Id == primary.Id && targetReplicas < cur:
		return fmt.Sprintf("蓝绿·缩主侧 %s %d→%d（保留旧镜像）", name, cur, targetReplicas)
	case opposite != nil && target.Id == opposite.Id && targetReplicas > cur:
		return fmt.Sprintf("蓝绿·对侧扩容 %s %d→%d（本场版本）", name, cur, targetReplicas)
	case opposite != nil && target.Id == opposite.Id && targetReplicas < cur:
		return fmt.Sprintf("蓝绿·撤回对侧 %s %d→%d", name, cur, targetReplicas)
	default:
		return fmt.Sprintf("蓝绿·调副本 %s %d→%d", name, cur, targetReplicas)
	}
}

// BlueGreenCapacityHint 给 UI / phase_hint 用的一句说明。
func BlueGreenCapacityHint(readyOpp, readyPri, wOpp, wPri int) string {
	return fmt.Sprintf("副本驱动权重：对侧 ready=%d → %d%% · 主侧 ready=%d → %d%%", readyOpp, wOpp, readyPri, wPri)
}
