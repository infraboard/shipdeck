package clusterproxy

import "sync"

// 集群内动作的**唯一入口**（决定性收敛，见 docs/CLUSTER_AGENT_ARCHITECTURE.md §9 ✓）。
//
// 为什么要有注册表 ✓：此前"集群内判定"是 `traffic` 里的一个**全局函数变量** ✗
// —— 与 `Executor` 接口**并存** ✗ ⇒ 同一职责两处实现（违反"一职责一入口" ✓）。
// 现在收敛为：
//
//	调用方 → clusterproxy.Get().Probe(ctx, clusterID, target) ✓
//
// 实现可替换（v0 平台代执行 / v1 集群内 agent / 单测桩 ✓），调用点从第一天就是对的 ✓。
var (
	mu       sync.RWMutex
	override Executor
)

// Register 替换执行者实现。传 nil 表示恢复内置默认（`AgentExecutor` ✓）。
//
// 用途：① 单测注入桩 ✓；② 将来 v0（平台代执行）与 v1（agent 通道）切换 ✓。
func Register(e Executor) {
	mu.Lock()
	defer mu.Unlock()
	override = e
}

// Get 返回集群内动作的唯一入口。
//
// 未显式注册时返回内置的 `AgentExecutor` ✓（**始终非 nil** ✓ ⇒ 调用方无需判空分支 ✗）。
func Get() Executor {
	mu.RLock()
	e := override
	mu.RUnlock()
	if e != nil {
		return e
	}
	return defaultExecutor
}

// defaultExecutor 内置实现（只含解析逻辑，构造无副作用 ✓，不访问 ioc/DB ✓）。
var defaultExecutor Executor = &AgentExecutor{}

// Reset 清除 Register 的覆盖，恢复内置实现（供单测收尾 ✓）。
func Reset() {
	Register(nil)
	ResolveClusterIDFunc = resolveClusterIDViaFacility
	agentStoreForBind = defaultAgentStoreForBind
}
