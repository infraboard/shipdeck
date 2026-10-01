package traffic

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// backendProbeTimeout 写权重前探测 backend_ref 的超时。
const backendProbeTimeout = 2 * time.Second

// AssertWeightedBackendsReachable 对权重 >0 的槽探测 backend_ref。
// 避免「账本 Ready/权重都对、网关实际 502」：本地 port-forward 断开、上游 Service 无 Endpoints 时会在此失败。
func AssertWeightedBackendsReachable(route *RouteContext, weights map[string]int) error {
	if route == nil || weights == nil {
		return nil
	}
	var failed []string
	for _, u := range route.Units {
		if u == nil || !isServingSlot(u) {
			continue
		}
		role := string(u.SlotRole)
		if weights[role] <= 0 {
			continue
		}
		if u.TrafficBinding == nil {
			failed = append(failed, fmt.Sprintf("%s: 缺少 backend_ref", role))
			continue
		}
		ref := strings.TrimSpace(u.TrafficBinding.BackendRef)
		addrs, err := ParseBackendNodes(ref)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", role, err))
			continue
		}
		for _, addr := range addrs {
			if err := probeBackendTCP(addr, backendProbeTimeout); err != nil {
				failed = append(failed, fmt.Sprintf(
					"%s(%s) 不可达：%v", role, addr, err,
				))
			}
		}
	}
	if len(failed) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"网关上游节点不可达，拒绝写入权重（否则入口会 502/504）：%s。请确认 traffic_binding.backend_ref 指向稳定可达地址（集群内 Service DNS / NodePort / LB）；本地演示若用 host.docker.internal:port-forward，Desired>0 时转发必须仍在监听",
		strings.Join(failed, "；"),
	)
}

// ProbeBackendTCP 探测 backend_ref；单测可替换为恒成功。
var ProbeBackendTCP = defaultProbeBackendTCP

func defaultProbeBackendTCP(addr string, timeout time.Duration) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("empty address")
	}
	if timeout <= 0 {
		timeout = backendProbeTimeout
	}
	var last error
	for _, candidate := range probeDialAddrs(addr) {
		conn, err := net.DialTimeout("tcp", candidate, timeout)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		last = err
	}
	if last == nil {
		return fmt.Errorf("empty address")
	}
	return last
}

// probeDialAddrs 平台进程往往跑在宿主机上。网关容器用 host.docker.internal
// 访问宿主机的端口转发，这个名字在宿主机上经常解析不了，转发实际听在 127.0.0.1。
func probeDialAddrs(addr string) []string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || !strings.EqualFold(host, "host.docker.internal") {
		return []string{addr}
	}
	return []string{addr, net.JoinHostPort("127.0.0.1", port)}
}

func probeBackendTCP(addr string, timeout time.Duration) error {
	return ProbeBackendTCP(addr, timeout)
}
