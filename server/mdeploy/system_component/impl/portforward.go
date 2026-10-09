package impl

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/rs/zerolog"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// portForwards 进程内的受管隧道表。
//
// 为什么放在进程里而不是落库：隧道是**进程本地的监听端口**，
// 换个进程就失效了；落库只会得到一份"看起来存在、实际连不通"的地址。
// 因此进程重启后由 Reconcile 依据安装记录重建。
var portForwards = newPortForwardManager()

type managedTunnels struct {
	key     string
	plan    systemcomponent.PortForwardPlan
	tunnels []*kube.PortForwardTunnel
}

// alive 隧道组是否仍然可用（任一断开即视为不可用，需整体重建）。
func (m *managedTunnels) alive() bool {
	if len(m.tunnels) == 0 {
		return false
	}
	for _, t := range m.tunnels {
		select {
		case <-t.Done():
			return false
		default:
		}
	}
	return true
}

// samePlan 隧道组是否与给定键代表**同一条**隧道。
//
// 键已由 `PortForwardPlan.Key` 把作用域（物理集群身份）+ 命名空间 + Service + 选择器 + 本地端口
// 全部编进去 ⇒ 键相等即"同一批 Pod、同一组本机端口"，不需要另比字段
// （这也正是"换了端口/换了 Service 必须重建"这条教训的落点 ✓）。
func (m *managedTunnels) samePlan(key string) bool {
	return m != nil && m.key == key
}

func (m *managedTunnels) close() {
	for _, t := range m.tunnels {
		t.Close()
	}
}

type portForwardManager struct {
	mu      sync.Mutex
	entries map[string]*managedTunnels
	log     *zerolog.Logger
}

func newPortForwardManager() *portForwardManager {
	return &portForwardManager{entries: map[string]*managedTunnels{}}
}

func (m *portForwardManager) setLogger(l *zerolog.Logger) {
	if l != nil {
		m.log = l
	}
}

func (m *portForwardManager) warn() *zerolog.Logger {
	if m.log != nil {
		return m.log
	}
	l := zerolog.Nop()
	return &l
}

// Ensure 保证某个目标的隧道已建立（幂等：已存活则复用，断开的会重建）。
//
// 隧道身份按 **tunnelScope（物理集群身份）** 算而不是按环境 id ——
// 同一台网关被多个环境各登记一条设施时复用**同一条**隧道：
// 本机端口是整机资源，第二条隧道必然绑不上（见 `PortForwardPlan.Key` 的实测记录）。
func (m *portForwardManager) Ensure(ctx context.Context, envID string, plan *systemcomponent.PortForwardPlan) error {
	if plan == nil || len(plan.Mappings) == 0 {
		return nil
	}
	key := plan.Key(tunnelScope(ctx, envID))

	m.mu.Lock()
	defer m.mu.Unlock()

	cli, err := resolveClientForPlan(ctx, envID, plan)
	if err != nil {
		return err
	}

	if cur, ok := m.entries[key]; ok && cur.alive() && cur.samePlan(key) {
		// "隧道活着"≠"还能转发"：隧道钉的是**具体 Pod**，Pod 被替换后
		// SPDY 连接未必立刻断开，而转发目标已经不存在 ——
		// 表现为"本地端口在监听、请求却连不通"（真实踩到：删 Pod 后自愈了一半）。
		if cur.targetPodAlive(ctx, cli, plan.Namespace) {
			return nil
		}
		m.warn().Warn().Str("key", key).Msg("port-forward target pod gone, rebuilding tunnel")
	}
	if cur, ok := m.entries[key]; ok {
		// 已断开或目标已消失：先清理再重建（否则本地端口还被旧监听占着）
		cur.close()
		delete(m.entries, key)
	}

	started := make([]*kube.PortForwardTunnel, 0, len(plan.Mappings))
	for _, mp := range plan.Mappings {
		tunnel, terr := cli.StartPortForward(ctx, kube.PortForwardRequest{
			Namespace:  plan.Namespace,
			Selector:   plan.Selector,
			LocalPort:  mp.LocalPort,
			RemotePort: mp.RemotePort,
		})
		if terr != nil {
			for _, t := range started {
				t.Close()
			}
			return fmt.Errorf("建立端口转发 %s(%d→%d) 失败: %w", mp.Name, mp.LocalPort, mp.RemotePort, terr)
		}
		started = append(started, tunnel)
	}

	m.entries[key] = &managedTunnels{key: key, plan: *plan, tunnels: started}
	m.warn().Info().
		Str("key", key).
		Str("namespace", plan.Namespace).
		Str("service", plan.ServiceName).
		Int("tunnels", len(started)).
		Msg("managed port-forward established")
	return nil
}

// Stop 关闭并移除某个目标的隧道。
func (m *portForwardManager) Stop(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur, ok := m.entries[key]; ok {
		cur.close()
		delete(m.entries, key)
	}
}

// tunnelScope 隧道作用域 = **物理集群身份**（`k8s:<host:port>` ✓）。
//
// 复用 A29 立的**唯一**入口 `clusterproxy.ResolveClusterID` ✓ —— 不在这里另写一份
// "环境 → 集群"的归一（那就是第二处实现 ✗）。
//
// 解析不出来时退化为**按环境**作用域：这种退化只会"少共享"（多建一条隧道 ⇒
// 撞本机端口时**显式失败** ✓），绝不会"错共享"（把别的集群的隧道当成自己的 ✗）；
// 真因写进日志，不静默。
func tunnelScope(ctx context.Context, envID string) string {
	id, err := clusterproxy.ResolveClusterID(ctx, envID)
	if err != nil || strings.TrimSpace(id) == "" {
		portForwards.warn().Warn().Err(err).Str("environment", envID).
			Msg("解析集群身份失败，隧道作用域退化为按环境（不会错共享，可能撞本机端口）")
		return "env:" + strings.TrimSpace(envID)
	}
	return id
}

// Reconcile 依据安装记录重建全部隧道。
//
// 进程重启后隧道一定失效，而设施上登记的 127.0.0.1:<端口> 地址仍然存在 ——
// 不对账就会出现"地址在、连不通"的静默状态。
func (m *portForwardManager) Reconcile(ctx context.Context) error {
	records, err := ListAllInstalls(ctx)
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	var firstErr error
	for _, rec := range systemcomponent.LatestSuccessfulPerTarget(records) {
		plan, perr := systemcomponent.PlanPortForwards(rec)
		if perr != nil {
			m.warn().Warn().Err(perr).Str("install_id", rec.Id).Msg("plan port-forward failed")
			if firstErr == nil {
				firstErr = perr
			}
			continue
		}
		if plan == nil {
			continue
		}
		wanted[plan.Key(tunnelScope(ctx, rec.EnvironmentId))] = true
		// 对账路径同样要查重：否则启动时会静默重建一条与**别的**网关撞车的隧道
		if err := verifyLocalAddressAvailable(ctx, rec, plan); err != nil {
			m.warn().Warn().Err(err).
				Str("component", rec.ComponentId).
				Str("install_id", rec.Id).
				Msg("skip port-forward: local address conflict")
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err := m.Ensure(ctx, rec.EnvironmentId, plan); err != nil {
			m.warn().Warn().Err(err).
				Str("component", rec.ComponentId).
				Str("namespace", plan.Namespace).
				Msg("ensure port-forward failed")
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	// 已不再需要的隧道（组件被卸载/换模式）要关掉，避免本地端口被长期占用
	m.mu.Lock()
	stale := make([]string, 0)
	for key := range m.entries {
		if !wanted[key] {
			stale = append(stale, key)
		}
	}
	for _, key := range stale {
		m.entries[key].close()
		delete(m.entries, key)
	}
	m.mu.Unlock()
	return firstErr
}

// ensurePortForwards 安装流程收尾：按本次安装的参数把隧道建起来。
//
// 顺序很关键：必须在**登记设施之前**建好隧道 —— port_forward 模式下
// 设施地址是 127.0.0.1:<本地端口>，隧道没起来时探活必然失败。
func ensurePortForwards(ctx context.Context, rec *systemcomponent.InstallRecord) error {
	plan, err := systemcomponent.PlanPortForwards(rec)
	if err != nil {
		return err
	}
	if plan == nil {
		return nil
	}
	if err := verifyLocalAddressAvailable(ctx, rec, plan); err != nil {
		return err
	}
	return portForwards.Ensure(ctx, rec.EnvironmentId, plan)
}

// resolveClientForPlan 按环境 + 落点解析集群客户端。
//
// 刻意用**合成单元**而不是依赖调用方传进来的部署单元：
// 安装路径与启动对账路径因此可以共用同一段逻辑（少一处各写一遍）。
func resolveClientForPlan(ctx context.Context, envID string, plan *systemcomponent.PortForwardPlan) (*kube.Client, error) {
	if strings.TrimSpace(envID) == "" {
		return nil, fmt.Errorf("environment id is required")
	}
	unit := &deployunit.DeployUnit{}
	unit.EnvironmentId = envID
	unit.Target.K8sNamespace = plan.Namespace
	return k8sops.ResolveClient(ctx, unit)
}

// verifyLocalAddressAvailable 防「地址撞车」。
//
// port_forward 登记的是**本机地址**（127.0.0.1:<本地端口>）。若该地址已被
// **另一台**网关的设施占用，两边就会指向同一个 URL —— 平台可能把 A 网关的
// 路由下发到 B 网关上。真实踩到：默认本地端口正好是本地 dev 网关容器的映射端口，
// 隧道用 127.0.0.1 抢先绑定后，两个设施登记成了同一个地址。
//
// 改默认端口只能降低概率，**查重才是根治**：任何来源（手工改过参数、别的组件、
// 运维自己起的进程）导致的撞车都会在这里被拦下。
func verifyLocalAddressAvailable(ctx context.Context, rec *systemcomponent.InstallRecord, plan *systemcomponent.PortForwardPlan) error {
	if rec == nil || plan == nil {
		return nil
	}
	local := plan.LocalPorts()["admin"]
	if local <= 0 {
		return nil
	}
	params := systemcomponent.Params(rec.Params)
	host := strings.TrimSpace(params["exposure_host"])
	if host == "" {
		host = "127.0.0.1"
	}
	want := fmt.Sprintf("http://%s:%d", host, local)

	// **必须全局查**：端口是整机资源，与空间/环境无关。
	// 真实踩到：撞车的 local-apisix-prod 属于**另一个环境(prod)与 system 空间**，
	// 按"本环境+本空间"去查什么也查不到，于是把它的端口抢了过来。
	candidates := []string{
		fmt.Sprintf("http://127.0.0.1:%d", local),
		fmt.Sprintf("http://localhost:%d", local),
	}
	owned := []*facility.Facility{}
	if err := datasource.DBFromCtx(ctx).
		Where("address IN ?", candidates).
		Limit(20).
		Find(&owned).Error; err != nil {
		return fmt.Errorf("查询本机地址占用情况: %w", err)
	}
	// "自己的设施"必须按**本记录的组件**算，不能写死成某一个组件：
	// 真实踩到：写死成网关的设施名后，MinIO 在对账时把自己的设施当成了冲突，
	// 于是启动后再也建不起隧道（地址在、连不通）。
	own := componentFacilityName(rec.ComponentId, rec)
	if conflict := localAddressConflict(own, want, owned); conflict != nil {
		// 同址**不一定**是撞车：同一套物理网关会被多个环境各登记一条设施（平台把设施绑在环境上），
		// 那些设施必然与本隧道同址 —— 见 samePhysicalGatewayFacility 的实测证据。
		if samePhysicalGatewayFacility(conflict, host, plan.LocalPorts()["data"], plan.LocalPorts()["metrics"]) {
			return nil
		}
		return fmt.Errorf("本机地址 %s 已被设施 %s（环境 %s / 空间 %s）占用："+
			"两个设施指向同一地址会导致路由下发到错误的网关，请换一组 local_*_port（当前 admin=%d）",
			want, conflict.Name, conflict.EnvironmentId, conflict.Namespace, local)
	}
	return nil
}

// samePhysicalGatewayFacility 判断"同址的另一条设施"是否就是**本隧道所服务的那套物理网关**（纯函数，便于单测）。
//
// 为什么必须做这层判断（2026-10-07 实测踩到）：一套物理网关会被**多个环境各登记一条**设施
// （平台把设施绑在环境上，dev/test/prod 无法共用同一条）。把 prod 的 `local-apisix-prod`
// 指向平台受管隧道的本机地址后，隧道自己的查重逻辑把这条**重复登记**当成了
// "两台网关抢同一个本机端口"，于是 `skip port-forward: local address conflict`，
// 受管隧道再也建不起来 —— 网关 admin 通道随之**整体失效**（越修越坏，正是查重想防的反面）。
//
// 判据刻意**窄**：该设施的**数据面**与**指标**地址都指向本隧道的本机端口，才认定为同一套网关
// （少一条对不上就仍按撞车拦下，原安全属性不变）。
func samePhysicalGatewayFacility(f *facility.Facility, host string, dataLocal, metricsLocal int) bool {
	if f == nil || dataLocal <= 0 || metricsLocal <= 0 {
		return false
	}
	return sameLocalHostPort(f.DataplaneURL, host, dataLocal) &&
		sameLocalHostPort(f.MetricsURL, host, metricsLocal)
}

// sameLocalHostPort 比较两个地址是否指向同一个**本机 host:port**（路径不参与，如 `/apisix/prometheus/metrics`）。
func sameLocalHostPort(raw, host string, port int) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || port <= 0 {
		return false
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return sameLocalAddress("http://"+u.Host, fmt.Sprintf("http://%s:%d", host, port))
}

// sameLocalAddress 判断两个地址是否指向**同一个本机端口**（纯函数，便于单测）。
//
// localhost 与 127.0.0.1 是同一件事；末尾斜杠、大小写不改变语义。
func sameLocalAddress(a, b string) bool {
	return normalizeLocalAddress(a) == normalizeLocalAddress(b)
}

func normalizeLocalAddress(in string) string {
	v := strings.ToLower(strings.TrimSpace(in))
	v = strings.TrimSuffix(v, "/")
	v = strings.Replace(v, "://localhost", "://127.0.0.1", 1)
	v = strings.Replace(v, "://[::1]", "://127.0.0.1", 1)
	return v
}

// localAddressConflict 找出**别的**设施是否占用了这个本机地址（纯函数，便于单测）。
//
// ownName 是本次安装自己那条设施的名字：它当然会占用这个地址（重装/升级的正常情况），
// 必须排除掉。这个判断必须按记录自己的组件来算 —— 写死成某一个组件的名字，
// 就会让别的组件永远认为自己被占用（真实踩到）。
func localAddressConflict(ownName, wantAddr string, facilities []*facility.Facility) *facility.Facility {
	for _, f := range facilities {
		if f == nil {
			continue
		}
		if strings.TrimSpace(f.Name) == strings.TrimSpace(ownName) {
			continue
		}
		if sameLocalAddress(f.Address, wantAddr) {
			return f
		}
	}
	return nil
}

// targetPodAlive 隧道钉住的那个 Pod 是否还在。
//
// 只要有一条隧道的目标不在了，整组就要重建（隧道组是同生共死的）。
func (m *managedTunnels) targetPodAlive(ctx context.Context, cli *kube.Client, namespace string) bool {
	if m == nil || cli == nil || len(m.tunnels) == 0 {
		return false
	}
	for _, t := range m.tunnels {
		pod := strings.TrimSpace(t.PodName())
		if pod == "" {
			return false
		}
		ok, err := cli.PodExists(ctx, namespace, pod)
		if err != nil || !ok {
			return false
		}
	}
	return true
}
