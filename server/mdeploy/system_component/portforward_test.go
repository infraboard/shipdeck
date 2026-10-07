package systemcomponent

import (
	"strings"
	"testing"
)

// 用真实目录渲染出的快照来验证隧道规划 —— 不 mock，直接拿平台真正会装的内容。
func TestPlanPortForwardsFromRealCatalog(t *testing.T) {
	comp, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	params := testParams()
	params["namespace"] = "shipdeck-gateway"
	params["exposure_mode"] = string(EXPOSURE_PORT_FORWARD)
	specs, err := comp.UnitSpecs(params)
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	rec := &InstallRecord{Id: "rec-1", ComponentId: comp.Id, Namespace: "system", Params: map[string]string(params), Snapshot: specs}

	plan, err := PlanPortForwards(rec)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if plan == nil {
		t.Fatal("port_forward 模式应当产出隧道计划")
	}
	// 入口必须是网关的 Service（apisix），不能挑到 etcd
	if plan.ServiceName != "apisix" {
		t.Fatalf("入口 Service 应为 apisix，got %q（挑错会把隧道建到内部组件上）", plan.ServiceName)
	}
	if plan.Namespace != "shipdeck-gateway" {
		t.Fatalf("命名空间不对: %q", plan.Namespace)
	}
	if len(plan.Selector) == 0 {
		t.Fatal("必须带上 Service 的 selector，否则无法定位 Pod")
	}
	if len(plan.Mappings) != 3 {
		t.Fatalf("应为 admin/data/metrics 三条映射，got %d: %+v", len(plan.Mappings), plan.Mappings)
	}
	want := map[string][2]int{
		"admin":   {29180, 9180},
		"data":    {29080, 9080},
		"metrics": {29091, 9091},
	}
	for _, m := range plan.Mappings {
		exp, ok := want[m.Name]
		if !ok {
			t.Fatalf("多出未知映射: %+v", m)
		}
		if m.LocalPort != exp[0] || m.RemotePort != exp[1] {
			t.Fatalf("%s 映射应为 %d→%d，got %d→%d", m.Name, exp[0], exp[1], m.LocalPort, m.RemotePort)
		}
	}
}

// 其它暴露方式**不需要**隧道：它们自己有可达地址。
func TestPlanPortForwardsSkipsOtherModes(t *testing.T) {
	for _, mode := range []EXPOSURE_MODE{EXPOSURE_CLUSTER_IP, EXPOSURE_NODE_PORT, EXPOSURE_LOAD_BALANCER, ""} {
		rec := &InstallRecord{
			Id: "rec", Params: map[string]string{"namespace": "ns", "exposure_mode": string(mode)},
		}
		plan, err := PlanPortForwards(rec)
		if err != nil {
			t.Fatalf("模式 %q 不应报错: %v", mode, err)
		}
		if plan != nil {
			t.Fatalf("模式 %q 不应产出隧道计划（会白建隧道并占用本地端口）", mode)
		}
	}
	if plan, err := PlanPortForwards(nil); plan != nil || err != nil {
		t.Fatal("nil 记录应安全返回")
	}
}

// 本地端口可由安装参数覆盖（运维要避开已占用端口时）。
func TestPlanPortForwardsHonoursCustomLocalPorts(t *testing.T) {
	comp, _ := Describe(ComponentApisixGateway)
	params := testParams()
	params["namespace"] = "ns"
	params["exposure_mode"] = string(EXPOSURE_PORT_FORWARD)
	params["local_admin_port"] = "29180"
	params["local_data_port"] = "29080"
	params["local_metrics_port"] = "29091"
	specs, _ := comp.UnitSpecs(params)
	rec := &InstallRecord{Id: "rec", Params: map[string]string(params), Snapshot: specs}

	plan, err := PlanPortForwards(rec)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	got := plan.LocalPorts()
	if got["admin"] != 29180 || got["data"] != 29080 || got["metrics"] != 29091 {
		t.Fatalf("应使用自定义本地端口: %+v", got)
	}
}

// 定位不到入口（快照缺失/被别人改坏）时必须**报错而不是猜**：
// 猜错会把隧道建到错误的服务上，症状是"地址通、功能全错"，比直接失败更难查。
func TestPlanPortForwardsFailsWhenEntryNotFound(t *testing.T) {
	rec := &InstallRecord{
		Id: "rec",
		Params: map[string]string{
			"namespace": "ns", "exposure_mode": string(EXPOSURE_PORT_FORWARD),
		},
	}
	_, err := PlanPortForwards(rec)
	if err == nil {
		t.Fatal("快照为空时应当报错")
	}
	if !strings.Contains(err.Error(), "Service") {
		t.Fatalf("错误信息应说明找不到入口 Service: %v", err)
	}
}

// 隧道身份键：同一环境+命名空间+Service 复用同一条；换任一维度都是新隧道。
func TestPortForwardPlanKey(t *testing.T) {
	p := PortForwardPlan{Namespace: "ns", ServiceName: "apisix"}
	// 用**另建的等值 Plan** 代表"下一轮请求复用同一条隧道"的输入，而不是自比
	// `p.Key(x) != p.Key(x)`（自比只能证明"不随机"，且会被 linter 判为 SA4000）：
	// Plan 每次都是**新构造**的，要钉的是"键只由字段值决定"。
	nextRound := PortForwardPlan{Namespace: "ns", ServiceName: "apisix"}
	if p.Key("env-1") != nextRound.Key("env-1") {
		t.Fatal("同一目标应得到相同键（否则每轮都会重建隧道）")
	}
	if p.Key("env-1") == p.Key("env-2") {
		t.Fatal("不同环境必须是不同隧道（否则会连到别的集群上）")
	}
	other := PortForwardPlan{Namespace: "ns2", ServiceName: "apisix"}
	if p.Key("env-1") == other.Key("env-1") {
		t.Fatal("不同命名空间必须是不同隧道")
	}
}

// 默认本地端口**必须避开**常见的本地网关端口。
//
// 真实踩到：默认值原本正是 19180/19080/19091，而本地 dev 环境的网关容器
// (mdeploy-apisix-prod) 就发布在这三个端口上。结果是隧道用 127.0.0.1 抢先绑定，
// 而两个**不同的设施**（local-apisix-prod 与本次安装的网关）登记成了同一个地址 ——
// 路由可能被发到错的那台。多端口绑定本身是 OS 层面的"更具体者胜"，
// 平台层面唯一能做的就是**默认值避开 + 登记前查重**。
func TestDefaultLocalPortsAvoidConventionalGatewayPorts(t *testing.T) {
	conventional := map[int]string{
		19180: "本地 APISIX 容器 Admin 端口",
		19080: "本地 APISIX 容器数据面端口",
		19091: "本地 APISIX 容器 metrics 端口",
		9180:  "容器内 Admin 端口映射",
		9080:  "容器内数据面端口映射",
	}
	for name, port := range map[string]int{
		"local_admin_port":   defaultLocalPort("admin"),
		"local_data_port":    defaultLocalPort("data"),
		"local_metrics_port": defaultLocalPort("metrics"),
	} {
		if why, bad := conventional[port]; bad {
			t.Errorf("默认 %s=%d 与「%s」撞车：会让两个设施指向同一地址，请换一段默认端口", name, port, why)
		}
		if port <= 1024 {
			t.Errorf("默认 %s=%d 落在特权端口区间，普通用户绑不上", name, port)
		}
	}
	// 三个默认端口必须互不相同
	ports := []int{defaultLocalPort("admin"), defaultLocalPort("data"), defaultLocalPort("metrics")}
	seen := map[int]bool{}
	for _, p := range ports {
		if seen[p] {
			t.Fatalf("默认本地端口重复: %v", ports)
		}
		seen[p] = true
	}
}

// **跨组件**：第二个组件的端口声明方式与网关不同（s3_port/console_port），
// 隧道计划必须跟着组件的真实端口走，而不是套用网关的默认值。
//
// 真实踩到：计划里写死了 admin_port 默认 9180，MinIO 声明的是 9000，
// 于是"快照里没有找到端口含 9180 的 Service"直接失败；
// 同时也不能给只有一个 S3+控制台的组件臆造出 metrics 隧道。
func TestPlanPortForwardsWorksForNonGatewayComponent(t *testing.T) {
	comp, err := Describe(ComponentMinio)
	if err != nil {
		t.Fatalf("describe minio: %v", err)
	}
	params := Params{}
	for _, p := range comp.Params {
		if p.Default != "" {
			params[p.Name] = p.Default
		}
	}
	params["namespace"] = "shipdeck-minio"
	params["exposure_mode"] = string(EXPOSURE_PORT_FORWARD)
	params["root_user"] = "u"
	params["root_password"] = "p"
	resolved, err := comp.ResolveParams(params)
	if err != nil {
		t.Fatalf("resolve params: %v", err)
	}
	specs, err := comp.UnitSpecs(resolved)
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	rec := &InstallRecord{Id: "rec-minio", ComponentId: comp.Id, Params: map[string]string(resolved), Snapshot: specs}

	plan, err := PlanPortForwards(rec)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if plan == nil {
		t.Fatal("MinIO 的 port_forward 也应产出隧道计划")
	}
	if plan.ServiceName != "minio" {
		t.Fatalf("入口 Service 应为 minio，got %q", plan.ServiceName)
	}
	if len(plan.Mappings) != 2 {
		t.Fatalf("应只有 S3 + 控制台两条映射（没有 metrics 端口），got %d: %+v", len(plan.Mappings), plan.Mappings)
	}
	want := map[int]int{29000: 9000, 29001: 9001} // 本地端口 → 远端端口
	for _, m := range plan.Mappings {
		remote, ok := want[m.LocalPort]
		if !ok {
			t.Fatalf("多出未知映射（可能是臆造的 metrics 隧道）: %+v", m)
		}
		if m.RemotePort != remote {
			t.Fatalf("远端端口不对: %+v", m)
		}
	}
}
