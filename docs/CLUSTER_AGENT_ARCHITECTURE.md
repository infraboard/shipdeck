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
        ⇒ 控制面 ✓：平台对网关 **Admin API** 的调用同样经**集群 agent 通道** ✓（见 §10 ✓）
          —— 不靠受管 tunnel ✗、不让平台本机直连 ✗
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

---

## 十、网关**归属环境** + 平台经 **agent 通道**访问 Admin（2026-10-07 用户拍板 ✓）

> **本条取代** §7 里"网关控制面走**受管隧道**（A25）"作为**常态形态**的结论 ✗
> —— tunnel 只是当时"平台在集群外、先把控制面接通"的**过渡手段** ✓，不是目标架构 ✓。
> 会话 1–5 期间把 dev 权宜之计当成了平台规则 ✗（正是本仓库 `holistic-product-design` 说的"补丁式塞功能" ✗），
> 本节把它**收口成规范** ✓。

### 10.0 前提：Shipdeck 是**独立运行环境**，被接入环境的网关**一律算外部**（2026-10-08 用户拍板 ✓）

> 用户原话（本节即其**规范表述** ✓，与 10.1 冲突时以本节为准 ✓）：
> Shipdeck 平台部署在**自己的独立环境**里（= 只承载 Shipdeck 自身服务的那个集群 ✓）；
> Shipdeck **管理的环境全部在外部** —— 每接入一个环境，都是把"该环境的部署能力"接进来 ✓；
> **网关在各自环境里面** ⇒ 因此**大多数场景下网关的形态都是"外部"** ✓。
> **只有** Shipdeck 自身环境里的那个网关是**内部**的 ✓，它代理的是 **Shipdeck 平台自己的服务** ✓。

⚠️ **"内部/外部"是两件不同的事，必须分开命名 ✗**（此前文档与代码只写了 ②，极易被读成 ① ✗）：

| # | 问题 | 取值 | 它决定什么 |
|---|---|---|---|
| **①** | 网关**归谁** | `internal`（Shipdeck 自身环境，**少数** ✓）/ `external`（被接入环境，**常态** ✓） | **平台与用户怎么到达它** ⇒ 控制面通道 + 对外入口地址形态 |
| **②** | 网关与它的**业务负载**是否同一个集群 | `same` / `different` | 槽的暴露方式 ⇒ `ClusterIP + <svc>.<ns>.svc:<port>` ✓ / NodePort ✗ |

⚠️ **② 的判据不是"地址形态" ✗**（2026-10-08 更正 ✓）：`clusterproxy.GatewayInCluster` 只看设施 Admin
地址形态 ✓，而 `external` 网关**本身在集群内、却常用 `port_forward` 暴露**（地址 `127.0.0.1:<local_port>` ✓）
⇒ 地址形态回答的是 **① / 通道**（"平台怎么到达它" ✓），**不是** ② ✗。

**② 的唯一判据入口 = `deployunit.GatewayPlacementInCluster`** ✓（见 §10.7 ✓）：先看网关设施是不是
**系统组件安装**的（受管标签 `facility.LabelManagedComponent` ✓ ⇒ 它必然装在该环境的集群里 ⇒ **同集群** ✓），
**再**回落地址形态 ✓（手工登记成集群内 DNS / ClusterIP ✓）。写代码/文档时不要拿 ② 去回答 ① 的问题 ✗。

**由 ① 推导出的两条硬规则** ✓

| 归属 ① | 控制面（Admin API 通道） | 对外入口（用户/浏览器打开的地址） |
|---|---|---|
| `internal`（Shipdeck 自身环境 ✓） | 平台与网关同集群 ⇒ `.svc` / ClusterIP ✓ | Shipdeck **自己**的对外入口（平台域名）✓ |
| `external`（**常态** ✓） | 平台**不在**该环境 ⇒ 经**该环境的 agent** 通道 ✓（agent 就在环境里 ⇒ 它能解析 `.svc` ✓；有直达网络时也可直连 ✓） | **必须**是该设施**登记的可达地址** ✓（由 `exposure_mode` 推导：`port_forward` ⇒ `127.0.0.1:<local_data_port>` ✓ / `node_port` ⇒ `<nodeIP>:<port>` ✓ / `load_balancer` ⇒ 域名 ✓）—— **禁止**把环境内 DNS（`*.svc`）当成对外入口 ✗ |

**随之作废 / 随之成立** ✓
1. **§10.6 末句「不要把'平台在集群外'当成常态解释写进注释/文档」✗ 作废** ✓ ——
   反过来：**"平台在集群外 + 网关在环境里"就是产品语义** ✓（这也正是 §11「环境内 agent = 环境内唯一代理」成立的原因 ✓）。
2. `exposure_mode` 的**推荐值按 ① 分** ✓：`external` ⇒ `port_forward`（本机/开发 ✓）或 `node_port` / `load_balancer`（生产 ✓）；
   `internal` ⇒ `cluster_ip` ✓。当前 apisix 组件默认 `port_forward` ✓ 对 `external` **是对的** ✓。
3. 「业务零 NodePort」**只对轴 ② 成立** ✓（槽 Service 用 ClusterIP ✓）；
   **不**等于"网关不需要对外暴露" ✗ —— `external` 的网关**必须有**自己的可达入口 ✓（否则用户与平台都进不去 ✓，正是 A43 ✓）。
4. `ComposeAccess` 的**展示** URL 与 `gateway_check` 的**探测**地址都要按 ① 取值 ✓（A43 / `APISIX_K8S_MIGRATION.md` §4.7 ✓）：
   探测**可以**经 agent 代发（那是**通道** ✓），但**展示给用户**的入口**不能**是 `.svc` ✗。
5. **单集群 dev 拓扑**里（Shipdeck 自身服务与 demo 业务同集群、且共用一套 APISIX ✓）①②**恰好重合** ⇒
   最容易把 **dev 现象升格成规则** ✗；此后写规则一律按**产品语义**（① 以 `external` 为常态 ✓）。
6. **一套物理网关会被多个环境各登记一条设施** ✓（平台把设施绑在**环境**上 ✓）⇒ **受管 `port_forward` 隧道必须按「物理集群」归一，不能按环境各建一条** ✓
   （2026-10-08 实测 ✓：本机只有一套 `shipdeck-gateway/apisix` ✓，而 `dev`/`test`/`prod` 三个环境都登记它 ✓；
   按环境建隧道 ⇒ 第二个环境必撞同一组本机端口 ⇒ 按"隧道没起来就跳过登记"的既有语义 ⇒ **该环境的设施永远停在 `.svc`** ✗）
   ⇒ 隧道作用域 = **集群身份** ✓（`clusterproxy.ResolveClusterID` ✓ = `k8s:<host:port>` ✓，A29 的同一入口 ✓；
   选择器与本地端口也进身份 ✓ —— 换端口/换 Pod 是**另一条**隧道 ✓，复用会"连得通但连错"✗）。
   见 `APISIX_K8S_MIGRATION.md` **§4.12** ✓ 与用例 `system_component/impl/portforward_scope_test.go` ✓。

### 10.1 拍板结果（规范 ✓，后续按此实现，勿再按 dev 现象写规则 ✗）

| 维度 | 决策 |
|---|---|
| **归属层** | **环境**：环境有 k8s ⇒ 网关就装在**该环境的 k8s** 里；每环境 **一条安装记录 + 一条 `kind=gateway` 设施**（都指向该环境集群里的那个网关）✓ |
| **网关 ↔ 业务** | **集群内通信** ✓：槽 `backend_ref` = `<svc>.<ns>.svc:<port>`（或 ClusterIP ✓）；业务 Service **一律 ClusterIP** ✓ |
| **对外** | **只暴露网关** ✓（真实场景 LB/Ingress ✓；本机 dev 才 NodePort ✓）；业务**零 NodePort** ✓ |
| **平台 ↔ 网关 Admin** | 走**集群 agent 通道** ✓（`clusterproxy.Executor` ✓）⇒ **Admin 调用**不再依赖 `exposure_mode=port_forward` / 受管隧道 ✓（⚠️ 但 **`external` 网关的对外入口**仍需 `port_forward`/`node_port`/`load_balancer` 之一 ✓ —— 两者是**通道**与**入口**两件事 ✗，见 **§10.0** ✓） |
| **旧形态** | 退役 ✓：`host.docker.internal:<NodePort>` 形态的 `backend_ref` ✗、每服务 NodePort ✗、手工登记的网关设施 ✗、e2e 残留设施 ✗ |

### 10.2 为什么必须收口（不是审美 ✗，是三处真实故障的同一根因 ✓）

只读实测（2026-10-07 16:4x ✓）：

| 现状 | 事实 | 后果 |
|---|---|---|
| 网关**只有一个物理实例**，且 Service 已是 **ClusterIP**（无对外暴露） | `shipdeck-gateway/apisix`+`etcd`（2d2h）✓ | 平台只能靠受管隧道 `127.0.0.1:29180/29080` 访问 ⇒ **控制面通道是"本机偶遇"不是架构** ✗ |
| 网关安装记录**只有 dev** | 18+ 条全 `environment_id=d3f3358d`、`exposure_mode=port_forward` ✗ | test/prod 没有安装记录 ⇒ prod 的网关设施是**手工登记**（A25）✗ ⇒ "环境里的网关"在数据上不存在 ✗ |
| 业务侧 **25 个 NodePort** + 全部 `backend_ref=host.docker.internal:<NodePort>` ✗ | `default` ns 实测 ✓ | **NodePort 会被重分配**（A12）⇒ 端口过期 ⇒ **502** ✗；且"平台从本机判集群内地址"⇒ 误判不可达（A13）✗ |
| 判定"槽用什么暴露"的依据是 **serving 字符串长得像不像集群外** ✗ | `deploy_unit/backend_ref.go` 的 `backendHostLooksOffCluster` ✗ | 把 **dev 现象**升格成了**规则** ✗ ⇒ 换到生产也照旧造 NodePort ✗ |

⇒ **A12 / A25 / A32 是同一件事的三个实例** ✓：**"平台在哪、网关在哪、谁在观测"从未被建模** ✗。

### 10.3 IA：一职责一入口（改之前先认清）

| 职责 | 唯一归属 | 入口 |
|---|---|---|
| 网关装在哪 | **环境的 k8s** | `system_component` 安装（与 agent 同构 ✓，会话 5 已建立"每环境一次安装"模式 ✓） |
| 平台对集群内的**任何**动作 | `clusterproxy.Executor` ✓ | 现有接缝 ✓（probe ✓ / exec ⏳ / apply ⏳ / observe ⏳ / **http ⏳ 新增** ✓） |
| APISIX Admin 的 HTTP 细节 | `pkg/apisix` ✓ | 新增**唯一** `Transport` 接缝 ✓（`HTTPTransport` 直连 ✓ / `ClusterTransport` 经 agent ✓）⇒ **不改 20 处调用点** ✓ |
| "槽该用什么地址" | **环境的网关与环境的集群是否同一个** ✓ | `clusterproxy.ClusterIdentity` ✓（物理集群身份 ✓）—— **禁止**再按 serving 字符串猜 ✗ |

### 10.4 迁移（**先新后旧** ✓，逐批可回退 ✓）

```
① 规范入档（本节 ✓）                                         ← ✅ 完成
② agent：集群内 HTTP 调用能力（`http_call` runner ✓）        ← ✅ 完成
③ clusterproxy.Executor 增 `HTTP` 接缝 + AgentExecutor 实现   ← ✅ 完成
   （下发仍只走 `task.Service.RunTask` ✓ + `WaitTaskResult` ✓，见 §9.5 不变式 ① ✓）
④ apisix.Client 抽 `Transport` + 集群内 transport + 接线
   ⇒ **停掉全部 tunnel** 后 `POST /gateway/{id}/probe` 仍 connected ✓（这就是"去掉 port-forward"的验收 ✓）
                                                              ← ✅ 完成（probe 实测 connected ✓）
⑤ 网关按环境安装（dev/test/prod 各一条 ✓，幂等 ✓，Pod 不无谓滚动 ✓）
                                                              ← ✅ 完成（3 环境设施地址均为 `apisix.shipdeck-gateway.svc:9180` ✓）
⑥ 槽暴露判据改为"网关与环境的集群相同" ⇒ ClusterIP + `<svc>.<ns>.svc:<port>`
   ⇒ **先建一条新槽**并验证灰度命中 ✓（new-first ✓）          ← ✅ 完成（判据 ✓ + **对账判据同步** ✓ + **backend_ref 同处重算** ✓，见 §10.7 ✓；端到端验证 ⏳）
⑦ 分批迁存量 demo 单元（迁移期两端并存 ⇒ 用户 URL 不失效 ✓）  ← ✅ **已完成（2026-10-08 ✓ 见 `APISIX_K8S_MIGRATION.md` §4.12.1 ✓）**
⑧ 退役旧物（先查引用 ✓）：旧 NodePort ✗ / 手工登记的网关设施 ✗ / `local-apisix-e2e` 残留 ✗ / 旧网关对象 ✗
                                                              ← ✅ **已退役网关设施（2026-10-08 ✓）**：`3a9c94c1` / `46a55044` / `aaf32467` 三设施 `usage` 归零后 `DELETE` ✓；旧 NodePort 由平台重建 Service 自然回收 ✓（**不要**手工 `kubectl patch svc` ✗）；`local-apisix-e2e` 残留单元已**成组搬离** ✓（A32 的 key 不一致随设施退役消除 ✓）
```

### 10.4.1 进度快照（2026-10-07 17:2x 只读实测 ✓）

| 环境 | 安装记录 | 设施 `kind=gateway`（新） | 地址 | probe（经 agent ✓） |
|---|---|---|---|---|
| prod `bc37fdfb` | `d1bd7600` success ✓ | `shipdeck-apisix-gateway-shipdeck-gateway` ✓ | `http://apisix.shipdeck-gateway.svc:9180` ✓ | `connected=true 3.18.0` ✓ |
| dev `d3f3358d` | `18b67dd9` success ✓（首次 imagePull 超时，重试 ✓） | 同上 ✓ | 同上 ✓ | `connected=true 3.18.0` ✓ |
| test `10f9599f` | `61581a71` success ✓ | 同上 ✓ | 同上 ✓ | `connected=true 3.18.0` ✓（首次 15s 超时，重试 ✓） |

**关键证据** ✓：3 个环境**各自**一条 `cluster_ip` 网关安装记录 + 一条设施，地址都是**集群内** Service DNS ✓；
`POST /gateway/{facility}/probe` **全部经集群 agent** 返回 `connected=true` ✓ ⇒ **不再依赖任何 tunnel** ✓（§10.5-1 ✓）。

**迁移期并存（历史 ✓）**：此处曾记录"每环境 2 套 shared 网关"（新的集群内 ✓ + 旧的 `local-apisix-prod` / `local-apisix-e2e` ✗）
⇒ `PickGateway` 不显式 `gateway_facility_ref` 时会报"≥2 套" ✓ ⇒ 迁移期**单元必须钉新设施** ✓（这也正是"分批可回退"的开关 ✓）。
**✅ 已收口（2026-10-08 ✓）**：三个旧设施**已 `DELETE` 退役** ✓ ⇒ 每环境**只剩 1 套** shared 网关 ✓，
"≥2 套"歧义**不再存在** ✓（详见 `APISIX_K8S_MIGRATION.md` **§4.12.1** ✓）。

### 10.7 槽暴露判据的落地（`deploy_unit` ✓）

**唯一判据 = 网关在哪** ✓（不再是"serving 字符串长得像不像集群外" ✗）：

| 落点 | 代码 | 说明 |
|---|---|---|
| 判据来源（唯一入口 ✓） | `deployunit.GatewayPlacementInCluster(ctx, envID, preferRef)` ✓ | ① **受管系统组件的网关** ✓（设施带 `facility.LabelManagedComponent` ✓ ⇒ 系统组件**只能装到某个环境的集群里** ⇒ **同集群** ✓，与平台用什么通道访问它/`exposure_mode` **无关** ✗）；② 否则回落 `clusterproxy.GatewayInCluster` ✓（按设施 Admin 地址形态 ✓，覆盖**手工登记**成集群内 `.svc` / ClusterIP 的网关 ✓）。⚠️ 旧实现**只看地址形态** ✗ ⇒ 把 `port_forward`（`127.0.0.1:<port>`）的**集群内**网关判成集群外 ✗ ⇒ 既误报 `exposure_not_reachable` 假缺口 ✗，又让"一键修复"把本来正确的 ClusterIP 槽改回 NodePort ⇒ 端口漂移 ⇒ 502 ✗（真实踩到 2026-10-08 ✓） |
| 对账的 serving 解析（A13 ✓） | `reconcile/slot_readiness.go` 的 `findServingFor` / `pickServingInEnvironment` ✓ | **必须同环境** ✓：只按 `service_id` 查会取到 dev/test 的槽（同服务各环境各一套 ✓）⇒ 拿别人的 `gateway_facility_ref` 去本环境解析 ⇒ **必然失败** ⇒ 判"网关在集群外" ⇒ 该槽真实缺口被**静默漏报** ✗（真实踩到：`demo-payment-prod-gray` ✓） |
| 地址形态分类 | `clusterproxy.ClassifyEndpoint` ✓ | 先去 scheme/path 再 `ClassifyAddress` ✓（修掉 `http://10.x` 被误判为集群外 ✓） |
| 槽暴露对齐 | `SlotExposureNeedsHeal` / `ApplySlotExposureToUnit(..., gatewayInCluster)` ✓ | 集群内 ⇒ **ClusterIP** ✓；集群外 ⇒ node_port ✓ |
| backend_ref | `BackendRefFromService(ep, serving, gatewayInCluster)` ✓ | 集群内 ⇒ **`<svc>.<ns>.svc:<port>`** ✓（名字缺失退回 ClusterIP ✓） |
| backend_ref 的**推导**（收口 ✓） | `UnitServiceEndpoint(u) (ep, ok)` ✓ / `ServingBackendRefForUnit(u, inCluster) (ref, ok)` ✓ | 与 `renderServiceYAML` **同源** ✓（Service 名 = `workloadNameForUnit` ✓、端口 = `Exposure.Ports[0].Port` ✓）；**由 `ApplySlotExposureToUnit` 一并写入** ✓ ⇒ "暴露变了、地址没变"这种半截状态**不会再出现** ✗（暴露改 ClusterIP 会**丢掉 NodePort** ✗ ⇒ 旧地址立即失效 ⇒ 502 ✗） |
| ⚠️ **不许猜**（A33 ✓） | `ok=false` ⇒ **保留既有 backend_ref** ✓ | 名字/端口没显式记着 ⇒ 平台**无权**推导 ✗（实测存量单元端口有 80/8080、Service 名 ≠ 单元名 ✗ ⇒ 猜必错 ✗）；宁可报"需重新部署该槽" ✗ |
| 预发 | `PreReleaseNeedsNodePort` / `applyPreReleaseExposure(..., gatewayInCluster)` ✓ | 同上 ✓ |
| 对账判据（A13 ✓） | `ExposureReachableFromGateway(t, gatewayInCluster)` ✓ | **唯一判据 = 网关在哪** ✓；`reconcile/slot_readiness.go` 的 `EvaluateSlotReadiness` ① 改用它 ✓ ⇒ 不会再把自己建好的 ClusterIP 槽报成缺口 ✗（否则"一键修复"会把迁移**改回去** ✗） |
| 对账的**现实层**判据（A55 ✓） | `SlotServiceShapeFunc` ✓ + `EvaluateSlotReadiness` ⑤ ✓ | **从集群读** Service 的**实际** `spec.type` ✓（复用**既有入口** `k8sops.ResolveClient` + `kube.DescribeServiceEndpoint` ✓，不另建 k8s 客户端 ✗）；期望形态与渲染**共用** `deployunit.K8sServiceTypeForExposure` ✓（**单一映射** ✓）；不一致 ⇒ `exposure_drift` ✓、集群没有 ⇒ `exposure_absent` ✓；**读不到 ⇒ 不下结论** ✓（同 `ReachVerified` ✓）。⚠️ **只读记录永远查不出**"记录已 ClusterIP、集群仍 NodePort" ✗（A40/A55 的**假绿** ✗）；且 `UpdateDeployUnit` **只改记录** ✗ ⇒ `converge` 文案必须**如实**说"记录已对齐，需**重新部署**才落到集群" ✓ |
| ⚠️ **只在"本应存在"时才判现实层**（2026-10-08 ✓） | `SlotReadinessInput.SupposedPresent` ✓ ← `deployunit.ListHealthFromStored(u) != WORKLOAD_HEALTH_ABSENT` ✓ | **复用既有健康判定** ✓（`list_health.go` ✓ 已把 `pending/released/stopped/suspended` 归为"按设计不存在" ✓），**不另写 phase 列表** ✗；否则 `phase=stopped` / `desired_replicas=0` 的槽（实测 6 个 ✓）会被报成 `exposure_absent` ⇒ **假阳性** ✗（对账一旦误报比不报更糟 ✗） |
| ⚠️ 对账范围（**A8 / A56** ✓） | `SlotReadinessReconciler.ReconciledShapes()` = `gray` + `pre_release` ✓ | **会话管理的临时槽**（灰度 ✓ / 预发 ✓）纳入 ✓ —— 两者期望形态由**同一个判据**决定（网关在哪 ✓）⇒ 判据是**同一句** ✓；范围**唯一出处** ✓ + **守门用例** ✓（改范围必须是显式动作 ✓）。**标准槽 / blue-green 仍不入** ✗（A8 未定：暴露是否必须 `node_port` ✓）—— 判据没拍板就扩范围 ⇒ "红且无解" ✗。**范围必须与"能不能修"同步** ✓：这两个形态都有平台认可的重新部署入口（灰度 `deploy.roll` ✓ / 预发 `POST /deploy_unit/{id}/redeploy` ✓）。⚠️ **预发槽缺 `gateway_ref` 是按设计** ✓（`BuildPreReleaseSpec` 显式清空 ✓，走自己的预发路由 + `pre.` Host 隔离 ✓）⇒ `SlotReadinessInput.PreRelease` 闸 ✓，否则 6 个预发槽被**误报致命** ✗（扩范围时实测 ✓）。详见 **A56** ✓ |
| "重新下发期望态"（**A56** ✓） | `POST /deploy_unit/{id}/redeploy` ✓ → 纯函数 `servicedeploy.BuildRedeploySpec` ✓ → **共用** `CreateServiceDeploy` ✓ | 与 `rollback` **同构**的**单元级动作** ✓；**与会话阶段解耦** ✓ ⇒ 修"会话走过 `pre`/`gray` 后`deploy.roll` 被 `assertUnitInSession` 拒 ✗"的死结 ✓。三条不变量（**各有用例** ✓）：不换制品 ✓ / 来源 = `operate` ✓（`SkipDeployPolicyGates` ✓，与"维护动作（扩缩/重启/停止）"同归属 ✓，**不新造来源** ✗）/ 策略 `rolling` ✓。两道闸**复用既有唯一判据** ✓：`ListHealthFromStored == ABSENT` ⇒ 拒 ✓（不许拉起 `stopped` 槽 ✗）/ `HasRedeployableWorkload` 与 `Validate` **同句** ✓。**决策：不扩 `deploy.roll` 的 lane 前缀** ✗（那是"每加一种槽位形态就特批一个前缀"的补丁 ✗）。⚠️ `Converge` **不半写预发记录** ✓（预发 apply 会**覆盖 Host ⇒ 丢 `pre.` 隔离** ✗，且写路径只带 `Exposure` ✗）⇒ 只给可执行出路 ✓ |
| 集群内探测（A27 ✓） | `traffic.ProbeBackendRef(ctx, environmentID, addr, timeout)` ✓ | **唯一入口** ✓；`reconcile` 自带的 `ProbeBackendTCP`/`NormalizeProbeAddr`/文案嗅探**已删** ✓ |
| 调用方（都传同一个判据 ✓） | `deploy_unit/impl` ✓ / `reconcile/slot_readiness.go` ✓ / `release_session/impl/gray_ensure.go` ✓ | 不各自发明判据 ✗ |

**回归用例** ✓：`slot_exposure_test.go` / `gray_exposure_test.go` / `backend_ref_test.go` 同时覆盖**集群内**与**集群外**两种形态 ✓；
`deploy_unit/gateway_placement_test.go` ✓（受管网关即便地址是回环也判集群内 ✓ / 手工登记回落地址形态 ✓）、
`reconcile/slot_readiness_test.go` ✓（同环境挑 serving ✓；**现实层漂移**：必报 ✓ / 一致不报 ✓ / 缺 Service 报 `exposure_absent` ✓ / 未观测不下结论 ✓ / 暴露关闭不报 ✓ / **`stopped` 槽不报**（`SupposedPresent` ✓）✓ / `SupposedPresent` 跟随 `ListHealthFromStored` 6 个 phase ✓ / **预发缺 `gateway_ref` 不报**（`PreRelease` ✓，灰度对照必报 ✓）/ **对账范围守门** ✓ / 下钻阶段跟随 shape ✓）、
`service_deploy/redeploy_test.go` ✓（"重新下发期望态"8 例：`stopped` 等 4 个 phase 必拒 ✓ / `failed`/`deploying` 放行 ✓ / 无制品或"只有 `artifact_ref` 的薄记录"必拒 ✓ / 制品原样抄 ✓ / 来源 `operate` 且过策略门 ✓ / 策略 `rolling` ✓ / **组装出的规格必过 `Validate`** ✓ / 缺省备注 ✓）、
`deploy_unit/applied_service_test.go` ✓（`K8sServiceTypeForExposure` 单一映射 ✓）、`release_session/impl/gray_diagnosis_test.go` ✓（离开灰度后不再报"插件没确认" ✓）。



### 10.5 验收标准（会话 6 的判据 ✓）

1. **控制面不再依赖隧道** ✓：`lsof :29180/:29080` 全部消失后，`POST /gateway/{facility}/probe` 仍 `connected=true` ✓、admit 快照仍可拉 ✓；
2. **规则里没有 dev 现象** ✓：`grep -rn "host.docker.internal" server` 在"**生成/校验 backend_ref 与暴露方式**"的路径上**零匹配** ✓；
3. **业务零 NodePort** ✓：新建 prod 槽 ⇒ `kubectl get svc` 为 `ClusterIP` ✓、`backend_ref=<svc>.<ns>.svc:<port>` ✓；
4. **灰度端到端** ✓：带白名单头经网关数据面 ⇒ **命中灰度槽** ✓（§9.3 ✓）；
5. **每环境都有网关** ✓：`GET /facility?environment_id=<env>&kind=gateway` 每环境 1 条 ✓ 且指向**集群内**地址 ✓。

### 10.6 与 A25 的关系（避免后人照抄 ✓）

- A25 的受管隧道**保留在代码里** ✓（`system_component/impl/portforward.go` ✓）—— 它仍然解决"**集群外的平台**怎么到达集群内基础设施"（mysql/redis/nats 等**平台自用**服务在 dev 仍可能需要 ✓）✓；
- 但 **gateway 的 Admin 调用不再走它** ✓：网关的形态是"**环境集群内的服务**"，平台经 agent 通道访问 ✓；
- ⚠️ `exposure_mode` 的**默认值/推荐值**按 §10.0 的**① 归属**分 ✓（**2026-10-08 更正** ✓）：
  - `external`（被接入环境，**常态** ✓）⇒ `port_forward`（本机/开发 ✓）/ `node_port` / `load_balancer`（生产 ✓）
    —— **不是** `cluster_ip` ✗；apisix 组件当前默认 `port_forward` ✓ 是对的 ✓（A43 拍板 ✓）；
  - `internal`（Shipdeck 自身环境，**少数** ✓）⇒ `cluster_ip` ✓。
  这一条的**语义**是「**用户与平台怎么到达网关**」✓，与「槽用 ClusterIP 还是 NodePort」（轴 ② ✓）**互不冲突** ✓——
  故**不能**再写成"网关一律 cluster_ip、业务零 NodePort"一刀切 ✗（那会把 `external` 网关的可达入口删掉 ✗，正是 A43 ✓）。
- ❌ **原句「不要把『平台在集群外』当成常态解释写进注释/文档」作废** ✗（2026-10-08 用户更正 ✓）：
  **"平台在集群外 + 网关在环境里"就是产品语义** ✓，见 **§10.0** ✓。凡是把这句话当依据的注释/文档，
  一律改按 §10.0 重写 ✓（勿保留两个版本 ✗）。

---

## 十一、边界与代理 review（2026-10-07 用户拍板 ✓）

> 起因 ✓：迁移收尾时发现"agent 到底在通信里承担什么"从未被写清 ✗，而它已经事实上变成
> **平台的唯一出站点** ✓。本次先出图（`docs/archify/agent-env-boundary.html` ✓）再拍板，
> 拍板结果如下 ✓ —— 后续实现**按本节**，不要再按各处的临时判断 ✗。

### 11.1 现状事实（图的三张卡，均有代码证据 ✓）

| agent 的身份 | 交给他的是什么 | 证据（唯一入口 ✓） |
|---|---|---|
| **通道端点** | 主动外拨 WS 注册/心跳 ⇒ 平台**不需要能连进集群** ✓（跨 NAT / 重启不丢 ✓） | `agent/connect/connect.go` ✓；解析 `label.cluster_ref = k8s:<host:port>` ✓（`clusterproxy.resolveAgentForCluster` ✓） |
| **视角拥有者** | "这个地址通不通"只由**集群内**视角回答 ✓（`viewpoint=cluster` ✓）；**通道不通 ≠ 对端拒绝** ✗（`ErrUnverifiable` / `ErrChannelUnavailable` 分开 ✓） | `clusterproxy.AgentExecutor.Probe` ✓（A13/A27 的教训 ✓） |
| **代执行者** | 平台调 APISIX **Admin API** 由 agent 代发 ✓（`http_call` ✓）；平台侧只有一条 `Transport` 接缝 ✓ | `AgentExecutor.HTTP` ✓ + `gatewayclient.New` ✓（§10.3 ✓） |

⚠️ **诚实记录** ✗：`AgentExecutor.Exec / Apply / Observe` 仍是 `ErrNotImplemented` ✓ ⇒
"平台不再直连 kube"目前是**目标**✓，**不是事实** ✗（S6 未开始 ✓）。

### 11.2 拍板结果（三条 ✓，用户 2026-10-07 确认 ✓）

| # | 决策 | 含义（实现约束 ✓） |
|---|---|---|
| **①** | **环境内 agent = 环境内唯一代理** ✓，**按能力分级声明** ✓ | 集群访问 / 控制面 / 制品 / 观测 / 执行**都**经它 ✓；agent 注册时声明能力集 ✓，任务带能力要求 ✓，**环境策略**决定放行哪一档 ✓（不是"装了就都放开" ✗） |
| **②** | **变更类能力 = 能力分级 + 强制审批 + 独立变更 SA** ✓ | `apply` / `exec` 属变更档 ✓ ⇒ ①独立 ServiceAccount（与只读档分开 ✓）②**必须有执行审批** ✓（复用既有审批 ✓）③**禁止**把 agent 做成"通用 kubectl 执行器" ✗（真要 exec ⇒ **预定义动作 + 参数 schema** ✓） |
| **③** | **敏感载荷默认密封** ✓，**没有加密能力就拒绝下发** ✓ | 去掉"未绑定 `enc_api_key_id` 就退回明文"的兼容分支 ✗（`seal_task.go` 的弱默认 ✓）；载荷不密封 ⇒ **拒发** ✓，宁可失败 ✗ 不降级 ✓ |

### 11.3 为什么"统一代理"要先补这三件（不是审美 ✗）

1. **只读与变更不能共用一套身份** ✗：现在 `probe`（只读 ✓）与 `apply`（改变更 ✓）共用同一个 WS 会话与同一个 SA ✗
   ⇒ 一旦 S6 接通，同一条通道既能读也能改 ✓ ⇒ 一处调用点写错的代价从"探测误判"✗ 升级成"改坏集群" ✗。
2. **控制面单点耦合要显式承认** ✓：网关在环境内 ✓ ⇒ 平台读写 Admin **必须**经 agent ✓ ⇒
   agent 离线 = 网关控制面全面不可用 ✓（**A37 实测 ✓**）⇒ 这不是"偶发故障"✗，是**架构属性** ✓ ⇒
   要么接受并做可观测/告警 ✓，要么给控制面留一条明确的降级路径 ✓（本轮回：接受 + 告警 ✓）。
3. **agent 的"统治力"必须是可声明的能力** ✓，不是"权限更大的后门" ✗：
   平台现有授权只到 **namespace / env** ✓，agent 自身**没有**"我能做什么"的声明 ✗ ⇒ 无法按环境收敛变更权 ✓。

### 11.4 落地步骤（每步独立可验收 ✓，尚未开始 ⏳）

| 步 | 内容 | 验收 |
|---|---|---|
| **B1** | 能力声明：agent 注册/心跳上报能力集 ✓（`probe` / `http_call` / `observe` / `apply` / `exec` ✓）；档案落库 ✓ | 单测：能力集归一 ✓；`POST /agent` 可见 ✓ |
| **B2** | 派发前按能力**与**环境策略校验 ✓（唯一入口 ✓，勿在调用方各自判 ✗） | 单测：只读档 agent 收到 `apply` ⇒ **明确拒绝** ✓（不假装成功 ✗） |
| **B3** | 变更档独立 SA + 审批闸门 ✓（`apply`/`exec` 走既有审批中间件 ✓） | 功能测试：无审批 ⇒ 拒 ✓；有审批 ⇒ 放行 ✓ 且审计可查 ✓ |
| **B4** | 载荷默认密封 ✓：去掉明文兼容分支 ✓；agent 无加密能力 ⇒ **拒发** ✓ | 单测：未绑 `enc_api_key_id` ⇒ `seal_failed` 类错误 ✓（**不再**明文下发 ✗） |
| **B5** | 集群内动作**全量审计** ✓（谁 / 何时 / 哪个集群 / 什么动作 / 结果 / 请求哈希 ✓） | 审计查询能还原一次 `apply` ✓ |
| **B6** | 通道强身份（mTLS ✓）与 agent 侧验权/验签 ✓ | 断掉 mTLS 证书 ⇒ 注册被拒 ✓ |

### 11.5 不变的既有约束（勿在实现里推翻 ✓）

- 一切集群内动作**只**经 `clusterproxy.Executor` ✓（含**新增**的 http ✓；`entry_guard_test.go` 守门 ✓）；
- 下发**只**走 `task.Service.RunTask` ✓（不变式 ① ✓，见 §9.5 ✓）；
- 平台**不**持有业务集群长期 kubeconfig ✓（§五-③ ✓）；k8s 只读用于**核验事实** ✓
  （`.cursor/rules/shipdeck-delivery-discipline.mdc` ✓）—— 唯一例外是"经 agent 的期望态下发" ✓。
