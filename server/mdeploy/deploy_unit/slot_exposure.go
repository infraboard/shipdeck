package deployunit

import "strings"

// SlotExposureNeedsHeal 任何**发布槽**（灰度 / 标准槽）的暴露是否与 serving 不一致。
//
// 为什么不能只治灰度槽：真实事故里整个 api 服务的槽**整组**都被建成了 `ingress`
// （灰度槽 + 标准槽 slot-a/slot-b），而网关跑在**集群外** ⇒ 平台解析不出可达地址 ⇒
// `SelectReleaseTagSlot` 按设计"留在正式槽"（有测试保护）⇒ 白名单永远判不进灰度、
// 点「确认验证」被拦（`whitelist_applied` 永远 false）。
//
// 结论：网关在集群外时，**所有槽**都必须外部可达（通常是 node_port），
// 不能只对齐其中一个 —— 否则就会出现"同一个发版单里 web 对、api 错"。
func SlotExposureNeedsHeal(u, serving *DeployUnit) bool {
	if u == nil || serving == nil || !isStandardSlotUnit(u) {
		return false
	}
	if !u.Exposure.Enabled {
		return true
	}
	// ⚠️⚠️ **本判据只在「网关位于集群外」时成立** ✗✓（用户指出的设计错误，见评审阶段 16）：
	//
	//   正确模型：暴露方式应由**网关所在位置**决定 ✓ ——
	//     · 网关在**集群内**（生产常态 ✓）：槽用 **ClusterIP + Service DNS** ✓，
	//       稳定、无端口漂移、不占用主机端口 ✓；
	//     · 网关在**集群外**（仅本机开发：dev 的 APISIX 跑在宿主机容器里 ✗）：才需要 NodePort ✓。
	//
	//   当前实现**无条件要求外部可达** ✗ ⇒ 把开发环境的权宜之计写成了平台规则 ✗。后果：
	//     ① 生产不该用 NodePort（主机端口有限、会冲突 ✗）；
	//     ② **NodePort 会被重新分配** ⇒ backend_ref 里的端口过期 ✗
	//        ⇒ **这正是本轮所有 502 的根因** ✗✗（30104→30938、30107→30646 ✓）；
	//     ③ 用 NodePort 验证**不代表生产行为** ✗。
	//
	//   TODO（A11，最高优先 ✓）：把「网关位置」作为入参传进来 ✓ ——
	//     集群内 ⇒ ClusterIP ✓；集群外 ⇒ NodePort ✓（可由设施 address 判定 ✓：
	//     loopback / host.docker.internal / 主机 IP ⇒ 集群外 ✗）。
	//
	// **唯一判据（暂定，仅适用于本机开发）**：槽必须对集群外网关可达。
	//
	// 为什么不是"和 serving 比"：真实普查里多个服务的 serving 槽**自己也是 ingress** ✗，
	// 比它等于把错的抄过来；而且修正后（node_port）与 serving（ingress）不同，会**反复判需要修** ✗
	// （自相矛盾的判据，被回归用例当场抓住 ✓）。
	_ = serving
	return !externallyReachableType(u.Exposure.Type)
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
	case SLOT_A, SLOT_B, SLOT_C, SLOT_BLUE, SLOT_GREEN, SLOT_STABLE:
		return true
	}
	return false
}

// ApplySlotExposureToUnit 把槽的暴露对齐到 serving（类型/端口/Host + 网关引用）。
//
// 关键：**保留槽自己的 shape / slot_role** —— 对齐的是"怎么被访问"，
// 不是"它是什么槽"。复用预发的 apply 会把 Host 换成为预发生成的名字，所以这里显式覆盖回 serving 的 Host。
func ApplySlotExposureToUnit(u, serving *DeployUnit) {
	if u == nil || serving == nil {
		return
	}
	spec := u.CreateDeployUnitSpec
	applyPreReleaseExposure(&spec, serving)
	// **不要盲抄 serving 的暴露方式**：普查发现多个服务的 serving 槽**自己也是 ingress** ✗，
	// 照它对齐等于把错的抄过来（网关在集群外仍然够不着 ✗）。
	// 判据回到"网关能不能到达"：serving 不是外部可达形态时，槽必须显式用 node_port
	// （本平台已联通服务的既有形态：web / api ✓）。
	if !externallyReachableType(serving.Exposure.Type) {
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
	u.TrafficBinding = &tb
}

// GrayExposureNeedsHeal / ApplyGrayExposureToUnit 保留为**薄包装**（灰度只是标准槽的一种）。
func GrayExposureNeedsHeal(u, serving *DeployUnit) bool {
	if u == nil || !IsGrayUnit(u) {
		return false
	}
	return SlotExposureNeedsHeal(u, serving)
}

func ApplyGrayExposureToUnit(u, serving *DeployUnit) {
	if u == nil || !IsGrayUnit(u) {
		return
	}
	ApplySlotExposureToUnit(u, serving)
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
