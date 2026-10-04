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

// BackendRefFromService 与正式槽同一套可达写法：集群外网关跟 serving 的 host + NodePort；集群内用 ClusterIP。
func BackendRefFromService(ep ServiceEndpoint, servingBackend string) string {
	port := ep.Port
	if port <= 0 {
		port = 80
	}
	host, _ := firstBackendHostPort(servingBackend)
	if backendHostLooksOffCluster(servingBackend) {
		if ep.NodePort <= 0 || strings.TrimSpace(host) == "" {
			return ""
		}
		return net.JoinHostPort(host, strconv.Itoa(ep.NodePort))
	}
	if ip := strings.TrimSpace(ep.ClusterIP); ip != "" && !strings.EqualFold(ip, "None") {
		return net.JoinHostPort(ip, strconv.Itoa(port))
	}
	name := strings.TrimSpace(ep.Name)
	if name == "" {
		return ""
	}
	ns := strings.TrimSpace(ep.Namespace)
	if ns == "" {
		ns = "default"
	}
	return net.JoinHostPort(name+"."+ns+".svc", strconv.Itoa(port))
}

// WorkloadServiceYAML Exposure 打开时的默认 Service 清单。
func WorkloadServiceYAML(unit *DeployUnit) string {
	if unit == nil || !unit.Exposure.Enabled {
		return ""
	}
	return renderServiceYAML(unit)
}
