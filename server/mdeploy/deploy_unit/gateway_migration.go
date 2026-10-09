package deployunit

import "strings"

// GatewayMigrationItem 一个部署单元在本轮网关迁移里的映射（**纯函数产物** ✓，不含集群动作 ✗）。
type GatewayMigrationItem struct {
	UnitId   string
	Name     string
	SlotRole SLOT_ROLE

	// PrevFacilityRef / FacilityRef 迁移前后钉的网关设施
	PrevFacilityRef string
	FacilityRef     string

	PrevExposureType EXPOSURE_TYPE
	ExposureType     EXPOSURE_TYPE

	PrevBackendRef string
	BackendRef     string
	// BackendRefKept **保留原地址** ✓ —— 记录不足以推导可信地址 ✓（见 `UnitServiceEndpoint` / A33 ✓）
	BackendRefKept bool

	// NeedsRedeploy 记录层已改，但**必须重新部署**才能落到集群 ✓
	//（暴露方式换成 ClusterIP ⇒ 单元重建 Service 会丢掉 NodePort ✗ ⇒ 只改记录等于留一半 ✗）。
	NeedsRedeploy bool
	// CannotDerive 记录太薄 ⇒ 平台**无权**推出地址 ✓（需先重新部署/补记录 ✓）
	CannotDerive bool
}

// Changed 本单元是否有需要落库的改动。
func (i GatewayMigrationItem) Changed() bool {
	if i.PrevFacilityRef != i.FacilityRef || i.PrevExposureType != i.ExposureType {
		return true
	}
	return i.PrevBackendRef != i.BackendRef
}

// GatewayMigrationPlan 一次「服务 × 环境」的网关迁移计划（**纯函数产物** ✓）。
type GatewayMigrationPlan struct {
	Namespace        string
	ServiceId        string
	EnvironmentId    string
	TargetFacility   string
	GatewayInCluster bool
	Items            []GatewayMigrationItem

	// AdmitMessage 白名单识别方式（A35 ✓）的搬运结果（人话 ✓，透出到动作消息/事件 ✓）。
	AdmitMessage string
}

// SingleSourceFacility 整条泳道**唯一的**迁移前网关设施（拿不准就返回空 ✓）。
//
// 为什么必须"唯一"才搬 ✓：A35 的搬运要挑一个来源 ✓；泳道一致性（`lane_integrity.go` ✓）
// 本该保证全组同一引用 ✓，但**不能假设**数据永远干净 ✗ ⇒ 出现两个不同来源或全是空时，
// 宁可**不搬**（并给出人话原因 ✓）也不猜 ✗。
func (p *GatewayMigrationPlan) SingleSourceFacility() string {
	if p == nil {
		return ""
	}
	found := ""
	for _, it := range p.Items {
		ref := strings.TrimSpace(it.PrevFacilityRef)
		if ref == "" || ref == strings.TrimSpace(p.TargetFacility) {
			continue
		}
		if found == "" {
			found = ref
			continue
		}
		if found != ref {
			return ""
		}
	}
	return found
}

// NeedsAdmitCarry 本组里存在"网关换了实例"的单元 ⇒ 需要搬白名单识别方式。
func (p *GatewayMigrationPlan) NeedsAdmitCarry() bool {
	if p == nil {
		return false
	}
	target := strings.TrimSpace(p.TargetFacility)
	for _, it := range p.Items {
		prev := strings.TrimSpace(it.PrevFacilityRef)
		if prev != "" && prev != target {
			return true
		}
	}
	return false
}

// PendingItems 有改动的单元。
func (p *GatewayMigrationPlan) PendingItems() []GatewayMigrationItem {
	if p == nil {
		return nil
	}
	out := make([]GatewayMigrationItem, 0, len(p.Items))
	for _, it := range p.Items {
		if it.Changed() {
			out = append(out, it)
		}
	}
	return out
}

// RedeployRequired 记录改完但仍需重新部署才能落到集群的单元 Id。
func (p *GatewayMigrationPlan) RedeployRequired() []string {
	if p == nil {
		return nil
	}
	var out []string
	for _, it := range p.Items {
		if it.NeedsRedeploy {
			out = append(out, it.UnitId)
		}
	}
	return out
}

// PlanGatewayMigration 把「服务 × 环境」下的一组部署单元整体迁到 `targetFacility`（**纯函数** ✓）。
//
// 为什么必须**成组**迁（真实阻塞 ✓）：`UpdateDeployUnit` 会拿**同泳道兄弟**校验
// `gateway_facility_ref` 一致（`lane_integrity.go` ✓）⇒ 多槽泳道（`slot_a` + `slot_b`）
// 永远无法逐个迁移 ✗ —— 改第一个必被第二个拒绝 ✗，改第二个必被第一个拒绝 ✗（死锁 ✗）。
// 所以"把网关换成环境内那套"只能是**一次作用于一整组单元**的原子动作 ✓：
// 本函数给计划，调用方在一个事务里落库 ✓。
//
// 判据仍然只有一个：**网关在哪** ✓，而且必须用**目标设施**判定 ✓
// （用现状判定会把"要迁到集群内网关"误算成"网关还在集群外" ⇒ 死守 NodePort ✗）。
//
// 幂等：已经是目标设施、且暴露方式对当前位置可达、且**地址与记录一致**的单元原样返回 ✓
// （不动它的端口/Host ✓）；但地址**已过期**（记录够全却还发旧 NodePort ✗）时会给出新地址 ✓
// —— 这是迁移收敛的最后一步 ✓，见下方 `sameFacility` 分支的注释 ✓。
func PlanGatewayMigration(units []*DeployUnit, targetFacility string, gatewayInCluster bool) *GatewayMigrationPlan {
	target := strings.TrimSpace(targetFacility)
	plan := &GatewayMigrationPlan{
		TargetFacility:   target,
		GatewayInCluster: gatewayInCluster,
	}
	if len(units) == 0 {
		return plan
	}
	plan.Namespace = units[0].Namespace
	plan.ServiceId = units[0].ServiceId
	plan.EnvironmentId = units[0].EnvironmentId

	serving := PickServingUnit(units)
	for _, u := range units {
		if u == nil {
			continue
		}
		it := GatewayMigrationItem{
			UnitId:   u.Id,
			Name:     u.Name,
			SlotRole: u.SlotRole,
		}
		if u.TrafficBinding != nil {
			it.PrevFacilityRef = strings.TrimSpace(u.TrafficBinding.GatewayFacilityRef)
		}
		it.PrevExposureType = u.Exposure.Type
		if u.TrafficBinding != nil {
			it.PrevBackendRef = strings.TrimSpace(u.TrafficBinding.BackendRef)
		}

		sameFacility := it.PrevFacilityRef == target
		if sameFacility && ExposureReachableFromGateway(u.Exposure.Type, gatewayInCluster) {
			// 暴露方式已对 ✓：**不重算端口/Host** ✓（避免把可用形态覆盖成猜值 ✗），
			// 但**地址可能已经过期** ✗ —— 这正是迁移收敛的最后一步 ✓：
			// 搬进集群时记录太薄（A33 ✓）⇒ 只能"保留旧 NodePort" ✗；等部署路径把渲染真相
			// 回写进记录后（`SyncServiceRecordFromRender` ✓）⇒ 这里必须把它收敛成 Service DNS ✓，
			// 否则"记录已对、网关还发旧地址"会一直挂着 ✗（实测过 ✓）。
			//
			// 判据仍然是**同一个** `ServingBackendRefForUnit` ✓（记录不够就 `ok=false` ⇒ 一个字不动 ✓）。
			it.FacilityRef = target
			it.ExposureType = u.Exposure.Type
			it.BackendRef = it.PrevBackendRef
			if ref, ok := ServingBackendRefForUnit(u, gatewayInCluster); ok && ref != it.PrevBackendRef {
				it.BackendRef = ref
				// 暴露方式没变 ⇒ Service 不用重建 ✓（现行地址由平台自己渲染 ✓）⇒ 不要求重新部署 ✓。
			}
			plan.Items = append(plan.Items, it)
			continue
		}

		next := copyUnitForGatewayMigration(u)
		// 没有正式槽可参照时用**自己**当参照 ✓：暴露方式由网关位置唯一决定 ✓
		//（`ApplySlotExposureToUnit` 的判据本来就不看 serving 的暴露方式 ✓，只借它的 Host/端口 ✓），
		// 不能因为 serving 缺失就整段跳过 ⇒ 那会把槽留在 NodePort 上 ✗。
		refUnit := serving
		if refUnit == nil {
			refUnit = next
		}
		switch {
		case IsPreReleaseUnit(next):
			ApplyPreReleaseExposureToUnit(next, refUnit, gatewayInCluster)
		case isStandardSlotUnit(next):
			ApplySlotExposureToUnit(next, refUnit, gatewayInCluster)
		}
		tb := TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}
		if next.TrafficBinding != nil {
			tb = *next.TrafficBinding
		}
		tb.Provider = TRAFFIC_PROVIDER_APISIX
		tb.IsActive = true
		tb.GatewayFacilityRef = target
		ref := strings.TrimSpace(tb.BackendRef)
		it.BackendRef = ref
		if strings.TrimSpace(ref) == strings.TrimSpace(it.PrevBackendRef) && !sameFacility {
			// 暴露方式会变（Service 要重建 ✗）而地址没变 ⇒ 只有"记录不足以推导"才是安全的 ✓
			// 若推导得出新地址，上面 `ApplySlotExposureToUnit` 已经写成新值 ✓。
			it.BackendRefKept = true
			it.CannotDerive = true
		}
		it.FacilityRef = target
		it.ExposureType = next.Exposure.Type
		it.NeedsRedeploy = it.ExposureType != it.PrevExposureType
		plan.Items = append(plan.Items, it)
	}
	return plan
}

// copyUnitForGatewayMigration 深拷贝到"改动安全"的副本：暴露/绑定都是**值语义**，
// 不能让计划函数改到调用方手里的原对象 ✓（否则"先算计划再决定落不落库"就不成立 ✗）。
func copyUnitForGatewayMigration(u *DeployUnit) *DeployUnit {
	if u == nil {
		return nil
	}
	cp := *u
	cp.Exposure = u.Exposure
	cp.Exposure.Ports = append([]ExposurePort(nil), u.Exposure.Ports...)
	cp.Exposure.Hosts = append([]string(nil), u.Exposure.Hosts...)
	cp.Exposure.Annotations = cloneStrMap(u.Exposure.Annotations)
	cp.Exposure.Extras = cloneStrMap(u.Exposure.Extras)
	if u.TrafficBinding != nil {
		tb := *u.TrafficBinding
		cp.TrafficBinding = &tb
	}
	return &cp
}

func cloneStrMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
