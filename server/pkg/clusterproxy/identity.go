package clusterproxy

import (
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
)

// ClusterIdentityPrefix 集群身份的前缀 ✓ —— 让 `label.cluster_ref` 里的值一眼能看出
// "这是**物理集群身份**，不是设施 Id" ✓（避免有人拿它去 `DescribeFacility` ✗）。
const ClusterIdentityPrefix = "k8s:"

// NormalizeClusterEndpoint 规范化集群接入地址 ✓（**纯函数** ✓）。
//
// 为什么需要它（真实故障 ✓，见 `docs/OPEN_ITEMS.md` **A29** ✓）：
// 同一个物理集群会被**多个环境各登记一条** k8s 设施 ✓（本仓库现状：dev/test/prod 三条设施 ✓
// 地址都是 `https://127.0.0.1:6443` ✓，Id 却不同 ✗）——而集群里**只有一个** agent ✓
// （RBAC 固定名 ✓，多套会互相抢占 ✗）。若把"环境那一条设施的 Id"当集群身份 ✗，
// 同一个 agent 的 `cluster_ref` 只能取一个值 ✗ ⇒ **只有最后安装的环境能探测** ✗。
// ⇒ 身份必须**按物理集群归一** ✓：同一接入地址 ⇒ 同一身份 ✓✓。
//
// 归一规则（都能在**同一集群的不同写法**之间收敛 ✓）：
//   - 去 `scheme://`：`https://h:6443` 与 `h:6443` 同身份 ✓（后者是 `host`+`port` 落库形态 ✓，
//     见 `facility.EffectiveAPIEndpoint` ✓ —— 同一平台里两种写法必须等价 ✓）；
//   - 去 userinfo：别把地址里的凭证**带进标签值** ✓；
//   - 去 path/query/fragment：只留 `host:port` ✓（同集群不同 path 不代表不同集群 ✓）；
//   - 大小写与首尾空白归一 ✓。
func NormalizeClusterEndpoint(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+len("://"):]
	}
	if i := strings.Index(s, "@"); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// ClusterIdentity 取设施的**物理集群身份** ✓（`k8s:<host:port>` ✓；纯函数 ✓，可单测 ✓）。
//
// 端点取值复用既有约定 ✓ `facility.EffectiveAPIEndpoint` ✓（优先 `address`，否则 `host:port` ✓
// —— 不另造一套 ✗）；取不到端点 ⇒ 返回空串 ✓（调用方据此报错 ✓，**不要**猜一个身份 ✗）。
//
// ⚠️ 边界（**知情** ✓）：身份与地址绑定 ⇒ 设施地址变更后需**重绑** ✓
// （`BindAgentToCluster` 幂等覆盖 ✓，重装一次集群 agent 即生效 ✓）；
// 在此之前探测会返回 `ErrUnverifiable` ✓ ⇒ 上层**保持现状** ✓（不误杀可用路由 ✓）。
// 更稳健的"地址无关身份"（显式 `cluster_uid` 声明 ✓）记为后续项，见 `docs/OPEN_ITEMS.md` A29 ✓。
func ClusterIdentity(fac *facility.Facility) string {
	if fac == nil {
		return ""
	}
	ep := NormalizeClusterEndpoint(facility.EffectiveAPIEndpoint(fac))
	if ep == "" {
		return ""
	}
	return ClusterIdentityPrefix + ep
}
