package deployunit

import (
	"testing"
)

// 真实形态（2026-10-07 试点只读普查 ✓）：多槽泳道的正式槽
// `demo-shop-api-prod-slot-a` —— `exposure.enabled=true` + `type=cluster_ip` + `path_prefix=/version`，
// 而 `ports` **缺失** ✗、`kind_spec` **为 null** ✗ ⇒ 迁移收不了尾 ✓（见 `docs/OPEN_ITEMS.md` A33 ✓）。
func multiSlotUnit() *DeployUnit {
	u := k8sUnit()
	u.Name = "demo-shop-api-prod-slot-a"
	u.Namespace = "default"
	u.SlotRole = SLOT_A
	u.ReleaseShape = SHAPE_MULTI_SLOT
	u.Exposure = ExposureSpec{Enabled: true, Type: EXPOSURE_CLUSTER_IP, PathPrefix: "/version"}
	u.WorkloadSpec.KindSpec = nil
	return u
}

// 核心：回写之后，`UnitServiceEndpoint` 必须能推出地址 ✓
// —— 这正是"网关一直发到已失效 NodePort"的根因 ✓。
func TestSyncServiceRecordUnblocksEndpointDerivation(t *testing.T) {
	u := multiSlotUnit()

	if _, ok := UnitServiceEndpoint(u); ok {
		t.Fatal("前置：记录太薄时必须推不出（保守判据）")
	}
	if !SyncServiceRecordFromRender(u) {
		t.Fatal("应当回写（名字 + 端口都缺）")
	}

	if got := u.WorkloadSpec.KindSpec[KindSpecDeploymentName]; got != "demo-shop-api-prod-slot-a" {
		t.Fatalf("deployment_name 应显式记为单元名，got %v", got)
	}
	if len(u.Exposure.Ports) != 1 || u.Exposure.Ports[0].Port != 80 || u.Exposure.Ports[0].TargetPort != 8080 {
		t.Fatalf("端口应回写成渲染值 80→8080，got %+v", u.Exposure.Ports)
	}
	if u.Exposure.Type != EXPOSURE_CLUSTER_IP {
		t.Fatalf("不得动 exposure.type，got %s", u.Exposure.Type)
	}

	ep, ok := UnitServiceEndpoint(u)
	if !ok {
		t.Fatal("回写后必须能推出 Service 端点")
	}
	if ep.Name != "demo-shop-api-prod-slot-a" || ep.Port != 80 {
		t.Fatalf("端点 name/port 不对：%+v", ep)
	}
	ref, ok := ServingBackendRefForUnit(u, true)
	if !ok || ref != "demo-shop-api-prod-slot-a.default.svc:80" {
		t.Fatalf("集群内网关应得到 Service DNS，got %q ok=%v", ref, ok)
	}
}

// 幂等：第二次调用不得报"有改动"，值也不得漂移 ✓（每次部署 sync 都会调 ✓ ⇒ 不能写放大 ✗）。
func TestSyncServiceRecordIsIdempotent(t *testing.T) {
	u := multiSlotUnit()
	if !SyncServiceRecordFromRender(u) {
		t.Fatal("第一次应回写")
	}
	name := u.WorkloadSpec.KindSpec[KindSpecDeploymentName]
	ports := append([]ExposurePort(nil), u.Exposure.Ports...)

	for i := 0; i < 5; i++ {
		if SyncServiceRecordFromRender(u) {
			t.Fatalf("第 %d 次不应再报改动", i+2)
		}
	}
	if u.WorkloadSpec.KindSpec[KindSpecDeploymentName] != name {
		t.Fatal("名字不应漂移")
	}
	if len(u.Exposure.Ports) != len(ports) || u.Exposure.Ports[0] != ports[0] {
		t.Fatalf("端口不应漂移：%+v → %+v", ports, u.Exposure.Ports)
	}
}

// **不覆盖**已显式的端口 ✓：真实槽有按 8080 发布的（`demo-inventory-slot-a` ✓）
// ⇒ 覆盖成渲染默认 80 会把可用地址改坏 ✗（A33 的"记录不等于权威"教训 ✓）。
func TestSyncServiceRecordKeepsExplicitPorts(t *testing.T) {
	u := multiSlotUnit()
	u.Exposure.Ports = []ExposurePort{{Name: "http", Port: 8080, TargetPort: 8080, Protocol: "TCP"}}

	SyncServiceRecordFromRender(u)
	if u.Exposure.Ports[0].Port != 8080 {
		t.Fatalf("不得把 8080 改成 %d", u.Exposure.Ports[0].Port)
	}
	if ref, ok := ServingBackendRefForUnit(u, true); !ok || ref != "demo-shop-api-prod-slot-a.default.svc:8080" {
		t.Fatalf("按 8080 发布就必须推导 8080，got %q ok=%v", ref, ok)
	}
	// 第二遍必须完全无改动 ✓（端口/名字都已显式 ✓）
	if SyncServiceRecordFromRender(u) {
		t.Fatal("记录已与渲染一致，不该再报改动")
	}
}

// 清单即真相 ✓：已显式记录的 `deployment_name` **不得**被渲染出的 Service 名覆盖 ✗
// （声明了清单的单元，Deployment 名以清单为准 ✓，Service 名可能与之不同 ✓）。
func TestSyncServiceRecordNeverOverwritesRecordedWorkloadName(t *testing.T) {
	u := multiSlotUnit()
	u.WorkloadSpec.KindSpec = map[string]any{KindSpecDeploymentName: "declared-by-manifest"}

	if !SyncServiceRecordFromRender(u) {
		t.Fatal("端口仍缺，应回写端口")
	}
	if got := u.WorkloadSpec.KindSpec[KindSpecDeploymentName]; got != "declared-by-manifest" {
		t.Fatalf("不得覆盖已记录的工作负载名，got %v", got)
	}
	if len(u.Exposure.Ports) != 1 {
		t.Fatal("端口应被补上")
	}
}

// 没开暴露 / 非 k8s ⇒ 平台**没有**发布 Service ⇒ 一个字都不写 ✓。
func TestSyncServiceRecordSkipsWhenNothingPublished(t *testing.T) {
	off := multiSlotUnit()
	off.Exposure.Enabled = false
	if SyncServiceRecordFromRender(off) {
		t.Fatal("未启用暴露时不该回写")
	}
	if off.WorkloadSpec.KindSpec != nil || len(off.Exposure.Ports) != 0 {
		t.Fatal("未启用暴露时记录必须原样")
	}

	vm := multiSlotUnit()
	vm.Platform = "vm"
	if SyncServiceRecordFromRender(vm) {
		t.Fatal("非 k8s 平台不渲染 k8s Service，不该回写")
	}

	if SyncServiceRecordFromRender(nil) {
		t.Fatal("nil 安全")
	}
}

// 守门不变量（最重要 ✓）：回写出的记录必须能**逐字段重现**刚渲染/应用的 Service ✓
// —— 记录与渲染分叉过（渲染回落 80 ✓、推导拒绝认 80 ✗）⇒ 这条例用把它钉死 ✓。
func TestServiceRecordMirrorsRenderedService(t *testing.T) {
	for _, ports := range [][]ExposurePort{
		nil,
		{{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"}},
		{{Name: "http", Port: 8080, TargetPort: 8080}},
		{{Name: "http", Port: 80, TargetPort: 8080, Protocol: "tcp"}},
		{{Name: "http", Port: 0, TargetPort: 0, Protocol: "TCP"}},
	} {
		u := multiSlotUnit()
		u.Exposure.Ports = append([]ExposurePort(nil), ports...)

		rendered := WorkloadServiceYAML(u)
		if rendered == "" {
			t.Fatal("暴露已启用，必须渲染出 Service")
		}
		doc, err := parseRenderedService(rendered)
		if err != nil {
			t.Fatalf("渲染产物必须可解析：%s", err)
		}

		SyncServiceRecordFromRender(u)
		if len(u.Exposure.Ports) == 0 {
			t.Fatal("回写后必须有端口")
		}
		got := u.Exposure.Ports[0]
		want := doc.Spec.Ports[0]
		if got.Name != want.Name || got.Port != want.Port || got.TargetPort != want.TargetPort || got.Protocol != renderedProtocol(want.Protocol) {
			t.Fatalf("记录 %+v 与渲染 %+v 不一致（记录必须 == 刚发布的 Service）", got, want)
		}
		// 名字也要同源 ✓
		if doc.Metadata.Name != workloadNameForUnit(u) {
			t.Fatalf("渲染名 %q ≠ 平台认定的工作负载名 %q", doc.Metadata.Name, workloadNameForUnit(u))
		}
	}
}

// 渲染产物解析不了 ⇒ 保守不写 ✓（不得把半份记录写进去 ✗）。
func TestSyncServiceRecordBailsOnUnparsableRender(t *testing.T) {
	if _, err := parseRenderedService(""); err == nil {
		t.Log("空串解析为缺失字段，应按空名字拦截")
	}
	bare := NewDeployUnit(*NewCreateDeployUnitSpec())
	bare.Platform = PLATFORM_K8S
	bare.Exposure = ExposureSpec{Enabled: true}
	if bare.Name != "" {
		t.Fatalf("前置：单元名应为空，got %q", bare.Name)
	}
	if SyncServiceRecordFromRender(bare) {
		t.Fatal("渲染不出名字/端口时不该回写")
	}
}

// 本轮 502 的根因收口（2026-10-08 现场 ✓）：**迁移入口自己**必须先补记录 ✓，
// 否则计划推不出地址 ⇒ 只会"保留旧 NodePort" ✗ ⇒ 网关上游一直
// `host.docker.internal:30xxx` ⇒「网关入口不可达」✗。
// 覆盖：补记录 → 同一个纯函数计划**必须**收敛成 Service DNS ✓，且不要求重新部署 ✓。
func TestHealServiceRecordsFromRenderUnblocksMigration(t *testing.T) {
	const facility = "8d1d4c11-a3f3-4961-827d-41ce5d286227"
	const staleRef = "host.docker.internal:30646"

	// 真实形态：生产灰度槽 + 正式槽（同一泳道），记录都太薄 ✗
	gray := multiSlotUnit()
	gray.Id = "u-gray"
	gray.Name = "demo-payment-prod-gray"
	gray.SlotRole = SLOT_GRAY
	gray.TrafficBinding = &TrafficBinding{
		Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true,
		GatewayFacilityRef: facility, GatewayRef: "demo-payment-prod-serving", BackendRef: staleRef,
	}

	slotA := multiSlotUnit()
	slotA.Id = "u-slot-a"
	slotA.Name = "demo-payment-prod-slot-a"
	slotA.SlotRole = SLOT_A
	slotA.TrafficBinding = &TrafficBinding{
		Provider: TRAFFIC_PROVIDER_APISIX, IsActive: true,
		GatewayFacilityRef: facility, GatewayRef: "demo-payment-prod-serving",
		BackendRef: "host.docker.internal:30105",
	}

	units := []*DeployUnit{gray, slotA}

	// 前置：不补记录 ⇒ 计划一个字都改不动（保守判据）✓
	if got := HealServiceRecordsFromRender(units); len(got) != 2 {
		t.Fatalf("两个薄记录都应被补齐，got %v", got)
	}
	// 幂等：再跑一次不得有改动 ✓
	if got := HealServiceRecordsFromRender(units); len(got) != 0 {
		t.Fatalf("第二次应为空（幂等），got %v", got)
	}

	plan := PlanGatewayMigration(units, facility, true)
	pend := plan.PendingItems()
	if len(pend) != 2 {
		t.Fatalf("补齐后两条都应收敛，got %d: %+v", len(pend), pend)
	}
	byID := map[string]GatewayMigrationItem{}
	for _, it := range pend {
		byID[it.UnitId] = it
	}
	if got := byID["u-gray"].BackendRef; got != "demo-payment-prod-gray.default.svc:80" {
		t.Fatalf("灰度槽应收敛成 Service DNS，got %q", got)
	}
	if got := byID["u-slot-a"].BackendRef; got != "demo-payment-prod-slot-a.default.svc:80" {
		t.Fatalf("正式槽应收敛成 Service DNS，got %q", got)
	}
	for _, it := range pend {
		if it.NeedsRedeploy || it.CannotDerive {
			t.Fatalf("暴露方式没变 ⇒ 不得要求重新部署/不得保守保留：%+v", it)
		}
	}
}

// 暴露方式 → Service `spec.type` 必须**只有一份映射** ✓：渲染清单（`renderServiceYAML` ✓）
// 与对账判据（`reconcile` 的期望形态 ✓）共用它。
// 两份映射一旦漂移 ⇒ 对账拿"错的期望"去比实际 ✗ ⇒ 要么假绿 ✗ 要么假报 ✗（A40 ✓）。
func TestK8sServiceTypeForExposureIsSingleSourceOfTruth(t *testing.T) {
	cases := []struct {
		t    EXPOSURE_TYPE
		want string
	}{
		{EXPOSURE_NODE_PORT, "NodePort"},
		{EXPOSURE_LOAD_BALANCER, "LoadBalancer"},
		{EXPOSURE_CLUSTER_IP, "ClusterIP"},
		{EXPOSURE_INGRESS, "ClusterIP"},
		{EXPOSURE_NONE, "ClusterIP"},
		{"", "ClusterIP"},
	}
	for _, c := range cases {
		if got := K8sServiceTypeForExposure(c.t); got != c.want {
			t.Fatalf("K8sServiceTypeForExposure(%q) = %q, want %q", c.t, got, c.want)
		}
	}
}
