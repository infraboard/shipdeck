package traffic

import (
	"context"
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
//
// 观测者按**地址形态**选择 ✓：集群外 ⇒ 平台本机 ✓；集群内 ⇒ **集群内视角**（`clusterproxy` ✓）。
func AssertWeightedBackendsReachable(ctx context.Context, route *RouteContext, weights map[string]int) error {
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
			err, verified := probeBackend(ctx, route, addr, backendProbeTimeout)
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
				"请先接入**集群内执行者**（`clusterproxy` ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md §9 ✓）再切换",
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

// ProbeBackendRef 探测一个 backend 地址，返回 (err, verified) ✓。
//
// **唯一入口** ✓（A27 收口 ✓）：后台对账（`reconcile`）与切流前校验（本包 ✓）都用它，
// 不许再各写一份"自己拨 TCP" ✗ —— 那种写法没有"集群内地址必须由集群内视角判定"这层 ✗
// ⇒ 会拿**平台网卡**判集群内地址 ⇒ 重演 502（误判不可达 ✗）。
//
// 语义见 probeBackend ✓：
//
//	err == nil            ⇒ 可达 ✓
//	err != nil && verified  ⇒ **可信的不可达** ✓（外部地址平台本机判 ✓ / 集群内由 agent 判 ✓）
//	err != nil && !verified ⇒ **平台无权下结论** ✗（无在线 agent / 通道不可用 / 超时 ✓）
//	     ⇒ 上层必须**保持现状** ✓（既不切流 ✗ 也不撤路由 / 不判"不可达" ✗）
func ProbeBackendRef(ctx context.Context, environmentID, addr string, timeout time.Duration) (error, bool) {
	if timeout <= 0 {
		timeout = backendProbeTimeout
	}
	kind, err := clusterproxy.ClassifyAddress(addr)
	if err != nil {
		return err, false
	}
	if kind == clusterproxy.AddressExternal {
		return ProbeBackendTCP(addr, timeout), true // 平台本机可判 ✓
	}
	// 集群内地址 ⇒ **必须**由集群内视角判定 ✓（平台用自己的网卡判必然误判 ✗）
	return probeViaClusterExecutor(ctx, environmentID, addr)
}

// probeBackend 按**地址形态**选择观测者，并返回"结论是否可信" ✓（`ProbeBackendRef` 的转发路由版 ✓）。
func probeBackend(ctx context.Context, route *RouteContext, addr string, timeout time.Duration) (error, bool) {
	environmentID := ""
	if route != nil {
		environmentID = route.EnvironmentId
	}
	return ProbeBackendRef(ctx, environmentID, addr, timeout)
}

// probeViaClusterExecutor 走 `clusterproxy` 的**唯一入口** ✓（不再有第二个"集群内判定"入口 ✗）。
//
// 收敛说明（见 §9 ✓）：此前这里读的是一个**全局函数变量**（"集群内判定者" ✗，**已删除** ✓）
// —— 它从未被赋值 ⇒ 恒 nil ⇒ 所有集群内地址都"无法判定" ✗。
// 现在改为 `clusterproxy.Get()` ✓（内置 `AgentExecutor` ✓，单测可 `Register` 替换 ✓）。
func probeViaClusterExecutor(ctx context.Context, environmentID, addr string) (error, bool) {
	ex := clusterproxy.Get()
	if ex == nil {
		return clusterproxy.ErrUnverifiable, false
	}
	clusterID, err := clusterproxy.ResolveClusterID(ctx, environmentID)
	if err != nil {
		// 解析不到集群身份 ⇒ 平台**无权下结论** ✗（≠ 不可达 ✗）
		return fmt.Errorf("%w: %v", clusterproxy.ErrUnverifiable, err), false
	}
	res, err := ex.Probe(ctx, clusterID, clusterproxy.Target{Address: addr})
	if err != nil {
		// 无在线 agent / 超时 / 通道不可用 ⇒ **不可信** ✓（上层保持现状 ✓）
		return err, false
	}
	if res == nil {
		return clusterproxy.ErrUnverifiable, false
	}
	if res.Reachable {
		return nil, true
	}
	reason := strings.TrimSpace(res.Reason)
	if reason == "" {
		reason = "集群内探测不通"
	}
	return fmt.Errorf("%s（%s）", reason, res.Viewpoint), true
}
