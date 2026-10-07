package systemcomponent

import "testing"

// 落点必须能随安装记录往返：安装之后的所有动作（初始化/寻址/登记/回滚/对账）
// 都读它。历史记录（本字段引入前）没有值，必须按 k8s 处理 —— 那是唯一与历史一致的解释。
func TestInstallRecordPlacementRoundTrip(t *testing.T) {
	rec := &InstallRecord{}
	if got := rec.Placement(); got.Kind != PLACEMENT_K8S {
		t.Fatalf("空记录应按 k8s 处理，got %+v", got)
	}

	host := Placement{Kind: PLACEMENT_HOST, HostPool: "vm-pool-1",
		ServiceManager: SERVICE_MANAGER_DOCKER_COMPOSE, Ports: map[string]int{"api": 38200}}
	if err := rec.SetPlacement(host); err != nil {
		t.Fatalf("写入落点失败: %v", err)
	}
	got := rec.Placement()
	if got.Kind != PLACEMENT_HOST || got.HostPool != "vm-pool-1" || got.Ports["api"] != 38200 {
		t.Fatalf("落点往返不一致: %+v", got)
	}

	// 脏值必须安全退化（不能让一条坏记录把安装后的动作全带偏）
	rec.PlacementJSON = "{not-json"
	if got := rec.Placement(); got.Kind != PLACEMENT_K8S {
		t.Fatalf("坏值应按 k8s 退化，got %+v", got)
	}
	rec.PlacementJSON = `{"kind":"host","host_pool":"vm-1","ports":{"api":1}}`
	if got := rec.Placement(); got.Kind != PLACEMENT_HOST || got.ServiceManager != SERVICE_MANAGER_DOCKER_COMPOSE {
		t.Fatalf("主机落点应补默认服务管理方式，got %+v", got)
	}
}
