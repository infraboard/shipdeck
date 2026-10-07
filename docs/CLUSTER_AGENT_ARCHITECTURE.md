# 集群任务执行架构（Cluster Task Execution）—— 架构升级方案

> 决策（用户 ✓）：**平台高于集群** ✓（1 平台 : N 环境 : 每环境多套 k8s ✓），
> **集群内部任务一律交给集群内 agent 执行** ✓ —— 平台不再"假装自己看得见集群内部" ✗。
> 现有 `agent/` 已是正确骨架（**外拨 WebSocket + 插件式 task runner + 容器化** ✓）⇒ **扩展它，不新建** ✓。

---

## 一、总原则（把"谁在观测/谁在执行"显式建模 ✓）
```
平台侧（集群外 ✓）: 只做 期望态计算 + 编排 + 账本        —— 永不直接触达集群内部 ✗
集群侧（每集群 1 个 agent ✓）: 一切"集群内动作"的唯一执行者 ✓
   ├─ probe    集群内拨测/连通性判定 ✓✓（本会话 502 的根治点 ✓）
   ├─ exec     集群内执行（命令/脚本/一次性 Pod ✓）
   ├─ apply    期望态落到集群（manifest/CR ✓）
   └─ observe  资源清单与状态上报（Service/Endpoints/Node/…  ✓）
```
**判定标准** ✓：平台代码里**不再出现** kube 客户端直接调用 ✗（逐步收敛 ✓）；
"这个地址通不通"**只由集群内 agent** 回答 ✓；新增集群 ⇒ **只装一个 agent** ✓（平台零改动 ✓✓）。

## 二、现有资产（复用，不重造 ✓）
| 资产 | 位置 | 复用方式 |
|---|---|---|
| 外拨通道（WS + 心跳 + 磁盘重试队列 ✓） | `agent/connect/connect.go` ✓ | 直接复用 ✓（跨 NAT/重启不丢 ✓） |
| 消息协议 | `server/flow/agent/protocol` ✓ | **扩展消息类型** ✓（见三） |
| 任务插件注册表 ✓ | `agent/tasks/interface.go` ✓（`RegisterTaskRunner` ✓） | **新增 runner 即新增能力** ✓✓ |
| 已有 k8s runner ✓ | `agent/tasks/k8s_runner/` ✓ | probe/apply/observe 的实现底座 ✓ |
| 会话/心跳（平台侧 ✓） | `server/flow/agent/` ✓ | 扩展为"**按集群**路由" ✓ |
| 容器化 ✓ | `agent/Dockerfile` ✓ | 部署为每集群 Deployment ✓ |

## 三、协议与能力边界的**唯一入口**（关键设计 ✓）
在平台侧定义**一个**接口，所有集群内动作都走它 ✓（调用方只依赖它 ✓）：
```go
// server/pkg/clusterproxy（新包 ✓）
type Executor interface {
    Probe(ctx, clusterID string, target ProbeTarget) (*ProbeResult, error)   // 连通性/端口/HTTP 探测 ✓
    Exec(ctx, clusterID string, in ExecRequest) (*ExecResult, error)         // 集群内执行 ✓
    Apply(ctx, clusterID string, manifests []byte) (*ApplyResult, error)     // 期望态下发 ✓
    Observe(ctx, clusterID string, kind string, ref Ref) (*Observed, error)  // 资源观测 ✓
}
```
**实现演进（同一接口，换实现 ✓）**：
```
v0（今天可用 ✓）: kubeAPIExecutor —— 平台用**已有 kube 凭据**在集群内跑探测/执行 ✓（agent 未部署也能用 ✓）
v1（本方案 ✓）  : agentExecutor   —— 走 agent 通道下发任务 ✓（平台不再直连集群 ✓✓）
```
⇒ **调用点从第一天就是对的** ✓，v0→v1 只是换实现 ✓✓（这就是"不打补丁"的关键 ✓）。

## 四、Agent 侧新增 runner（每类能力一个 ✓）
```
agent/tasks/probe_runner/    ← 集群内探测（dial / TCP / HTTP / DNS ✓）→ ProbeResult ✓
agent/tasks/exec_runner/     ← 集群内执行（复用 k8s_runner ✓）
agent/tasks/observe_runner/  ← 资源观测（Service/Endpoints/Deployment/Node ✓）→ JSON ✓
apply 复用现有 k8s_runner（manifest 应用 ✓）
```
注册方式 ✓：各 runner 在自己的 `init()` 里 `RegisterTaskRunner("probe", …)` ✓，
并在 `agent/main.go` **显式导入** ✓（否则 init 不跑 ✗ —— 本会话踩过这个坑 ✓✓）。

## 五、安全与身份（生产必须 ✓）
```
① 集群身份：agent 以 **ServiceAccount** 运行 ✓（最小权限 RBAC：get/list/watch/pods/exec ✓）
② 通道身份：agent 外拨时用**集群凭据**注册 ✓（平台侧按 cluster_id 鉴权 ✓，mTLS 优先 ✓）
③ 平台侧不持有业务集群的**长期** kubeconfig ✓（v1 起可回收 ✓）—— 这是架构收益之一 ✓
④ 审计：每次集群内执行都记（谁 ✓ 何时 ✓ 对哪个集群 ✓ 执行什么 ✓ 结果 ✓）
```

## 六、灰度链路的落地（本会话问题的**根因根治** ✓）
```
现状 ✗：平台在**自己的网卡**上探测 backend_ref ⇒ 集群内地址必然误判 ✗ ⇒ 502 ✓
目标 ✓：backend_ref = <svc>.<ns>:<port>（集群内 ✓ 稳定不漂移 ✓）
        可达性 = Executor.Probe(clusterID, target) ✓ ⇒ 由**集群内 agent** 判定 ✓✓
        ⇒ 平台接受 Service DNS ✓ ⇒ 灰度上游正确指向灰度槽 ✓✓
        ⇒ 对外只暴露**网关**（生产 LB ✓ / dev NodePort ✓）；其余 Service 一律 ClusterIP ✓
```

## 七、实施步骤（每步独立可验收 ✓）
| 步 | 内容 | 验收标准 |
|---|---|---|
| **S1** ✓ | 新增 `server/pkg/clusterproxy` 接口 ✓ + `kubeAPIExecutor`（v0 ✓） | 单测：集群内地址由"集群视角"判定 ✓；平台不再用本机 TCP 判集群内地址 ✓ |
| **S2** ✓ | `traffic/backend_probe.go` 改为走 `Executor.Probe` ✓ | **实测**：把某服务 `backend_ref` 改 Service DNS ✓ ⇒ 平台接受 ✓ ⇒ 灰度检查 200 ✓✓ |
| **S3** ✓ | agent 加 `probe_runner` ✓（+ 显式导入 ✓） | agent 单测通过 ✓；本地起 agent 能返回探测结果 ✓ |
| **S4** ✓ | agent 部署进集群（Deployment + SA + RBAC ✓） | agent 外拨注册成功 ✓；平台侧按 cluster_id 可见 ✓ |
| **S5** ✓ | `agentExecutor`（v1 ✓）替换 v0 ✓ | 断掉平台→集群直连 ✓ 后，探测/灰度仍通过 ✓✓ |
| **S6** ✓ | exec/observe/apply 全部收敛到该通道 ✓ | 平台代码中不再有直连 kube 调用 ✗（grep 验收 ✓） |

## 八、判定"架构是否真的升级了"（避免自我感觉良好 ✓）
```
① grep 平台代码：集群内动作是否**只**经 Executor ✓（不再散落 kube 调用 ✗）
② 新增集群：是否**只装 agent** ✓（平台零改动 ✓）
③ 探测类结论：是否**全部来自集群内视角** ✓（平台不再代替集群下结论 ✗）
④ 灰度验证：backend_ref 是否为 **Service DNS** ✓ 且灰度请求**落到灰度槽** ✓✓
```
