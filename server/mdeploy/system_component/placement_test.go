package systemcomponent

import "testing"

// 落点是"组件跑在哪"的唯一描述。核心规则：**两种落点的字段不能混填** ——
// 静默挑一个用，会出现"以为装到主机上、其实装进了集群"这种很久以后才发现的事。
func TestPlacementValidate(t *testing.T) {
	ok := []Placement{
		{Kind: PLACEMENT_K8S, Namespace: "system"},
		{Kind: "", Namespace: "system"}, // 未声明 ⇒ 按 k8s（历史行为不变）
		{Kind: PLACEMENT_HOST, HostPool: "vm-pool-1", ServiceManager: SERVICE_MANAGER_DOCKER_COMPOSE,
			Ports: map[string]int{"api": 8200}},
		{Kind: PLACEMENT_HOST, HostPool: "vm-pool-1", Ports: map[string]int{"api": 8200}}, // service_manager 缺省
	}
	for i, p := range ok {
		if err := p.Validate(); err != nil {
			t.Fatalf("第 %d 组合法落点被拒: %v", i+1, err)
		}
	}

	bad := []struct {
		name string
		p    Placement
	}{
		{"k8s 缺 namespace", Placement{Kind: PLACEMENT_K8S}},
		{"k8s 混填 host_pool", Placement{Kind: PLACEMENT_K8S, Namespace: "system", HostPool: "vm-1"}},
		{"k8s 混填 service_manager", Placement{Kind: PLACEMENT_K8S, Namespace: "system", ServiceManager: SERVICE_MANAGER_SYSTEMD}},
		{"host 缺 host_pool", Placement{Kind: PLACEMENT_HOST, Ports: map[string]int{"api": 1}}},
		{"host 混填 namespace", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", Namespace: "system", Ports: map[string]int{"api": 1}}},
		{"host 混填 cluster_ref", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", ClusterRef: "k8s-1", Ports: map[string]int{"api": 1}}},
		{"host 端口为空", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1"}},
		{"host 端口冲突", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", Ports: map[string]int{"api": 8200, "admin": 8200}}},
		{"host 端口越界", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", Ports: map[string]int{"api": 70000}}},
		{"未知落点类型", Placement{Kind: "nomad", Namespace: "system"}},
		{"未知服务管理方式", Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", ServiceManager: "supervisord", Ports: map[string]int{"api": 1}}},
	}
	for _, c := range bad {
		if err := c.p.Validate(); err == nil {
			t.Fatalf("%s：必须报错（混填/缺字段不能静默挑一个用）", c.name)
		}
	}
}

// 兼容性：已装好的六个组件没有声明任何落点参数 ⇒ 必须仍然解析成 k8s + 原 namespace。
func TestPlacementFromParamsKeepsExistingBehavior(t *testing.T) {
	for _, ns := range []string{"shipdeck-gateway", "shipdeck-minio", "shipdeck-mysql", "shipdeck-redis", "shipdeck-nats", "shipdeck-vault"} {
		p, err := PlacementFromParams(Params{"namespace": ns})
		if err != nil {
			t.Fatalf("%s 的既有参数应可解析: %v", ns, err)
		}
		if p.Kind != PLACEMENT_K8S || p.Namespace != ns {
			t.Fatalf("%s 应解析为 k8s 落点，got %+v", ns, p)
		}
		if !p.SupportsConfigFiles() {
			t.Fatalf("k8s 落点必须支持配置文件下发")
		}
	}
}

func TestPlacementFromParamsHost(t *testing.T) {
	p, err := PlacementFromParams(Params{
		ParamPlacementKind:  "host",
		ParamHostPool:       "vm-pool-1",
		ParamServiceMgr:     "docker_compose",
		"host_port_api":     "8200",
		"host_port_metrics": "9100",
	})
	if err != nil {
		t.Fatalf("主机落点应可解析: %v", err)
	}
	if p.Namespace != "" || p.HostPool != "vm-pool-1" || len(p.Ports) != 2 {
		t.Fatalf("主机落点解析不对: %+v", p)
	}
	if p.Ports["api"] != 8200 || p.Ports["metrics"] != 9100 {
		t.Fatalf("端口前缀解析不对: %+v", p.Ports)
	}

	// 声明 host 却没给端口 ⇒ 必须报错（否则服务开在哪个端口是未知的）
	if _, err := PlacementFromParams(Params{ParamPlacementKind: "host", ParamHostPool: "vm-1"}); err == nil {
		t.Fatal("主机落点没有端口分配时必须报错")
	}

	// systemd 不支持任意文件挂载（只有 EnvironmentFile）—— 能力差异必须显式暴露
	sd, _ := PlacementFromParams(Params{
		ParamPlacementKind: "host", ParamHostPool: "vm-1", ParamServiceMgr: "systemd",
		"host_port_api": "8200",
	})
	if sd.SupportsConfigFiles() {
		t.Fatal("systemd 落点不应声称支持任意配置文件下发")
	}
}
