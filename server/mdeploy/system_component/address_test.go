package systemcomponent

import "testing"

// D1 的核心后果：平台在集群外时，地址必须由安装参数推导，而不是去 exposure 里猜。
func TestAddressSpecClusterIP(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_CLUSTER_IP, Namespace: "apisix-prod"}
	admin, err := spec.AdminURL()
	if err != nil {
		t.Fatalf("admin: %v", err)
	}
	if admin != "http://apisix.apisix-prod.svc:9180" {
		t.Fatalf("集群内应走 Service DNS，got %s", admin)
	}
	data, _ := spec.DataplaneURL()
	if data != "http://apisix.apisix-prod.svc:9080" {
		t.Fatalf("数据面地址不对: %s", data)
	}
	// 集群内不需要 host
	if _, _, err := spec.HostPort(); err != nil {
		t.Fatalf("集群内不应要求 host: %v", err)
	}
}

func TestAddressSpecOutsideCluster(t *testing.T) {
	cases := []EXPOSURE_MODE{EXPOSURE_NODE_PORT, EXPOSURE_PORT_FORWARD, EXPOSURE_LOAD_BALANCER}
	for _, mode := range cases {
		spec := AddressSpec{Mode: mode, Namespace: "apisix-prod", Host: "gateway.demo.local", AdminPort: 19180}
		admin, err := spec.AdminURL()
		if err != nil {
			t.Fatalf("%s admin: %v", mode, err)
		}
		if admin != "http://gateway.demo.local:19180" {
			t.Fatalf("%s 应使用集群外主机与端口，got %s", mode, admin)
		}
	}
}

// 集群外模式缺 host 必须报错：宁可装不上，也不要登记一个永远连不上的地址。
func TestAddressSpecRequiresHostOutsideCluster(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_NODE_PORT, Namespace: "apisix-prod"}
	if _, err := spec.AdminURL(); err == nil {
		t.Fatal("集群外模式缺少 host 应当报错")
	}
}

func TestAddressSpecRejectsUnknownMode(t *testing.T) {
	spec := AddressSpec{Mode: "whatever", Namespace: "n"}
	if _, err := spec.AdminURL(); err == nil {
		t.Fatal("未知暴露方式应当报错")
	}
}

func TestAddressSpecRequiresNamespace(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_CLUSTER_IP}
	if _, err := spec.AdminURL(); err == nil {
		t.Fatal("缺少命名空间应当报错")
	}
}

// 端口缺省要落到容器内的标准端口，避免推导出 :0 这种废地址。
func TestAddressSpecAppliesDefaultPorts(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_CLUSTER_IP, Namespace: "n"}
	if got, _ := spec.AdminURL(); got != "http://apisix.n.svc:9180" {
		t.Fatalf("Admin 默认端口不对: %s", got)
	}
	if got, _ := spec.MetricsURL(); got != "http://apisix.n.svc:9091" {
		t.Fatalf("metrics 默认端口不对: %s", got)
	}
}

func TestAddressSpecTLS(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_LOAD_BALANCER, Namespace: "n", Host: "gw.example.com", TLS: true}
	if got, _ := spec.AdminURL(); got != "https://gw.example.com:9180" {
		t.Fatalf("TLS 应使用 https: %s", got)
	}
}

func TestAddressSpecHostPort(t *testing.T) {
	spec := AddressSpec{Mode: EXPOSURE_NODE_PORT, Namespace: "n", Host: "10.0.0.1", AdminPort: 30180}
	host, port, err := spec.HostPort()
	if err != nil {
		t.Fatalf("hostport: %v", err)
	}
	if host != "10.0.0.1" || port != 30180 {
		t.Fatalf("host/port 拆解不对: %s:%d", host, port)
	}
}

// NodePort 是 k8s 分配的：拿不到就必须报错，不能推一个假端口登记上去。
func TestBuildAddressSpecNodePortRequiresAssignedPort(t *testing.T) {
	in := ExposureInput{Mode: EXPOSURE_NODE_PORT, Host: "10.0.0.9", Namespace: "n"}
	if _, err := BuildAddressSpec(in, EndpointPorts{}); err == nil {
		t.Fatal("Service 未分配 NodePort 时应当报错")
	}
	got, err := BuildAddressSpec(in, EndpointPorts{AdminNodePort: 30180, DataNodePort: 30080, MetricsNodePort: 30091})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if u, _ := got.AdminURL(); u != "http://10.0.0.9:30180" {
		t.Fatalf("应用 k8s 实际分配的 nodePort，got %s", u)
	}
	if u, _ := got.DataplaneURL(); u != "http://10.0.0.9:30080" {
		t.Fatalf("数据面端口不对: %s", u)
	}
}

// LoadBalancer 地址是控制器回填的；没回填就要明确报错或要求显式提供 host。
func TestBuildAddressSpecLoadBalancer(t *testing.T) {
	in := ExposureInput{Mode: EXPOSURE_LOAD_BALANCER, Namespace: "n"}
	if _, err := BuildAddressSpec(in, EndpointPorts{}); err == nil {
		t.Fatal("LB 未回填地址时应当报错")
	}
	got, err := BuildAddressSpec(in, EndpointPorts{LBHost: "gw.example.com", AdminPort: 9180, DataPort: 9080})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if u, _ := got.AdminURL(); u != "http://gw.example.com:9180" {
		t.Fatalf("应使用 LB 回填地址，got %s", u)
	}
	// 显式 host 优先于空回填
	got2, err := BuildAddressSpec(ExposureInput{Mode: EXPOSURE_LOAD_BALANCER, Namespace: "n", Host: "manual.example.com"},
		EndpointPorts{LBHost: "gw.example.com"})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if u, _ := got2.AdminURL(); u != "http://gw.example.com:9180" {
		t.Fatalf("回填地址应优先，got %s", u)
	}
}

// port_forward 用宿主机本地端口（不需要集群入口信息）。
func TestBuildAddressSpecPortForwardUsesLocalPorts(t *testing.T) {
	got, err := BuildAddressSpec(ExposureInput{
		Mode: EXPOSURE_PORT_FORWARD, Host: "127.0.0.1", Namespace: "n",
		AdminPort: 19180, DataPort: 19080,
	}, EndpointPorts{})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if u, _ := got.AdminURL(); u != "http://127.0.0.1:19180" {
		t.Fatalf("port_forward 应用本地端口，got %s", u)
	}
	if u, _ := got.DataplaneURL(); u != "http://127.0.0.1:19080" {
		t.Fatalf("数据面本地端口不对: %s", u)
	}
}

func TestBuildAddressSpecClusterIPNeedsNoEndpoint(t *testing.T) {
	got, err := BuildAddressSpec(ExposureInput{Mode: EXPOSURE_CLUSTER_IP, Namespace: "apisix-prod"}, EndpointPorts{})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if u, _ := got.AdminURL(); u != "http://apisix.apisix-prod.svc:9180" {
		t.Fatalf("集群内应走 Service DNS，got %s", u)
	}
}

func TestBuildAddressSpecRejectsUnknownModeAndMissingNamespace(t *testing.T) {
	if _, err := BuildAddressSpec(ExposureInput{Mode: "nope", Namespace: "n"}, EndpointPorts{}); err == nil {
		t.Fatal("未知模式应报错")
	}
	if _, err := BuildAddressSpec(ExposureInput{Mode: EXPOSURE_CLUSTER_IP}, EndpointPorts{}); err == nil {
		t.Fatal("缺少命名空间应报错")
	}
}
