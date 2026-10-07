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
		if got := SlotExposureNeedsHeal(c.u, serving); got != c.want {
			t.Errorf("%s: SlotExposureNeedsHeal = %v，期望 %v", c.name, got, c.want)
		}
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
	ApplySlotExposureToUnit(slotB, serving)

	if slotB.Exposure.Type != "node_port" {
		t.Fatalf("暴露类型必须对齐 serving，got %s", slotB.Exposure.Type)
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
	if !GrayExposureNeedsHeal(gray, serving) {
		t.Fatal("灰度包装应判定需要 heal")
	}
	ApplyGrayExposureToUnit(gray, serving)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("灰度包装应对齐暴露，got %s", gray.Exposure.Type)
	}
	// 非灰度单元不得被灰度包装改动
	if GrayExposureNeedsHeal(serving, serving) {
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
	ApplySlotExposureToUnit(gray, serving)
	if gray.TrafficBinding == nil || gray.TrafficBinding.GatewayRef != "demo-shop-api-prod-serving" {
		t.Fatalf("必须补上 gateway_ref（否则解析不出路由），got %+v", gray.TrafficBinding)
	}

	// 已有 gateway_ref 时不得覆盖（避免跨环境/跨泳道被改错）
	keep := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY, Exposure: ExposureSpec{Enabled: true, Type: "ingress"},
	}}
	keep.TrafficBinding = &TrafficBinding{GatewayRef: "already-set"}
	ApplySlotExposureToUnit(keep, serving)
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
	ApplySlotExposureToUnit(gray, serving)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("serving 不可外部到达时，槽必须用 node_port（否则集群外网关够不着），got %s", gray.Exposure.Type)
	}
	if gray.TrafficBinding == nil || gray.TrafficBinding.GatewayRef != "demo-payment-prod-serving" {
		t.Fatalf("gateway_ref 仍须补齐，got %+v", gray.TrafficBinding)
	}

	// serving 本身已外部可达时，照它对齐即可
	serving.Exposure.Type = "load_balancer"
	ApplySlotExposureToUnit(gray, serving)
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
	if !SlotExposureNeedsHeal(gray, serving) {
		t.Fatal("两者都是 ingress（都不可外部到达）时必须判为需要修")
	}
	ApplySlotExposureToUnit(gray, serving)
	if gray.Exposure.Type != "node_port" {
		t.Fatalf("修正后必须是 node_port，got %s", gray.Exposure.Type)
	}
	// 修好之后不再反复改（幂等）
	if SlotExposureNeedsHeal(gray, serving) {
		t.Fatal("已可外部到达后不应再判为需要修")
	}
}
