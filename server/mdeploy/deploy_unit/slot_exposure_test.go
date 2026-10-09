package deployunit

import "testing"

// 真实事故：api 服务的槽**整组**都是 ingress（灰度槽 + 标准槽 slot-a/slot-b），
// 而网关在集群外 ⇒ 平台解析不出可达地址 ⇒ `SelectReleaseTagSlot` 按设计留在正式
// ⇒ 白名单永远判不进灰度、点「确认验证」被拦。
// 所以对齐必须覆盖**所有槽**，不能只治灰度槽。
func TestSlotExposureNeedsHealCoversStandardSlots(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}

	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	slotB := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		SlotRole: SLOT_B, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	slotA := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		SlotRole: SLOT_A, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	pre := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_PRE_RELEASE, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	plain := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "not-a-slot", Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}

	for _, c := range []struct {
		name string
		u    *DeployUnit
		want bool
	}{
		{"灰度槽", gray, true},
		{"标准槽 B", slotB, true},
		{"标准槽 A", slotA, true},
		{"预发槽（走自己的 Host 规则，不归这条）", pre, false},
		{"非槽单元（不得误改）", plain, false},
	} {
		// gatewayInCluster=false ⇒ 集群外网关（遗留/本机开发形态）
		if got := SlotExposureNeedsHeal(c.u, serving, false); got != c.want {
			t.Errorf("%s: SlotExposureNeedsHeal = %v，期望 %v", c.name, got, c.want)
		}
	}
}

// 网关在集群内（生产常态）：槽**一律用 ClusterIP + Service DNS**。
// serving 是 node_port（历史错误形态）也不抄 —— 判据只看网关位置。
func TestSlotExposureNeedsHealInClusterGateway(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"}, // 历史错误形态
	}}
	grayNodePort := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	if !SlotExposureNeedsHeal(grayNodePort, serving, true) {
		t.Fatal("网关在集群内时，node_port 槽必须被判为需要修（改成 ClusterIP）")
	}
	ApplySlotExposureToUnit(grayNodePort, serving, true)
	if grayNodePort.Exposure.Type != EXPOSURE_CLUSTER_IP {
		t.Fatalf("网关在集群内时槽必须用 ClusterIP，got %s", grayNodePort.Exposure.Type)
	}
	if SlotExposureNeedsHeal(grayNodePort, serving, true) {
		t.Fatal("已对齐为 ClusterIP 后不应再判为需要修（幂等）")
	}
	// 集群外网关：node_port 反而是正确形态，不应被反复改
	grayNodePort2 := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	if SlotExposureNeedsHeal(grayNodePort2, serving, false) {
		t.Fatal("集群外网关时 node_port 是正确形态，不应判为需要修")
	}
}

// 对齐后：暴露与 Host 跟随 serving，**槽角色必须保持原样**（标准槽不能变成灰度/预发）。
func TestApplySlotExposureKeepsSlotIdentity(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port", Hosts: []string{"demo-shop-api-prod.local"}},
	}}
	serving.TrafficBinding = &TrafficBinding{GatewayFacilityRef: "gw-1", Provider: TRAFFIC_PROVIDER_APISIX}

	slotB := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "demo-shop-api-prod-slot-b", SlotRole: SLOT_B,
		Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	// 集群外网关 ⇒ 期望 node_port
	ApplySlotExposureToUnit(slotB, serving, false)

	if slotB.Exposure.Type != "node_port" {
		t.Fatalf("集群外网关时暴露类型必须是 node_port，got %s", slotB.Exposure.Type)
	}
	if len(slotB.Exposure.Hosts) != 1 || slotB.Exposure.Hosts[0] != "demo-shop-api-prod.local" {
		t.Fatalf("Host 必须沿用 serving，got %v", slotB.Exposure.Hosts)
	}
	if slotB.SlotRole != SLOT_B || slotB.ReleaseShape == SHAPE_GRAY {
		t.Fatalf("槽身份必须保持（不能被改成灰度/预发），got role=%s shape=%s", slotB.SlotRole, slotB.ReleaseShape)
	}
	if slotB.TrafficBinding == nil || slotB.TrafficBinding.GatewayFacilityRef != "gw-1" {
		t.Fatalf("网关引用应补齐，got %+v", slotB.TrafficBinding)
	}
}

// 兼容：灰度专用包装仍然工作（既有接线与用例不受影响）。
func TestGrayWrappersStillWork(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "cluster_ip"},
	}}
	if !GrayExposureNeedsHeal(gray, serving, false) {
		t.Fatal("集群外网关：cluster_ip 灰度槽应判定需要 heal")
	}
	ApplyGrayExposureToUnit(gray, serving, false)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("集群外网关：灰度包装应对齐为 node_port，got %s", gray.Exposure.Type)
	}
	// 非灰度单元不得被灰度包装改动
	if GrayExposureNeedsHeal(serving, serving, false) {
		t.Fatal("非灰度单元不应被灰度包装改动")
	}
}

// P0-1：heal 必须同时补 `gateway_ref` —— 缺它平台就解析不出 APISIX 路由，
// 灰度槽永远选不中（"APISIX route id is empty"），白名单永远"没生效"。
func TestApplySlotExposureAlsoFillsGatewayRef(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port", Hosts: []string{"demo-shop-api-prod.local"}},
	}}
	serving.TrafficBinding = &TrafficBinding{
		Provider: TRAFFIC_PROVIDER_APISIX, GatewayFacilityRef: "gw-1", GatewayRef: "demo-shop-api-prod-serving",
	}

	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	ApplySlotExposureToUnit(gray, serving, false)
	if gray.TrafficBinding == nil || gray.TrafficBinding.GatewayRef != "demo-shop-api-prod-serving" {
		t.Fatalf("必须补上 gateway_ref（否则解析不出路由），got %+v", gray.TrafficBinding)
	}

	// 已有 gateway_ref 时不得覆盖（避免跨环境/跨泳道被改错）
	keep := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	keep.TrafficBinding = &TrafficBinding{GatewayRef: "already-set"}
	ApplySlotExposureToUnit(keep, serving, false)
	if keep.TrafficBinding.GatewayRef != "already-set" {
		t.Fatalf("已有 gateway_ref 不得被覆盖，got %s", keep.TrafficBinding.GatewayRef)
	}
}

// 普查发现的系统性缺陷：多个服务的 **serving 槽自己也是 ingress** ✗ ——
// 若 heal 盲抄 serving，就会把错的抄过来（网关在集群外仍够不着）。
// 正确判据是"网关能不能到达"：serving 不是外部可达形态时，槽必须用 node_port。
func TestApplySlotExposurePrefersReachableTypeWhenServingIsIngress(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "ingress", Hosts: []string{"demo-payment-prod.local"}},
	}}
	serving.TrafficBinding = &TrafficBinding{GatewayRef: "demo-payment-prod-serving", GatewayFacilityRef: "gw-1"}

	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	ApplySlotExposureToUnit(gray, serving, false)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("serving 不可外部到达时，槽必须用 node_port（否则集群外网关够不着），got %s", gray.Exposure.Type)
	}
	if gray.TrafficBinding == nil || gray.TrafficBinding.GatewayRef != "demo-payment-prod-serving" {
		t.Fatalf("gateway_ref 仍须补齐，got %+v", gray.TrafficBinding)
	}

	// serving 本身已外部可达时，照它对齐即可
	serving.Exposure.Type = "load_balancer"
	ApplySlotExposureToUnit(gray, serving, false)
	if gray.Exposure.Type != "load_balancer" {
		t.Fatalf("serving 可达时应沿用它的形态，got %s", gray.Exposure.Type)
	}
}

// 漏洞回归：灰度槽与 serving **都是 ingress**（都不可外部到达）时，早先的判据会判"已对齐"⇒
// 什么都不做 ✗。必须判为"需要修"，否则支付/网关/订单/Worker 四个服务永远修不好。
func TestSlotExposureNeedsHealWhenBothAreIngress(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	if !SlotExposureNeedsHeal(gray, serving, false) {
		t.Fatal("集群外网关：两者都是 ingress（都不可外部到达）时必须判为需要修")
	}
	ApplySlotExposureToUnit(gray, serving, false)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("修正后必须是 node_port，got %s", gray.Exposure.Type)
	}
	// 修好之后不再反复改（幂等）
	if SlotExposureNeedsHeal(gray, serving, false) {
		t.Fatal("已可外部到达后不应再判为需要修")
	}
}

// ⭐ **本轮迁移的关键回归（网关进集群）**：暴露改成 ClusterIP 后，单元重建 Service 会**丢掉 NodePort** ✗
// ⇒ 旧的 `host.docker.internal:<NodePort>` 立刻失效 ⇒ 502 ✗。
// 所以"网关位置变了"必须**同时**把网关往哪发（`backend_ref`）改掉 ✓ —— 一处改，不可能漏 ✓。
func TestApplySlotExposureRewritesBackendRefWhenGatewayMovesInCluster(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "demo-inventory-prod-slot-b", SlotRole: SLOT_B,
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	serving.TrafficBinding = &TrafficBinding{GatewayRef: "demo-gateway-prod-full-link"}

	// 真实形态：单元名 `demo-inventory-prod-slot-a`，但 Service 名是 `demo-inventory-slot-a` ✗
	// （按单元名猜地址必错 ✗ ⇒ 必须与 Service 渲染**同源** ✓）
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "demo-inventory-prod-gray", ReleaseShape: SHAPE_GRAY,
		Target:   DeployTarget{K8sNamespace: "default"},
		Exposure: ExposureSpec{Enabled: true, Type: "node_port", Ports: []ExposurePort{{Port: 80, TargetPort: 8080}}},
	}}
	SetWorkloadName(gray, "demo-inventory-slot-a")
	gray.TrafficBinding = &TrafficBinding{BackendRef: "host.docker.internal:30088"}

	ApplySlotExposureToUnit(gray, serving, true)

	if gray.Exposure.Type != EXPOSURE_CLUSTER_IP {
		t.Fatalf("集群内网关 ⇒ 暴露必须是 ClusterIP，got %s", gray.Exposure.Type)
	}
	if got, want := gray.TrafficBinding.BackendRef, "demo-inventory-slot-a.default.svc:80"; got != want {
		t.Fatalf("网关在集群内 ⇒ backend_ref 必须重算为 Service DNS（且用 **Service 名** 而不是单元名 ✗），got %q，want %q", got, want)
	}
}

// 集群外网关（遗留/本机开发）：NodePort 由 k8s 分配 ✗ ⇒ 平台**推不出**可信地址 ✓
// ⇒ 必须**保留**既有 backend_ref ✓，绝不能用猜出来的端口覆盖可用地址 ✗（宁可不动 ✗）。
func TestApplySlotExposureKeepsBackendRefWhenGatewayOutside(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	u := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "demo-order-prod-gray", ReleaseShape: SHAPE_GRAY,
		Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	SetWorkloadName(u, "demo-order-prod-gray")
	u.TrafficBinding = &TrafficBinding{BackendRef: "host.docker.internal:30938"}

	ApplySlotExposureToUnit(u, serving, false)

	if u.Exposure.Type != "node_port" {
		t.Fatalf("集群外网关 ⇒ 暴露应为 node_port，got %s", u.Exposure.Type)
	}
	if u.TrafficBinding.BackendRef != "host.docker.internal:30938" {
		t.Fatalf("集群外时平台推不出 NodePort ⇒ 必须保留既有地址，got %q", u.TrafficBinding.BackendRef)
	}
}

// ⭐⭐ **不许猜**（本轮普查的真实形态 ✓）：存量单元普遍是 `exposure.ports = NULL`、
// 且 KindSpec 里**没有**显式工作负载名 ✗ —— 而真实 Service 名/端口与单元名、80 端口**都不一样** ✗
// （实测：单元 `demo-inventory-prod-slot-a` → Service `demo-inventory-slot-a`，端口 **8080** ✗）。
// ⇒ 推导必须在**保守**前提下才生效 ✓；记录不足时**一个字都不许改** ✓
// （否则平台会用一个错地址覆盖可用地址 ⇒ 502 ✓，比不动更糟 ✗）。
func TestApplySlotExposureDoesNotGuessBackendRefFromThinRecords(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	// 真实存量形态：没记工作负载名、没记端口
	u := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name: "demo-inventory-prod-slot-a", SlotRole: SLOT_A,
		Target:       DeployTarget{K8sNamespace: "default"},
		Exposure:     ExposureSpec{Enabled: true, Type: "ingress"},
		ReleaseShape: SHAPE_GRAY,
	}}
	u.TrafficBinding = &TrafficBinding{BackendRef: "host.docker.internal:30088"}

	ApplySlotExposureToUnit(u, serving, true)

	if u.Exposure.Type != EXPOSURE_CLUSTER_IP {
		t.Fatalf("暴露仍应按网关位置改为 ClusterIP，got %s", u.Exposure.Type)
	}
	if got := u.TrafficBinding.BackendRef; got != "host.docker.internal:30088" {
		t.Fatalf("记录不足时不得凭空推导 backend_ref（真实 Service 名/端口都与记录不同 ✗），got %q", got)
	}
}

// 记录**齐**时（平台自己建的槽 ✓）才允许推导 —— 与上面同构，只差"端口显式记下" ✓。
func TestUnitServiceEndpointRequiresExplicitNameAndPort(t *testing.T) {
	thin := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name:     "demo-inventory-prod-slot-a",
		Target:   DeployTarget{K8sNamespace: "default"},
		Exposure: ExposureSpec{Enabled: true, Type: EXPOSURE_CLUSTER_IP},
	}}
	if _, ok := UnitServiceEndpoint(thin); ok {
		t.Fatal("没有显式工作负载名 + 端口 ⇒ 不得认为推导可信")
	}
	rich := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name:   "demo-inventory-prod-slot-a",
		Target: DeployTarget{K8sNamespace: "default"},
		Exposure: ExposureSpec{Enabled: true, Type: EXPOSURE_CLUSTER_IP,
			Ports: []ExposurePort{{Port: 8080, TargetPort: 8080}}},
	}}
	SetWorkloadName(rich, "demo-inventory-slot-a")
	ep, ok := UnitServiceEndpoint(rich)
	if !ok {
		t.Fatal("名字 + 端口都显式时推导应可信")
	}
	if ep.Name != "demo-inventory-slot-a" || ep.Namespace != "default" || ep.Port != 8080 {
		t.Fatalf("推导应取**Service 名**与显式端口，got %+v", ep)
	}
	if ref, ok := ServingBackendRefForUnit(rich, true); !ok || ref != "demo-inventory-slot-a.default.svc:8080" {
		t.Fatalf("集群内应得 Service DNS，got %q ok=%v", ref, ok)
	}
}

// 迁移收敛的最后一步（2026-10-07 试点实测 ✓）：暴露方式已是 ClusterIP ✓，但 `backend_ref`
// 还停在"搬进集群时保留"的旧 NodePort ✗（那时记录太薄 ⇒ A33 只能保守保留 ✓）。
// 部署路径把渲染真相回写记录后（`SyncServiceRecordFromRender` ✓）⇒ heal **必须**判 true ✓，
// 否则"记录已对、网关还发旧地址"会永远挂着 ✗。
func TestSlotExposureNeedsHealOnStaleBackendRef(t *testing.T) {
	newSlotOfType := func(ref string, ports []ExposurePort, name string, expType EXPOSURE_TYPE) (*DeployUnit, *DeployUnit) {
		serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
			Name:     "demo-shop-api-prod-slot-a",
			Exposure: ExposureSpec{Enabled: true, Type: EXPOSURE_CLUSTER_IP},
		}}
		u := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
			Name:           name,
			SlotRole:       SLOT_A,
			ReleaseShape:   SHAPE_MULTI_SLOT,
			Target:         DeployTarget{K8sNamespace: "default"},
			Exposure:       ExposureSpec{Enabled: true, Type: expType, Ports: ports},
			TrafficBinding: &TrafficBinding{Provider: TRAFFIC_PROVIDER_APISIX, BackendRef: ref, IsActive: true},
		}}
		if len(ports) > 0 {
			SetWorkloadName(u, name)
		}
		return u, serving
	}
	newSlot := func(ref string, ports []ExposurePort, name string) (*DeployUnit, *DeployUnit) {
		return newSlotOfType(ref, ports, name, EXPOSURE_CLUSTER_IP)
	}

	// 记录已补齐 + 地址过期 ⇒ 需要 heal ✓
	stale, serving := newSlot("host.docker.internal:30101",
		[]ExposurePort{{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"}}, "demo-shop-api-prod-slot-a")
	if !SlotExposureNeedsHeal(stale, serving, true) {
		t.Fatal("记录够全而地址过期 ⇒ 应判定需要对齐")
	}
	ApplySlotExposureToUnit(stale, serving, true)
	if got := stale.TrafficBinding.BackendRef; got != "demo-shop-api-prod-slot-a.default.svc:80" {
		t.Fatalf("heal 后应收敛为 Service DNS，got %q", got)
	}
	if SlotExposureNeedsHeal(stale, serving, true) {
		t.Fatal("收敛后不应再判需要 heal（必须幂等）")
	}

	// 记录仍太薄 ⇒ 一个字都不改 ✓（绝不猜地址 ✗）
	thin, serving2 := newSlot("host.docker.internal:30101", nil, "demo-shop-api-prod-slot-b")
	if SlotExposureNeedsHeal(thin, serving2, true) {
		t.Fatal("记录太薄时不得判定可对齐（推不出可信地址）")
	}
	if thin.TrafficBinding.BackendRef != "host.docker.internal:30101" {
		t.Fatal("推不出时必须保留原值")
	}

	// 集群外网关：平台本机推不出 NodePort ✓ ⇒ 不得因"地址过期"判 heal ✓（否则会把地址清成空 ✗）
	off, serving3 := newSlotOfType("host.docker.internal:30101",
		[]ExposurePort{{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"}},
		"demo-shop-api-prod-slot-a", EXPOSURE_NODE_PORT)
	if SlotExposureNeedsHeal(off, serving3, false) {
		t.Fatal("集群外网关下平台推不出 NodePort，不得判定可对齐")
	}
}
