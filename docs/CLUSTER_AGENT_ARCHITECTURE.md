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
> ⚠️ **状态（2026-10-07 二次 review 修正 ✓，勿把"设计"当"完成" ✗）**：
> S1/S2 **代码侧已完成** ✓（接口 ✓ + 地址分类 ✓ + §9 接缝收敛 ✓：`clusterproxy.Register/Get` ✓、
> `AgentExecutor` 走 agent 探测 ✓、`WaitTaskResult` ✓、`cluster→agent` 解析 ✓、
> 全局钩子**已删除** ✓ ⇒ `backend_probe` 现在**只**经 `clusterproxy.Get()` ✓）；
> **v0 `kubeAPIExecutor` 未实现** ✗，且**决定不做** ✓（直接走 v1 agent 通道，避免维护两套 ✗）。
> S3/S4 **已完成** ✓；**S5 代码侧完成 ✓**（`label.cluster_ref` 注入已补 ✓、**A29 集群身份已按物理集群归一 ✓**；
> 网关控制面通道 **A25 已修** ✓ —— 见下 ✓；**端到端实测 ⏳**）；S6 **未开始** ✗。
>
> ✅ **A25 已修（2026-10-07 ✓，平台 API + 前后实测 ✓）**：prod 网关设施 `local-apisix-prod`（`aaf32467…` ✓）
> 的 `address` 由失效的旧 NodePort `http://127.0.0.1:32332` ✗ 改指**平台受管隧道** `http://127.0.0.1:29180` ✓
> （数据面 `:29080` ✓ / metrics `:29091/apisix/prometheus/metrics` ✓ 同步对齐 ✓）；`credential_secret_id` 等字段**原样保留** ✓
> （整行 Save 语义 ⇒ 全量回填 ✓，见下 §7 备注 ✓）。**实测** ✓：`POST /gateway/aaf32467…/probe`
> 修复前 `connected=false`（connection refused ✗）⇒ 修复后 `connected=true`「Admin API 连通正常（3.18.0）」✓✓。
> ⚠️ **改完立刻暴露并已一并修掉的一环** ✓：受管隧道的**本机地址查重**会把"同一套网关被多个环境各登记一条设施"
> 误判成撞车 ✗（重启后 `skip port-forward: local address conflict` ✗ ⇒ 连 dev 的网关通道一起挂 ✗）。
> 已加**窄**豁免 ✓：同址设施的**数据面 + 指标**都指向本隧道的本机端口 ⇒ 认定同一套物理网关 ✓（否则仍拦下 ✓）；
> 实测重启后隧道重建 ✓、`conflict` 计数 0 ✓、probe 仍 `connected=true` ✓。详见 `OPEN_ITEMS.md` **A25** ✓。
>
> ✅ **A29 已修（2026-10-07 ✓，用户拍板方案 A ✓）**：集群身份改为**按物理集群派生**
> （`clusterproxy.ClusterIdentity` ✓ = `k8s:<host:port>` ✓）⇒ dev/test/prod 三条 k8s 设施（地址同为
> `https://127.0.0.1:6443` ✓）解析出**同一个** clusterID ✓ ⇒ 集群里那**一个** agent 的 `cluster_ref`
> 对所有共用该集群的环境都成立 ✓✓（此前"只有最后安装的环境能探测" ✗）。单测 `identity_test.go` ✓ + 变异验证 ✓。
>
> ✅ **`label.cluster_ref` 注入已落地（2026-10-07 ✓）**：`clusterproxy.BindAgentToCluster` ✓
> （`server/pkg/clusterproxy/bind.go` ✓）由 `RegisterAgentFacility` 在**安装集群 agent 成功后**调用 ✓，
> 幂等写入该环境的 agent 记录 ✓ —— **与 `Probe` 用同一个 `ResolveClusterID`** ✓（不各算一遍 ✗），
> 身份取自 `shipdeck_agent_key.metadata.agent_id` ✓（与 agent 自己用的一致 ✓ ⇒ 不会绑错 ✓）。
> ⇒ **"没有 agent 绑定该集群"这条原因已消除** ✓（仍待端到端实测 ✓：`backend_ref=<svc>.<ns>:80` ✓，见 §9.3 ✓）。
> ⚠️ 写入发生在**安装时** ✓ ⇒ **存量 agent 要重装一次** ✗（只读核实 ✓：`prod-cluster-agent` 现在 `label={}` ✓，见 `OPEN_ITEMS.md` **A26-存量** ✓）；重装安全 ✓（A23 已修 ⇒ Pod 不再无谓滚动 ✓）。**✅ 已完成（2026-10-07 15:07 ✓）**：重装后 `prod-cluster-agent` 的 `label={"cluster_ref":"k8s:127.0.0.1:6443"}` ✓（`registered=true` ✓ `register_message` 里可见 ✓），且**Pod 未被重建** ✓（`shipdeck-agent-cd84d4cdd-fd96c` / `05:25:18Z` ✓、`generation=23` ✓）⇒ 端到端实测的前置全部就绪 ✓。

| 步 | 内容 | 状态 | 验收标准 |
|---|---|---|---|
| **S1** | 新增 `server/pkg/clusterproxy` 接口 ✓ + `kubeAPIExecutor`（v0） | 接口 + `ClassifyAddress` + 注册表 + `AgentExecutor` ✅ / **v0 决定不做** ✓ | 单测：集群内地址由"集群视角"判定 ✓；平台不再用本机 TCP 判集群内地址 ✓ ✅ |
| **S2** | `traffic/backend_probe.go` 改为走 `Executor.Probe` ✓ | ✅ **完成**（全局钩子已删 ✓；`ctx`/`RouteContext` 已贯穿 ✓；集群内地址经 `clusterproxy.Get().Probe` ✓） | **实测**：把某服务 `backend_ref` 改 Service DNS ✓ ⇒ 平台接受 ✓ ⇒ 灰度检查 200 ✓（**待** A25 后做 ✓；`cluster_ref` 已具备 ✓）。⚠️ `reconcile/slot_readiness.go` 仍**自带**一份 `ProbeBackendTCP` ✗ ⇒ 属**同一职责的第二处** ✓，应并入本入口 ✓（记入 `OPEN_ITEMS.md` ✓） |
| **S3** | agent 加 `probe_runner` ✓（+ 显式导入 ✓） | ✅ 完成（`agent/main.go` 已显式导入 ✓） | agent 单测通过 ✓；本地起 agent 能返回探测结果 ✓ |
| **S4** | agent 部署进集群（Deployment + SA + RBAC ✓） | ✅ 完成 ✓ | agent 外拨注册成功 ✓；平台侧按 cluster_id 可见 ✓ |
| **S5** | `agentExecutor`（v1 ✓）替换 v0 ✓ | ✅ **代码侧完成**（`AgentExecutor` + `WaitTaskResult` + `resolveAgentForCluster` ✓ + **`cluster_ref` 注入 ✓** + **A29 身份归一 ✓**）；**A25 网关通道已修 ✓** ⇒ 只剩**端到端实测** ⏳ | 断掉平台→集群直连 ✓ 后，探测/灰度仍通过 ✓✓ |
| **S6** | exec/observe/apply 全部收敛到该通道 ✓ | ⏳ **未开始**（`AgentExecutor.Exec/Apply/Observe` 现为 `ErrNotImplemented` ✓，明确报错不假装成功 ✓） | 平台代码中不再有直连 kube 调用 ✗（grep 验收 ✓） |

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
> ✅ **已按 9.2 落地（2026-10-07 ✓）**：下列 3 条是**动手前**的现状 ✓，保留以记录根因（勿当成"还没做" ✗）。
> 落地证据：`server/pkg/clusterproxy/{registry,agent_executor,wait}.go` ✓；
> `traffic/backend_probe.go` 已改走 `clusterproxy.Get()` ✓；两处全局钩子已删 ✓；
> 单测 `clusterproxy` + `traffic` 全绿 ✓，并做过**变异验证** ✓（把"不可信"改回"可信" ⇒ 用例确实失败 ✓）。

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
   - `clusterID` = **物理集群身份** ✓（`k8s:<host:port>` ✓，由 `clusterproxy.ClusterIdentity` 从设施的接入地址派生 ✓
     —— 端点取值复用 `facility.EffectiveAPIEndpoint` ✓：优先 `address` ✓，否则 `host:port` ✓）。
     ⚠️ **已修正** ✗→✓（2026-10-07，见 A29 ✓）：原定"环境的 k8s 设施 Id" ✗ 在**多环境共集群**时会互相覆盖 ✗
     （dev/test/prod 的三条设施地址相同 `https://127.0.0.1:6443` ✓、Id 不同 ✗，而集群里只有一个 agent ✓）
     ⇒ 改为**按物理集群归一** ✓（同一接入地址 ⇒ 同一身份 ✓✓）。
   - agent→集群绑定写在 agent 的 `Label["cluster_ref"]` ✓（**安装集群 agent 时注入** ✓ ✅ 已落地：`clusterproxy.BindAgentToCluster` ✓，见 §7 ✓）。
   - 解析 `clusterID → agent`：查 `devops_agents` 中 `label.cluster_ref=clusterID` 且**在线**的 agent ✓；无则按注册命名空间/`env_name` 回退 ✓，仍无 ⇒ 判定"不可用"（见 9.3-④ ✓）。
   - 探测调用点**已持有** `RouteContext.EnvironmentId` ✓ ⇒ `environment → k8s facility → clusterID` ✓。
3. **同步探测**（复用**现有 task 通道** ✓，不新建基建 ✗）：
   ```
   AgentExecutor.Probe(ctx, clusterID, target):
     agent := resolveAgentForCluster(ctx, clusterID)      // 9.2-2
     task  := buildProbeTask(agent, target)               // Name="probe"，input_params={address,protocol,path}
     out   := taskSvc.RunTask(ctx, task)                  // ⚠️ 必须走**平台入口**（见 §9.5 ✓）；勿用内层 agentSvc.RunTask ✗
     res   := WaitTaskResult(ctx, out.Id, timeout)        // ← 新增：同步等待原语（先短轮询 DescribeTask ✓）
     return mapToProbeResult(res)                         // Reachable/Reason/Viewpoint="cluster"/Detail
   ```
   > ⚠️ **本节代码草图原文写的是 `agentSvc.RunTask` ✗ —— 那正是 2026-10-07 占槽泄漏事故的成因 ✓**
   > （详见 §9.5 ✓ 与 `OPEN_ITEMS.md` **A31** ✓）。已按实际实现改正为 `taskSvc.RunTask` ✓。
   - `WaitTaskResult` **先做短轮询**（`task.DescribeTask` 到终态 ✓，简单、无新基建 ✓）；若压测发现轮询开销大，再评估换结果总线订阅 ✓。
4. **错误语义（与 `backend_probe` 对齐 ✓，这是本轮 502 的教训 ✓）**：
   | 情形 | 结论 | 上层动作 |
   |---|---|---|
   | Executor 返回"可达" ✓ | verified ✓ | 允许切流 ✓ |
   | Executor 返回"不可达" ✓ | verified ✓ | 拒绝切流 ✓（安全 ✓） |
   | 无在线 agent / 超时 / 通道不可用 ✗ | **不可信**（`ErrUnverifiable` ✓） | **保持现状** ✓（**不切流、也不撤路由** ✓） |
   | 地址是集群外 ✓ | 平台本机判定 ✓ | 同现状 ✓ |

### 9.3 验收（会话 6 用 ✓）
- ✅ **`grep -rn "ClusterInternalProber" server` 无匹配** ✓（入口已收敛 ✓；连注释里的字面量也已改写 ✓，避免日后误判 ✓）；集群内动作**只**经 `clusterproxy` ✓。
- ✅ **单测**：Executor 注册/覆盖/复位 ✓；**超时=不可信**（不是不可达 ✓）✓；`Task→ProbeResult` 映射 ✓；探测任务带 `cluster_ref` 路由（namespace / ScheduleAgent / env_name ✓）✓。已做**变异验证** ✓。
- ⏳ **真实实测**（**下一步** ✓）：`backend_ref = <svc>.<ns>:80` ✓ ⇒ 平台接受 ✓ ⇒ 带白名单头请求**命中灰度槽** ✓✓。
  **前置**：① ✅ **A25 已修** ✓（网关控制面地址已改指**平台受管隧道** ✓，实探 `connected=true`（3.18.0）✓，
  见 `OPEN_ITEMS.md` A25 实测复核 ✓ —— Service DNS 在本形态不可行 ✗）；② ✅ **`label.cluster_ref` 注入已完成** ✓
  （`clusterproxy.BindAgentToCluster` ✓，见 §7 ✓）；③ ✅ **A29 集群身份已按物理集群归一** ✓
  （`clusterproxy.ClusterIdentity` ✓ ⇒ dev/test/prod 解析出同一身份 ✓）。⇒ **三条前置已全部消除** ✓，
  只剩"装一次集群 agent 让存量记录拿到 `cluster_ref`"（A26-存量 ✓）+ 端到端实测 ✓。

### 9.4 拍板结果（2026-10-07 ✓，会话 6 已按此实现 ✓）
- `clusterID` 语义 ⇒ **物理集群身份** ✓（`k8s:<host:port>` ✓，见 §9.2-2 ✓）。
  ⚠️ **修订记录** ✗→✓：原拍板为"k8s 设施 Id" ✗ —— 但"设施 Id"是"每环境一条" ✗
  （只读核实 ✓：dev/test/prod 的 k8s 设施**地址完全相同** ✓ `https://127.0.0.1:6443` ✓，Id 却不同 ✗）
  ⇒ 同一个 agent 的 `cluster_ref` 只能取一个值 ✗ ⇒ **多环境共集群时只有最后安装的那个能探测** ✗。
  已按 **A29 用户拍板方案 A** 改为**派生身份** ✓：`clusterproxy.ClusterIdentity` ✓（纯函数 ✓，
  归一规则：去 scheme ✓/userinfo ✓/path ✓、大小写与空白归一 ✓ ⇒ `https://h:6443` ≡ `h:6443` ✓）。
  解析唯一入口仍是 `clusterproxy.ResolveClusterID` ✓（复用 `facility.PickK8sForEnvironment` ✓，不新造第二套 ✓）。
  ⚠️ **知情边界** ✓：身份与**接入地址**绑定 ⇒ 设施地址变更后需**重绑** ✓（重装一次集群 agent 即幂等覆盖 ✓）；
  在此之前探测返回 `ErrUnverifiable` ✓ ⇒ 上层**保持现状** ✓（不误杀可用路由 ✓）。
  更稳健的"地址无关身份"（设施上显式 `cluster_uid` 声明 ✓）= 后续项 ✓，见 `OPEN_ITEMS.md` **A29** ✓。
- 同步等待 ⇒ **短轮询** ✓（`WaitTaskResult` 轮询 `DescribeTask` 到终态 ✓；轮询本体已抽成**可注入 describe** 的纯函数 ✓ ⇒ 无需 DB 即可单测 ✓）。若日后压测显示开销大，再评估结果总线订阅 ✓。
- ✅ **A16 已修（代码侧 + 运维侧 ✓，2026-10-07）**：`hashed:` 占位已拒绝 ✓，5 条 serving 路由已用真 PAT 重挂 ✓。
- ✅ **A25 已修（2026-10-07 ✓）**：平台连网关 admin 的地址已从失效的旧 NodePort `127.0.0.1:32332` ✗
  改指**平台受管隧道** `127.0.0.1:29180` ✓（实探 `POST /gateway/aaf32467…/probe` ⇒ `connected=true`「3.18.0」✓）；
  见 `OPEN_ITEMS.md` **A25** ✓。
- ✅ **`label.cluster_ref` 注入已完成** ✓（A26 ✓）：`clusterproxy.BindAgentToCluster` ✓ 由
  `RegisterAgentFacility` 在安装成功后调用 ✓（幂等 ✓、只合并一个键 ✓、失败如实写进登记消息 ✓）；见 §7 ✓。
  ⇒ 前置**已全部消除** ✓（A25 ✓ / A26 ✓ / A29 ✓）⇒ 剩 **A26-存量**（重装一次集群 agent，让存量记录拿到标签 ✓）
  + **端到端实测**（`backend_ref=<svc>.<ns>:80` ⇒ 命中灰度槽 ✓）。

### 9.5 下发入口与占槽不变式（2026-10-07 实测修复 ✓，会话 6 前置 ✓）

> 来源：会话 6 开跑前的 review ✓ —— 在 §9.3 的三条前置全绿之后，**真实链路**仍第 4 次探测即被拒 ✗。
> 事故与修法的完整证据在 `OPEN_ITEMS.md` **A31** ✓；本节只固化**两条不变式** ✓（让下一个人不会再犯 ✓）。

**不变式 ①：集群内动作的任务，必须由平台入口下发 ✓**

- 唯一正确入口：`task.GetService().RunTask` ✓（= `POST /tasks` 走的那个 ✓）。
- **禁止** `agent.GetService().RunTask` ✗：内层只做"选人 + 占槽 + 推送" ✓，**不推进任务状态** ✗
  ⇒ `CheckpointDispatch` 会把任务落成**「等待处理」** ✗ ⇒ 结果回来时
  `releaseOccupancy(prev=「等待处理」)` 判"**本来就不占槽**" ⇒ **直接 return（不 DECR）** ✗
  ⇒ `agent:running:<id>` **只增不减** ✗ ⇒ 该 agent 从第 `max_running+1` 次起恒被
  `SCHEDULE_OCCUPANCY_FULL` 拒 ✗ ⇒ 上层只能拿到"无法判定" ✗（**只能人工 `repair_occupancy`** ✗）。
- 守门用例 ✓：`server/pkg/clusterproxy/entry_guard_test.go` ✓ ——
  "内层 `agent.GetService().RunTask` **只允许**出现在 `server/flow/task/impl/task.go`" ✓
  ⇒ 再有人从别处直调内层 ⇒ **用例红** ✓（不靠口头约定 ✓）。

**不变式 ②：平台持有的调度事实，不被上报值覆盖 ✓**

- agent 上报的 `TaskStatus` **不含** `scheduled_agent` ✓（它本就不该知道 agent 是谁 ✓）
  ⇒ 若 `ApplyReportedTaskStatus` 做 `t.TaskStatus = reported` **整体覆盖** ✗
  ⇒ `GetScheduledAgentId()` 变空 ✗ ⇒ `releaseOccupancy` 取不到 agentID ⇒ **还不了槽** ✗。
- 修法 ✓：`server/flow/task/status_extras.go` 的 `schedulingFacts()` / `restoreSchedulingFacts()` ✓ ——
  **上报值自带调度信息时才尊重它** ✓，否则回填 `ScheduledAt` / `ScheduledAgentId` / `ScheduledConfirmTTL` /
  `ScheduledConfirmed` ✓。用例 `TestApplyReportedKeepsSchedulingFacts` ✓。
- 归属 ✓：修在**覆盖点**（"平台事实不被上报值覆盖"是**这一处**的职责 ✓），**不是**让每个调用方各自记着 ✗。

**不变式 ③：占槽校正必须覆盖"未入索引"的 agent ✓**

- `presence.luaPut` **不索引** `env==""` 的 agent ✓（**A28** ✓，不是缺陷 ✓）⇒ 集群 agent 不在 `agent:idx:*` 里 ✓
  ⇒ 看门狗若用 `presence.LiveIDs()` ✗ 就**永远扫不到它** ⇒ 泄漏**从"分钟级自愈"变成"永久"** ✗。
- 修法 ✓：`RepairOccupancyAll` 用 **`presence.ListSessions(ctx,"")`** ✓ + 纯函数
  `occupancyRepairPlan(counts, sessionIDs)` ✓（**占槽账本 ∪ 已连接会话** ✓）。
- 实测 ✓：换新二进制重启 ⇒ 泄漏的 `running=2` **被一次扫平到 0** ✓。

**实测复核（2026-10-07 15:5x–16:0x ✓，平台 API + Redis 只读 ✓）**

| 步骤 | 结果 |
|---|---|
| 重启（新二进制）+ 看门狗 | `agent:running:da1a24bc…` **2 → 0** ✓（不变式 ③ ✓） |
| `POST /tasks` 6 连发（`name=probe` ✓ / `schedule_agent` 钉 `prod-cluster-agent` ✓ / 假服务名 `sd-probe-stub.system.svc:8080` ✗） | 每次 `已下发` → `失败` ✓，失败原因 `lookup …: no such host` ✓（**集群内视角** ✓）；`scheduled_agent` ✓ `scheduled_confirmed=True` ✓ **未被抹掉** ✓（不变式 ② ✓）；`agent:running` **峰值 0** ✓ **未再出现 `SCHEDULE_OCCUPANCY_FULL`** ✓（不变式 ① ✓） |
| 3 次慢探（不可达 ClusterIP `10.99.99.99:9999` ⇒ `i/o timeout` ✓），20ms 采样 | `agent:running` 每次 **0 → 1 → 0** ✓✓（**升 ✓ 降 ✓ 都实测到** ✓） |
| 回归 | `go test -count=1 ./server/...` ⇒ **85 包全绿** ✓ |

**⚠️ 仍未闭环的一步（诚实记录 ✓）**：`Probe` 的**外层包装**（`buildProbeTask` → `WaitTaskResult` →
`probeResultFromTask` ✓）本轮是**单测** ✓ + **同构任务实测** ✓（同一 `task.Service.RunTask` 入口 ✓）；
真正"经 **`POST /traffic/switch`** 触发"走不通 ✗ —— 该接口**受执行审批管辖** ✓
（`mcenter/token/middleware/approval.go` ✓）：本轮建了 **pending 审批 `id=154`** ✓ 但**未批准** ✓
⇒ 请求被 202 拦下 ✓、**权重一字未改** ✓（`observe` 前后一致 ✓）。
⇒ 会话 6 要走真切流，**先批准** ✓（批准后带 `X-Execution-Approval: 154:<ticket>` ✓ 重放同一 body ✓）。
另：`switch` **不能**把 `to_slot_role` 指向 `gray`/`pre_release` ✓（`AssertServingSwitchTarget` ✓）
⇒ "集群内地址 ⇒ 命中灰度槽"的验收路径**不是** `switch` ✓，别把它写成阻塞项 ✗。
```
