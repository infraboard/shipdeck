package gateway

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// SITE 网关相对**平台自身环境**的归属（规范见 `docs/CLUSTER_AGENT_ARCHITECTURE.md` **§10.0** ✓）。
//
// 背景（用户拍板 ✓）：Shipdeck 平台跑在**自己的独立环境**里 ✓，而它管理的环境
// **一律在外部** ✓ ⇒ **大多数场景下网关都是"外部"** ✓；
// **只有** Shipdeck 自身环境里的那个网关是"内部" ✓，它代理的是平台自己的服务 ✓。
type SITE string

const (
	// SITE_EXTERNAL 被接入环境里的网关（**常态** ✓）：平台不在该环境里 ⇒ 平台与用户都必须
	// 经**可达地址**（port_forward / node_port / load_balancer ✓）或**该环境的 agent 通道**到达它 ✓。
	SITE_EXTERNAL SITE = "external"
	// SITE_INTERNAL Shipdeck **自身环境**里的网关（**少数** ✓）：平台与它同一个集群 ⇒
	// 环境内 DNS（`.svc` / ClusterIP ✓）就是它的正常形态 ✓。
	SITE_INTERNAL SITE = "internal"
)

// SiteOf 由环境的「平台自身环境」标记推导网关归属 —— **唯一来源** ✓。
//
// ⚠️ **不许**按地址形态 / 环境类型 / 名字去猜 ✗：地址形态只是**结果** ✓
//（`cluster_ip` 装出来的地址恰好长得像集群内 ✓），拿结果当原因会把规则写反 ✗。
func SiteOf(env *environment.Environment) SITE {
	if env != nil && env.IsPlatform() {
		return SITE_INTERNAL
	}
	return SITE_EXTERNAL
}

// SiteOfEnv 同上，但由环境 Id 自己查（调用方不必各自查环境 ✓；读失败按外部 ✓ = 严格侧 ✓）。
func SiteOfEnv(ctx context.Context, environmentID string) SITE {
	return SiteOf(describeEnvironmentOrNil(ctx, environmentID))
}

// EntryAddressProblem 判对外入口**地址本身**是否成立。空串 = 成立 ✓。
//
// 判据（**只判能证明的** ✓，与 A33「宁可报需处理，也不猜」同一原则 ✓）：
// 被接入环境（**常态** ✓）的对外入口**不能是环境集群内的 DNS** ✗
//（`<svc>.<ns>` / `<svc>.<ns>.svc` / `…svc.cluster.local` ✓）——
// 平台自己的进程解析不了 ✗、用户的浏览器更解析不了 ✗ ⇒ 界面上"能点、点了没反应" ✗
//（真实症状 ✓，见 A43 ✓；`http://127.0.0.1:29080/...` 与 `http://apisix.…svc:9080/...` 是同一类 ✗）。
//
// ⚠️ **刻意不按 IP 段判** ✗：`10.x` / `192.168.x` 既可能是 ClusterIP ✓ 也可能是 **node IP** ✓
// ⇒ 拿它当判据会把正确的 `node_port` 入口一起挡住 ✗（误判比漏判更贵 ✗）。
// ClusterIP 那种形态由**声明的暴露方式**判 ✓（见 `EntryProblemForPlacement`），不靠嗅探 ✗。
//
// 另注：**两条通道要分清** ✗ —— 控制面（Admin API）经该环境的 agent 代发是**对的** ✓
//（agent 就在环境里 ⇒ 它能解析 `.svc` ✓），那是**通道** ✓；本函数管的是**对外入口** ✓。
func EntryAddressProblem(site SITE, dataplaneURL string) string {
	raw := strings.TrimSpace(dataplaneURL)
	if raw == "" {
		// 没有入口地址是另一类问题（`gateway_missing` / 未登记 ✓），不在本判据里 ✗。
		return ""
	}
	if site != SITE_EXTERNAL {
		return ""
	}
	host := entryHost(raw)
	if host == "" {
		return fmt.Sprintf("网关登记的对外入口地址 %s 无法识别主机；请按 port_forward / node_port / load_balancer 重新登记", raw)
	}
	if clusterproxy.IsClusterDNSName(host) {
		return fmt.Sprintf(
			"该环境是**被接入环境**（网关在外部），但登记的是**环境内 DNS**（%s）—— 平台与浏览器都解析不了它，入口打不开。"+
				"请把网关按 port_forward / node_port / load_balancer 之一重新安装或登记（见 CLUSTER_AGENT_ARCHITECTURE §10.0）",
			raw,
		)
	}
	return ""
}

// entryHost 从 `scheme://host[:port][/path]` 里取主机（纯函数 ✓，**不猜**别的语义 ✗）。
//
// 与 `clusterproxy.ClassifyAddress` 同源的地方是主机判定 ✓（都走 `IsClusterDNSName` ✓）；
// 这里只多做一步"去掉 scheme / port / path" ✓（`ClassifyAddress` 要的是 `host:port`，不能喂整串 ✗）。
func entryHost(raw string) string {
	s := stripScheme(raw)
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	// IPv6 字面量 `[::1]:9080`：方括号里的冒号不是端口分隔符 ✓。
	if strings.HasPrefix(s, "[") {
		if i := strings.Index(s, "]"); i >= 0 {
			s = s[1:i]
		}
	} else if i := strings.LastIndex(s, ":"); i > 0 {
		s = s[:i]
	}
	host := strings.ToLower(strings.TrimSpace(s))
	if strings.ContainsAny(host, " ") {
		return ""
	}
	return host
}

// EntryProblemForPlacement 在地址判据之上，再加一条**声明的暴露方式**判据（更准 ✓，不靠嗅探 ✗）：
// `declaredClusterIP=true` 表示这次安装/登记选的暴露方式就是 `cluster_ip`
//（= 平台与网关同集群 ✓）—— 那**只对 Shipdeck 自身环境成立** ✓。
func EntryProblemForPlacement(site SITE, dataplaneURL string, declaredClusterIP bool) string {
	if site == SITE_EXTERNAL && declaredClusterIP {
		return "该环境是**被接入环境**（网关在外部），但暴露方式选了 cluster_ip（= 平台与网关同集群）——" +
			"那只对 Shipdeck 自身环境成立。请改选 port_forward / node_port / load_balancer" +
			"（见 CLUSTER_AGENT_ARCHITECTURE §10.0）"
	}
	return EntryAddressProblem(site, dataplaneURL)
}

// EntryProblemForEnv 把归属解析与两条判据收成一次调用 ✓（调用方不必各自查环境、也不必各自判 ✓）。
//
// 环境查不到时**不阻断** ✓（那是另一类问题 ✓），只是判不出归属 ⇒ 按外部处理 ✓（严格侧 ✓）。
func EntryProblemForEnv(ctx context.Context, environmentID, dataplaneURL string, declaredClusterIP bool) string {
	return EntryProblemForPlacement(SiteOfEnv(ctx, environmentID), dataplaneURL, declaredClusterIP)
}

// stripScheme 去掉 `scheme://` 前缀（只留 `host[:port][/path]` ✓）。
func stripScheme(raw string) string {
	if i := strings.Index(raw, "://"); i >= 0 {
		return raw[i+3:]
	}
	return raw
}

// describeEnvironmentOrNil 读环境；失败返回 nil（调用方按最严格的一侧继续 ✓）。
// 复用 `environment.GetService()` ✓（它自带读请求级缓存 ✓，见 `reqcache` ✓），不另开查询 ✗。
func describeEnvironmentOrNil(ctx context.Context, environmentID string) *environment.Environment {
	id := strings.TrimSpace(environmentID)
	if id == "" {
		return nil
	}
	svc := environment.GetService()
	if svc == nil {
		return nil
	}
	env, err := svc.DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(id))
	if err != nil {
		return nil
	}
	return env
}
