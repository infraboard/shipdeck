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
> ⚠️ **状态（2026-10-07 review 修正 ✓，勿把"设计"当"完成" ✗）**：
> S1/S2 **部分**（接口 + 地址分类已落地 ✓，但 **v0 `kubeAPIExecutor` 未实现** ✗，且 `backend_probe` 走的是**全局钩子** `ClusterInternalProber` 而非 `Executor.Probe` ✗）；
> S3/S4 **已完成** ✓；S5/S6 **未开始** ✗（即交接文档 `HANDOVER.md` 的"会话 6" ✓）。

| 步 | 内容 | 状态 | 验收标准 |
|---|---|---|---|
| **S1** | 新增 `server/pkg/clusterproxy` 接口 ✓ + `kubeAPIExecutor`（v0 ✓） | 接口 + `ClassifyAddress` ✅ / **v0 未实现** ✗ | 单测：集群内地址由"集群视角"判定 ✓；平台不再用本机 TCP 判集群内地址 ✓ |
| **S2** | `traffic/backend_probe.go` 改为走 `Executor.Probe` ✓ | **部分** ✓（已按 `ClassifyAddress` 决定"谁判定" ✓；但走的是全局钩子 `ClusterInternalProber` ✗，未接 `Executor.Probe` ✗） | **实测**：把某服务 `backend_ref` 改 Service DNS ✓ ⇒ 平台接受 ✓ ⇒ 灰度检查 200 ✓✓ |
| **S3** | agent 加 `probe_runner` ✓（+ 显式导入 ✓） | ✅ 完成（`agent/main.go` 已显式导入 ✓） | agent 单测通过 ✓；本地起 agent 能返回探测结果 ✓ |
| **S4** | agent 部署进集群（Deployment + SA + RBAC ✓） | ✅ 完成 ✓ | agent 外拨注册成功 ✓；平台侧按 cluster_id 可见 ✓ |
| **S5** | `agentExecutor`（v1 ✓）替换 v0 ✓ | ⏳ **未开始**（= 会话 6 ✓） | 断掉平台→集群直连 ✓ 后，探测/灰度仍通过 ✓✓ |
| **S6** | exec/observe/apply 全部收敛到该通道 ✓ | ⏳ **未开始** | 平台代码中不再有直连 kube 调用 ✗（grep 验收 ✓） |

## 八、判定"架构是否真的升级了"（避免自我感觉良好 ✓）
```
① grep 平台代码：集群内动作是否**只**经 Executor ✓（不再散落 kube 调用 ✗）
② 新增集群：是否**只装 agent** ✓（平台零改动 ✓）
③ 探测类结论：是否**全部来自集群内视角** ✓（平台不再代替集群下结论 ✗）
④ 灰度验证：backend_ref 是否为 **Service DNS** ✓ 且灰度请求**落到灰度槽** ✓✓

---

## 九、平台侧接缝收敛设计（2026-10-07 review 追加，会话 6 的**前置决策** ✓）

> 背景：会话 1–5 之后，`clusterproxy.Executor` 与 `traffic.ClusterInternalProber` **并存** ✗。
> 本节的目的是把"集群内动作"收敛成**唯一入口** ✓，并补齐"同步探测 + 集群→agent 解析"两处缺口 ✓。

### 9.1 现状（3 个问题，均有代码证据 ✓）
1. **双表示** ✗：`server/pkg/clusterproxy/executor.go` 的 `Executor` 接口及其 `Target/ProbeResult/…` **全仓零引用** ✗（grep 无匹配 ✓）；
   真正在用的是 `server/mdeploy/traffic/backend_probe.go` 的**全局变量** `var ClusterInternalProber func(addr string) error` ✗，且**从未被赋值** ✓。
   ⇒ 违反"一职责一入口" ✓，也与本文 §三"所有集群内动作都走 `Executor`"矛盾 ✗。
2. **无同步 RPC** ✗：`dispatch.Dispatch` 只等**写 ack** ✓；执行结果走 `MSG_TYPE_TASK_RESULT` **异步落库** ✓（`server/flow/agent/handlers/task.go` ✓）。
   而 `ClusterInternalProber(addr) error` 是**同步**、无 `ctx/clusterID/timeout` ✗。
3. **无集群身份** ✗：`devops_agents`（`server/flow/agent/model.go` ✓）只有 `namespace/label(env)/feature/metadata` ✗，**没有 cluster 列** ✗；
   `Executor.Probe(ctx, clusterID, …)` 无从解析到 agent ✗。

### 9.2 决策（唯一入口 = `clusterproxy.Executor` ✓）
1. **接缝收敛** ✓：`backend_probe` 不再引用全局变量，改为调用 `clusterproxy` 的注入点（`Register(Executor)` / `Get()` ✓）；
   `traffic` 不再出现第二个"集群内判定"入口 ✓。`ClusterInternalProber` **删除** ✓。
2. **集群身份与解析**：
   - `clusterID` 采用**环境的 k8s 设施 Id**（`cmdb_facilities` `kind=k8s` ✓）—— 与"每环境一套 k8s"的既有模型一致 ✓（同一物理集群的多环境会落到同一 facility ✓，符合"每集群一个 agent" ✓）。
   - agent→集群绑定写在 agent 的 `Label["cluster_ref"]` ✓（**安装集群 agent 时注入** ✓；`shipdeck-agent` 组件已能由环境推导 k8s 设施 ✓）。
   - 解析 `clusterID → agent`：查 `devops_agents` 中 `label.cluster_ref=clusterID` 且**在线**的 agent ✓；无则按注册命名空间/`env_name` 回退 ✓，仍无 ⇒ 判定"不可用"（见 9.3-④ ✓）。
   - 探测调用点**已持有** `RouteContext.EnvironmentId` ✓ ⇒ `environment → k8s facility → clusterID` ✓。
3. **同步探测**（复用**现有 task 通道** ✓，不新建基建 ✗）：
   ```
   AgentExecutor.Probe(ctx, clusterID, target):
     agent := resolveAgentForCluster(ctx, clusterID)      // 9.2-2
     task  := buildProbeTask(agent, target)               // Name="probe"，input_params={address,protocol,path}
     out   := agentSvc.RunTask(ctx, task)                 // 复用 occupy/dispatch ✓
     res   := WaitTaskResult(ctx, out.Id, timeout)        // ← 新增：同步等待原语（先短轮询 DescribeTask ✓）
     return mapToProbeResult(res)                         // Reachable/Reason/Viewpoint="cluster"/Detail
   ```
   - `WaitTaskResult` **先做短轮询**（`task.DescribeTask` 到终态 ✓，简单、无新基建 ✓）；若压测发现轮询开销大，再评估换结果总线订阅 ✓。
4. **错误语义（与 `backend_probe` 对齐 ✓，这是本轮 502 的教训 ✓）**：
   | 情形 | 结论 | 上层动作 |
   |---|---|---|
   | Executor 返回"可达" ✓ | verified ✓ | 允许切流 ✓ |
   | Executor 返回"不可达" ✓ | verified ✓ | 拒绝切流 ✓（安全 ✓） |
   | 无在线 agent / 超时 / 通道不可用 ✗ | **不可信**（`ErrUnverifiable` ✓） | **保持现状** ✓（**不切流、也不撤路由** ✓） |
   | 地址是集群外 ✓ | 平台本机判定 ✓ | 同现状 ✓ |

### 9.3 验收（会话 6 用 ✓）
- `grep -rn "ClusterInternalProber" server` **无匹配** ✓（入口已收敛 ✓）；集群内动作**只**经 `clusterproxy` ✓。
- 单测：Executor 注入 ✓；**超时=不可信**（不是不可达 ✓）；`ExecutionResult→ProbeResult` 映射 ✓。
- 真实实测：`backend_ref = <svc>.<ns>:80` ✓ ⇒ 平台接受 ✓ ⇒ 带白名单头请求**命中灰度槽** ✓✓。

### 9.4 仍待拍板（会话 6 开工前）
- `clusterID` 语义：**环境 Id** vs **k8s 设施 Id**（多环境共集群时的粒度差异 ✓）。
- 同步等待：**短轮询** vs **结果总线订阅**（默认短轮询 ✓）。
- ⚠️ 另有一处**独立阻塞** ✗（见 `OPEN_ITEMS.md` **A16** ✓）：白名单插件回调用 token 若为 `hashed:` 占位 ⇒ 数据面拉快照**鉴权失败** ✗ ⇒ 上面第 3 条实测**过不了** ✗ ⇒ 必须先修 A16 ✓。
```
