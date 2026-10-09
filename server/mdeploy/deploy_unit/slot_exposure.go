package deployunit

import "strings"

// SlotExposureNeedsHeal 任何**发布槽**（灰度 / 标准槽）的暴露是否与**网关位置**不一致。
//
// **唯一判据 = 网关在哪** ✓（`gatewayInCluster` ✓，由 `clusterproxy.GatewayInCluster` 统一判定 ✓）：
//   - 网关在**集群内**（生产常态 ✓）：槽用 **ClusterIP + Service DNS** ✓ ⇒ 期望 ClusterIP ✓；
//   - 网关在**集群外**（仅本机开发/遗留 ✗）：槽必须**外部可达**（node_port / load_balancer ✓）。
//
// 不再"和 serving 比" ✓ —— 真实普查里多个 serving 槽自己就是错的形态 ✗，
// 照它对齐等于把错的抄过来 ✗（见下文历史注释 ✓）。
func SlotExposureNeedsHeal(u, serving *DeployUnit, gatewayInCluster bool) bool {
	if u == nil || serving == nil || !isStandardSlotUnit(u) {
		return false
	}
	if !u.Exposure.Enabled {
		return true
	}
	if !ExposureReachableFromGateway(u.Exposure.Type, gatewayInCluster) {
		return true
	}
	// 地址是否与"平台现在能推出的地址"一致 ✓ —— 真实卡点（迁移收敛的最后一步 ✓）：
	// 搬进集群时记录太薄 ⇒ 只能保留 `host.docker.internal:<旧 NodePort>` ✗；等部署路径把
	// 渲染真相回写进记录后（`SyncServiceRecordFromRender` ✓），它就该被对齐成 Service DNS ✓。
	// 记录不够时 `ServingBackendRefForUnit` 返回 `ok=false` ⇒ 一个字不动 ✓（绝不猜 ✗）。
	if ref, ok := ServingBackendRefForUnit(u, gatewayInCluster); ok {
		return ref != currentBackendRef(u)
	}
	return false
}

func currentBackendRef(u *DeployUnit) string {
	if u == nil || u.TrafficBinding == nil {
		return ""
	}
	return strings.TrimSpace(u.TrafficBinding.BackendRef)
}

// ExposureReachableFromGateway 某个暴露方式**能否被网关所在网络位置到达**（唯一判据 ✓）。
//
// 这是 A13 的落地：对账**不能**判"是不是 node_port" ✗，只能判"从网关所在位置能不能到" ✓
// —— 否则网关搬进集群后，平台会把自己刚建好的 ClusterIP 槽报成"不可达" ✗，
// 再"一键修复"回 node_port ✗，把迁移整个推翻 ✗（同一个 `gatewayInCluster` 判据，
// 与 `SlotExposureNeedsHeal` / `ApplySlotExposureToUnit` / `BackendRefFromService` 同源 ✓）。
func ExposureReachableFromGateway(t EXPOSURE_TYPE, gatewayInCluster bool) bool {
	if gatewayInCluster {
		// 集群内网关：槽统一走集群网络 ⇒ 只有 cluster_ip 是本平台的期望形态 ✓
		return normalizedExposureType(t) == EXPOSURE_CLUSTER_IP
	}
	return externallyReachableType(t)
}

// normalizedExposureType 把暴露方式归一到"集群内可达形态"（cluster_ip / ingress ✓）。
//
// 历史背景：早期实现**无条件要求外部可达** ✗ ⇒ 把本机开发的权宜之计写成了平台规则 ✗，
// 导致槽一律 node_port ⇒ NodePort 重分配后 backend_ref 端口过期 ⇒ 502 ✗
// （30104→30938、30107→30646 ✓）。现在由 `gatewayInCluster` 决定 ✓。
func normalizedExposureType(t EXPOSURE_TYPE) EXPOSURE_TYPE {
	switch strings.ToLower(strings.TrimSpace(string(t))) {
	case string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER):
		return EXPOSURE_NODE_PORT
	case string(EXPOSURE_INGRESS):
		return EXPOSURE_INGRESS
	default:
		return EXPOSURE_CLUSTER_IP
	}
}

// isStandardSlotUnit 是否属于"需要与 serving 对齐暴露"的标准槽。
//
// 排除预发：预发槽有自己的 Host 生成规则（`ApplyPreReleaseExposureToUnit`），
// 走那条既有路径，不在这里重复处理。
func isStandardSlotUnit(u *DeployUnit) bool {
	if u == nil || IsPreReleaseUnit(u) {
		return false
	}
	if IsGrayUnit(u) {
		return true
	}
	switch u.SlotRole {
	case SLOT_A, SLOT_B, SLOT_C, SLOT_BLUE, SLOT_GREEN, SLOT_STABLE, SLOT_CANARY:
		return true
	}
	return false
}

// ApplySlotExposureToUnit 把槽的暴露对齐到**网关位置**（类型/端口/Host + 网关引用）。
//
// 关键：**保留槽自己的 shape / slot_role** —— 对齐的是"怎么被访问"，
// 不是"它是什么槽"。复用预发的 apply 会把 Host 换成为预发生成的名字，所以这里显式覆盖回 serving 的 Host。
func ApplySlotExposureToUnit(u, serving *DeployUnit, gatewayInCluster bool) {
	if u == nil || serving == nil {
		return
	}
	spec := u.CreateDeployUnitSpec
	applyPreReleaseExposure(&spec, serving, gatewayInCluster)
	// **不要盲抄 serving 的暴露方式**：真实普查里多个 serving 槽自己也是错形态 ✗。
	// 判据回到"网关能不能到达"：网关在集群内 ⇒ ClusterIP ✓；集群外 ⇒ 显式 node_port ✓。
	if gatewayInCluster {
		spec.Exposure.Type = EXPOSURE_CLUSTER_IP
	} else if !externallyReachableType(serving.Exposure.Type) {
		spec.Exposure.Type = "node_port"
	}
	if len(serving.Exposure.Hosts) > 0 {
		spec.Exposure.Hosts = append([]string(nil), serving.Exposure.Hosts...)
	}
	u.CreateDeployUnitSpec = spec

	tb := TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true}
	if u.TrafficBinding != nil {
		tb = *u.TrafficBinding
	}
	if serving.TrafficBinding != nil {
		if strings.TrimSpace(tb.GatewayFacilityRef) == "" {
			tb.GatewayFacilityRef = serving.TrafficBinding.GatewayFacilityRef
		}
		// **gateway_ref 必须指向 serving 的入口路由**（空则不动已有的）。
		//
		// 为什么必须补：`RouteID()` 用 gateway_ref（否则 lane_id）解析 APISIX 路由，
		// 缺它就直接报 "APISIX route id is empty"（真实事故：灰度槽的 binding 没有 gateway_ref
		// ⇒ 平台永远选不中灰度槽 ⇒ 白名单永远"没生效" ⇒ 点确认验证被 400 拦）。
		// 这个字段与我手工补的第 4 轮是同一处，属于"平台本该在创建槽时写好的"。
		if strings.TrimSpace(tb.GatewayRef) == "" {
			tb.GatewayRef = strings.TrimSpace(serving.TrafficBinding.GatewayRef)
		}
	}
	tb.Provider = TRAFFIC_PROVIDER_APISIX
	tb.IsActive = true
	// **网关位置变了 ⇒ 网关往哪发也要跟着变** ✓（本轮迁移的关键一步 ✓）。
	//
	// 为什么必须在这里：`Exposure.Type` 改成 ClusterIP 后，单元重建 Service 会**丢掉 NodePort** ✗
	// ⇒ 旧的 `host.docker.internal:<NodePort>` 立刻失效 ⇒ 502 ✗。
	// 推导是**纯函数** ✓（`ServingBackendRefForUnit` ✓，与 Service 渲染同源 ✓）；
	// 记录不足以推出可信地址时它返回 `ok=false` ✓ ⇒ **保留原值** ✓
	// （宁可报"需重新部署该槽" ✗，也不用猜出来的端口/名字覆盖可用地址 ✗）。
	if ref, ok := ServingBackendRefForUnit(u, gatewayInCluster); ok {
		tb.BackendRef = ref
	}
	u.TrafficBinding = &tb
}

// GrayExposureNeedsHeal / ApplyGrayExposureToUnit 保留为**薄包装**（灰度只是标准槽的一种）。
func GrayExposureNeedsHeal(u, serving *DeployUnit, gatewayInCluster bool) bool {
	if u == nil || !IsGrayUnit(u) {
		return false
	}
	return SlotExposureNeedsHeal(u, serving, gatewayInCluster)
}

func ApplyGrayExposureToUnit(u, serving *DeployUnit, gatewayInCluster bool) {
	if u == nil || !IsGrayUnit(u) {
		return
	}
	ApplySlotExposureToUnit(u, serving, gatewayInCluster)
}

// externallyReachableType 该暴露方式能否被**集群外的网关**到达。
//
// ingress / cluster_ip 都依赖集群内入口或集群内网络 ⇒ 集群外网关够不着 ✗；
// 只有 node_port / load_balancer 天然对集群外可达 ✓（本平台已联通服务的形态）。
func externallyReachableType(t EXPOSURE_TYPE) bool {
	switch strings.ToLower(strings.TrimSpace(string(t))) {
	case "node_port", "load_balancer":
		return true
	}
	return false
}
