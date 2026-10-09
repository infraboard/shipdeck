# Agent 运行面设计

> 状态：**S1–S7 已落地**。本文是 Agent 运行面的架构真源：概念、分层、冷热数据、状态机、故障域、安全。  
> 目标：边界清晰到「换一层、其它层不动」。不迁就旧实现，不做兼容。  
> 协议帧见 [protocol/README.md](./protocol/README.md)。  
> 产品语义：**未开工的任务等任意在线 Agent；已开工的任务只认原 Agent 是否还在跑。**  
> 同进程闪断 → Dump 附着，不重跑。进程死或永不上线 → 服务端回收，按 `max_retry` 重新下发（可换人）。  
> 投递：本进程有连接则 **函数直写 WS**；只有连接在别的副本上才走 Fabric（默认 NATS Core 当定位器，不是任务队列）。详见 §6.3 / §6.6。

---

## 1. 一句话

**档案在 MySQL，在线在 Redis，连接在 Gateway 内存，投递走点对点，任务状态机在编排。五件事五层，互不代管。**

多状态对象必须有完整状态机（§4）。开工前必须满足 §3.3 不变量。链路长，必须能按层看见、卡住、动手。

本面偏 **正确性**：宁可 ACK 失败让任务失败，也不广播、不脏账、不把明文 Secret 送进 Fabric。高可用靠 Redis/NATS 自身 HA + Drain 滚动 + 看门狗冻结，不靠「尽力投递」。

---

## 2. 核心概念（各管一块，禁止串味）

| 概念 | 是什么 | 不是什么 |
|------|--------|----------|
| **Inventory（档案）** | Agent 身份：id、凭证、标签、特性、是否启用、并发上限 | 不是在线、不是位置、不是连接 |
| **Session（会话）** | 「这个 Agent **此刻**挂在哪台 Gateway」的 lease | 不是档案；断线即消失 |
| **Connection（连接）** | 一条 WebSocket | 不进 Redis / MySQL |
| **Dispatch（投递）** | 把一条命令送到 **已有 Session** 的连接上，并拿到写出 ACK | 不选 Agent、不改任务状态 |
| **Schedule（调度）** | 在「在线且有空位」的档案里选一个 Agent | 不写连接、不投递 |
| **Task（任务）** | 一次工作的持久状态机 | 不表示 Agent 在线 |
| **Agent Gateway** | L2 进程：持 WS、登记 Presence、Drain。代码在 `flow/agent` | 不是「节点档案」、没有 `devops_nodes`；主机指标不入库 |
| **Agent Metric** | **Agent 运行实例**的 CPU/内存/磁盘/负载/占用，由 Agent 经 WS `agent_metric` 上报，`flow/agent_metric` 落库 | 不是 Gateway 进程指标；v1 不参与 Select |

两个确认，两层语义，不要合成一个：

| 信号 | 层 | 含义 |
|------|------|--------|
| **Dispatch ACK** | 投递 | Gateway 已把帧写进 socket |
| **Agent Confirm** | 编排 / 任务 | Agent 已接受并开工 |

没有 Session → 不能调度、不能投递。没有 **明确 Write 成功** → 不得把 Task 标成「已下发」。`ack_timeout` 仍占槽、粘原 Agent（§6.6），不是「没送到可以换人」。Confirm 超时由编排回收，与投递层无关。

---

## 3. 分层

自上而下，**只依赖下一层的接口，禁止跨层读写对方的库。**

```text
        流水线 / Job / API
                 │
                 ▼
┌─────────────────────────────────────────────┐
│  L5  Orchestration   任务状态机、持久化、看门狗   │
│      存：MySQL Task                          │
├─────────────────────────────────────────────┤
│  L4  Schedule        选谁跑                   │
│      读：Presence + Occupancy（v1 不读主机指标） │
├─────────────────────────────────────────────┤
│  L3  Dispatch        送到那个人               │
│      读：Presence；走 Fabric；等 ACK          │
├─────────────────────────────────────────────┤
│  L2  Gateway         连接生命周期              │
│      内存 Connection；登记/注销 Presence      │
├─────────────────────────────────────────────┤
│  L1  Agent           DAGP / WebSocket         │
└─────────────────────────────────────────────┘

旁路（不是调用栈上的一层，是 L2/L4 的后端）：
  Inventory  → MySQL     冷档案
  Presence   → Redis     热会话与索引
```

同进程可以跑齐 L2～L5，**包和接口仍按层切开**。以后只扩 Gateway 副本，不必拆库。

### 3.1 每层契约

**L5 Orchestration**

| | |
|--|--|
| 做 | 展开入参、密封、`RunTask` 编排：Schedule → Dispatch → 持久化；收 Confirm / Result / 取消意图；终态；超时与离线回收；**重连 Reconcile**；**足迹** |
| 存 | MySQL `devops_tasks`（及流水线） |
| 不做 | 不查「Agent 在哪台」；不持 WS；不扫 `devops_agents` 做在线过滤 |
| 可独立改 | 状态机、重试、看门狗策略 |

**L4 Schedule**

| | |
|--|--|
| 做 | 按 env（及 feature）取候选 → 过滤在线与空位 → **RR** → `TryIncrRunning` |
| 读 | Redis Presence / Occupancy |
| 不做 | 不读 MySQL；不投递；不写 Task |
| 可独立改 | v1=RR；v2 才换打分。不改投递 |

**L3 Dispatch**

| | |
|--|--|
| 做 | `Dispatch(agent_id, cmd)`：无 Session 立即失败；本 Gateway 直写 WS，否则 Fabric 点对点到持有者；等待写出 ACK |
| 不做 | 不选 Agent；成功/失败都不自己 `UPDATE` 任务行（由 L5 根据返回值写） |
| 可独立改 | Fabric 实现细节（仍限 NATS Core 定点）；**禁止**再引入节点 RPC 并列 | L4/L5 不变 |

**L2 Gateway**

| | |
|--|--|
| 做 | 鉴权档案（空间+key）、升级 WS（TLS）、持有 Connection、心跳续租并在 session 丢失时重 Put、写帧前校验 epoch、上行交给 L5；**注册成功后收 Dump**；订 NATS `cmd.{agent_id}`（跨副本 Fabric） |
| 写 | 内存 map；Presence 登记/续约/删除 |
| 不做 | 不跑调度；不写 Task；不把连接或 Session 写入 MySQL；**不在 Register 按连接数拒入场**（再均衡见 §8.5） |
| 可独立改 | WS → gRPC stream；L3 仍是「写到 Connection」 |

**Inventory（冷，供 L2 注册与管理面）**

| | |
|--|--|
| 做 | Agent CRUD；凭证；标签 / feature / enabled / max_running |
| 存 | MySQL `devops_agents` |
| 不做 | 不存 `node_name`、`status`、心跳时间作为**运行语义**（展示若需要，从 Presence 读） |
| 写后 | 更新 Presence 上的**投影**（env 索引、session 内 max_running），供 L4 热读 |

**Presence（热，供 L3/L4）**

| | |
|--|--|
| 做 | Session lease、env 索引、Occupancy；**不存 Gateway 主机指标** |
| 存 | Redis |
| 不做 | 不存密钥、描述、历史；不充当任务队列；不存连接计数 / `agent:balance:*` |

### 3.2 层间调用方向（只准向下）

```text
L5  → L4 Schedule.Select
L5  → L3 Dispatch.Dispatch / Cancel
L5  → Inventory.Get          仅管理面或密封所需档案，不在选人热路径
L4  → Presence               Candidates / Get / TryIncr / Decr / PauseEnv
L3  → Presence.GetSession    命令失败不得当离线
L3  → L2 Connection.Write   （本节点）或 Fabric（跨节点）
L2  → Inventory.Get          注册鉴权
L2  → Presence.Put/Touch/Del
L1  → L2                    唯一上行入口（帧）
```

禁止：L5 读 Connection map；L4 读 MySQL；L2 写 Task；Inventory 被当成在线表。

### 3.3 开工不变量（缺一条不准写代码）

1. **占槽原子**：`running < max` 与 `INCR` 必须在同一条 Redis Lua 里完成（`TryIncrRunning`）。**max 只从 session 哈希读取，禁止调用方传入。** 禁止 Get 后再 Incr。  
2. **同一 Task 只占一次槽**：先 CAS 任务行（queued→scheduling 或等价），成功才 TryIncr；CAS 失败禁止 INCR。已 INCR 后 CAS 失败必须立刻 DECR。  
3. **Session fencing**：每次成功注册 `epoch++`；连接与写出携带 epoch；旧连接发现 epoch 落后则关闭。禁止两 Gateway 同时持有同一 Agent 的 live session。  
4. **索引带租户**：倒排键为 `agent:idx:{namespace}:{env}`，禁止跨空间选人。  
5. **Fabric 无明文 Secret**：含 Secret 的任务进 NATS 前必须已密封；未绑 MLE 的 Agent 只允许本节点直写，否则 `DISPATCH_UNSEALED_FORBIDDEN`。**Secret 禁止写入 Pipeline SharedDir**（共享盘只承载数据；见 `template/PLATFORM_SCOPE_DESIGN.md` §5.5.5）。  
6. **Presence 不可用时禁止离线屠宰**：Redis 报错则看门狗跳过「无 session → 失败任务」。Gateway `Touch` 若本地有连接但 session 键丢失，必须 **重新 Put**（自愈），避免 Redis 闪断或 flush 后误杀运行中任务。  
7. **同一 `task_id` 同一时刻只允许一个 Agent 执行。** 一旦 Select 占槽并开始 Dispatch，在 Confirm 时钟结束前禁止改派。`ack_timeout` 按 **maybe-delivered**，不得当成「没送到」再选第二台。只有本进程 `Write` **明确失败** 才还槽再选。回收 CAS 成功后才允许新的 `TASK_RUN`（含 `max_retry`）。  
8. **取消必须先落账。** 用户取消时立刻写 `cancel_requested`（及截止时间），再尽力 Dispatch cancel。Agent 不在线也不得只依赖「L3 失败就当没取消」。重连 Dump / 看门狗按该标志收口。

滚动发版必须 Drain（§4.4 / §8）。同进程部署时杀 Gateway = 杀该节点上未完成的 `RunTask`，这是预期。

---

## 4. 状态机（防卡死）

凡有「多个状态」的对象，必须有：**状态集合、合法边、CAS 条件、时钟、超时后谁改、占用槽是否释放。** 没有超时责任人的非终态，禁止落库 / 落 Redis。

三条总规：

1. **一物一机**。档案启用 ≠ 在线；Session 在线 ≠ 任务运行中。禁止一个字段身兼两机。
2. **只准画过的边**。非法迁移拒绝并打 `FSM_ILLEGAL`，不默默改。
3. **每个非终态有表 4.10 里的一行看门狗**。进程崩溃只允许停在「带时钟的状态」，由看门狗推进。

实现：`UPDATE … WHERE id=? AND status=<from>`（或 Redis Lua）。`RowsAffected=0` 视为竞争，重读，不重放 INCR。

**单调性（第 4 条，2026-10-07 补 ✓，A37 F4 ✓）**：**非终态写入不得覆盖终态**。Task 的状态写入**只有一个收口**
（`task/impl.persistTaskUpdateMergingExtras` ✓，`persistRunTask` / `UpdateTaskStatus` 全走它 ✓）——
凡写入的状态**非终态**（`!Status.IsComplete()` ✓），SQL 必须带 `AND (status IS NULL OR status NOT IN (<CompleteStatuses>))` ✓。
为什么必须有（真实代价 ✓）：下发落库（`已下发`）与结果回写（`成功`）由**不同 goroutine** 并发写同一行 ✓，
`http_call` 这类 2ms 级任务会让**结果先落地** ✓ ⇒ 迟到下发若覆盖终态 ✗，随后带守卫的 Confirm 看到 `已下发` 就**合法**推进成 `运行中` ✗
⇒ 任务被"复活"并**永久占槽**，账本里却留着结果（表现为「任务结果回写缺失」✗、队列锁死 ✗）。
终态集合**只准**用 `task.CompleteStatuses()` ✓（`IsComplete()` 同一份定义 ✓，禁止第二处枚举 ✗）。

### 4.1 哪些机、存在哪

| 机 | 对象 | 存哪 | 终态 |
|----|------|------|------|
| Inventory | 档案启用 | MySQL | 删除 |
| Presence | 是否在线 | Redis session TTL | `absent`（无 key） |
| EnvGate | 环境是否允许调度 | Redis flag | 无（人工开关） |
| Gateway | 本进程是否接新连接 | 内存 | 进程退出 |
| Connection | 本进程 WS | 内存 | 已关 |
| Occupancy | 槽位数 | Redis int | 0 |
| ScheduleAttempt | 一次选人+占槽 | **不落库**（请求内） | 交割或回滚 |
| Dispatch | 一次写出 | corr + ACK 槽 | acked / failed |
| Task | 一次工作 | MySQL | 成功/失败/取消/忽略 |
| AgentRun | Agent 进程内该 task | Agent 内存 | idle |

UI「在线 / 离线 / 停用」是 **派生**，不是第四台机器：

```text
disabled            → 停用
enabled ∧ session   → 在线
enabled ∧ ¬session  → 离线
```

### 4.2 Inventory（档案）

```text
                创建
                  │
                  ▼
            ┌─ enabled ◄──┐
            │             │ 启用
            └─► disabled ──┘
                  │
                  ▼
               deleted
```

| from → to | 谁 | 副作用 |
|-----------|----|--------|
| enabled → disabled | 管理面 | 立刻从 env 索引剔除，**不再接新任务**；已占槽 / 已下发的 **继续跑完**（不停掉 in-flight） |
| disabled → enabled | 管理面 | 加回索引（须仍有 session 才可被选） |
| 任意 → deleted | 管理面 | Kick（关连接+删 session）、摘索引；名下占槽 Task **立刻按 Dump=[] 回收**（`AGENT_DELETED`，不可再附着——档案没了不能重连） |

停用 ≠ Kick。维护窗口用停用；机器报废 / 凭证泄漏用删除。

**不做**：档案上写 ONLINE/OFFLINE。未注册就是派生「离线」，没有单独「未就绪」运行态。指定 Agent 运行必须 **enabled**；已停用的拒绝新派，不影响其正在跑的任务。

### 4.3 Presence（会话）

```text
  absent ──Put(epoch++)──► live ──Touch──► live
              ▲         │                    │
              │         │                    └── session 键丢但本机仍有连接 → 再 Put（自愈）
              └─ Del / TTL / Kick / 旧 epoch 被取代 ─┘
```

| from → to | 谁 | 时钟 |
|-----------|----|------|
| absent → live | L2 注册成功（持 `agent_id` 锁） | `lease_sec` TTL；`epoch++` |
| live → live | 心跳 Touch | 续 TTL；键不存在则再 Put |
| live → absent | 断开 / Kick / TTL / **更高 epoch 的 Put** | 旧连接收到 fencing 后关闭 |

**不变量**：`session.node_id = N` 且 `session.epoch = E` ⟺ 节点 N 上 epoch=E 的 Connection。本节点「session 指向我但 `Has(id)=false`」必须 `Del`（仅当 epoch 仍是自己的）。写出 / 处理 Fabric 命令时 epoch 不匹配 → 丢弃并关旧连接。

超时：TTL 即看门狗。**Redis 命令失败 ≠ session absent**，不得当离线。

### 4.4 EnvGate / Gateway / Connection

**EnvGate**

```text
  env_open ◄────► env_paused(until)     （PauseEnv，必须带截止时间）
```

暂停时 Select → `ENV_PAUSED`：新任务 **queued**（wait_reason=env_paused，deadline=`until`），禁止当 `SCHEDULE_NO_CANDIDATE` 立刻失败。已占槽、已下发继续。`until` 到期自动打开并 Wake。禁止无截止的暂停。

Select **跳过** `session.draining=1` 的 Agent（Agent 进程正在排空，§6.8）。

**Gateway**

```text
  serving ◄────► draining
```

draining：新注册 `GW_DRAINING`；已有连接仍 Write。退出前必须 Drain 或 Kick 光。卡在 draining：取消 Drain 或超时 Kick。

扩容后连接挤在旧副本：那是 sticky WS，**不是** Drain，也不是调度倾斜。v2 用空闲 Kick + Dump 周转（§8.5），禁止在 Register 按连接数拒入场。

**Connection**

```text
  none ──Register──► open ──Close/读失败──► none
```

仅 open 可 Write。Kick = Close + Presence.Del，一次完成。

### 4.5 Occupancy（槽位，不是 Agent 状态）

整数，绑定 **Task 占槽态**（`scheduled_agent` 已设且 status ∈ scheduling / dispatched / running）。禁止用「Agent 在线」或 `ActiveStatuses()`（含 queued）当槽位。

| 事件 | 槽 |
|------|----|
| Select 成功 | **TryIncrRunning**（Lua 内读 `session.max_running`：`n < max \|\| max==0` 才 INCR） |
| **明确** Dispatch write_fail / 本轮 CAS 失败 | DECR（下限 0） |
| `ack_timeout` | **不** DECR，占槽直到 Confirm/Dump/回收 |
| Task → 终态或 parked | DECR |
| RepairOccupancy | Lua：用 `COUNT(占槽态 Task)` **SET**；与 TryIncr 互斥（见 §4.5.2） |

v1 选人：**RR**（有 session、未 draining、有空槽）。Agent 运行实例指标（`flow/agent_metric`）只给展示，**不参与 Select**。单 env 候选建议 < 500；再大改为「仅 live 成员的 SET」，不改 L4 接口。

**槽满不是任务失败。** 全体在线 Agent 都 TryIncr 失败 → Select 返回 `SCHEDULE_OCCUPANCY_FULL`，L5 **把任务留在 queued 等待**（§6.5），禁止因此把步骤打成 failed。

### 4.5.1 Agent 并发上限

| 字段 | 层 | 含义 |
|------|------|------|
| `max_running` | Inventory | 该 Agent **同时占槽** 上限（scheduling 已占槽 + dispatched + running） |
| 缺省 | **1** | 必须有上限；`0` 仅显式表示不限制（调试） |

Agent 进程内必须再挡一层：本地 executing 数 ≥ session.max_running（且 max≠0）时拒绝新 `TASK_RUN`（明确回执，按 write_fail 还槽）。权威仍是服务端占槽。

### 4.5.2 并发穿透（必须挡住的场景）

「6 个任务同时调度同一台 Agent」是默认要发生的：流水线一批多步、多个 `POST /tasks`、多 API 副本、一次 DECR 后 Wake。**防穿透靠占槽，不靠调度排队变单线程。**

| 场景 | 会不会超 max_running 真跑 | 靠什么 |
|------|---------------------------|--------|
| 6 个 RunTask 同时 Select 同一 Agent | **不会** | Lua TryIncr 串行：只有 max 个 INCR 成功，其余换下一名或 queued |
| 同一 task 被 Advance / API 调两次 | **不会** | 任务行 CAS；失败者不得 INCR |
| 6 个都 RR「选中」看起来是同一人 | **不会超卖** | 先到的占槽，后到的 TryIncr 失败后 **继续试候选列表里下一个**，不是一失败就 OCCUPANCY_FULL |
| 看门狗把排队里 6 条全拉起来 | **不会超卖**，但会空打 | 只允许按 **空槽估计** Pop，且每条自己 TryIncr；失败回队头 |
| 3 个 API 进程各 wake_inflight_max=8 | **不会超卖** | 该上限只限制本进程 goroutine，不是 Agent 槽；槽仍是 Redis |
| 指定 Agent 运行 | **不会**（若走 TryIncr） | 指定路径 **禁止跳过** TryIncr |
| Echo / 心跳 / Dump | 不占槽 | 禁止走 TryIncr |
| 调用方把 max=99 传进 Incr | **会穿透（旧写法）** | Lua **只信 session.max_running** |
| RepairOccupancy 与 INCR 同时 | 可能短暂漂移 | Repair 用 Lua SET 到 COUNT；看门狗稍后对齐；禁止 Get-Set 无锁 |

**Select 契约**

```text
CAS 任务进入「本轮调度」（失败则退出，不 INCR）
candidates = 该 env 在线且未 draining
for a in RR(candidates):          // 不要只试第一个
    if TryIncr(a) ok: 绑定 scheduled_agent，去 Dispatch
全体失败 → OCCUPANCY_FULL / NO_SESSION，回 queued，DECR 不会发生
Dispatch write_fail → DECR，可试其余候选（仍是同一轮，未改派已 maybe 的）
```

Lua 伪代码（`max` 不得当参数）：

```text
session = HGETALL agent:session:{id}
if not session: return ERR_NO_SESSION
max = tonumber(session.max_running)  -- 缺省当 1；0=不限制
n = tonumber(GET agent:running:{id} or 0)
if max ~= 0 and n >= max: return FAIL
return INCR agent:running:{id}
```

**Wake 不得一窝蜂**

- DECR / Agent 上线：Pop **最多** `max(1, 该 env 估算空槽)` 条，默认仍先 Pop 1 也正确（慢，但不穿透）。
- 禁止 `SELECT 全部 queued` 然后并行 RunTask。
- 看门狗只补「有空槽但队非空」的漏唤醒，同样有界。
- `wake_inflight_max` 防本进程把编排打满，**不能**代替 TryIncr。

**L1 皮带**

即使控制面 bug 连发 6 个 `TASK_RUN`：第 `max_running+1` 个必须拒绝并明确回执。这是穿透的最后闸门，不是选人算法。

**流水线领取**

`Claim` 只防止同一 **步骤** 被两个 Advance 双跑。一批 6 个不同步骤同时 `RunTask` 是允许的，由 TryIncr 把多出来的打回 queued。不要把 Advance 改成全局单线程来「防穿透」。

---

### 4.6 ScheduleAttempt（请求内；崩溃靠 Task 时钟）

```text
  selecting → no_pick          （无在线 / 槽满 → **不** 在此把 Task 标失败，见 §6.5）
            → occupied → dispatching → handed_off
                                 └──► released
```

已 INCR 未 handed_off 就进程死：Task 停在 `scheduling`，看门狗失败并 RepairOccupancy。指定 Agent 运行从 occupied 起，后半段相同。

### 4.7 Dispatch（一次 corr_id）

```text
  issuing ──► acked
       └──► write_fail      （本进程 Write 报错 → 未送达）
       └──► ack_timeout     （回执丢失 → maybe-delivered，不是 failed 交割）
```

issuing 时钟：`dispatch_ack_timeout_sec`（默认 5s）。**write_fail** → 未送达，可 DECR 再选。**ack_timeout** → 不得改派；Task 保持 `scheduling` + 已占槽，时钟切到 Confirm TTL，等 Confirm/Dump。Echo 共用此机，不碰 Task / 槽位。

`Dispatch()` 必须把这两种失败 **分开返回**，禁止合成一个 `error`。

### 4.8 AgentRun（L1，Agent 进程内）

```text
  idle ──TASK_RUN──► accepted ──发 Confirm──► executing
                            │                      │
                            │                      ├── Result ──► idle（Wait + 清 workspace）
                            │                      ├── CANCEL graceful ──► terminating（SIGTERM）
                            │                      │         ├── 宽限内退出 ──► idle
                            │                      └── 宽限到 / force ──► SIGKILL ──► idle
                            │                      ├── WS 断、进程仍在 ──► executing（继续跑，不自杀）
                            │                      └── ABORT（Reconcile）──► 同 CANCEL
                            └── 同 task_id 再 RUN ──► 忽略（幂等）
                            └── draining 时新 RUN ──► 拒绝 AGENT_DRAINING
  进程 Drain ──► 对 executing 走同一套 TERM→KILL ──► 冲刷 ──► 断 WS
  进程崩溃重启 ──► 全部 idle；启动时按 reap 账本清残留（不续跑）
```

accepted 必须发 Confirm。**每个任务必须在独立进程组里跑**（`Setpgid`，生产禁止关掉）。取消默认 **SIGTERM 进程组**，宽限到点再 **SIGKILL 进程组**；必须 `Wait()` 收尸，禁止只 kill 不 Wait 留下僵尸。

**执行态只在进程内存。** 磁盘只允许：(1) 上行重试；(2) **reap 账本**（pgid / 容器 id，仅供重启清残留，禁止当续跑依据）。

Dump 是重连契约。Agent **没有**「已下发」态。

**L1 清理（离开 executing / terminating 必须做）**：Wait 收尸 → 插件收口（容器/Pod）→ 删 workspace；Secret 不落盘。

### 4.9 Task（执行过程，冷账本）

状态名与 catalog 一致；迁移必须 CAS。

```text
 pending ──claim──► queued ──RunTask──► scheduling
    │                  │                    │
    │                  │                    ├── ACK ──► dispatched ──Confirm──► running
    │                  │                    │                 │                    │
    │                  │                    └── 选人/投递失败        Confirm超时         ├── success/failed/canceled
    │                  │                         / 本态超时 ──► failed     ──► failed      ├── waiting（还槽）
    │                  └── cancel ──► canceled                                  │          └── pending_audit（还槽）
    ├── skip / cancel                                                            │
    ▼                                                                      wake / 通过审核
 skipped / canceled                              waiting / pending_audit ──► queued
```

**合法边（仅这些）**

| from | to | 触发 | 占槽 |
|------|------|------|------|
| pending | queued | 编排领取 | 否 |
| pending | skipped / canceled | 跳过 / 取消 | 否 |
| queued | scheduling | `RunTask` 且 Select 占到槽 | 否→随 Select 占槽 |
| queued | queued | Select 槽满或暂无在线；`wait_reason` 写入 | 否 |
| queued | canceled | 排队中取消 | 否 |
| queued | failed | 等待超时 / 队列溢出策略 | 否 |
| scheduling | dispatched | L3 **明确 ACK** | 是（Select 时已 INCR） |
| scheduling | scheduling | `ack_timeout`：时钟改为 Confirm TTL；足迹 maybe | 保持 |
| scheduling | failed | **仅** 明确 write_fail / 无 Agent 的本态超时；**不含** ack_timeout、槽满 | 已 INCR 则 DECR |
| scheduling | canceled | 取消（含 `cancel_requested` 收口） | 同上 |
| dispatched | running | Confirm | 保持 |
| dispatched | failed | Confirm 超时 / 离线回收 | DECR |
| dispatched | canceled | 取消收口 | DECR |
| running | success / failed / canceled | Result / 取消 / 执行超时 | DECR |
| running | waiting / pending_audit | 约定退出码 | DECR |
| waiting | queued | wake / callback | 否（下一轮再占） |
| pending_audit | queued | 人工通过 | 否 |
| pending_audit | failed / canceled | 拒绝 / 取消 | 否 |
| 终态 | queued 或 scheduling | 重跑 Reset | 否 |

**禁止**：`running → dispatched`；`success → running`（须 Reset）；`dispatched → pending`；无 **明确 ACK** 进 dispatched；Confirm 把 `failed` 改回 running。

**Parked**（waiting / pending_audit）不是终态，**必须有时钟**（`wake_at` / audit_timeout）。禁止无限 parked。

**取消意图**不是新的 Task.status：占槽态保持，写 `cancel_requested_at` + `cancel_mode` + `cancel_deadline`。L1 默认 SIGTERM 宽限后再 SIGKILL，见 §6.7。UI 派生「取消中」（catalog）。

连接还在、脚本已挂死：没有独立「执行心跳」。v1 靠 **任务执行超时**；长等待必须走 waiting，禁止把 running 超时拉到数小时却无进度。

### 4.10 看门狗总表（防卡死清单）

没有本表一行的非终态，不准上线。

| 卡住的态 | 时钟 | 默认 | 动作 | 还槽 |
|----------|------|------|------|------|
| session 指向本机但无连接 | 自愈 | 立即 | Del session | — |
| session live | lease | 90s | TTL 删除 | — |
| env_paused | `until` | 必填 | 到期自动打开；指标告警 | — |
| Presence **命令失败** | 探测 | 连续失败 | **冻结** `AGENT_OFFLINE_ACTIVE` 回收 | 不屠宰 |
| Task running 且无 session | grace | 120s | Presence **可读** 且未重连：到期 `AGENT_OFFLINE_ACTIVE` | DECR |
| Task running/dispatched，已重连但 Dump **不含** 该 id | Dump 到达或 `reconnect_dump_timeout_sec` | 5s | 执行已丢 `AGENT_EXEC_LOST`，不等剩余 grace | DECR |
| Task running/dispatched，Dump **含** 该 id | — | — | 无取消意图 → 附着；`cancel_requested` → ABORT | 附着则保持 |
| Gateway draining | Drain 时刻 | 60s 可配 | Kick 剩余 | — |
| Agent draining | `agent_drain_timeout_sec` | 60s | in-flight TERM→KILL；超时 force | 随 Result |
| Dispatch issuing **write_fail** | Write 返回 | 立即 | 未送达，DECR，可再选 | DECR |
| Dispatch issuing **ack_timeout** | 切 Confirm TTL | 15s | **不** DECR、不改派；同 dispatched 未 Confirm | 保持 |
| Task queued **无** wait_reason | `update_at` | 60s | 领取后没开始等容量：当编排崩溃 → failed | 否 |
| Task queued `wait_reason=occupancy` / `no_agent` | `queue_deadline` | 默认 1h | 到期 failed `SCHEDULE_WAIT_TIMEOUT`；到期前由 Wake 再 Select | 否 |
| Task queued `wait_reason=env_paused` | PauseEnv `until` | 必填 | **到期不失败**：打开环境 + Wake；禁止当 `SCHEDULE_WAIT_TIMEOUT` | 否 |
| Task scheduling **尚未**占到 Agent | `update_at` | 60s | 编排崩溃 → failed | 否 |
| Task scheduling **已占槽**（含 ack_timeout） | Confirm TTL | 15s | 无 Dump/Confirm → 回收；**禁止**换人 | DECR |
| Task dispatched 未 Confirm | `scheduled_at` | 15s | 无 Dump 附着则 `CONFIRM_TIMEOUT`；禁止改派 | DECR |
| `cancel_requested` 仍占槽（graceful） | `cancel_requested_at` + `termination_grace_sec` | 30s+slack | 到期未 Result → 再发 **force**；仍无则 CAS canceled | 有 Result 则随终态 |
| `cancel_requested` mode=force | 短窗 | 15s | 仍占槽：CAS canceled；残留交给 Agent 重启 reap | DECR |
| Task running | `start_at`+任务超时 | 任务字段 | failed + 尽全力 cancel | DECR |
| running + log EOF 无 Result | EOF 时刻 | 短窗 | failed | DECR |
| waiting | wake_at / max_wait | 已有策略 | 再调度或失败 | 已还 |
| pending_audit | audit_timeout | 已有策略 | 失败或告警 | 已还 |
| occupancy ≠ COUNT(占槽 Task) | 周期 | 60s | RepairOccupancy | 校正 |

人工暂停单任务回收必须带截止（默认 30min），防止忘开。

### 4.11 足迹

每条 **成功越过的边** 写 `hop` + `from` + `to` + `code`。看门狗走的边同样写，code 用 §10。最后 hop 应对上 4.9 / 4.10。

---

## 5. 冷热数据

判断标准：**进程重启或 Redis 被 flush 之后，还能不能从「档案 + Agent 重连」重建。** 能重建的是热数据；必须靠备份恢复的是冷数据。

```text
冷 ────────────── 温（投影）──────── 热 ────────── 热·本地
MySQL              Redis 索引         Redis lease    进程内存
年 / 审计          丢了可从冷+会话重建  秒～分钟 TTL    不断即没
```

### 5.1 冷 · MySQL

只放 **身份** 和 **工作的账本**。

| 表 | 内容 | 运行面怎么用 |
|----|------|----------------|
| `devops_agents` | id、key、name、namespace、label、feature、enabled、max_running、metadata | 管理面 CRUD；注册时鉴权；**调度热路径不扫此表** |
| `devops_tasks` 等 | 任务 / 流水线状态机、调度结果、Confirm、输出 | L5 唯一账本 |
| 指标历史（可选） | 时序，给图表 | 不参与选人 |

档案字段 **禁止** 再承担：在线、所在节点、心跳、运行中任务数。那些全是热数据。

### 5.2 热 · Redis

只放 **此刻**。丢失的后果是：全体视为离线，Agent 重连后自动恢复。调度暂时空窗，**不会脏写档案**。

| Key | 类型 | TTL | 权威问题 |
|-----|-------|-----|----------|
| `agent:session:{id}` | HASH | lease（默认 90s） | **是否在线、在哪台、epoch** |
| `agent:idx:{ns}:{env}` | SET | 无 | 该空间+环境候选（幽灵 id 读时 `EXISTS session`） |
| `agent:running:{id}` | STRING | 无 | 占槽；与占槽态 Task 对账 |
| `agent:dispatch:ack:{corr}` | LIST | 30s | ACK 槽 |
| `agent:envgate:{ns}:{env}` | STRING | 到 `until` | 调度暂停截止 |
| `agent:wait:{ns}:{env}` | ZSET | 无 | 容量等待 FIFO；**真相是 Task.queued** |

`session` 字段：

```text
namespace, node_id, epoch, connected_at, lease_sec, env, max_running, features, proto_ver, draining
（不含 advertise：Fabric 已选定 NATS，不靠副本地址直打）
```

**在线 = `EXISTS agent:session:{id}`。** Redis **报错** 时不得推断离线。`agent:idx:*` 只是倒排。

ACK 槽是投递的瞬时协作，不是业务状态。

### 5.3 热·本地 · 内存

```text
Gateway.connections: map[agent_id]*Conn
```

只此一份。Redis 里没有 socket。其它进程只能通过 Dispatch Fabric 让「持有者」代写。

### 5.4 读写分离（热路径）

| 动作 | 读 | 写 |
|------|----|----|
| 管理面改标签 / 启用 | MySQL 档案 | MySQL + 更新 `agent:idx:{ns}:{env}` / session 投影 |
| 注册 / 心跳 / 断开 | 注册时读一次档案 | 内存连接 + Redis session |
| 选 Agent | **只 Redis** | TryIncrRunning |
| 下发 | Presence | ACK 槽；**含 Secret 则须已密封**；成功后 L5 写 Task |
| Confirm / 结果 | — | MySQL Task；Occupancy DECR（终态时） |
| 列表页「在不在线」 | Presence overlay 到档案 | — |

**热路径（选人 + 投递）零 MySQL。** 冷路径（CRUD、任务落库、审计）零 Redis 运行语义。

---

## 6. 主路径（穿过各层）

### 6.1 注册（L2）

```text
Agent 拨 Gateway（生产必须 TLS）
  帧内带 proto_ver（整数）；拒绝 CheckOrigin=*
  L2 低于 min_agent_proto 或高于 max → 拒绝 PROTO_TOO_OLD / PROTO_UNSUPPORTED，不 Put
  L2 用 Inventory 验 id/key/namespace；**disabled 仍允许注册**（in-flight Dump 附着），Select 永不选中；删除 → INV_NOT_FOUND
  L2 持 agent_id 分布式锁
  L2 若已有旧连接：关连接（fencing）
  L2 持有 Connection（记下 epoch）
  L2 订 NATS `cmd.{agent_id}`（仅持有者；跨副本 Fabric）
  L2 Presence.Put(session)  epoch++  （含 node_id、proto_ver）
```

心跳：`Touch`；键丢失且本机仍有连接 → 再 Put。不写 MySQL，不上总线。

断开：退订、Del（仅 epoch 仍匹配时）。换节点 = 新 Put 更高 epoch，旧节点写出失败则关连接。

### 6.2 跑任务（L5 → L4 → L3 → L2）

```text
L5  CAS 本任务进入本轮调度（失败则返回，不占槽）
    展开 Secret；密封
L4  按候选逐个 TryIncr，直到成功或名单用尽（v1 序 = RR）
L3  Dispatch(id, TASK_RUN)
      校验 session.namespace == task.namespace
      含未密封 Secret 且目标非本节点 → DISPATCH_UNSEALED_FORBIDDEN
      本节点有连接且 epoch 匹配 → 进程内 Write WS
      否则走 Fabric，等 ACK
    明确 Write 失败 → DECR，可试其余候选
    ack_timeout → 不 DECR、不换人（§6.6）
L5  ACK 成功 → 持久化已下发
L1  Confirm → 运行中
L1  Result  → 终态 + DECR
```

指定 Agent：仍 **必须** TryIncr；失败则 queued（wait_reason=occupancy）或 `fail_if_busy`，不得硬下发。取消见 §6.7。指定运行仍校验同空间 + enabled + session。

### 6.3 Fabric：跨副本怎么送到「那一根 WS」（不是任务队列）

WebSocket 只活在 **某一个 Gateway 进程的内存里**。`Dispatch()` 是 Go 接口，底下分两条路：

```text
session.node_id == 本进程
    → Gateway.Write()          内部函数，不走网络、不走 API、不走 NATS
session.node_id == 别的副本
    → Fabric                   只做「找到持有者并代写」，一次请求一次 ACK
```

编排、选人、排队 **都不** 经过 Fabric。同进程部署、Agent 连在本机时，整条下发就是普通函数调用。

#### 为什么不能「走对外 API / 随便打一个内部 HTTP」

API 入口有负载均衡。Dispatch 必须打到 **持有那根 WS 的那一个副本**，打到邻居等于没连接。所以：

| 做法 | 行不行 | 原因 |
|------|--------|------|
| 本进程 `Write` | **主路径** | 无跨进程 |
| 对外 REST（过 Ingress / Service VIP） | **禁止** | 会被分到没有连接的副本 |
| NATS Core `cmd.{agent_id}` 仅持有者订阅 | **选定 Fabric** | 用订阅当定位器，不必维护副本 IP |
| 节点 RPC（session `advertise` 直打持有者） | **放弃** | 与总线二选一；见下 |
| NATS JetStream / QueueSubscribe / 持久化 | **禁止** | 那才是消息队列；与「无订阅者即失败」相反 |

#### 取舍：消息总线（选定）vs 节点 RPC（放弃）

跨副本只解决一件事：**把命令送到持有那根 WS 的进程**。L3 仍是 `Dispatch()`；**不是**「用队列下发任务」。产品只保留一种 Fabric，禁止 NATS + RPC 并列。

| | 节点 RPC | NATS Core（**选定**） |
|--|----------|----------------------|
| 语义 | 调持有者 `Write`，HTTP/gRPC 响应即 ACK | 持有者订 `cmd.{id}`，写出后回 ACK 槽 |
| 定位持有者 | session 必须带 `advertise`（Pod IP / headless），**禁止**走 VIP | 谁持连接谁订阅，发布端不用知道 IP |
| 依赖 | 新内部端口、副本间 mTLS、滚动时地址刷新 | 集群已有总线（S3 已落地） |
| 运维面 | 多一套副本互信与服务发现 | 与现网总线同一套 ACL / HA |
| 持有者不在 | 连接失败 / 超时 | 无订阅者，ACK 超时（同样失败） |
| 积压 | 没有 | **禁止** JetStream；Core 不存盘 |
| 正确性 | 与总线等价 | 同左 |

**选定 NATS 的理由（取舍，不是「以后再换」）：**

1. **难题是定位，不是排队。** 订阅模型把「谁持有 Agent」交给总线；RPC 还要维护 `advertise` + 滚动更新，多一块故障面。
2. **已落地。** S3 已是 NATS Core `cmd.{id}` + Redis ACK；再开 RPC 等于第二套投递路径。
3. **复杂度。** RPC 要内部端口、mTLS、advertise 与 Presence 同步；对本产品收益只是少一次总线跳，换不来正确性提升。
4. **禁止双路径。** 文档与代码均不得再写「成熟后整段换成节点 RPC」。要换等于另开项目重做 Fabric，不是演进项。

NATS 在这里必须是 **Core、每 Agent 一个 subject、恰好一个订阅者**。看起来像消息系统，做的是 request/reply 路由。ACK 用 Redis `BRPOP`（或等价一次回执），不是任务积压。

帧：body 上限（建议 1MiB）、读超时、单连接未确认写上限。Echo/任务共用。跨副本报文 **禁止** 含未密封 Secret。

### 6.4 没有任务队列，也没有广播

旧实现用总线 **`QueueSubscribe` 把 TaskRun/Cancel 发给所有 API 节点**，各节点再看自己有没有连接——那是广播碰运气，不是队列积压。

本设计 **定点投放**：已经知道 `agent_id`（以及 session 上的 `node_id`）。因此：

| 通道 | 还用吗 | 做什么 |
|------|--------|--------|
| `flow.agent.task_run` / `task_cancel` 广播 | **删除** | — |
| `flow.agent.heartbeat` 总线 | **删除** | 心跳只 Redis `Touch` |
| 本节点有连接 | **主路径** | 进程内 `Write`，返回值就是 ACK |
| Fabric（NATS `cmd.{id}`） | 仅 **跨副本** | 送到唯一持有者；无持有者 → 这一跳失败 |
| Redis `agent:dispatch:ack:{corr}` | 仅跨节点 ACK（若不用 NATS request-reply） | 一次投递回执，**不是** 任务队列 |

**下发通道不是队列：** 没有「命令进 NATS 等 Agent 来拉」。持有者不在 → ACK 超时 → **这一跳**失败。取消、Echo 与 Run 同一条 Dispatch 契约。

**容量等待不是 Fabric 积压：** Agent 忙不过来时，任务停在 MySQL 的 `queued`（§6.5）。

任务日志等其它模块仍可用自己的总线，与 Agent 下发无关。

### 6.5 容量限制与服务端等待（排队）

Agent 处理能力有限。限制在 **占槽**；挤在 **任务账本**，不在消息队列。

#### 三种「等」不要混

| 状态 | 在等什么 | 占槽 | 取消 |
|------|----------|------|------|
| **pending（等待处理）** | DAG 依赖 / 编排尚未领取 | 否 | 直接 `pending → canceled`，从未碰 Agent |
| **queued + 无 wait_reason** | 本请求内即将 Select（极短） | 否 | `queued → canceled` |
| **queued + wait_reason** | 容量 / 暂无 session / 环境暂停 | 否 | 同上，从等待队摘除 |
| waiting / pending_audit | 步骤自己的唤醒 / 审核 | 否 | 既有策略 |

流水线 **pending ≠ 容量排队**。依赖没齐的步骤不得因槽满去占 Agent。

#### 上限

```text
Agent.max_running     同时占槽数（默认 1；0=显式不限制）
env 等待深度          max_queued_per_env（默认 100，按 ns+env）
queued 等待时限       queue_wait_sec（默认 3600）
```

超出 `max_queued_per_env`：新领取失败 `QUEUE_FULL`（独立任务 API 返回该码；流水线该步 failed 或按 Job 策略 ignore）。**禁止无界积压。**

#### 槽满 / 暂无在线时

```text
L4 Select 失败
  SCHEDULE_OCCUPANCY_FULL  有在线，槽都满
  PRESENCE_NO_SESSION       该 env 当前无 session（Agent 都离线）
L5  不进入 scheduling
    Task 保持 queued
    wait_reason = occupancy | no_agent | env_paused
    occupancy / no_agent：queue_deadline = now + queue_wait_sec
    env_paused：queue_deadline = PauseEnv.until（不是 now+queue_wait_sec）
    写入等待索引（可选热）：ZADD agent:wait:{ns}:{env}  queued_at  task_id
    足迹 + LogInfo（空位 / 无 Agent / 环境暂停）
    流水线：不 MarkedFailed，Advance 结束本轮（与待审核类似，整单仍 running）
```

`PRESENCE_UNAVAILABLE`（Redis 故障）**不要**当成 no_agent 去排队空耗，应失败本跳或冻结（§8.3）。

#### 唤醒（有空位再定点投放）

有空位时再走 L4 Select + L3 Dispatch，仍然 **定点**，不是把积压广播出去。

触发：

1. **主路径**：任一 Task 占槽 DECR → `WakeQueued`：按 §4.5.2 **有界 Pop**（不是把排队一次性倒空）→ 每条自己 Select/TryIncr。
2. **Agent 上线**（Presence.Put）→ 同 env 有界 Wake（可按该 Agent 空槽数 Pop，每条仍 TryIncr）。
3. **PauseEnv `until` 到期**：打开环境 + Wake；`wait_reason=env_paused` **不得**走 `SCHEDULE_WAIT_TIMEOUT`。Wake 后若仍满槽/无人，改 `wait_reason=occupancy|no_agent` 并重写 `queue_deadline`。
4. **看门狗**：只补漏。`occupancy` / `no_agent` 到期 → `SCHEDULE_WAIT_TIMEOUT`。禁止全表 queued 并行 RunTask。

FIFO：同一 `ns+env` 按 `queued_at`。不按 Agent 排队——占槽前不知道最终是哪台。

Wake 时 Select 仍可能满（并发），则留在队头，等下一次 DECR。

#### 排队中取消

见 §6.7。queued 只 CAS + ZREM，不发帧。

#### 独立任务（非流水线）

`POST /tasks` 槽满：默认同样进入 queued 等待（API 返回任务，status=排队中，带 wait_reason）。客户端按足迹/SSE 看「等待空位」。若请求 `fail_if_busy=true` 则立即 `SCHEDULE_OCCUPANCY_FULL`。

同一流水线占用该 env 等待位超过 `max_queued_per_pipeline`（默认 20）→ 该步 `QUEUE_FULL`（防止一条流水线占满整个 env 的 100）。

#### 唤醒并发

`WakeQueued` **有界**：每进程同时 in-flight 的 `RunTask`（含等 ACK）不超过 `wake_inflight_max`（默认 8）。超出则留在队头。禁止每个 DECR 无界起 goroutine。Wake 仍一次只 Pop 能跑得动的条数，FIFO 不变。

---

### 6.6 Agent 随时上下线（执行归属）

调度必须同时吃下两种现实：**过一会儿又来了**，和 **再也不来了**。两者不能用同一条策略。

#### 行业怎么做（以及我们跟谁）

| 系统 | 进程还在、只断了控制面 | 进程死了再起来 | 执行真相 |
|------|------------------------|----------------|----------|
| GitHub Actions / GitLab Runner | 短等后 job 失败 | **不**把半截 job 续上 | 服务端 |
| Temporal | activity 超时后任意 worker 重试 | worker 不恢复 in-flight activity | 服务端 workflow |
| Kubernetes Job | 新 Pod **从头**跑 | checkpoint 是应用自己的事 | 控制面 |
| Jenkins Durable Task | 同进程可续跑 | 靠 agent 本地文件，易分脑 | 例外，不跟 |
| 本系统 | Dump 命中 → **附着** | Dump 空 → **回收 + 可选重下发** | L5 Task |

可靠性和实现成本都站在 Temporal / GitHub 这一边：**Worker 可抛弃，账本在服务端。**  
「Agent 本地记下任务、重启后续跑」看起来能扛闪断，实际会在回收/改派之后 **双跑**，而且 shell/docker 半截本来就不可恢复。本产品要续的业务状态，走已有 **有状态步骤**（短执行 + `output_params` 落在 Task + waiting 再调度），不要做进 Agent 内核。

#### 先分清：掉线的是连接，还是进程

```text
WS / Gateway 闪断，Agent 进程还在跑
  → 工作没丢，只是控制面看不见
  → 重连后 Dump 带上正在跑的 task_id → 附着

Agent 进程崩溃、机器重启、永不上线
  → 工作已丢（子进程通常一起死）
  → 同 agent_id 再注册但 Dump 为空 ≠ 还能续跑
  → 立刻回收，不要把剩余 grace 熬完
```

**禁止**把「同一 `agent_id` 又上线了」当成执行还在。必须看 Dump。

#### 按 Task 态决定等谁、等多久

| 断线时 Task 态 | 等谁 | 等多久 | 回来了怎么办 | 再不来怎么办 |
|----------------|------|--------|--------------|--------------|
| pending / queued | **任意** 该 env 的 Agent | `queue_wait_sec` | Put / DECR → Wake，重新 Select | `SCHEDULE_WAIT_TIMEOUT` |
| scheduling + **write_fail** | 不粘 | 本跳结束 | 可再选或 queued | 本进程确认没写出 |
| scheduling / dispatched + **ack_timeout** | **原 Agent** | Confirm TTL | Dump/Confirm 命中 → 附着 | 当 maybe-delivered；**禁止**换人，超时 `CONFIRM_TIMEOUT` / `DISPATCH_ACK_TIMEOUT` |
| dispatched（已 ACK，未 Confirm） | **原 Agent** | Confirm TTL 15s | Dump/Confirm 命中 → 附着 | `CONFIRM_TIMEOUT`；**禁止**改派 |
| running | **原 Agent** | `offline_reclaim_grace_sec`（默认 120s） | Dump 含该 id → 附着 | 未重连：`AGENT_OFFLINE_ACTIVE`；已重连 Dump 不含：`AGENT_EXEC_LOST`（不等完 grace） |

已开工（dispatched/running）粘原 Agent，是为了不变量 6：宁可空等两分钟，也不让第二台同时跑同一个 `task_id`。这段时间该 Agent 的槽仍被占着，**别的 Agent 照样可以接其它 queued 任务**。

未开工（queued）**不**粘某台机器——那台可能永不上线。谁先有空位谁跑。

#### 重连协议（L1 契约，不是调试）

注册成功、`Presence.Put` 之后，Agent **立刻**按这个顺序说话：

```text
1. 先冲刷上行重试队列（Confirm / Result / 日志）   // 结局优先于对账
2. Dump { epoch, task_ids[] }                      // 当前进程里还在跑的
3. 之后才是普通心跳
```

L5 `Reconcile(agent_id, dump)`：

```text
对该 Agent 名下所有占槽 Task（scheduling 已占槽 / dispatched / running）：
    dump 含 task_id
    cancel_requested → 按 mode 走 §6.7.2（TERM 或立刻 KILL）+ Result
    否则附着（清离线时钟，足迹 hop=reattach）
  dump 不含
    cancel_requested → CAS canceled + DECR（执行已不在）
    否则 CAS 回收 AGENT_EXEC_LOST
Put 后 reconnect_dump_timeout_sec 仍无 Dump → 视为 dump=[]
已终态的 Task 若又来 Result/Confirm → 忽略，足迹 AGENT_STALE_RESULT，不改终态
```

Gateway 滚动导致的集体重连：进程还在，Dump 命中，任务不失败。这是 grace 存在的唯一正当理由。

#### 回收之后：统一从服务端再跑

```text
回收 CAS 成功
  → DECR + WakeQueued
  → 若 Job.max_retry 未用尽：Reset → queued（不指定原 Agent）
  → 若已用尽或独立任务无重试：保持 failed，等人重跑 / checkpoint
```

这是 **新的一次 `TASK_RUN`**，可以换 Agent，Secret 重新密封。不是把旧进程从磁盘唤醒。

Agent 重启后 **禁止**自己把上次的 `task_id` 再执行一遍。没有新的 `TASK_RUN` 就 idle。若 Recycle 已完成而旧进程还活着（少见：只杀了父进程），Dump/迟到 Result 走 ABORT / `AGENT_STALE_RESULT`。

#### 插件要「续跑」走哪条路

| 需求 | 做法 |
|------|------|
| 脚本/镜像构建挂了重来 | 平台回收 + `max_retry` 或人工重跑（**新执行**） |
| 批次/工单/cursor 要跨 Agent 活下来 | **有状态步骤**：每次短跑，状态写在 Task `output_params`，waiting 后再调度 |
| 控制面闪断但构建还在同一台跑 | Dump 附着（本节），不是插件协议 |

#### max_retry 吃哪些失败

| 种类 | 计 retry | 说明 |
|------|----------|------|
| 插件失败（exit 1 等） | 是 | 已有 Job.max_retry |
| `AGENT_OFFLINE_ACTIVE` / `AGENT_EXEC_LOST` / `AGENT_DELETED` | 是 | 已开工后基建失败，换人再跑 |
| ack_timeout（maybe） | 否 | 不是新 attempt，仍粘原 Agent |
| 用户取消 / `cancel_requested` 收口 | 否 | 终态 canceled，不重试 |
| 槽满 / no_agent 等待 | 否 | 未开工 |
| `QUEUE_FULL` / `SCHEDULE_WAIT_TIMEOUT` | 否 | 未开工即失败 |

#### 和 §6.5 的衔接

- `wait_reason=no_agent`：还没选中任何人，Agent 上线 Wake **一条** FIFO，不是把积压广播出去。
- `wait_reason=occupancy`：有人在线但槽满；其中部分槽可能正被「离线但仍 running」或 ack_timeout 占着——这是故意的，避免超卖。
- Redis 故障：仍冻结屠宰（§8.3），不要把全体当成永不上线。

---

### 6.7 取消：优雅关闭（默认）与强制杀死

对照 Kubernetes 删 Pod：先 SIGTERM，等 `terminationGracePeriodSeconds`（默认 30s），再 SIGKILL。本系统同一套时钟，分两层：

| | Kubernetes | 本系统 |
|--|-----------|--------|
| 开始删 | `deletionTimestamp` | `cancel_requested_at`（先落账） |
| 优雅信号 | SIGTERM → 容器 PID 1 | SIGTERM → **任务进程组**；Docker/K8s 插件再透传到容器/Pod |
| 宽限 | `terminationGracePeriodSeconds` 默认 30 | `termination_grace_sec` 默认 **30** |
| 到期 | SIGKILL | SIGKILL 进程组 + 插件 `kill`（`docker kill` / 强制删 Pod） |
| 强制删 | `--grace-period=0 --force` | 取消 `mode=force` |
| kubelet 重启收尸 | 按 Pod 继续停 | Agent 启动按 reap 账本清残留，**不续跑** |

现状缺口（实现时改掉）：Cancel 对进程组直接 SIGKILL、无 TERM 宽限；`docker run` 无稳定 name/label、脚本无 trap，杀 CLI 可能留下容器。

#### 6.7.1 控制面（先落账）

```text
取消（默认 graceful）
  1. CAS 写 cancel_requested_at、cancel_mode=graceful
     cancel_deadline = now + termination_grace_sec + cancel_slack_sec
     （slack 默认 15s：Dispatch ACK + Result 回传）
  2. pending / queued → 立刻 canceled；ZREM；不发帧
     占槽态 → L3 kind=cancel, mode=graceful, grace_sec
  3. Agent 在线且 cancel ACK → L1 进入 terminating（§6.7.2）
  4. Agent 离线 / cancel ack_timeout
     → 意图保留；重连 Dump 命中则 ABORT（仍先 TERM 再 KILL）
     → cancel_deadline 到仍无 Result：再发 force；仍无则 CAS canceled + DECR
        残留进程/容器等 Agent 回来 reap（§6.7.4）

强制取消
  已是 cancel_requested 则把 mode 升为 force，立刻再 Dispatch cancel mode=force
  未先点「取消」也允许（运维），须二次确认
  离线强制：仍 CAS canceled（账本先结）；机器上的进程等 reap
```

UI：占槽态显示「取消中」（catalog 派生，不是新 status）。  
**取消**：默认按钮。  
**强制取消**：危险按钮；任务已终态时 disabled，原因「任务已结束」。正在取消中可点，用于 TERM 没停。禁止静默 disabled。

流水线取消整单：未开工步骤直接 canceled；已开工步骤逐个 graceful。整单「强制取消」对仍占槽步骤发 force。

禁止：L3 失败就丢掉取消意图。

#### 6.7.2 L1 停进程（进程组 + Wait）

每个任务：

```text
exec.Command + SysProcAttr.Setpgid=true     // 生产强制
pgid = 子进程 PID
reap 账本写入 {task_id, pgid, containers[], started_at}
```

收到 `cancel graceful`：

```text
1. SIGTERM  → 进程组  kill(-pgid, SIGTERM)     // 负 PID
2. 插件 Cancel(graceful, grace_sec)            // Docker/K8s 必须自己停负载
3. 等待 min(grace_sec, 进程退出) 且 Wait()
4. 仍活着 → SIGKILL → kill(-pgid, SIGKILL)
5. 插件 Cancel(force)
6. Wait() 直到收尸；从 reap 账本删除
7. 清 workspace；Result canceled（约定退出码）上报
```

`force`：跳过 1–3，从 SIGKILL 起。

**僵尸**：只 Kill 不 Wait 会变僵尸。`Wait()` 是契约。进程组杀光后，父进程（Agent）仍要 Wait 自己的那一个 `cmd`。  
**逃逸进程**：子进程自己 `setpgid` 会离开组——禁止任务脚本这么做；Docker 守护进程不在组内，所以必须插件 Cancel，不能只杀组。

`CommandContext` 超时走同一条 TERM→KILL，不要再走「context 一取消就 SIGKILL」。

#### 6.7.3 插件如何把信号透进去

进程组 TERM 只能打到 **宿主机上的包装进程**（`/bin/sh`、`docker` CLI）。容器/Pod 在 daemon 里，必须插件显式停。

**docker_runner（必须）**

```text
docker run
  --name devops-<task_id 截断规则>
  --label devops.task_id=<id>
  --label devops.agent_id=<id>
  --init                         // PID 1 能转 SIGTERM（否则镜像 PID1 是 shell 常 Ign）
  不要把「杀 docker CLI」当成停容器

graceful:  docker stop -t <grace_sec>  <name>     // 对 PID1 SIGTERM，到期 SIGKILL
force:     docker kill <name> && docker rm -f <name>
reap:      docker ps -aq -f label=devops.agent_id=... 全部 rm -f
```

`docker_runner.sh` 须 `trap` SIGTERM/SIGINT：转 `docker stop`，再退出。Agent 杀进程组时 trap 才能跑；trap 失败仍靠 Agent 按 label `stop/kill`。

**k8s_runner**：graceful = Delete Pod `gracePeriodSeconds=grace_sec`；force = `gracePeriodSeconds=0`。按 label `task_id` 查找，禁止只杀 kubectl。

**普通脚本**：进程组 TERM 即够；脚本应处理 SIGTERM 做清理。不处理则 30s 后被 KILL。

插件接口（L1）：

```text
TaskRunner.Cancel(taskID, mode graceful|force, grace time.Duration) error
未实现时：仅进程组信号（脚本类）
Docker/K8s：必须实现，否则视为设计不合格
```

#### 6.7.4 重启后干净（reap 账本）

这不是续跑账本。Agent **启动、Register 之前**：

```text
读本地 reap 目录
  对每条记录：SIGKILL -pgid（进程还在则杀）
  docker rm -f 按 name/label
  k8s 强制删仍挂着的 Pod
  Wait / 忽略 ESRCH
  删记录、清对应 workspace
然后才接受 TASK_RUN / 发 Dump
```

Dump 为空（新进程没在跑）。服务端按 §6.6 EXEC_LOST 回收业务任务。reap 只保证 **机器上不留容器和孤儿进程**。

崩溃瞬间来不及写盘的残留：启动时仍按 label 扫本 Agent 的容器/Pod（`devops.agent_id`）。进程组无 label，只能扫账本里的 pgid；没入账的孤儿靠下次主机重启。因此 **启动任务后立刻写 reap 账本**（在 Confirm 之前）。

#### 6.7.5 时钟对齐

```text
termination_grace_sec     30    L1 TERM→KILL（= k8s 默认）
cancel_slack_sec          15    控制面等 Result
cancel_deadline           = grace + slack
Agent Drain 对每个 in-flight 任务复用同一套 TERM→KILL；
  agent_drain_timeout_sec ≥ grace + slack（默认 60）
```

任务级可覆盖 `termination_grace_sec`（Job/Task 字段，上限如 300s，防止无限优雅）。catalog 下发默认与上限说明。

#### 6.7.6 协议

```text
kind=cancel
  task_id
  mode: graceful | force
  grace_sec: int   // graceful 必填，默认 30；force 忽略
```

Agent 回 Cancel ACK = **已经开始停**，不是已经停完。真正结案仍是 Result。重复 cancel：graceful 已在 terminating 则忽略；force 升级为立刻 KILL。

---

### 6.8 Agent Drain（与 Gateway Drain 对称）

Agent 进程退出（升级、systemd stop）必须走 Drain，禁止把杀进程当常规运维。

```text
Agent 收到 SIGTERM / 管理 Drain
  → 上行帧 kind=drain
  → Presence session.draining = 1
  → 拒绝新 TASK_RUN，明确回执 AGENT_DRAINING（write_fail，不是 ack_timeout）
  → 对每个 executing：**同一套** TERM → grace → KILL（§6.7.2），不是无限等跑完
  → 冲刷 Result / 日志
  → reap 账本清空后 Dump 为空
  → 断 WS、Del session
```

`agent_drain_timeout_sec`（默认 60）是所有 in-flight 停完的总预算，须 ≥ `termination_grace_sec + cancel_slack_sec`。超时仍活着的 force KILL。崩溃未走 Drain → §6.6 + 下次启动 reap。

### 6.9 协议版本

握手带 `proto_ver`。服务端 `min_agent_proto` / `max_agent_proto`（配置，catalog 可下发当前区间说明）。过低拒绝注册，避免新旧帧混跑。升级顺序：先发兼容的服务端，再滚 Agent。

### 6.10 L1 清理

任务离开 executing / terminating（Result / CANCEL / ABORT / Drain）：**Wait 收尸** → 插件收口容器/Pod → 删 reap 记录 → 删 workspace。Secret 不落盘。上行重试队列禁止明文 Secret。残留磁盘与 reap 账本 **不是** 续跑依据。

此处 **workspace** = 单 Task 的 WorkDir。Pipeline 级本机共享目录 `shared/<pipelineTaskId>` 不随单 Task 结束删除，而绑定 run 生命周期与 **workspace 亲和锚点 Agent**；跨步骤同盘正确性见 [`../pipeline/WORKSPACE_AFFINITY_DESIGN.md`](../pipeline/WORKSPACE_AFFINITY_DESIGN.md)。

---

## 7. 包与接口（实现切分）

```text
flow/agent/inventory    档案 CRUD（MySQL）
flow/agent/presence      Session / env / occupancy
flow/agent/gateway       Connection + 注册 / 心跳 / 上行分发（Agent Gateway 进程）
flow/agent_metric        Agent 运行实例指标（上报入库；不是 GW 主机指标）
flow/agent/dispatch      Dispatcher + Fabric
flow/agent/dispatch      Dispatcher + Fabric
flow/scheduler          只依赖 presence（已有模块收口为纯 L4）
flow/task               L5 状态机（已有）
```

对外只留窄接口（**S1 已实现 Presence 的 session 子集**；`TryIncrRunning` / 排队 / PauseEnv 在 S2–S4 接到同一 `Presence` 接口，禁止另起一套 Redis 语义）：

```go
// Inventory 冷档案
type Inventory interface {
    Create / Update / Delete / Get / List   // List 给管理面，不给调度
}

// Presence 热运行视图
type Presence interface {
    Put(session) error
    Touch(agentID) error
    Del(agentID) error
    Get(agentID) (*Session, error)            // 无键=离线；**命令失败必须返回 error，禁止当离线**
    Candidates(ns, env string) []string
    TryIncrRunning(agentID string) (int, error) // max 只读 session；满则 error OCCUPANCY
    DecrRunning(agentID) error              // DECR 后由 L5 WakeQueued
    EnqueueWait(ns, env, taskID string, at time.Time) error
    PopWait(ns, env string) (taskID string, error) // FIFO；可空
    PauseEnv(ns, env string, until time.Time) error
    SetDraining(agentID string, on bool) error  // Agent Drain；Select 跳过
    GC(ctx) error
    Healthy(ctx) error                       // 看门狗探测 Presence
}

// Gateway 本进程连接
type Gateway interface {
    Register(ws, creds) error
    Write(agentID, frame) error
    Close(agentID) error                     // Kick：关连接 + Del session
    Drain(on bool) error
    Has(agentID) bool
    Self() NodeSnapshot
}

// Dispatcher 投递
type Dispatcher interface {
    Dispatch(ctx, agentID, Command) (Outcome, error)
    // Outcome: Acked | WriteFail | AckTimeout | NoSession | Stale
    // kind = run|cancel|echo|abort；cancel 带 mode=graceful|force
}

// Scheduler 选人
type Scheduler interface {
    Select(ctx, SelectRequest) (agentID string, error)
    Explain(ctx, SelectRequest) (*ExplainResult, error) // 只读
}

// Orchestration 编排（已有 task 模块收口）
type Orchestration interface {
    RunTask(ctx, *Task) (*Task, error)
    Reconcile(ctx, agentID string, dump []string) error // 重连 Dump；不是 Presence 的职责
}
```

L5 只编排上述接口，不再出现 `node_name`、总线 topic、连接 map。`Reconcile` 不走进 L4。

---

## 8. 故障域与可用性

本面 **不追求**「Agent 断线期间命令在总线里等着重连」。明确 Write 失败 = 这次没送到。`ack_timeout` 见 §6.6，不是「没送到」。已开工任务的断线见 Dump 附着或回收，不是 Fabric 持久化。可用性靠依赖 HA、Gateway/Agent Drain、以及服务端账本。

### 8.1 依赖

| 依赖 | 不可用时 | 要求 |
|------|----------|------|
| Redis | 调度 / 远程 ACK / 在线判断停止；本机已有连接仍可本节点直写（session 读失败则 Dispatch 失败） | 生产 Sentinel 或 Cluster |
| NATS | 仅远程投递失败；本节点快路径仍可用 | ACL；核心不持久是预期 |
| MySQL | L5 落账 / 注册鉴权失败 | 与现网一致 |
| 单 Gateway | 该节点连接全断，Agent 换节点重连；**明确 Write 失败**的 RunTask 可再选；ack_timeout / 已 running 走 Dump（§6.6） | 滚动必须 Drain |

### 8.2 滚动

Drain → 连接归零或超时 Kick → 停进程。不 Drain 会在滚动窗口出现批量 `DISPATCH_ACK_TIMEOUT`，属操作错误不是丢消息 bug。

### 8.3 看门狗与 Redis

| Redis 状况 | 离线回收 |
|------------|----------|
| 命令 error | **冻结** `AGENT_OFFLINE_ACTIVE` |
| flush 后可读、键空 | Gateway 下次 Touch **再 Put**；有连接则再 Dump；grace 内不回收 |
| 确无连接且无 session | grace 后 `AGENT_OFFLINE_ACTIVE`；一旦重连以 Dump 为准 |

Confirm / 执行超时仍走 MySQL 时钟，不依赖 Redis。

### 8.4 SLO（v1 目标，用于告警不是营销）

| 指标 | 目标 |
|------|------|
| `dispatch_ack_ms` p99 本节点 | < 200ms |
| `dispatch_ack_ms` p99 Fabric | < 2s（含 5s 超时预算） |
| Presence error 持续 | 分页告警；冻结屠宰 |
| `OCCUPANCY_DRIFT` | 告警 |

`RunTask` 同步等 ACK 最多 5s。Wake 并发由 `wake_inflight_max` 封顶，不要把阻塞当 Fabric 故障。

### 8.5 Gateway 连接再均衡（人工已落地；周期器仍延后）

**看板 + `POST /agent/gateway/rebalance` 已落地。** 扩容后新副本空、旧副本挤，是 sticky WebSocket 的预期，不是 L4 调度 bug。周转 = **现有 Kick + Dump**。禁止把已删除的入场拒绝（`CheckBalance` / Redis 连接计数）加回来。周期器 / live GW lease 仍按 §19 延后。

#### 8.5.1 问题

连接钉在某一个 Gateway **进程内存**（§4.4 Connection）。Agent 只在 Register / Kick / 读失败 时重新拨入口。Dispatch 靠 `session.node_id` 找持有者，L4 选的是 Agent 不是 Gateway。因此再均衡动的是 **L2 连接附着**，不是换执行人、不改 Task。

| 发生了什么 | 结果 | 对不对症 |
|------------|------|----------|
| 新扩一台 GW | 入口有了，已在线 Agent **不会**自己搬家 | 再均衡（本节） |
| 这台 GW 要停 | 必须拒新注册、排空 | **Drain**（§8.2），不是再均衡 |
| 旧 GW 崩溃/未 Drain 重启 | 连接全断，Agent 重连，可能再分布 | Drain/崩溃的副作用 |
| 注册时按「本机连接数」拒绝 | 空节点接不到已在线的人；计数一漂就把 Agent 挡在门外 | **已删，禁止加回** |

#### 8.5.2 组合现有机制（不新增原语）

不新写「迁移动作」。一条空闲连接的周转 = 已有 Kick + 已有重连契约：

```text
挑选空闲 agent_id                         // 谓词见 8.5.3
  → Kick = Gateway.Close / Dispatch kind=kick
     关 WS + Presence.Del（epoch 匹配）+ gone     // §13.2 / §20.7
  → 窗口内：无 session → L4 选不中（空闲本就无占槽）
  → Agent 读失败，重拨入口
  → Register → Put epoch++（清 gone；node_id 可能变）
  → Dump { epoch, task_ids[] }                   // §6.6，空闲则为 []
  → L5 Reconcile：[] 无事；若误踢了忙连接且 Dump 命中 → 附着
     （不变量 7：禁止当成改派）
```

| 原则 | 挂钩 |
|------|------|
| Kick 一次完成 | 禁止只 Del Redis 留 WS（分裂脑，§13.2） |
| 不指定目标副本 | 产品不「迁到 gw-B」；不写 `advertise` 指挥下一跳 |
| 观察面 = Presence 投影 | `GET /agent/gateway/board`；禁止 `devops_nodes`、`local_ws` 当集群真相、禁止 `agent:balance:*` |
| 误踢的安全网是 Dump | 同「只杀 WS、进程还在」（§18 附着）；busy 默认不踢，避免无谓进入 Confirm/grace 窗口 |

跨节点 Kick 已有：本节点不必持有那条 WS。再均衡控制器跑在任一副本即可。

#### 8.5.3 空闲谓词（忙的走 Drain）

**空闲**（可以踢）须同时成立：

1. Presence occupancy / `running == 0`（§4.5：槽绑定 Task 占槽态，不是「在线」）。
2. 该 `agent_id` 名下 **没有** 占槽 Task（`scheduling` 已占槽 / `dispatched` / `running`）。
3. `session.draining=0`（Agent Drain 中的交给 §6.8）。
4. 所在 Gateway **serving**（正在 Drain 的副本上的连接由 Drain 排空，再均衡不去抢）。

`ack_timeout` **不** DECR（§4.5），占槽仍在 → 不是空闲。这是不变量 7 的 maybe-delivered：再均衡不得把 maybe 窗口里的人踢去「换个更好的 GW」。

occupancy 与 Task 计数不一致 → **跳过**，走 `RepairOccupancy`，不要在漂移上 Kick。

忙连接需要腾空某台 GW：用 Drain，不要把再均衡当成缩容。

#### 8.5.4 观察与挑选（看板看不到别人的空副本）

`GET /agent/gateway/board` 按 `session.node_id` 分组；**其它空节点不出现**，只有本进程无连接时带 `is_self`。因此：

```text
禁止：skew = max(seen) - min(seen)
      若全集群连接都在 A、B 为空且 B 不在 seen 里 → min=max=|A|，skew=0，永远不踢
```

**人工（v2 默认）：** 操作者看见倾斜（或新副本 `is_self` 为空）→ 从 **最胖的 seen 节点** 踢空闲，每批 `rebalance_batch_k`（默认 1）。不要求看板列出空 B。踢完靠入口把重连放到别的副本。

**周期器（默认关）：** 没有「活着的 Gateway 集合」就 **禁止** 用 seen 的 min 当瘦侧。可选、仍不是档案：serving GW 对自己打一条短 lease `agent:gw:{node_id}`（TTL=`session_lease_sec`，Drain 则停 Touch）。分母 = live GW；目标 = ceil(总空闲连接 / live 数)。这是进程 Presence，禁止 CRUD、禁止当主机监控。

```text
从最胖 serving 节点取空闲 Agent
本批最多 k 个；同一 agent_id 距上次 Kick / connected_at 冷却 rebalance_cooldown_sec
Kick 一个 → 等它再次出现在 board（新或旧 node_id）再踢下一个（人工 API 一批内顺序 Kick，不等重连）
一批内禁止踢光某 env 的全部空闲（≥2 个空闲时至少留 1；仅 1 个空闲仍可踢）
```

**max_age（可选，同一执行器）：** `rebalance_max_age_sec>0` 且 `connected_at` 超龄且空闲 → 纳入候选。解决「哈希粘死、扩容后永远不挪」。仍禁止踢忙连接。

#### 8.5.5 和 Drain / 入场拒绝的边界

| | Drain Gateway | 再均衡 Kick | 入场拒绝（禁止） |
|--|----------------|-------------|------------------|
| 目的 | 这台要停 | 集群还在，摊连接 | 防止某台「太满」 |
| 新注册 | `GW_DRAINING` | 照常接 | 计数超限就失败 |
| 已有连接 | 等到空或超时 Kick 剩余 | 只 Kick **空闲** | 不动已有连接 |
| 任务 | 已 running 仍 Write；超时才 Kick | 空闲无任务；误踢则 Dump 附着 | 无 |
| 数据 | 本进程标志 | Presence 投影 + 现有 Kick | Redis 计数（已删） |

滚动发版继续走 Drain（§8.2 / §14）。再均衡失败（踢完 `node_id` 不变）先查入口，不要加 Register 拒绝。

#### 8.5.6 入口必须允许换节点

§15 稳态可以「入口按 `agent_id` 哈希」——那是为了连接局部性，**不是**自动摊连接。永久哈希下 Kick 后仍打回同一副本，周转无效。

再均衡前置（先改入口，再开 Kick）：

- 入口 random / least-conn / 短 TTL 哈希；或
- 握手带一次性 nonce / `x-rebalance-gen`，只打散被 Kick 的下一次拨号，稳态仍可按 `agent_id` 哈希。

控制面不在 Register 里挑 `node_id`。

#### 8.5.7 触发

| 方式 | 谁 | 何时 |
|------|-----|------|
| 人工 | 看板 / `POST /agent/gateway/rebalance`（`flow.agent:manage`） | 看到倾斜、扩容后；支持 `dry_run` |
| 周期 | 控制面小环（单 leader 或锁） | **未落地**；有 live GW 集合且持续超目标 |
| 禁止 | Register / TryIncr / Dispatch 热路径 | 任何「本机满了就 503」 |

配置：`rebalance_batch_k`（默认 1）、`rebalance_cooldown_sec`（默认 300）、`rebalance_max_age_sec`（默认 0=关）。接口形态：带空闲谓词的 Kick，不是 `Migrate(agent, to_node)`。

#### 8.5.8 验收（落地才测，现在不准做、不准列入 §18 v1 清单）

- 两台 GW，全部空闲 Agent 在 A；Kick 后 board 上出现 B（入口非永久哈希）。
- 忙连接被跳过；running 不 `AGENT_EXEC_LOST`；queued 不因小批量 Kick 打成 `SCHEDULE_WAIT_TIMEOUT`。
- 误 Kick 忙连接：Dump 命中则附着，任务不换 Agent；窗口内按 §6.6 时钟，禁止改派。
- 数字只来自 Presence；不写 MySQL 在线字段、不写 balance key、不写 `devops_nodes`。
- Drain 中的 GW：不从它上面「再均衡踢人」（那是 Drain 自己的 Kick）；也不把它当瘦侧目标（它在拒新注册）。
- 周期器在只有一台 seen、且无 live GW 集合时 **不踢**（避免把「全在 A」当成已均衡或当成该踢光）。

---

## 9. 安全

### 9.1 威胁（必须挡）

| 威胁 | 控制 |
|------|------|
| 偷订 `cmd.{id}` 拿走任务/Secret | NATS 仅内网；账号 ACL 仅 Gateway 可 subscribe |
| 明文 Secret 进总线 | 不变量 4；未密封禁跨节点 |
| 伪造 Agent 抢 session 接任务 | TLS + key；`agent_id` 锁 + epoch fencing |
| 跨空间调度 / 指定 Agent | idx 带 ns；Dispatch 校验 `session.namespace`；指定运行同校验 |
| 运维 API 误用/越权 | `agent.ops`；Kick/Drain/Echo/Dump/Explain 均带空间；审计操作者 |
| 足迹/日志泄密 | trace **禁止** 入参明文、JWE、Agent Key |
| WS 慢速/超大帧 | body 上限、读超时、压缩后仍计上限 |
| Origin 绕过 | 生产禁止 `CheckOrigin: true`；Agent 不是浏览器，可固定拒绝浏览器 Origin |

### 9.2 认证

- 注册：TLS + AgentId + AgentKey（解密比对）；失败不泄漏「id 是否存在」以外的细节（可统一 unauthorized）。
- 连接绑定：帧内不得改 agent_id。
- Key 禁止打日志。

### 9.3 运维面

Dump / Echo / 指定 Agent / 重投 = 高权限。指定 Agent 等于把已展开 Secret 打到那台机器，必须审计。

---

## 10. 失败归哪一层

每层失败必须带 **稳定错误码**（UI / 日志 / 告警同一份，catalog 下发中文）。禁止只返回一层模糊的 InternalError。

| 错误码 | 层 | 含义 | 自动处理 |
|--------|------|------|----------|
| `INV_NOT_FOUND` / `INV_KEY_MISMATCH` | Inventory / L2 | 档案或凭证 | 拒绝注册 |
| `INV_DISABLED` | Inventory / L4 | 已停用 | **不选人**；仍可注册以附着 in-flight |
| `ENV_PAUSED` | L4 | PauseEnv 未到期 | queued 等到 `until` 再 Wake |
| `PRESENCE_NO_SESSION` | L4 | 该 env 无在线 session | queued 等待（wait_reason=no_agent） |
| `SCHEDULE_NO_CANDIDATE` | L4 | 索引里没有任何 Agent（未配置该 env） | 立即 failed，不排队 |
| `SCHEDULE_OCCUPANCY_FULL` | L4 | 在线均满槽 | L5 queued 等待（wait_reason=occupancy） |
| `QUEUE_FULL` | L5 | 该 env 等待深度超限 | 拒绝新排队；本步失败 |
| `SCHEDULE_WAIT_TIMEOUT` | L5 | occupancy / no_agent 等到 `queue_deadline` | failed；**不含** env_paused（until 到期是 Wake） |
| `DISPATCH_NO_SESSION` | L3 | 选中后会话消失 | 明确未写出：DECR，可再选 |
| `DISPATCH_WRITE_FAIL` | L2 / L3 | 本进程 Write 报错 | 同上 |
| `DISPATCH_ACK_TIMEOUT` | L3 | Fabric 回执丢失（maybe） | **不** DECR、**不** 换人；粘到 Confirm/Dump |
| `DISPATCH_STALE_NODE` | L3 | session 与持有者 / epoch 不一致 | 按 maybe；等重连 Dump |
| `DISPATCH_UNSEALED_FORBIDDEN` | L3 | 未密封 Secret 禁止上 Fabric | 不标已下发 |
| `DISPATCH_NS_MISMATCH` | L3 | 任务空间 ≠ session.namespace | 拒绝 |
| `PRESENCE_UNAVAILABLE` | Presence | Redis 命令失败 | 不推断离线；冻结屠宰 |
| `CONFIRM_TIMEOUT` | L5 | 有 ACK 无 Confirm 且未附着 | 已下发超时 → 失败 + DECR；禁止改派 |
| `AGENT_OFFLINE_ACTIVE` | L5 | running 且 grace 内未重连 | 回收；可 `max_retry` 再 queued |
| `AGENT_EXEC_LOST` | L5 | 已重连但 Dump 无该 task | 立刻回收，不等完 grace |
| `AGENT_STALE_RESULT` | L5 | 终态后又收到 Confirm/Result | 忽略，不改账本 |
| `AGENT_ABORT` | L1 ← L5 | Reconcile / 取消意图要求停掉本地跑 | Agent 停工 → idle |
| `AGENT_DRAINING` | L1 | Agent 正在排空，拒新 TASK_RUN | Select 已跳过；不占新槽 |
| `AGENT_DELETED` | L5 | 档案删除，名下占槽立刻回收 | 不可附着；可 max_retry 换人 |
| `PROTO_TOO_OLD` / `PROTO_UNSUPPORTED` | L2 | 协议版本不在区间 | 拒绝注册 |
| `CANCEL_REQUESTED` | L5 | 优雅取消已落账 | L1 TERM，等 grace |
| `CANCEL_FORCE` | L5 | 强制取消 | L1 立刻 SIGKILL |
| `CANCEL_GRACE_EXPIRED` | L5 | 宽限到仍无 Result | 再发 force；仍无则 CAS canceled |
| `OCCUPANCY_DRIFT` | L5 看门狗 | Redis 槽位 ≠ 占槽 Task 数 | 用 Task 回写 Redis |
| `GW_DRAINING` | L2 | Gateway 正在排空 | Agent 换节点重连 |
| `FSM_ILLEGAL` | 各机 | 非法状态迁移 | 拒绝；不改状态 |

Agent 对 `task_id` **幂等**：同一任务重复 `TASK_RUN` 不跑第二份。这是 L1 契约，支撑 L3 at-least-once。

---

## 11. 可观测性（与分层同级）

原则：**人排错先看 Task 足迹，再看结构化日志，最后才 redis-cli / 上机器。** 关联 ID 从 L5 贯穿到 L1，缺一层算设计失败。

### 11.1 关联 ID

| ID | 谁生成 | 跟到哪 |
|----|--------|--------|
| `task_id` | L5 | 全程 |
| `corr_id` | L3 每次 Dispatch | Fabric、ACK 槽、Gateway 写帧 |
| `agent_id` | 档案 | 全程 |
| `node_id` | L2 | Session、ACK、日志 |
| `message_id` | DAGP 帧 | Agent ↔ Gateway |

日志、指标、足迹同一套字段。禁止各层自编 request_id。

### 11.2 任务足迹（冷，给人看）

每次 Schedule / Dispatch 写入 Task（`dispatch_trace` JSON + 一行 `LogInfo`）。步骤详情页直接展示。

**禁止** 写入入参明文、JWE、Agent Key。只允许 hop / code / id / node / latency。

```json
{
  "hop": "dispatch",
  "code": "DISPATCH_ACK_TIMEOUT",
  "corr_id": "...",
  "agent_id": "...",
  "from_node": "api-b",
  "to_node": "api-a",
  "path": "fabric",
  "latency_ms": 5000,
  "at": "2026-09-05T12:00:00Z"
}
```

Schedule 足迹含：env、候选数、过滤原因计数（`no_session` / `full` / `disabled`）、选中 id、算法。默认 **不** 把全量候选 id 打进足迹；细查走 Explain。

人读：

```text
[调度] env=prod 候选 5 → 在线 3 → 空位 2 → 选中 agent-7 (rr)
[投递] corr=… fabric api-b→api-a 写出 ACK 12ms
[确认] Agent 已开工
```

卡住时看足迹最后一条 `hop` + `code`。

### 11.3 每层必打点

本面只收 **Agent 运行实例指标**（L1 上行 `agent_metric` → `flow/agent_metric`）。  
Gateway 进程的 CPU/内存/FD、以及「这台 GW 挂了多少连接」用于扩缩容，由外部平台采集；**禁止**再写 `devops_nodes` 或 Redis 连接计数当 GW 性能指标。`GET /agent-gateway/self` 只给 Drain/排错，不是指标管道。

| 层 | 本面管什么 | 日志事件 |
|----|-----------|----------|
| L1 / Agent Metric | Agent 上报的运行实例快照（按 `agent_id`） | 保存失败打日志 |
| Inventory | （可选）档案总数 | `inv.update` |
| Presence | occupancy 漂移 | `session.put/del/touch`；`gc.ghost_env` |
| L2 | 注册成败（错误码），不是主机监控 | `gw.register` / `gw.close` / `gw.write` |
| L3 | 投递延迟与错误码 | `dispatch.start/ack/fail` |
| L4 | 选人结果码 | `schedule.select` |
| L5 | 任务状态转换 | Confirm / 回收带 agent_id |

告警挂 **错误码突增** 和 **occupancy_drift**，不要对心跳或 GW 主机负载打告警。

### 11.4 运行快照

`GET /agents/{id}/runtime`：管理面排错主入口，一次对齐四层。

```text
inventory   enabled, env, max_running, features
presence    session? node_id, lease_ttl, occupancy
agent_metric  运行实例最新上报（可选；不是 GW 主机）
gateway     本进程是否持有连接；否则返回 session.node_id 提示去哪台看
tasks       该 Agent 上 Active 任务（条数封顶）
```

`GET /agents/runtime?env=`：索引成员 × 有无 session，暴露幽灵 id。

`GET /agent/gateway/board`：Presence 只读投影，按 `session.node_id` 看当前挂了哪些 Agent。本进程无连接也会列出（`is_self`）；其它空节点不出现。**不是 Gateway 档案，禁止再写 `devops_nodes`。** 这是再均衡（§8.5）的观察面，不是执行面。

`GET /agent-gateway/self`：本进程 `node_id`、本地连接数、drain 状态（**进程运行态，不是 GW 性能指标、不是档案**）。

错误码进 `GET /agent/catalog`（`dispatch_codes` / `cancel_modes`），前端禁止硬编码「取消 / 强制取消」文案。

---

## 12. 排错路径（先定位层）

「任务卡住 / Agent 不跑」按足迹 `hop` 进表，禁止从 L5 日志一路 grep 到 WS。

| 现象 | 先看 | 判定 | 下一手 |
|------|------|------|--------|
| 调度中、无选中 Agent | hop=schedule | `NO_CANDIDATE`（未配置 env，应失败） | Explain(env)；runtime |
| **排队中、wait_reason=occupancy** | 足迹 | 正常等空位 | 等 Wake；或取消 queued |
| **排队中、wait_reason=no_agent** | 足迹 / runtime | 该 env 暂无 session | 等 Agent 上线；或取消 |
| **排队中、wait_reason=env_paused** | 足迹 / PauseEnv until | 环境冻结，不是失败 | 等到 until 自动 Wake；或取消 queued |
| 槽位满、任务都终态但 queued 不走 | wait 索引 vs DECR | Wake 没触发 | 人工 Wake / 看 DECR |
| 已选中、投递未确认 | hop=dispatch maybe | ack_timeout | **禁止**改派；等 Confirm/Dump |
| 点了取消仍 running | extras cancel_requested | 正在 TERM 宽限 | 等 Result 或点强制取消 |
| 取消后机器上还有容器 | docker ps label | 没走插件 Cancel / 没 reap | Agent 重启 reap；查 docker_runner name |
| 已下发、未运行中 | 无 confirm | Confirm 超时或未附着 | Agent 是否还活着；等 Dump，禁止改派 |
| Agent 刚上线、任务仍 running | 足迹 hop=reattach | Dump 命中 | 正常，等 Result |
| Agent 刚上线、任务被失败 | hop=reclaim `EXEC_LOST` / `OFFLINE_ACTIVE` | 进程没带上旧任务 | 等 max_retry 再调度；不要在 Agent 上找续跑 |
| 列表在线、选不中 | runtime | 满槽 / disabled / env 投影错 | 改档案或 RepairOccupancy |
| 列表离线、进程活着 | session 空 | 未注册或 lease 过期 | register 日志；凭证 |
| B 下发、Agent 在 A | from/to | `STALE_NODE` 或 ACK 超时 | 持有者是否订了 `cmd.{id}`；Kick |
| 槽位满、任务都终态 | occupancy vs 占槽态 Task | drift | RepairOccupancy |
| 扩容后新 GW 一直空 | board | sticky WS，不是调度 bug | 空闲 Kick（§8.5）；禁止 Register 拒入场 |
| Kick 后仍回同一 `node_id` | 入口 | 永久哈希 / IP 粘滞 | 先改入口或 nonce（§8.5.6），不要加 CheckBalance |

**Explain**（只读，不占槽）：

```text
POST /agents/schedule/explain  { env, feature? }
→ 索引成员、逐个过滤原因、分数、此刻会选谁
```

生产可开，要权限。这是 L4 调试面。

---

## 13. 人工介入点

每层给出 **显式、可审计** 的操作（谁、对哪个 agent/task、何时）。运维改 Redis 不算产品能力。

### 13.1 闸门

```text
L5  取消 / 强制取消 / 重跑 / 指定 Agent 再投 / 单任务暂停看门狗回收
L4  暂停某 env 调度；Explain
L3  对已选 Agent 再 Dispatch（幂等 + ACK）
L1  Drain Agent；接协议版本
L2  Drain 本 Gateway；Kick 连接；Echo；再均衡=带空闲谓词的 Kick（§8.5，v2）
Inv 停用（不接新活）/ 删除（Kick+回收）；改 max_running / env
```

### 13.2 操作

| 操作 | 层 | 做什么 | 何时 |
|------|------|--------|------|
| **停用 Agent** | Inventory | 立刻不可选新任务；in-flight 跑完 | 机器维护 |
| **删除 Agent** | Inventory | Kick + 名下占槽立刻回收 | 报废 / 泄漏 |
| **Kick** | L2 | 关 WS 且 Del session，Agent 重连 | 连接假死、session/连接不一致 |
| **再均衡 Kick（v2）** | L2 | 带 §4.5 空闲谓词的 Kick；Dump 周转；不指定目标副本 | 副本间连接倾斜，见 §8.5 |
| **Drain Gateway** | L2 | 拒新注册（`GW_DRAINING`）；已有连接仍收 Dispatch | 发版、缩容；连接归零再停进程 |
| **Drain Agent** | L1 | 拒新任务；in-flight 走 TERM→KILL；reap 空再退出 | Agent 升级 |
| **暂停调度（env）** | L4 | PauseEnv(ns, env, until) | 环境冻结；到期自动打开 |
| **指定 Agent 运行** | L5 | 跳过 L4 选人，仍走 L3；**必须同空间、enabled、有 session、未 draining** | 复现、打到调试机 |
| **取消** | L5→L3→L1 | 落账 + SIGTERM 进程组/容器 | 默认停任务 |
| **强制取消** | L5→L3→L1 | 立刻 SIGKILL / docker kill | TERM 不停或运维强拆；终态时 disabled「任务已结束」 |
| **重投** | L5→L3 | 仅 **明确 write_fail**；同一 corr 幂等 | 未写出。**禁止** ack_timeout / 已开工改派 |
| **RepairOccupancy** | L5 | 用占槽态 Task 数回写 Redis | 漂移 |
| **暂停回收（单任务）** | L5 | 看门狗跳过该 task | 人正在看 Agent 现场 |
| **Presence GC** | Presence | 清 env 幽灵成员 | 索引脏 |

Kick 必须关连接 + 删 session 一次完成。只删 Redis 留 WS = 分裂脑。跨节点 Kick 走 `kind=kick` Drop；Fabric 未 Ack 时本节点仍 Del，并用 gone 挡住持有者心跳再 Put。

再均衡（§8.5）不是新 L2 原语：同一 Kick，加上 §4.5 空闲谓词和批次/冷却。忙连接误踢时 Dump 按 §6.6 附着，禁止改派。

### 13.3 调试通道（不占用业务任务）

| 能力 | 说明 |
|------|------|
| **Echo** | `kind=echo` 走同一套 Dispatch ACK。测 B 能否打到 A 上的 Agent，不必跑 Job |
| **Dump** | **重连必发**（§6.6）。也可人工对账占用槽。不是可选项 |

Echo 失败而 Session 还在：连接在、协议栈坏了 → Kick。

---

## 14. 维护

| 场景 | 做法 |
|------|------|
| Gateway 发版 | Drain Gateway → `ws_connected=0` 或超时 Kick → 停进程。Agent 连其它副本。已 running Dump 附着 |
| Agent 发版 | Agent Drain → Dump 空再退出；服务端 Select 跳过 draining |
| 扩容后连接挤在旧副本 | 空闲 Kick + Dump 周转（§8.5）。先确认入口允许换节点。禁止 CheckBalance，不要用 Drain 代替 |
| Redis 重启 / flush | Gateway Touch 再 Put；看门狗冻结离线回收至自愈窗口结束。禁止把「键空」当全员离线立刻杀任务 |
| Redis **持续 error** | 调度失败可见；**禁止** AGENT_OFFLINE 屠宰 |
| 冷热不一致 | 冷真相 = Task / Inventory；热数据可 Rebuild。禁止用 Redis 回写档案 |
| 幽灵索引 | runtime?env= + GC |
| 权限 | 写操作：`agent.ops`；Explain / runtime 只读可给开发 |

看门狗属 L5：Confirm 超时、执行超时、离线回收、占用对账。单任务 Pause 时跳过该 id。

---

## 15. 按层优化（设计是否干净的判据）

| 要优化 | 动哪一层 | 不动 |
|--------|----------|------|
| 选人更聪明 | L4（v2 才把 metric 纳入打分） | 投递、连接、档案表结构 |
| 降低投递延迟 | L3 快路径 / Fabric | 调度算法、Task 表 |
| 连接数十万 | 只扩 L2 副本；稳态入口可按 agent_id 哈希 | L4/L5 仍无状态 |
| 副本间连接倾斜 | L2 空闲 Kick + 现有 Dump（§8.5） | L4 选人、Task、Register 拒绝、Gateway 档案。永久哈希须先改入口 |
| 档案加字段 / 权限 | Inventory | 热路径；除非把新字段投影进 session |
| 任务重试 / DAG | L5 | Presence / Gateway |
| 换消息中间件 | L3 Fabric | 其它层接口 |

如果改调度必须改 Gateway，或改连接必须改 Task 表，说明边界又糊了。

---

## 16. 配置（运行面）

| 项 | 默认 | 所属层 |
|-----|------|--------|
| `node_id` | hostname | L2 Session.node_id |
| `session_lease_sec` | 90 | Presence；须 > Agent ping×2 |
| `dispatch_ack_timeout_sec` | 5 | L3 |
| `presence_gc_interval_sec` | 60 | 清理 env 索引幽灵成员 |
| `offline_reclaim_grace_sec` | 120 | running 且 **尚未重连** 才等；Dump 空立刻回收 |
| `reconnect_dump_timeout_sec` | 5 | Put 后无 Dump 视为 dump=[] |
| `dispatch_trace` | 开 | 足迹写入 Task |
| `ws_max_body_bytes` | 1MiB | L2 帧上限 |
| `presence_unhealthy_skip_offline_reclaim` | true | L5 看门狗 |
| `queue_wait_sec` | 3600 | queued 等容量 / 等上线 |
| `max_queued_per_env` | 100 | 每 ns+env 等待深度 |
| `max_queued_per_pipeline` | 20 | 同一流水线占用该 env 等待位 |
| `wake_inflight_max` | 8 | 每进程同时 RunTask（含等 ACK） |
| `termination_grace_sec` | 30 | L1 TERM→KILL，等同 k8s |
| `cancel_slack_sec` | 15 | 控制面等 Result |
| `agent_drain_timeout_sec` | 60 | ≥ grace+slack；in-flight 总预算 |
| `min_agent_proto` / `max_agent_proto` | 实现时钉 | L2 握手 |
| 档案 `max_running` 缺省 | 1 | Inventory；`0` 显式不限制 |
| `rebalance_batch_k` | 1 | 再均衡每批最多 Kick 几个空闲连接 |
| `rebalance_cooldown_sec` | 300 | 同一 agent_id 两次再均衡 Kick 间隔（看 connected_at） |
| `rebalance_max_age_sec` | 0 | 0=关；空闲且 `connected_at` 超龄才纳入 |
| `rebalance_loop` | false | **未落地**；周期器默认关 |

Agent `ping_interval` 默认 60s，与 lease 90s 对齐。生产 Agent 入口 TLS。

---

## 17. 不做

- 用 MySQL 表示在线或路由。
- 全节点广播任务体。
- 用消息队列积压任务或 QueueSubscribe 广播下发。
- 槽满或 Agent 暂离线就把步骤直接 failed（应用 §6.5 等待）。
- Agent 落盘执行态、重启后自己把旧 `task_id` 续跑（会与回收/改派双跑）。
- `dispatched` / `running` 时改派到第二台 Agent。
- 把「同一 agent_id 又上线」当成执行还在（必须看 Dump）。
- 无界 queued（必须有 max_queued_per_env + deadline）。
- 自建注册中心进程；Presence = Redis。
- 调度热路径 `SELECT` Agent 表。
- 为兼容保留 `node_name`/`status` 运行语义、心跳总线、注册过载拒连。
- 注册时按本机连接数 / Redis `agent:balance:*` 拒入场（已删的 CheckBalance，解决不了空节点）。
- 控制面 `Migrate(agent_id, to_node_id)`；用 `devops_nodes` 或连接计数当再均衡真相。
- 用再均衡代替 Gateway Drain，或在 Register / Dispatch 热路径做摊连接。
- 在 L3 里做选人，或在 L2 里写任务状态。
- 用对外 REST / Ingress / Service VIP 投递（会打到没有 WS 的副本）。
- NATS JetStream / QueueSubscribe / 持久化做 Agent 下发。
- 双投递实现并列（NATS + 节点 RPC / gRPC 同时作为产品路径）。
- 用节点 RPC（advertise 直打副本）替换或并行于 NATS Fabric（§6.3 已选定总线）。
- 非终态没有 4.10 看门狗行仍落库。
- 档案字段表示在线；用 Agent ONLINE 当占槽。
- 失败只打非结构化日志、不写错误码、不写任务足迹。
- 把 redis-cli / 改库当正式运维入口。
- Get-then-Incr 占槽；把 max 当 TryIncr 参数传入（必须 Lua 读 session）。
- 明文 Secret 进 NATS；Presence error 当离线屠宰任务。
- 无 epoch 的双 Gateway 同时持连接。
- 取消直接 SIGKILL、不给 TERM 宽限；只杀 docker CLI 不 `docker stop`。
- 取消后不 Wait，留下僵尸进程。
- 把 reap 账本当续跑依据。
- 优先级、抢占、CPU/内存 binpack、按 Agent 粘缓存排队。
- Temporal 式 activity 心跳；把 running 超时拉到数小时当心跳用。
- 每个 DECR 无界起 `RunTask` goroutine。
- 用未定义的 metric 快当做 Select 打分。
- 无截止时间的 PauseEnv。

---

## 18. 验收（按层）

- **Inventory**：停 Redis、停 Agent，档案 CRUD 仍正确。
- **Presence**：杀 Gateway，session 在 lease 内过期，L4 不再选中该 Agent。
- **Gateway**：双副本，Agent 只连 A；连接只在 A 的内存里。
- **Dispatch**：从 B 下发到连在 A 的 Agent，B 收到 ACK，A 写出帧。
- **Schedule**：同环境 Agent 数量超过任意分页大小，仍全部可被选中；热路径无 Agent 表 SQL。
- **Orchestration**：明确 Write 失败则任务不是「已下发」；ack_timeout 不得改派第二台；有 ACK 无 Confirm 则由 L5 超时回收。
- **状态机**：非法迁移被拒绝；queued/scheduling/dispatched 超时必离场；Kill 进程后残留 scheduling 由看门狗失败并还槽。
- **足迹**：调度失败 / 投递超时的任务，详情页能看到 hop + 错误码，无需查日志；足迹无明文 Secret。
- **占槽**：6 个请求同时选同一 Agent（max_running=1），只有 1 个进入 scheduling/running，其余 queued；指定 Agent 路径同样。
- **同任务**：两个 Advance 同时 RunTask 同一 id，只占一次槽。
- **租户**：两空间同名 env 不会互相选中。
- **密封**：未绑 MLE 且含 Secret，跨节点 Dispatch 失败且 NATS 无该 payload。
- **Redis 不可用**：看门狗不把运行中任务标失败。
- **fencing**：后注册踢掉先注册；旧连接写失败。
- **Explain**：人为造满槽，Explain 给出 `OCCUPANCY_FULL` 及每个 Agent 原因。
- **Kick**：Kick 后 session 与 WS 一起消失。
- **Echo**：从 B 对连在 A 的 Agent Echo，ACK 成功。
- **Drain**：新 Agent 收到 `GW_DRAINING` 并连上其它节点；旧连接任务仍能 ACK。
- **RepairOccupancy**：Redis running 被改错后，接口能用 Task 校正。
- **容量等待**：全体满槽时步骤保持 queued（wait_reason=occupancy），流水线不 failed；DECR 后 FIFO Wake 再 Select。
- **排队取消**：queued 取消只 CAS + ZREM，不发 TASK_CANCEL。
- **队列上限**：同 ns+env 等待超过 `max_queued_per_env` 返回 `QUEUE_FULL`；等到 `queue_deadline` 失败 `SCHEDULE_WAIT_TIMEOUT`。
- **附着**：Kill 仅 WS（进程仍跑），重连 Dump 含该 task_id，任务保持 running 并出 Result。
- **进程重启**：Agent 重启后 Dump 为空，running 任务立刻 `AGENT_EXEC_LOST`，不空等 120s；`max_retry` 未尽则换人再 queued。
- **永不上线**：grace 到期 `AGENT_OFFLINE_ACTIVE`；queued 的 no_agent 等到 deadline，不粘死掉的那台。
- **双跑**：ack_timeout 或 dispatched 期间改派第二台，必须被拒绝；ACK 丢失但 Agent 已执行，只能有一台在跑。
- **迟到 Result**：回收 failed 后再收到成功 Result，账本不变（`AGENT_STALE_RESULT`）。
- **离线取消**：running + Agent 已掉线，取消后 `cancel_requested` 落账；到期 force / CAS canceled；Agent 回来 reap 容器，不得留下 docker。
- **优雅取消**：脚本 trap SIGTERM 可在 30s 内退出；超时被 SIGKILL；Result 为 canceled。
- **Docker 取消**：`docker stop -t 30` 打到容器 PID 1；杀 Agent 后 `docker ps -f label=devops.task_id` 为空。
- **强制取消**：跳过 TERM，立刻 SIGKILL / `docker kill`。
- **Agent 重启**：启动时 reap 账本 + label 扫容器，无孤儿进程/容器后再 Register。
- **停用 vs 删除**：停用后新任务选不中，但仍可注册以便 Dump 附着；删除后立刻回收占槽，该 Agent 无法再附着。
- **PauseEnv**：暂停期间新任务 queued（wait_reason=env_paused），流水线不 failed；`until` 到期打开并 Wake，任务不因暂停结束而 `SCHEDULE_WAIT_TIMEOUT`。
- **Agent Drain**：draining 期间 Select 跳过；超时前 Result 冲刷成功则任务不走 EXEC_LOST。
- **协议版本**：过低 proto 拒绝注册，session 不出现。
- **Wake 并发**：同时 RunTask 不超过 `wake_inflight_max`；多出来的仍 FIFO 留在队头。
- **流水线排队限额**：同一流水线等待超过 `max_queued_per_pipeline` 得 `QUEUE_FULL`。

---

## 19. 明确延后（v2，不准偷塞进 v1）

| 能力 | 为什么延后 |
|------|----------|
| 任务优先级 / 抢占正在跑的构建 | 用取消低优先级 + 人工指定；隐式抢占易双跑 |
| CPU/内存 binpack | 环境 Agent 少，槽位够 |
| Select 按 last_agent 亲和 docker 缓存 | 可加在 L4 打分，不改排队键 |
| 节点 RPC 替换 NATS | **已放弃**（§6.3 取舍）。正确性等价但多 advertise/mTLS；禁止与总线并列 |
| 共享万级 runner | 单 env 500 是边界；真要农场再改 live SET |
| Gateway 连接再均衡 | 人工 Kick + Dump 已落地（§8.5 / `POST /gateway/rebalance`）。周期器 / live GW lease 仍延后。禁止加回入场拒绝 |

有状态步骤继续承担「跨调度续业务状态」。不要把 L4 做成第二套工作流引擎。

---

## 20. 实施阶段（按依赖切开，禁止一锅端）

每阶段必须：**包边界可编译**、**该阶段验收可测**、**不引入第二套并行下发**。做完一阶段再合入主路径。旧广播 `task_run` / `task_cancel` / 心跳总线在 **S3 结束时删除**，中间禁止 NATS 广播与定点 Fabric 并存当产品路径。

| 阶段 | 目标 | 做完的标志 | 依赖 |
|------|------|----------|------|
| **S1 会话地基** | Inventory 不再承担在线；Presence session/idx/epoch；Gateway 注册+心跳+Dump 契约；协议版本 | **已落地（见 §20.1）**。杀 Gateway 后 lease 过期不再被 `QueryAgent(ONLINE)` / Candidates 选中；Kick=关连接+Del session；过低 proto 拒注册 | 无 |
| **S2 占槽与选人** | Lua TryIncr（max 只读 session）；Select 扫完全部候选；CAS 任务再占槽；指定 Agent 同样 TryIncr；L1 超 max 拒 TASK_RUN | **已落地（见 §20.2）**。6 并发 max_running=1 只有 1 个 INCR 成功 | S1 |
| **S3 定点投递** | `Dispatch()`：本进程 Write，跨副本 NATS `cmd.{id}` 单订阅者；区分 write_fail / ack_timeout；删广播 Topic | **已落地（见 §20.3）**。B 下发到连在 A 的 Agent 走 `cmd.{id}` + ACK 槽；无 QueueSubscribe 任务体 | S1（建议先合 S2） |
| **S4 排队与 Wake** | queued + wait_reason；orchestrator 槽满不 MarkedFailed；有界 Wake；PauseEnv→env_paused 等待 | **已落地（见 §20.4）**。满槽流水线仍 running；DECR 后 FIFO 再跑 | S2、S3 |
| **S5 上下线归属** | Reconcile/Dump 附着；EXEC_LOST / OFFLINE_ACTIVE；max_retry 分类；ack_timeout 不换人 | **已落地（见 §20.5）**。闪断附着；进程重启 Dump 空立刻回收 | S3、S4 |
| **S6 取消与收尸** | cancel_requested；TERM→grace→KILL；docker stop -t；reap 账本；强制取消 | **已落地（见 §20.6）**。取消先落账；L1 TERM→宽限→KILL；Dump 命中已取消则 ABORT | S5、L1 |
| **S7 运维与产品面** | Gateway/Agent Drain；Explain；runtime；catalog（错误码/取消中/排队原因）；足迹 UI；RepairOccupancy | **已落地（见 §20.7）**。§18 清单可手工走通 | S4–S6 |
| **S7.1 人工再均衡** | `POST /gateway/rebalance`：空闲 Kick + Dump 周转；看板按钮；dry_run | **已落地（见 §20.8）**。忙连接跳过；不指定目标副本 | S7 |

**不要先做**：优先级、metric 打分、节点 RPC（已放弃，§6.3）、Gateway 再均衡周期器、前端大改视觉。S4 需要流水线 Advance 改领取语义（pending→queued，占槽失败不 failed）——与 Task 表字段（wait_reason、queue_deadline、cancel_*）同一阶段迁移。

**建议合入顺序**：S1→S2 可同一 PR 若改动可控；**S3 单独 PR**（下发通道切换）；S4 与编排强耦合单独 PR；S5/S6 可并行（S6 偏 Agent 仓）；S7 最后以免 UI 对着半成品状态。

### 20.1 S1 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- 在线 = `EXISTS agent:session:{id}`；心跳只 `Touch` / 键丢再 `Put`，不写 MySQL status。
- 索引 `agent:idx:{ns}:{env}`；停用 Agent 可注册但不进索引。
- 注册 `epoch++`；旧连接心跳 epoch 落后则关连接；Kick / 断开 `Del` 仅匹配 epoch。
- 列表/调度 `status=ONLINE` 走 Presence，lease 过期即不可选。
- 握手 `x-agent-proto-ver`，默认 DAGP Version=2；区间外拒绝且不 Put。
- Agent 连上后先冲刷重试队列再发 `MSG_TYPE_DUMP`；Gateway 存于 Connection，L5 Reconcile 见 §20.5。
- CheckOrigin：无 Origin 才放行。
- 删除档案：关连接 + Del session。

明确留给后续阶段（不是 S1 欠账）：

- Occupancy Lua / Select 扫全候选 / CAS 再占槽 → **S2（已落地，见 §20.2）**
- `cmd.{agent_id}` Fabric、删广播 → **S3（已落地，见 §20.3）**
- Dump 到达后 L5 Reconcile → **S5（已落地，见 §20.5）**
- 前端 catalog 替换 NOT_READY 文案 → **S7（已落地，见 §20.7）**

MySQL `devops_agents.status` / `node_name` 列仍在，**禁止再当运行真源**；展示与调度一律 overlay Presence。S2 起不要再往这两列写在线语义。

### 20.2 S2 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- `TryIncrRunning` / `DecrRunning`：Lua 只读 `session.max_running`（缺省 1，`0`=不限制）；调用方不能传入 max。
- 6 路并发 `max_running=1` 只有 1 个 INCR 成功，其余 `SCHEDULE_OCCUPANCY_FULL`。
- Select：Presence `Candidates` → 跳过 draining → RR 旋转后 **逐个** TryIncr；Write 失败立刻 DECR 再试下一个。禁止用 `QueryTask` 计占用。
- 指定 `schedule_agent` 同样必须 TryIncr；无 session / draining / 停用分别返回 Presence / `AGENT_DRAINING` / `INV_DISABLED`。
- 任务行 CAS：`queued|pending → scheduling` 成功才占槽；失败者不得 INCR。占槽失败滚回 queued 并写 wait_reason（S4）。
- 离开占槽态（终态 / parked）`UpdateTaskStatus` 后 DECR；自动重试 / ReRun 先还槽再 `RunTask`。
- 新建 Agent `max_running` 默认 1；库存 `0` 仍为显式不限制。
- L1：`executing ≥ max && max≠0` 拒绝新 `TASK_RUN`（`AGENT_OCCUPANCY_REJECT`）；同一 `task_id` 已在跑则忽略重复帧。
- Catalog 增加占槽相关错误码。

明确留给后续阶段（不是 S2 欠账）：

- 槽满不把流水线打 failed、queued `wait_reason`、Wake / PauseEnv → **S4（已落地，见 §20.4）**
- L1 拒收按 write_fail 让 L3 立刻换人（当前拒收仍走 TASK_RESULT 失败回执；本进程 Write 成功即 ACK）→ **后续可补协议 ACK**
- RepairOccupancy Lua SET → **S7（已落地，见 §20.7）**

### 20.3 S3 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- `Dispatch()` 本进程有连接且 epoch 匹配 → `Gateway.Write`，返回值即 ACK。
- 跨副本走 NATS Core `flow.agent.cmd.{agent_id}`：**仅持有者 Subscribe**（不是 QueueSubscribe）；写出后 Redis `agent:dispatch:ack:{corr}` 回执。
- `write_fail` / `no_session` / `stale` 可还槽再选；`ack_timeout` 不 DECR、不换人，任务保持 scheduling。
- 未密封 Secret 禁止上 Fabric：`DISPATCH_UNSEALED_FORBIDDEN`。
- 注册订 `cmd.{id}`，断开退订。已删除 `flow.agent.task_run` / `task_cancel` 广播。

明确留给后续阶段：

- L1 occupancy 拒收改成 Dispatch write_fail（需协议层 NEED_ACK 等待）→ 不阻塞 S5
- Dump Reconcile → **S5（已落地，见 §20.5）**

（节点 RPC 替换 NATS：**已放弃**，见 §6.3 / §17，不是后续阶段。）

### 20.4 S4 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- Select 槽满 / 暂无 session / 环境暂停：Task 保持 `queued`，写入 `wait_reason`（occupancy / no_agent / env_paused）与 `queue_deadline`；ZADD `agent:wait:{ns}:{env}`。
- `PRESENCE_UNAVAILABLE` 不排队；`fail_if_busy` 立即返回原错误；超出 `max_queued_per_env` / `max_queued_per_pipeline` → `QUEUE_FULL`。
- 流水线 Advance：容量等待返回任务本体而非 error，整单保持 running（与待审核类似）。
- DECR / Agent 上线 / 看门狗：`WakeQueued` 有界 Pop（`wake_inflight_max`），每条自己 Select/TryIncr；仍满则回队头（保留 `wait_queued_at` FIFO）。
- PauseEnv 必填 `until`；新任务 `wait_reason=env_paused`；到期 Resume + Wake，**不得** `SCHEDULE_WAIT_TIMEOUT`。occupancy/no_agent 到期 → `SCHEDULE_WAIT_TIMEOUT`。
- 无 `wait_reason` 的 queued 超过 60s 当编排崩溃失败。queued 取消走 CAS + ZREM，不发帧。

明确留给后续阶段：

- PauseEnv HTTP / 足迹展示 wait_reason → **S7（已落地，见 §20.7）**
- RepairOccupancy → **S7（已落地，见 §20.7）**
- 取消中 / 强制取消按钮文案走 catalog → **S7（已落地，见 §20.7）**

### 20.5 S5 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- Dump 命中该 `task_id`：scheduling/dispatched 视为 Confirm 附着；running 清离线时钟。禁止把「同一 agent_id 又上线」当成还在跑。
- Dump 不含：立刻 `AGENT_EXEC_LOST` + DECR，不等完 120s grace。Put 后 `reconnect_dump_timeout_sec`（默认 5s）无 Dump 视为 `dump=[]`。
- 无 session 且 `AbsentSince` ≥ `offline_reclaim_grace_sec`：`AGENT_OFFLINE_ACTIVE`。Presence 命令失败冻结屠宰。
- Confirm 超时只扫占槽态（不含 queued），码 `CONFIRM_TIMEOUT`，**禁止** max_retry 改派（maybe-delivered）。
- `AGENT_EXEC_LOST` / `OFFLINE_ACTIVE` / `AGENT_DELETED`：流水线 `max_retry` 未尽则 Reset→queued（不指定原 Agent）。
- 删除档案：Kick + 立刻按 Dump=[] 回收 `AGENT_DELETED`。
- 已终态的 Confirm/Result：忽略（`AGENT_STALE_RESULT`）。

明确留给后续阶段：

- 足迹 hop=reattach / reclaim 产品文案 → **S7（已落地，见 §20.7）**
- 取消中 UI / 强制取消 disabled 原因 → **S7（已落地，见 §20.7）**

### 20.6 S6 落地对照（实施不得偏离；缺口只允许属于后续阶段）

已对齐：

- 取消先 CAS 写 `cancel_requested_at` / `cancel_mode` / `cancel_deadline`，再尽力 Dispatch `kind=cancel`（mode + grace_sec）。L3 失败不得丢掉意图。
- pending / queued / 停泊：立刻 `canceled` + ZREM，不发帧。占槽态保持直到 Result 或 deadline。
- 强制取消：mode 升为 force 再下发；离线强制仍 CAS canceled（账本先结），残留交给 reap。
- Dump 命中且已取消 → ABORT（同一套 TERM→KILL）。Dump 不含且已取消 → CAS canceled。Dump 里已终态的 id → force ABORT。
- 迟到 Result：已终态忽略（`AGENT_STALE_RESULT`）并再发 ABORT。
- L1：进程组 SIGTERM → WaitDelay grace → SIGKILL；`Wait()` 收尸。启动先读 reap 账本再 Register/Dump。
- docker_runner：`--name` / `--label` / `--init`；trap 转 `docker stop -t`；插件 `Cancel` 作兜底；启动按 label `rm -f`。
- `GET /agent/catalog` 与 `GET /task/catalog` 下发 `cancel_modes`。前端产品按钮 → **S7（已落地，见 §20.7）**。

明确留给后续阶段：

- Gateway / Agent Drain（进程退出排空）→ **S7（已落地，见 §20.7）**
- k8s_runner 插件 Cancel（当前 runner 未注册）→ 有实现时补
- 取消中 / 强制取消按钮与 disabled 原因 → **S7（已落地，见 §20.7）**
- 足迹 hop=reattach / reclaim → **S7（已落地，见 §20.7）**

### 20.7 S7 落地对照（实施不得偏离）

已对齐：

- Gateway Drain：`gwDraining` 拒新 `RegisterAgent`（`GW_DRAINING`）；已有连接 `Has`/`Write` 仍可用。`OnPreStop` 先 Drain 再超时 Kick 剩余连接。
- Agent Drain：`SetDraining` + Drain 帧；Select / TryIncr 跳过；L1 拒新 `TASK_RUN`（`AGENT_DRAINING`）。在途 TERM 后**保持 WS**；`mode=off` 恢复接单（不得 `Close()` 停掉重连）。
- Explain 只读：复用 Candidates / inventory / running，不 `TryIncr`。满槽给出 `SCHEDULE_OCCUPANCY_FULL` 及每个 Agent 原因。
- `GET /agents/{id}/runtime`、`GET /agents/runtime?env=`：档案 + session + 本进程持有 + 占槽任务（上限 20）；idx 幽灵 id 列入 `ghost_ids`。
- Kick / Echo：Kick=本进程 `CloseConnection`；跨节点 `Dispatch kind=kick` → 持有者 `Drop`（关 WS + Del）。未 Ack 则本节点 `Presence.Del`。Echo 走 `Dispatch kind=echo`，写出成功即 ACK。
- RepairOccupancy：Lua `SET running = COUNT(占槽态 Task)`；`RepairOccupancyAll` 一次 `GROUP BY scheduled_agent` 与 `LiveIDs` 取并集（含离线仍占槽）。禁止 Get-then-Set。
- PauseEnv / ResumeEnv HTTP：`until` 必填；Resume 后 Wake。
- 足迹：`status_extras.dispatch_trace` JSON hops（schedule/dispatch/confirm/reattach/reclaim/wait/cancel）；无明文 Secret。catalog 下发 `hops`。
- 前端：Agent 状态只用 catalog 的 ONLINE/OFFLINE（不再写 NOT_READY）；任务 wait_reason / 取消中 / 取消与强制取消按钮走 catalog；终态强制取消 disabled「任务已结束」。

对照强化（v1 缺口修复，不是 S8）：

- Kick 后 `luaDel` 打 `gone`；心跳 `Touch` 得 `PRESENCE_NO_SESSION` 且 `IsGone` 则关连接、禁止再 Put。Register `Put` 仍清 gone（允许换节点重连）。无 gone 时心跳仍可再 Put（Redis 闪断自愈）。
- `ClaimScheduling` 写 `update_at`；CAS 失败（含非 occupying）直接 Conflict，禁止 fallthrough `TryIncr`。尚未占到 Agent 的 scheduling 看门狗按 `update_at` ~60s 回收。
- Registry `Upgrade` 前查 `IsGatewayDraining()`，Drain 时不再升成 WS。
- `OnPreStop` 尊重 `ctx`；到期或取消即 Kick 剩余连接。
- L1 收到 `TASK_RUN` 后先发 `TASK_CONFIRM` 再异步执行；不得把 Confirm 误接到下行分支（否则足迹永远没有 hop=confirm）。
- 删除档案走 Kick（含跨节点 Drop），再 Recycle 占槽。
- Drain 帧 `WriteFail`/`Stale` 返回错误（`NoSession`/`AckTimeout` 仍成功：Presence draining 已生效）。
- HTTP 出口：`agent.Error` 转 `ApiException`，`Reason` 为稳定码；`AGENT_DRAINING` / 无候选为 409，Presence 不可用 / `GW_DRAINING` 为 503。禁止业务码落到 500。
- `DISPATCH_NS_MISMATCH` 不得标成 `DISPATCH_STALE_NODE`；选中后会话消失用 `DISPATCH_NO_SESSION`。
- Confirm / Result 并发写 `dispatch_trace` 必须合并 hops，不得互相覆盖。
- Confirm / wait / cancel / reattach 的 `dispatch_trace` 走 `Select("status_extras")+serializer`，禁止 `Updates(map)` 直写 Go map。
- `TASK_RUN` **写出前**落库 `scheduling` + `scheduled_agent`（`CheckpointDispatch`），否则独立任务 Confirm 会打到「行不存在」被丢。`status_extras` 只走 `persistStatusExtras`（按 task 串行合并 hops），`Save`/`Updates` 不得直写足迹。已终态 Confirm 仍写 hop（码 `AGENT_STALE_RESULT`），不改终态。

明确不在 v1：

- k8s_runner 插件 Cancel（runner 未注册）
- L1 occupancy 拒收改成 Dispatch write_fail（需协议 NEED_ACK）
- 优先级 / metric 打分（§19）
- 节点 RPC Fabric（§6.3 已放弃）
- Gateway 再均衡周期器 / live GW lease（§8.5 / §19）

### 20.8 S7.1 人工再均衡落地对照

已对齐：

- `POST /agent/gateway/rebalance`：`dry_run` 只返回候选；否则顺序 `Kick`（现有 L2，含跨节点 Drop）。
- 源节点 = 连接最多的非 `process_draining` Gateway（可 `node_id` 指定）；不指定目标副本。
- 空闲谓词：Presence `running==0`、无名下占槽 Task、非 Agent draining；`running≠occupying` 跳过（drift）；`connected_at` 冷却；可选 `rebalance_max_age_sec`。
- 一批内某 env ≥2 个空闲时至少留 1；仅 1 个空闲仍可踢。
- 看板「再均衡」：先 dry_run 确认再 Kick；权限 `flow.agent:manage`。
- 配置：`rebalance_batch_k` / `rebalance_cooldown_sec` / `rebalance_max_age_sec`。

禁止：

- `CheckBalance` / Register 入场拒绝 / `Migrate(to_node)` / `devops_nodes` / Redis 连接计数。

v1 实施表到此结束。后续只做对照缺口与故障修复；周期再均衡不准偷塞成 S8 实施阶段。

---
