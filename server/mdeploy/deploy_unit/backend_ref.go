package deployunit

import (
	"net"
	"strconv"
	"strings"
)

// ServiceEndpoint 工作负载 Service 的可达信息（不依赖 k8s 类型）。
type ServiceEndpoint struct {
	Name      string
	Namespace string
	Type      string
	ClusterIP string
	Port      int
	NodePort  int
}

func firstBackendHostPort(ref string) (host, port string) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", ""
	}
	part := strings.TrimSpace(strings.Split(ref, ",")[0])
	h, p, err := net.SplitHostPort(part)
	if err != nil {
		return "", ""
	}
	return h, p
}

// BackendRefFromService 生成网关指向业务 Pod 的 upstream 地址。
//
// **判据只有一个：网关在哪** ✓（`gatewayInCluster` ✓，由 `clusterproxy.GatewayInCluster` 统一判定 ✓）：
//   - 网关在集群内（生产常态 ✓）⇒ 用 **Service DNS** `<svc>.<ns>:<port>` ✓
//     （稳定 ✓、不占主机端口 ✓、不会因 NodePort 重分配而失效 ✗ —— 这正是本轮 502 的根因 ✗）；
//   - 网关在集群外（仅遗留/本机开发 ✗）⇒ 才退化为 `serving 的 host + NodePort` ✓。
func BackendRefFromService(ep ServiceEndpoint, servingBackend string, gatewayInCluster bool) string {
	port := ep.Port
	if port <= 0 {
		port = 80
	}
	if gatewayInCluster {
		name := strings.TrimSpace(ep.Name)
		ns := strings.TrimSpace(ep.Namespace)
		if ns == "" {
			ns = "default"
		}
		if name != "" {
			return net.JoinHostPort(name+"."+ns+".svc", strconv.Itoa(port))
		}
		if ip := strings.TrimSpace(ep.ClusterIP); ip != "" && !strings.EqualFold(ip, "None") {
			return net.JoinHostPort(ip, strconv.Itoa(port))
		}
		return ""
	}
	host, _ := firstBackendHostPort(servingBackend)
	if ep.NodePort <= 0 || strings.TrimSpace(host) == "" {
		return ""
	}
	return net.JoinHostPort(host, strconv.Itoa(ep.NodePort))
}

// WorkloadServiceYAML Exposure 打开时的默认 Service 清单。
func WorkloadServiceYAML(unit *DeployUnit) string {
	if unit == nil || !unit.Exposure.Enabled {
		return ""
	}
	return renderServiceYAML(unit)
}

// UnitServiceEndpoint 由**单元记录**推导它的 Service 可达信息（纯函数 ✓，不访问集群 ✓）。
//
// 与 `renderServiceYAML` **同源** ✓（同一个 `workloadNameForUnit` ✓ / `K8sNamespaceForUnit` ✓ /
// 同一套端口取值规则 ✓）—— 这样"Service 长什么样"与"网关往哪发"不会各算一遍 ✗
// （真实踩过：单元名是 `demo-inventory-prod-slot-a`，Service 名却是 `demo-inventory-slot-a` ✗
// ⇒ 按单元名猜地址必错 ✗）。
//
// ⚠️ **`ok=false` 表示"这份记录不足以推出可信地址"** ✓ —— 必须是**保守**判据 ✓：
//
//	① 工作负载名要**显式**记在 KindSpec 里 ✓（否则 `workloadNameForUnit` 会退回单元名 ✗，
//	   而真实 Service 名**不一定**等于单元名 ✗ —— 上面那行就是实例 ✓）；
//	② Service 端口要**显式**记录 ✓（`Exposure.Ports[0].Port > 0` ✓；否则只能猜 80 ✗，
//	   而真实槽的 Service 端口有 80 也有 8080 ✗ ⇒ 猜错就是 502 ✗）。
//
// 不满足 ⇒ 调用方**必须保留既有 backend_ref** ✓，绝不用猜出来的值覆盖可用地址 ✗
// （"记录不等于权威来源 ✗"是本案最痛的教训 ✓；宁可报"需重新部署该槽" ✗，也不静默写坏地址 ✗）。
func UnitServiceEndpoint(u *DeployUnit) (ServiceEndpoint, bool) {
	if u == nil {
		return ServiceEndpoint{}, false
	}
	if strings.TrimSpace(kindSpecString(u, KindSpecDeploymentName)) == "" {
		return ServiceEndpoint{}, false
	}
	if len(u.Exposure.Ports) == 0 || u.Exposure.Ports[0].Port <= 0 {
		return ServiceEndpoint{}, false
	}
	ep := ServiceEndpoint{
		Name:      workloadNameForUnit(u),
		Namespace: K8sNamespaceForUnit(u),
		Type:      "ClusterIP",
	}
	switch u.Exposure.Type {
	case EXPOSURE_NODE_PORT:
		ep.Type = "NodePort"
	case EXPOSURE_LOAD_BALANCER:
		ep.Type = "LoadBalancer"
	}
	ep.Port = u.Exposure.Ports[0].Port
	if ep.Name == "" || ep.Port <= 0 {
		return ServiceEndpoint{}, false
	}
	return ep, true
}

// ServingBackendRefForUnit 该单元在**当前网关位置**下应有的 backend_ref（纯函数 ✓）。
//
// ok=false ⇒ "平台推导不出可信地址" ⇒ 调用方**必须保留原值** ✓（不得用空串/猜值覆盖 ✗）：
//   - 记录不完整（见 `UnitServiceEndpoint` ✓）⇒ 需先重新部署该槽 ✗；
//   - 网关在**集群外**：地址要 k8s 分配的 `NodePort` ✗ ⇒ 平台本机推不出 ✗。
func ServingBackendRefForUnit(u *DeployUnit, gatewayInCluster bool) (string, bool) {
	ep, ok := UnitServiceEndpoint(u)
	if !ok {
		return "", false
	}
	ref := BackendRefFromService(ep, "", gatewayInCluster)
	if ref == "" {
		return "", false
	}
	return ref, true
}
