package systemcomponent

import (
	"fmt"
	"strings"
)

// EXPOSURE_MODE 组件安装时选择的暴露方式 —— 决定「**平台怎么到达环境里的网关**」。
//
// 依据决策 D1：平台自身运行在**自己的独立环境**里 ✓，而它管理的环境**一律在外部** ✓
// （见 `docs/CLUSTER_AGENT_ARCHITECTURE.md` **§10.0** ✓）⇒ 网关**多数场景是"外部"** ✓
// ⇒ 装完必须由安装流程把**可达地址**推导出来并登记到设施上 ✓，而不是靠环境内 DNS 猜 ✗。
type EXPOSURE_MODE string

const (
	// EXPOSURE_CLUSTER_IP 平台与网关**同集群** ⇒ 走 Service DNS，最干净。
	//
	// ⚠️ 这是**少数**场景 ✓：只有 Shipdeck **自身环境**（= 只承载平台自己服务的那个集群 ✓）
	// 的网关才在"内部"✓；被接入环境的网关是**外部** ✓ ⇒ 用这个模式会让用户/平台进不去 ✗（见 A43 ✓）。
	EXPOSURE_CLUSTER_IP EXPOSURE_MODE = "cluster_ip"
	// EXPOSURE_NODE_PORT 网关在**外部环境**（**常态** ✓）：走节点端口。
	EXPOSURE_NODE_PORT EXPOSURE_MODE = "node_port"
	// EXPOSURE_PORT_FORWARD 网关在**外部环境**（**常态** ✓）：走受管的 kubectl port-forward
	// （本机首选 ✓，避开 NodePort 冲突 ✓）。
	EXPOSURE_PORT_FORWARD EXPOSURE_MODE = "port_forward"
	// EXPOSURE_LOAD_BALANCER 网关在**外部环境**（**常态** ✓）：走 LB / Ingress 域名（生产形态 ✓）。
	EXPOSURE_LOAD_BALANCER EXPOSURE_MODE = "load_balancer"
)

const (
	// DefaultGatewayServiceName 网关清单里的 Service 名（见 catalog/apisix/20-apisix.yaml）。
	DefaultGatewayServiceName = "apisix"
	// DefaultAdminPort / DefaultDataPort / DefaultMetricsPort 容器内端口。
	DefaultAdminPort   = 9180
	DefaultDataPort    = 9080
	DefaultMetricsPort = 9091
)

// AddressSpec 推导网关设施地址所需的全部输入 —— **显式给全，不做猜测**。
//
// 刻意不读 unit.Exposure：组件把 Service 交给了清单声明，端口不在平台的 exposure 模型里。
// 如果这里再去 exposure 里"顺手猜一个"，就会出现两处各算一遍、结果不一致的问题。
type AddressSpec struct {
	Mode        EXPOSURE_MODE
	Namespace   string // 网关所在的 k8s 命名空间
	ServiceName string // 空则用 DefaultGatewayServiceName
	// Host 集群外可达主机；cluster_ip 模式不需要，其它模式必填
	Host        string
	AdminPort   int
	DataPort    int
	MetricsPort int
	// TLS true 时用 https
	TLS bool
}

func (s AddressSpec) normalize() AddressSpec {
	out := s
	out.Namespace = strings.TrimSpace(out.Namespace)
	out.Host = strings.TrimSpace(out.Host)
	if strings.TrimSpace(out.ServiceName) == "" {
		out.ServiceName = DefaultGatewayServiceName
	}
	if out.AdminPort <= 0 {
		out.AdminPort = DefaultAdminPort
	}
	if out.DataPort <= 0 {
		out.DataPort = DefaultDataPort
	}
	if out.MetricsPort <= 0 {
		out.MetricsPort = DefaultMetricsPort
	}
	return out
}

// Validate 校验地址推导的输入是否完整。
func (s AddressSpec) Validate() error {
	n := s.normalize()
	if n.Namespace == "" {
		return fmt.Errorf("网关命名空间必填")
	}
	switch n.Mode {
	case EXPOSURE_CLUSTER_IP:
		return nil
	case EXPOSURE_NODE_PORT, EXPOSURE_PORT_FORWARD, EXPOSURE_LOAD_BALANCER:
		if n.Host == "" {
			return fmt.Errorf("暴露方式 %s 需要提供集群外可达主机（host）", n.Mode)
		}
		return nil
	default:
		return fmt.Errorf("未知暴露方式 %q（可选：cluster_ip/node_port/port_forward/load_balancer）", n.Mode)
	}
}

func (s AddressSpec) scheme() string {
	if s.TLS {
		return "https"
	}
	return "http"
}

// AdminURL 网关 Admin API 地址（登记到设施的就是它）。
func (s AddressSpec) AdminURL() (string, error) {
	return s.url(s.normalize().AdminPort)
}

// DataplaneURL 数据面地址（业务流量入口）。
func (s AddressSpec) DataplaneURL() (string, error) {
	return s.url(s.normalize().DataPort)
}

// MetricsURL metrics 地址。
func (s AddressSpec) MetricsURL() (string, error) {
	return s.url(s.normalize().MetricsPort)
}

func (s AddressSpec) url(port int) (string, error) {
	n := s.normalize()
	if err := n.Validate(); err != nil {
		return "", err
	}
	if n.Mode == EXPOSURE_CLUSTER_IP {
		return fmt.Sprintf("%s://%s.%s.svc:%d", n.scheme(), n.ServiceName, n.Namespace, port), nil
	}
	return fmt.Sprintf("%s://%s:%d", n.scheme(), n.Host, port), nil
}

// HostPort 拆出设施上的 host/port 字段（网关设施模型里 host 与 port 是分开的）。
func (s AddressSpec) HostPort() (string, int, error) {
	n := s.normalize()
	if err := n.Validate(); err != nil {
		return "", 0, err
	}
	if n.Mode == EXPOSURE_CLUSTER_IP {
		return fmt.Sprintf("%s.%s.svc", n.ServiceName, n.Namespace), n.AdminPort, nil
	}
	return n.Host, n.AdminPort, nil
}

// ExposureInput 安装参数里与「暴露/寻址」相关的部分。
type ExposureInput struct {
	Mode        EXPOSURE_MODE
	Host        string
	Namespace   string
	ServiceName string
	// AdminPort/DataPort/MetricsPort 语义随模式变化：
	//   cluster_ip / port_forward → 直接用这三个端口（后者是宿主机本地端口）
	//   node_port / load_balancer → 由集群实际分配/回填决定，这里仅作兜底
	AdminPort   int
	DataPort    int
	MetricsPort int
	TLS         bool
}

// EndpointPorts 集群里 Service 的实际端口（按名字），用于 node_port / load_balancer。
type EndpointPorts struct {
	AdminNodePort   int
	DataNodePort    int
	MetricsNodePort int
	AdminPort       int
	DataPort        int
	MetricsPort     int
	LBHost          string
}

// BuildAddressSpec 结合安装参数与**集群实际入口**推导设施地址（纯函数，便于单测）。
//
// 为什么 node_port / load_balancer 必须依赖实际入口：
// NodePort 是 k8s 分配的、LoadBalancer 地址是控制器回填的 —— 自己推一个出来，
// 登记到设施上的地址很可能连不通，而"登记成功却连不上"比没登记更糟。
func BuildAddressSpec(in ExposureInput, ep EndpointPorts) (AddressSpec, error) {
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return AddressSpec{}, fmt.Errorf("网关命名空间必填")
	}
	spec := AddressSpec{
		Mode:        in.Mode,
		Namespace:   ns,
		ServiceName: strings.TrimSpace(in.ServiceName),
		TLS:         in.TLS,
	}
	switch in.Mode {
	case EXPOSURE_CLUSTER_IP:
		spec.AdminPort = firstNonZero(in.AdminPort, DefaultAdminPort)
		spec.DataPort = firstNonZero(in.DataPort, DefaultDataPort)
		spec.MetricsPort = firstNonZero(in.MetricsPort, DefaultMetricsPort)
	case EXPOSURE_PORT_FORWARD:
		// 宿主机本地端口：由安装参数决定（运维自己起 port-forward 到这些端口）
		spec.Host = strings.TrimSpace(in.Host)
		spec.AdminPort = firstNonZero(in.AdminPort, 29180)
		spec.DataPort = firstNonZero(in.DataPort, 29080)
		spec.MetricsPort = firstNonZero(in.MetricsPort, 29091)
	case EXPOSURE_NODE_PORT:
		spec.Host = strings.TrimSpace(in.Host)
		if ep.AdminNodePort <= 0 {
			return AddressSpec{}, fmt.Errorf("Service 还没有分配 NodePort（确认 Service type=NodePort 且已创建）")
		}
		spec.AdminPort = ep.AdminNodePort
		spec.DataPort = firstNonZero(ep.DataNodePort, ep.AdminNodePort)
		spec.MetricsPort = firstNonZero(ep.MetricsNodePort, ep.AdminNodePort)
	case EXPOSURE_LOAD_BALANCER:
		spec.Host = strings.TrimSpace(ep.LBHost)
		if spec.Host == "" {
			spec.Host = strings.TrimSpace(in.Host)
		}
		if spec.Host == "" {
			return AddressSpec{}, fmt.Errorf("LoadBalancer 还没有回填对外地址（status.loadBalancer.ingress 为空），请稍后重试或显式提供 exposure_host")
		}
		spec.AdminPort = firstNonZero(ep.AdminPort, in.AdminPort, DefaultAdminPort)
		spec.DataPort = firstNonZero(ep.DataPort, in.DataPort, DefaultDataPort)
		spec.MetricsPort = firstNonZero(ep.MetricsPort, in.MetricsPort, DefaultMetricsPort)
	default:
		return AddressSpec{}, fmt.Errorf("未知暴露方式 %q", in.Mode)
	}
	if err := spec.Validate(); err != nil {
		return AddressSpec{}, err
	}
	return spec, nil
}

func firstNonZero(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

// PROBE_KIND 设施地址对应的探活方式。
type PROBE_KIND string

const (
	// PROBE_HTTP 地址是 URL（网关/对象存储/密钥库这类）。
	PROBE_HTTP PROBE_KIND = "http"
	// PROBE_TCP 地址是 host:port（数据库/缓存/消息队列这类）。
	PROBE_TCP PROBE_KIND = "tcp"
)

// ProbeTargetForAddress 由登记地址推导探活方式与目标（纯函数）。
//
// 为什么需要：设施登记是"装那一刻"的判断，之后组件可能失活
// （Vault 被 seal、Pod 被驱逐、隧道失效）—— 登记过就应该周期性确认"还能连上"。
// 而设施横跨多种协议，探活方式只能由**地址形态**决定。
func ProbeTargetForAddress(address string) (PROBE_KIND, string, bool) {
	addr := strings.TrimSpace(address)
	if addr == "" {
		return "", "", false
	}
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return PROBE_HTTP, addr, true
	}
	if strings.Contains(addr, "://") {
		// 其它 scheme（如 tcp://host:port）暂不支持：宁可不上报，也不要误报
		return "", "", false
	}
	if strings.Contains(addr, ":") {
		return PROBE_TCP, addr, true
	}
	return "", "", false
}
