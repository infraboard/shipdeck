package deployunit

import "testing"

func migrationTestUnit(id, name string, role SLOT_ROLE, shape RELEASE_SHAPE, expType EXPOSURE_TYPE, ref string, ports []ExposurePort, deployName string) *DeployUnit {
	u := &DeployUnit{
		CreateDeployUnitSpec: CreateDeployUnitSpec{
			Namespace:     "default",
			ServiceId:     "svc-1",
			EnvironmentId: "env-1",
			Name:          name,
			SlotRole:      role,
			ReleaseShape:  shape,
			Exposure: ExposureSpec{
				Enabled: true,
				Type:    expType,
				Ports:   ports,
			},
			TrafficBinding: &TrafficBinding{
				Provider:           TRAFFIC_PROVIDER_APISIX,
				GatewayFacilityRef: "gw-outside",
				GatewayRef:         "demo-serving",
				BackendRef:         ref,
				IsActive:           true,
			},
		},
	}
	u.Id = id
	u.Status = UNIT_STATUS_ACTIVE
	if deployName != "" {
		u.WorkloadSpec = WorkloadSpec{KindSpec: map[string]any{KindSpecDeploymentName: deployName}}
	}
	return u
}

// 多槽泳道逐个迁移在 `UpdateDeployUnit` 里必然死锁（同泳道兄弟校验）⇒
// 迁移必须是成组动作：一组槽一起换设施，且**暴露方式按目标网关位置**统一对齐。
func TestPlanGatewayMigrationMultiSlotToInCluster(t *testing.T) {
	slotA := migrationTestUnit("u-a", "demo-prod-slot-a", SLOT_A, SHAPE_MULTI_SLOT, EXPOSURE_INGRESS, "host.docker.internal:30101", nil, "")
	slotB := migrationTestUnit("u-b", "demo-prod-slot-b", SLOT_B, SHAPE_MULTI_SLOT, EXPOSURE_INGRESS, "host.docker.internal:30102", nil, "")

	plan := PlanGatewayMigration([]*DeployUnit{slotA, slotB}, "gw-inside", true)
	if plan == nil || !plan.GatewayInCluster {
		t.Fatal("expected in-cluster plan")
	}
	if len(plan.PendingItems()) != 2 {
		t.Fatalf("expected 2 pending items, got %+v", plan.PendingItems())
	}
	expectRef := map[string]string{
		"demo-prod-slot-a": "host.docker.internal:30101",
		"demo-prod-slot-b": "host.docker.internal:30102",
	}
	for _, it := range plan.Items {
		if it.FacilityRef != "gw-inside" || it.ExposureType != EXPOSURE_CLUSTER_IP {
			t.Fatalf("slot %s not migrated to cluster_ip/in-cluster gateway: %+v", it.Name, it)
		}
		// 记录太薄（无显式端口、无 deployment_name）⇒ 平台无权推地址，必须保留原值。
		if it.BackendRef != expectRef[it.Name] {
			t.Fatalf("backend_ref must be kept conservatively, got %q", it.BackendRef)
		}
		if !it.BackendRefKept || !it.CannotDerive {
			t.Fatalf("expected conservative keep for thin record: %+v", it)
		}
		if !it.NeedsRedeploy {
			t.Fatalf("exposure changed ⇒ must ask for redeploy: %+v", it)
		}
	}
	if len(plan.RedeployRequired()) != 2 {
		t.Fatalf("expected 2 redeploy-required units, got %v", plan.RedeployRequired())
	}
	// 计划是纯函数：不得改动传入的单元。
	if slotA.Exposure.Type != EXPOSURE_INGRESS || slotA.TrafficBinding.GatewayFacilityRef != "gw-outside" {
		t.Fatal("plan must not mutate input units")
	}
}

// 记录完整（显式端口 + 显式工作负载名）⇒ 平台直接推出 Service DNS 地址，无需重新部署也拿得到地址；
// 但暴露方式从 node_port 变 cluster_ip ⇒ Service 仍要重建才会丢掉 NodePort。
func TestPlanGatewayMigrationDerivesServiceDNS(t *testing.T) {
	gray := migrationTestUnit("u-gray", "demo-prod-gray", SLOT_GRAY, SHAPE_GRAY, EXPOSURE_NODE_PORT,
		"host.docker.internal:30115",
		[]ExposurePort{{Port: 80, TargetPort: 8080}}, "demo-prod-gray")

	plan := PlanGatewayMigration([]*DeployUnit{gray}, "gw-inside", true)
	it := plan.Items[0]
	if it.BackendRef != "demo-prod-gray.default.svc:80" {
		t.Fatalf("expected svc DNS ref, got %q", it.BackendRef)
	}
	if it.BackendRefKept || it.CannotDerive {
		t.Fatalf("fully specified record must be derivable: %+v", it)
	}
	if !it.NeedsRedeploy {
		t.Fatalf("node_port → cluster_ip must require redeploy: %+v", it)
	}
}

// 已是目标网关 + 暴露方式对集群内网关可达 ⇒ 幂等：计划里没有待改项，且**不动**已有端口。
func TestPlanGatewayMigrationIdempotent(t *testing.T) {
	gray := migrationTestUnit("u-gray", "demo-prod-gray", SLOT_GRAY, SHAPE_GRAY, EXPOSURE_CLUSTER_IP,
		"demo-prod-gray.default.svc:80",
		[]ExposurePort{{Port: 80, TargetPort: 8080}}, "demo-prod-gray")
	gray.TrafficBinding.GatewayFacilityRef = "gw-inside"

	plan := PlanGatewayMigration([]*DeployUnit{gray}, "gw-inside", true)
	if got := plan.PendingItems(); len(got) != 0 {
		t.Fatalf("expected no-op, got %+v", got)
	}
	if len(gray.Exposure.Ports) != 1 || gray.Exposure.Ports[0].Port != 80 {
		t.Fatal("idempotent path must not touch ports")
	}
}

// 目标网关在集群外 ⇒ 保留/退回外部可达暴露方式（NodePort），不能把槽改成 ClusterIP。
func TestPlanGatewayMigrationOffClusterKeepsNodePort(t *testing.T) {
	slotA := migrationTestUnit("u-a", "demo-prod-slot-a", SLOT_A, SHAPE_MULTI_SLOT, EXPOSURE_INGRESS,
		"host.docker.internal:30101", nil, "")
	plan := PlanGatewayMigration([]*DeployUnit{slotA}, "gw-outside-2", false)
	it := plan.Items[0]
	if it.ExposureType != EXPOSURE_NODE_PORT {
		t.Fatalf("off-cluster gateway must keep external exposure, got %s", it.ExposureType)
	}
	if it.FacilityRef != "gw-outside-2" {
		t.Fatalf("facility must still move, got %s", it.FacilityRef)
	}
}

// 预发槽走自己的 Host 规则（pre. 前缀），不能被标准槽的对齐逻辑顶掉。
func TestPlanGatewayMigrationPreReleaseKeepsHost(t *testing.T) {
	serving := migrationTestUnit("u-slot", "demo-prod-slot-a", SLOT_A, SHAPE_MULTI_SLOT, EXPOSURE_CLUSTER_IP,
		"demo-prod-slot-a.default.svc:8080", []ExposurePort{{Port: 8080, TargetPort: 8080}}, "demo-prod-slot-a")
	serving.Exposure.Hosts = []string{"demo.local"}
	pre := migrationTestUnit("u-pre", "demo-prod-pre", SLOT_PRE_RELEASE, SHAPE_PRE_RELEASE, EXPOSURE_NODE_PORT,
		"host.docker.internal:30413", nil, "demo-prod-pre")
	pre.Exposure.Hosts = []string{"old.local"}

	plan := PlanGatewayMigration([]*DeployUnit{serving, pre}, "gw-inside", true)
	var preItem GatewayMigrationItem
	for _, it := range plan.Items {
		if it.UnitId == "u-pre" {
			preItem = it
		}
	}
	if preItem.ExposureType != EXPOSURE_CLUSTER_IP || preItem.FacilityRef != "gw-inside" {
		t.Fatalf("pre release slot not migrated: %+v", preItem)
	}
	if pre.Exposure.Hosts[0] != "old.local" {
		t.Fatal("plan must not mutate pre-release hosts in place")
	}
}

// 迁移收敛的收尾（2026-10-07 试点实测 ✓）：槽已在目标设施、暴露已是 ClusterIP ✓，
// 但 `backend_ref` 还停在搬进集群时**保守保留**的旧 NodePort ✗（A33 ✓）。
// 记录被部署路径补齐（`SyncServiceRecordFromRender` ✓）后再跑一次计划 ⇒ **必须**收敛 ✓，
// 且**不要求重新部署** ✗（暴露方式没变 ⇒ Service 不用重建 ✓）。
func TestPlanGatewayMigrationConvergesStaleRefAfterRecordHeal(t *testing.T) {
	const facility = "gw-inside"
	const staleRef = "host.docker.internal:30101"

	thin := migrationTestUnit("u-a", "demo-shop-api-prod-slot-a", SLOT_A, SHAPE_MULTI_SLOT,
		EXPOSURE_CLUSTER_IP, staleRef, nil, "")
	thin.TrafficBinding.GatewayFacilityRef = facility
	if got := PlanGatewayMigration([]*DeployUnit{thin}, facility, true).PendingItems(); len(got) != 0 {
		t.Fatalf("记录太薄 ⇒ 只能保留原值，不该有待改项：%+v", got)
	}

	healed := migrationTestUnit("u-a", "demo-shop-api-prod-slot-a", SLOT_A, SHAPE_MULTI_SLOT,
		EXPOSURE_CLUSTER_IP, staleRef,
		[]ExposurePort{{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"}},
		"demo-shop-api-prod-slot-a")
	healed.TrafficBinding.GatewayFacilityRef = facility

	plan := PlanGatewayMigration([]*DeployUnit{healed}, facility, true)
	pend := plan.PendingItems()
	if len(pend) != 1 {
		t.Fatalf("记录补齐后必须收敛地址，got %+v", pend)
	}
	if pend[0].BackendRef != "demo-shop-api-prod-slot-a.default.svc:80" {
		t.Fatalf("应收敛成 Service DNS，got %q", pend[0].BackendRef)
	}
	if pend[0].NeedsRedeploy || len(plan.RedeployRequired()) != 0 {
		t.Fatal("暴露方式没变 ⇒ 不得要求重新部署")
	}
	if pend[0].CannotDerive || pend[0].BackendRefKept {
		t.Fatalf("已可推导就不该再标保守保留：%+v", pend[0])
	}
	// 纯函数：不得改到入参 ✓
	if healed.TrafficBinding.BackendRef != staleRef {
		t.Fatal("计划不得改动传入单元")
	}
}
