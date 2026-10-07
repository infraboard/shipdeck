package traffic

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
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
	// unverified：平台**无法判定**的（集群内地址且尚未接入集群内执行者 ✓）——
	// 不阻断切流 ✓，但必须如实记录 ✓（避免"看起来都验证过了" ✗）。
	var unverified []string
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
			err, verified := probeBackend(addr, backendProbeTimeout)
			switch {
			case err == nil: // 通过 ✓
			case !verified:
				// **无法判定** ⇒ **拒绝切换**（安全优先 ✓）：不许把流量切到"没人验证过"的槽 ✗。
				// 这不是"不可达" ✗，而是"**平台无权下结论**" ✓ ⇒ 等集群内执行者接入后再切 ✓✓
				//（这条语义使"先接集群内执行者、再改 Service DNS"成为**代码强制**的顺序 ✓）
				unverified = append(unverified, fmt.Sprintf("%s(%s)", role, addr))
			default:
				failed = append(failed, fmt.Sprintf("%s(%s) 不可达：%v", role, addr, err))
			}
		}
	}
	if len(unverified) > 0 {
		// 安全优先 ✓：无法判定 ⇒ 拒绝切换（而不是放行 ✗），并说明**怎么办** ✓
		return exception.NewBadRequest(
			"存在无法从平台侧判定的集群内地址（%s）：平台在集群外，无权重下结论 ✗。"+
				"请先接入**集群内执行者**（clusterproxy.ClusterInternalProber ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md ✓）再切换",
			strings.Join(unverified, "、"))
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

// ClusterInternalProber 集群内地址的判定者（**必须由集群内视角**回答 ✓）。
//
// 未接线时语义是"**无法判定**" ⇒ 返回 ErrUnverifiable ✓，上层据此**不当作不可达** ✗
// （宁可让网关在运行期以 502 暴露 ✓，也不要平台凭自己的网卡误杀集群内地址 ✗✓）。
var ClusterInternalProber func(addr string) error

// ErrUnverifiable 表示"平台无法从自身位置判定"（≠ 不可达 ✓）。
var ErrUnverifiable = errors.New("无法从平台侧判定集群内地址（需由集群内 agent 执行 ✓）")

// probeBackend 按**地址形态**选择观测者，并返回"结论是否可信" ✓。
//
// 返回 (err, verified)：
//
//	err == nil            ⇒ 可达 ✓
//	err != nil && verified  ⇒ **可信的不可达** ✓（外部地址由平台判定 ✓ / 集群内地址由已接入的集群内执行者判定 ✓）
//	err != nil && !verified ⇒ **平台无法判定** ✗（集群内地址 + 尚未接入集群内执行者 ✓）
//	     ⇒ 上层必须**不改变现状** ✓（既不切流 ✗ 也不撤路由 ✗✓）——
//	       本会话故障的两面：a) 平台用自己的网卡判集群内地址 ⇒ 误撤路由 ✗；
//	                         b) 把"无法判定"当"可达"放行 ⇒ 破坏"不可达不切流"的安全属性 ✗。
func probeBackend(addr string, timeout time.Duration) (error, bool) {
	kind, err := clusterproxy.ClassifyAddress(addr)
	if err != nil {
		return err, false
	}
	if kind == clusterproxy.AddressExternal {
		return ProbeBackendTCP(addr, timeout), true // 平台本机可判 ✓
	}
	if ClusterInternalProber != nil {
		return ClusterInternalProber(addr), true // 由集群内执行者判定 ✓（可信 ✓）
	}
	// 未接入 ⇒ 平台**无权**对集群内地址下结论 ✗ ⇒ 结论不可信 ✓（上层据此保持现状 ✓）
	return ProbeBackendTCP(addr, timeout), false
}
