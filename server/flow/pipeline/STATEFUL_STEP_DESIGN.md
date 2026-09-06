# 有状态步骤（Stateful Step）设计方案

> **状态**：Phase A/B/C + P2/P3 已落地（2026-08-29）；含 `parked` 筛选、暂停审核软展示、`audit_roles`、超时前 escalation；飞书等通道可挂 `AfterParkedEscalation`。  
> **关联**：[`PRODUCT_DESIGN.md`](./PRODUCT_DESIGN.md) Phase 18、[`README.md`](./README.md)（编排引擎）、[`../task/`](../task/)（步骤执行）、Agent `result.json`  
> **定稿原则**：**退出码 = 插件开发者 API**；**等待中 = 平台内部语义**；二者分层，不互相替代。

---

## 1. 背景

### 1.1 典型场景

| # | 场景 | 特征 | 若按「成功/失败」二态处理的问题 |
|---|------|------|--------------------------------|
| A | **外部工单** | 创建工单 → 轮询状态（可能数天）→ 完成；失败应**继续轮询**而非重新建单 | `exit 0` 误判成功、DAG 提前推进；`exit ≠0` 误判失败、触发 max_retry |
| B | **分批处理** | 1000 条分 10 批，每批跑完退出，cursor 持久化，下轮续跑 | 同上；且长占容器浪费资源 |
| C | **失败阻断** | 步骤失败，是否拖垮整条 Pipeline **由 DAG 流向决定**（`on_success` / `on_failure` 分支） | 需与插件级策略、`when` 条件协同说明 |
| D | **失败继续** | 步骤失败但不影响后续（告警/旁路类插件） | 已有 `ignore_error`，需升格为统一策略枚举 |
| E | **失败暂停 · 人工审核** | 步骤失败后 Pipeline 暂停，等人决定放行/重试/终止 | 尚无一等「待审核」态；`CurrentAuditTaskIds` 已预留 |

### 1.2 产品目标

1. **容器短执行**：每次调度跑一小段后退出，释放 Agent 资源。
2. **状态 durable**：阶段、cursor、ticket_id 等与容器生命周期解耦，跨多次调度保留。
3. **语义三分**：步骤一次运行结束可能是 **成功 / 失败 / 继续（deferred）**，插件用**退出码**表达，平台用 **等待中** 承接。
4. **与现有模型兼容**：复用 `Output` / `${node.param}` / `InjectOutputParams`、watchdog、checkpoint rerun，不引入独立 workflow 引擎。

### 1.3 行业对照（简述）

| 模式 | 代表 | 与本方案关系 |
|------|------|--------------|
| Sensor + Reschedule | Airflow | 短执行 + 平台再调度 ≈ 本方案 waiting + wake |
| Durable Timer | Temporal | 我们用 DB state + watchdog 实现轻量版 |
| Callback Token | Step Functions | `callback_token` + `POST /pipeline_task/callback`（已落地） |
| Suspend / Resume | Argo | 对应 Task `等待中` + Resume |
| continue-on-error | GitHub Actions | 对应 `on_failure_policy=continue` |
| input / manual stage | Jenkins、GitLab | 对应 `pause` / `exit 44` 人工门禁 |
| when: on_failure | Argo/GitLab | 已有 DAG `on_failure` 分支，决定 Pipeline 是否整体失败 |

---

## 2. 核心设计：三层分离

```text
┌──────────────────────────────────────────────────────────┐
│  Layer 1 · 插件层（开发者只关心）                          │
│    exit N  +  output_params（state / cursor / 业务产出）    │
│    可选：output 里 _wake_after_sec、_progress 等增强键      │
└────────────────────────────┬─────────────────────────────┘
                             │ Agent 翻译（exit → completion）
┌────────────────────────────▼─────────────────────────────┐
│  Layer 2 · 传输层（result.json，已有）                     │
│    exit_code / success / deferred / output_params         │
└────────────────────────────┬─────────────────────────────┘
                             │ Server 映射
┌────────────────────────────▼─────────────────────────────┐
│  Layer 3 · 平台层（开发者无感）                            │
│    completion → Task.status（含 等待中）                   │
│    task_state 持久化 + wake 调度 + Resume/Retry/Rerun 分流 │
└──────────────────────────────────────────────────────────┘
```

**定稿决策**

| 层级 | 职责 | 插件是否必须了解 |
|------|------|------------------|
| 退出码 | 表达本次运行的**语义结论** | **是**（主 API） |
| `output_params` | 业务数据 + 可选调度提示 | 是（state 载体） |
| `completion` / `等待中` | 平台编排、UI、watchdog | **否**（Agent/Server 自动生成） |

---

## 3. 保留退出码约定（插件 API）

### 3.1 平台保留码表

| 退出码 | 常量名（文档用） | 插件语义 | 平台 `completion` | Task 终态/次态 |
|--------|------------------|----------|---------------------|----------------|
| `0` | `EXIT_SUCCESS` | 本步骤**逻辑完成** | `success` | 成功 |
| `1` | `EXIT_FAILURE` | 不可恢复失败 | `failure` | 失败（可进 max_retry） |
| `2` | `EXIT_RETRY` | 本 phase 瞬时失败，**立即同 phase 再跑** | `retry` | 短暂失败后重调度（保留 state） |
| `42` | `EXIT_DEFERRED` | 本段完成，**整体未完成**，等待下轮调度 | `deferred` | **等待中** |
| `43` | `EXIT_SKIP` | 跳过（可选，与 `Skipped` 字段二选一） | `skip` | 忽略执行 |
| `44` | `EXIT_MANUAL_GATE` | 主动请求人工审核（**非必须失败**） | `manual_gate` | **待审核** |

> **扩展规则**：`45`–`127` 预留给平台未来语义（如 `45`=等外部回调）；`128+` 留给插件私有含义（平台按 `EXIT_FAILURE` 处理并记录 `exit_code`）。

### 3.2 插件最小示例（Shell）

**场景 A · 工单轮询（未完成）**

```bash
# output.params 由平台/脚本约定格式写入
echo "ticket_id=WO-123" >> "${DEVOPS_OUTPUT_FILE}"
echo "ticket_status=pending" >> "${DEVOPS_OUTPUT_FILE}"
echo "poll_count=43" >> "${DEVOPS_OUTPUT_FILE}"
exit 42
```

**场景 A · 工单通过**

```bash
echo "ticket_status=approved" >> "${DEVOPS_OUTPUT_FILE}"
exit 0
```

**场景 B · 分批（未完成）**

```bash
echo "cursor=300" >> "${DEVOPS_OUTPUT_FILE}"
echo "total=1000" >> "${DEVOPS_OUTPUT_FILE}"
exit 42
```

插件**不需要**写 JSON `completion` 字段；Agent 根据 `exit_code` 填充。

### 3.3 可选 output 增强键（零负担默认）

| 键 | 含义 | 缺省行为 |
|----|------|----------|
| `_wake_after_sec` | 下次调度间隔（秒） | Job 级 `default_poll_interval` → 平台默认（如 300） |
| `_progress` | 进度文案，如 `43/1000` | UI 不展示进度条 |
| `_phase` | 当前阶段名，如 `poll` / `batch_loop` | 平台仅记录，不强制 |
| `_log_mode` | `append` / `rotate_progress` | `append` |

---

## 4. 平台语义：等待中（waiting）

### 4.1 Task 状态扩展

在 Phase 16 状态机基础上增加：

```text
… → 运行中 ──exit 42──► 等待中 ──wake──► 排队中 → 调度中 → … → 运行中
                │                              │
                └── exit 0 ──► 成功              └── exit 1 ──► 失败
```

| 状态 | 含义 | 占 Agent 并发 | DAG 着色 |
|------|------|---------------|----------|
| **等待中** | 步骤逻辑未完成，已释放容器，等待下次 wake | **否** | running 色系（与排队/运行一致，Tooltip 区分） |

**原则**

- `等待中` **不是**失败，不触发「失败告警」语义。
- `等待中` **不是**成功，Orchestrator **不** Advance 下游。
- 取消 Pipeline 时，`等待中` 步骤一并取消。

### 4.2 持久化：`task_state`

| 字段 | 类型 | 说明 |
|------|------|------|
| `task_state` | JSON（新列或 `status_extras` 演进） | 平台管理的阶段机快照 |
| `output` | 现有 | 业务产出 + 供 `${node.param}` 引用 |
| `wake_at` | timestamp | 下次调度时间 |
| `attempt` | int | 同一 logical step 的调度次数（观测用） |

**MVP 策略**：`exit 42` 时，将 `output_params` 合并进 `task_state`；Resume 时注入 `input._state`（JSON）及解析后的 `${self.xxx}`。

**大体量（已落地）**：单键 >16KiB 或合计 >64KiB 时整包 spill 到 `devops_task_state_blobs`，`task_state` 仅保留 `_state_artifact` 指针 + 小键（`ticket_id`/`cursor`/`_progress` 等）；Resume 前内存 hydrate。后续可把 blob 后端换成对象存储，指针约定不变。

### 4.3 Agent 侧翻译（相对现状的变更）

**现状**：`Success = (cmd.Run() err == nil)` → 非 0 即失败。

**目标**：

```text
exit 0   → Success=true,  Deferred=false
exit 42  → Success=true,  Deferred=true   // 非错误性退出
exit 2   → Success=false, Retry=true
exit 1   → Success=false, Deferred=false
```

Server `convertExecutionResultToTaskStatus` 增加对 `Deferred` / `Retry` 的分流，**不再**把 42 映射为 `STATUS_FAILED`。

---

## 5. 唤醒调度（Wake Scheduler）

### 5.1 流程

```mermaid
sequenceDiagram
    participant Job as 插件脚本
    participant Agent
    participant Server
    participant WD as Watchdog

    Job->>Agent: exit 42 + output
    Agent->>Server: result (deferred)
    Server->>Server: status=等待中, merge state, wake_at
    Note over Server: 释放 Agent 槽位
    WD->>Server: 扫描 wake_at <= now
    Server->>Server: CAS 等待中→排队中
    Server->>Server: inject state → input
    Server->>Agent: RunTask（新容器）
```

### 5.2 唤醒时间优先级

1. `output._wake_after_sec`（任务 override，含退避）
2. Job 插件声明 `default_poll_interval_sec`
3. 平台默认（配置项，如 60s / 300s / 3600s 分档）

### 5.3 并发控制

- 同一 Task 同一 logical attempt：`等待中 → 排队中` 必须 **CAS**，防止 watchdog 与手动 Resume 双发。
- 手动「继续」与到期 wake 共用同一 Resume 路径。

### 5.4 Watchdog 补充

| 检查项 | 条件 | 动作 |
|--------|------|------|
| 等待超时 | `等待中` 且 `now - first_waiting_at > max_wait_duration` | 失败或告警（可配置） |
| 到期唤醒 | `等待中` 且 `wake_at <= now` | Resume 调度 |

配置项建议：`FLOW_STATEFUL_MAX_WAIT_DURATION`、`FLOW_STATEFUL_DEFAULT_POLL_INTERVAL`。

---

## 6. 三种「再执行」语义（与 max_retry / checkpoint 边界）

| 操作 | API/入口 | state / ticket_id | 典型场景 |
|------|----------|-------------------|----------|
| **Resume（继续）** | 自动 wake / 手动「继续」 | **保留** | 工单仍 pending，下一轮 poll |
| **Retry（重试）** | `exit 2` 或 max_retry | **保留**，同 phase | 调 API 超时 |
| **Rerun（重跑）** | 现有 checkpoint rerun / 手动「从头重跑」 | **清空或按 checkpoint 截断** | 工单作废，需新建 |

**与 `max_retry` 边界**

- `max_retry` **仅**适用于 `exit 1`（failure）类瞬时错误。
- `exit 42` **不计入** max_retry，不计为失败。
- 「重新轮询」≠「重新创建」：Resume 路径**禁止**在无显式 Rerun 确认时清空 `ticket_id`。

---

## 7. 场景映射

### 7.1 场景 A：外部工单

**阶段机**

```text
create ──► poll ──► done
              ↑__________|  (exit 42 循环，数天)
```

| 阶段 | 容器内逻辑 | 退出码 |
|------|------------|--------|
| create | 若 state 无 ticket_id 则创建，否则 skip | 42（进入 poll） |
| poll | 查询一次；pending → 42；approved → 0；rejected → 1 | 42 / 0 / 1 |

**幂等**：create 仅在 `ticket_id` 为空时执行（at-most-once）。

**可选 Phase C**：工单平台 webhook → Callback Resume（`callback_token`），轮询作兜底。已落地：`POST /pipeline_task/callback`。

### 7.2 场景 B：分批处理

**阶段机**

```text
batch_loop(cursor) ──exit 42──► … ──exit 0──► done
```

| 字段 | 示例 |
|------|------|
| cursor | 300 |
| batch_size | 100（运行参数） |
| total | 1000 |

默认 wake 间隔：**秒级**（与场景 A 小时级区分，可通过 Job 配置）。

---

## 8. 失败传播与人工审核（On Failure Policy）

> **开关归属**：**Job 插件**声明默认策略；模板 DAG **节点**可覆盖（与现有 `ignore_error` 节点级覆盖同构）。  
> **与退出码关系**：插件仍用 `exit 1` 表达「本次执行失败」；**失败后怎么办**由 `on_failure_policy` 决定，不由退出码扩展多种失败含义。

### 8.1 三种策略（对应产品场景 C / D / E）

| 策略值 | 中文 | 场景 | 步骤失败后 Task 态 | Pipeline | 下游调度 |
|--------|------|------|-------------------|----------|----------|
| `block` | **阻断**（默认） | 失败应中断主路径；Pipeline 是否整体失败看 **DAG 流向** | `失败` | 若 DAG 终态含 failed 节点 → Pipeline **failed**；若有 `on_failure` 分支仍可执行 | `on_success` 下游 **skip**；`on_failure` 下游 **可运行** |
| `continue` | **继续** | 失败不影响后续（旁路/通知类） | `失败` → 编排层改 **`忽略执行`** | 不因该步骤失败而 failed | 同 **`ignore_error=true`**（今日已实现） |
| `pause` | **暂停 · 人工审核** | 失败需人工决定放行/重试/终止 | **`待审核`** | **running + paused**（`CurrentAuditTaskIds`），Advance **冻结** | **全部冻结**，等人处理 |

**与现有 `ignore_error` 迁移**

| 现有 | 目标 |
|------|------|
| `ignore_error=false`（默认） | `on_failure_policy=block` |
| `ignore_error=true` | `on_failure_policy=continue` |

实现期可双读：`ignore_error=true` 等价 `continue`；UI 逐步改为三态 Radio。

### 8.2 场景 C：失败阻断 — Pipeline 整体结果由 DAG 流向决定

**原则**：平台**不**在单点失败时立刻拍板 Pipeline 终态，而是交给 DAG 完成度 + 分支语义。

```text
        ┌─ deploy (on_success) ─► 失败则 skip
  build ┤
        └─ notify_fail (on_failure) ─► 仍可运行
```

**编排行为（与现有 DAG 一致，文档化）**

1. 步骤 `exit 1` 且 `policy=block` → Task **`失败`**。
2. `GetNextRunnableTasks`：
   - 依赖该步骤且 `when=on_success` / 默认的节点 → **skip**（依赖失败）。
   - `when=on_failure` 的节点 → **可运行**（清理、告警、回滚通知等）。
3. `GetDAGStatus`：
   - 仍有 runnable / running → Pipeline **running**。
   - 全部完成且存在 **failed 节点**（未被 continue/skip 吸收）→ Pipeline **failed**。
4. **并发分支**：一条分支 failed 不会 cancel 其他已在跑的无关分支；Finalize 时按 DAG 整体判定。

**示例**

| DAG 拓扑 | build 失败 | 最终 Pipeline |
|----------|-----------|---------------|
| build → deploy | deploy skip | **failed**（有 failed 节点） |
| build → deploy；build → notify_fail(on_failure) | notify 运行 | **failed**（build 仍 failed，即使 notify 成功） |
| 仅 notify 类、policy=continue | 记 skip | **success**（无 failed 节点） |

> 若产品需要「主路径失败但 cleanup 成功即算 success」，应通过 **continue 策略** 或 **on_failure 分支 + 末节点聚合** 显式建模，而非隐式吞掉 failed 状态。

### 8.3 场景 D：失败继续 — 不影响后续

**行为**：与今日 `ApplyReportedStatus` + `TaskIgnoreError` 一致。

```go
// 已有逻辑（orchestrator.go）
if t.Status == task.STATUS_FAILED && TaskIgnoreError(t) {
    t.Skipf("ignore error: %s", msg)
}
```

**编排**：步骤变 **`忽略执行`**，DAG 视为 success 类完成，下游 `on_success` **正常推进**。

**适用插件**：飞书/邮件通知、指标上报、非门禁扫描等「尽力而为」步骤。

**Job 配置示例**

```json
{
  "on_failure_policy": "continue"
}
```

### 8.4 场景 E：失败暂停 — 人工审核后继续

**与 `exit 42 等待中` 的区别**

| 维度 | exit 42 · 等待中 | exit 1 + pause · 待审核 |
|------|------------------|-------------------------|
| 步骤是否失败 | 否（deferred） | **是**（已失败，待人裁决） |
| 典型场景 | 工单 pending、分批未完成 | 发布失败需 SRE 确认是否放行 |
| 人审后默认动作 | Resume 同 phase | **放行 / 重试 / 终止** 三选一 |

**状态机**

```text
运行中 ──exit 1 + policy=pause──► 待审核 ──人工──► 放行(skip) / 重试 / 终止(failed|canceled)
                                      │
                                      └── exit 44（可选，主动门禁，未失败）
```

| Task 状态 | 含义 | 占 Agent |
|-----------|------|----------|
| **待审核** | 步骤失败或主动门禁，Pipeline 暂停 | 否 |

**Pipeline 侧**

- `Status` 保持 **`running`**（或新增 `paused` 展示态，落库仍 running）。
- `CurrentAuditTaskIds` 写入待审步骤 ID（**字段已预留**）。
- `Message`：`等待人工审核：步骤 {name} — {reason}`。
- Orchestrator **不** Advance，直到人审结案。

**人工操作（运行详情 Hero / 步骤卡片）**

| 操作 | 效果 | 下游 |
|------|------|------|
| **放行继续** | 步骤标 **`忽略执行`**（附 `audit_approved_by`） | Advance，等同 continue |
| **重试步骤** | Reset + RunTask（保留/清空 state 可选） | 仍 blocked 直到重试结果 |
| **终止流水线** | Pipeline **failed** 或 **canceled** | 全部停止 |

**权限**：模板 `audit_roles`（可选）优先用于人审；空则回退 `run_roles`。手动唤醒等待中仍用 `run_roles`。disabled 须带原因（全局规约）。

**超时**：watchdog `audit_timeout` / `max_wait` → 自动 failed；**超时前**按 `FLOW_STATEFUL_ESCALATION_RATIO`（默认 0.8）发一次 escalation（任务日志 + extras + webhook：模板 `notify_webhook_url` 优先，否则 `FLOW_ESCALATION_WEBHOOK_URL`）。

**插件主动门禁（未失败）**

- 脚本 `exit 44`：进入 **待审核**，不要求先失败（如「生产变更双人复核」）。
- 与 `policy=pause` 共用同一套 UI/API，区分 `audit_reason=manual_gate|failure_review`。

### 8.5 Job / 节点配置

**Job 插件（`CreateJobSpec` 新增，物化到 Task）**

| 字段 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `on_failure_policy` | `block` \| `continue` \| `pause` | `block` | 步骤失败后的传播策略 |
| `max_retry` | int | 0 | 仅对 `block`/`pause` 在 **自动重试阶段** 生效；`continue` 失败即 skip 不重试 |
| `audit_timeout_sec` | int | 0 | `pause` 时人工超时（0=不超时） |

**模板节点（覆盖 Job 默认）**

| 字段 | 说明 |
|------|------|
| `on_failure_policy` | 可选，覆盖 Job |
| `when` | 已有；与 policy 正交（policy 管「失败之后」，when 管「是否运行」） |

**配置优先级**：节点 > Job > 平台默认（`block`）。

**前端**

- Job 表单 / 模板节点配置：三态 Radio + 说明文案。
- 废弃独立 `ignore_error` Switch，或只读映射到 `continue`。

### 8.6 与退出码、max_retry、deferred 的协作

```text
                    ┌─ exit 0 ──► success ──► Advance
                    │
运行中 ──┬─ exit 42 ──► 等待中（与 policy 无关）
         │
         ├─ exit 2 ──► retry（max_retry 计数）
         │
         └─ exit 1 ──► 看 on_failure_policy：
                        block   → 失败 → DAG 流向
                        continue→ 忽略执行 → Advance
                        pause   → 待审核 → 人审
         exit 44 ──► 待审核（manual_gate，与是否 exit 1 无关）
```

| 组合 | 行为 |
|------|------|
| `block` + max_retry>0 | 自动 Retry（exit 2 / 内部 retry）耗尽后 → **失败** → DAG 流向 |
| `pause` + max_retry>0 | 建议 **先自动 retry**，仍失败再 **待审核**（避免每次失败都打扰人） |
| `continue` + max_retry | **忽略 max_retry** 或仅记日志（失败即 skip） |
| `等待中` + 失败 | 不存在；deferred 非失败 |

### 8.7 行业对照（失败语义）

| 产品 | 机制 | 本方案映射 |
|------|------|------------|
| GitHub Actions | `continue-on-error: true` | `continue` |
| GitLab CI | `when: on_failure` job | DAG `on_failure` + `block` |
| Jenkins | `post { failure }` + `input` step | `on_failure` 分支 + `pause` / `exit 44` |
| Airflow | `trigger_rule=one_failed` | DAG when 表达式族（后续可扩展） |

---

## 9. Input / Output 与现有流水线衔接

### 9.1 已有能力（保持不变）

- `${upstream.param}`：`InjectOutputParams` + `resolve.go`
- 重跑时 `InputParamsTemplate` 保留 `${...}` 不展开（`model_test.go` 已覆盖）
- Pipeline checkpoint rerun（`rerun_from_checkpoint`）

### 9.2 新增注入（Resume 时）

| 注入键 | 来源 | 用途 |
|--------|------|------|
| `_state` | `task_state` JSON | 阶段机完整状态 |
| `_phase` | state.phase | 脚本分支 |
| `_attempt` | 平台 | 日志与观测 |
| `_wake_reason` | `schedule` / `manual` / `callback` / `timeout` | 观测 |
| `_callback_token` | 平台签发的唤醒凭证 | 插件登记外部 webhook |

插件模板示例：

```yaml
input:
  ticket_id: ${create_ticket.ticket_id}   # 上游（若有）
  state_json: ${_state}                    # 本平台 Resume
  cursor: ${batch_step.cursor}             # 自引用 output（Resume 前一次）
```

### 9.3 日志：轮询覆盖

| `_log_mode` | 行为 | UI |
|-------------|------|-----|
| `append` | 默认，stdout 追加 | 完整日志 |
| `rotate_progress` | 同一 progress slice 覆盖 | 展示「最新一轮 + _progress」 |

---

## 10. Pipeline / DAG 行为

| 策略 | 说明 | 默认 |
|------|------|------|
| **Blocked** | 步骤 `等待中` 时下游不调度 | **是** |
| **Async branch** | 无依赖步骤可并行 | 模板可选（后续） |

| **Paused audit** | 存在 `待审核` 步骤时 Advance 冻结 | **是**（policy=pause / exit 44） |

Pipeline 层展示：

- `等待中`：「等待外部/下批 · 下次检查 HH:mm · 进度 x/y」
- `待审核`：「等待人工审核 · 步骤 {name} · [放行/重试/终止]」

---

## 11. 分阶段实施（评估用）

### Phase A · MVP（覆盖场景 A/B）

- [x] 退出码表 + Agent `Deferred` 翻译
- [x] Task `等待中` + catalog
- [x] `task_state` / `wake_at` 落库
- [x] Watchdog wake + Resume（state → input）
- [x] Orchestrator：`等待中` 不 Advance 下游依赖、不占 Agent 并发
- [x] 前端：DAG/详情展示等待中与「立即唤醒」

### Phase B · 语义产品化

- [x] Resume / Retry / Rerun（审核三入口 + 手动唤醒）
- [x] max_retry 与 exit 42/2 边界固化
- [x] `_log_mode=rotate_progress`
- [x] Job 编辑器：`on_failure_policy`、`default_poll_interval_sec`、`audit_timeout_sec`
- [x] **`on_failure_policy` 三态**（Job + 节点覆盖，兼容 `ignore_error`）
- [x] Task **`待审核`** + Pipeline `CurrentAuditTaskIds` + 人审 API
- [x] 运行详情：放行 / 重试 / 终止
- [x] 等待超时 / 审核超时 watchdog（`FLOW_STATEFUL_MAX_WAIT` / `FLOW_STATEFUL_AUDIT_TIMEOUT` + Job `audit_timeout_sec`）
- [x] UI：DAG / 步骤列表 / 节点视图展示 `_progress`、`wake_at`
- [x] UI：运行列表 Waiting / Audit 徽标 + Hero 本页统计
- [x] UI：Job 表单旁「插件退出码速查」
- [x] UI：插件市场「开发手册」页（退出码 / I/O / Callback / 失败策略）
- [x] UI：列表 `parked=audit|waiting` 快捷筛 + 待审时软展示「暂停审核」（落库仍 running）

### Phase C · 增强（按行业惯例落地）

- [x] Webhook callback resume（Task Token：`resume` / `heartbeat` / `success` / `failure`；resume/success/failure 消费 token）
- [x] 大 state artifact（超限 spill → `devops_task_state_blobs`，`task_state` 存 `_state_artifact`；可换对象存储）
- [x] 等待超时策略：默认 **fail**；可选 `_on_wait_timeout=wake` 强制再跑一轮
- [x] 审批权限：模板 `audit_roles`（可选）优先；空则回退运行快照 `run_roles`；唤醒仍用 `run_roles`
- [x] 超时前 escalation：`EscalateParkedApproachingTimeouts` + `AfterParkedEscalation` 钩子 + `FLOW_ESCALATION_WEBHOOK_URL`
- [x] exit 44 产品化文案：`人工门禁` / `失败待审`

---

## 12. 验收标准

### Phase A（有状态 deferred）

1. 插件仅 `exit 42` + output，步骤进入 **等待中**，Agent 槽位释放。
2. 到期后自动再次 RunTask，**input 含上轮 state**，ticket_id / cursor 不丢失。
3. `exit 0` 步骤成功，DAG Advance；`exit 1` + `block` 失败，可 max_retry；**42 不计 retry**。
4. 工单场景：poll 失败（exit 1）+ 手动 Resume **不**重新 create。
5. 分批场景：10 轮 exit 42 后 exit 0，cursor 从 0 到 1000 正确。
6. 取消流水线，`等待中` 步骤变取消。

### Phase B（失败策略 + 人审）

7. `continue`：步骤 exit 1 变 **忽略执行**，下游 `on_success` 仍推进，Pipeline 不因该步 failed。
8. `block`：步骤 failed 后 `on_failure` 分支可跑；全部完成后 Pipeline **failed**。
9. `pause`：步骤 exit 1 进入 **待审核**，Pipeline 冻结；**放行** 后下游推进。
10. `pause` + max_retry：自动重试耗尽后才进入待审核。
11. `exit 44`：未失败亦可进入待审核（manual_gate）。

### 示范插件

- [x] [`plugins/stateful_demo`](../../../plugins/stateful_demo/)：ticket / batch / gate 三种 mode

---

## 13. 非目标（本方案不做）

- 引入 Temporal/独立 workflow 引擎
- 运行中修改 DAG
- 强制的 JSON Schema 插件协议（退出码始终是主入口）
- 容器内长驻 poll（反模式，不在平台鼓励）

---

## 14. 待评估议题

| # | 议题 | 选项 | 建议 |
|---|------|------|------|
| 1 | `task_state` 存独立列 vs `status_extras` | 列更清晰 / extras 零迁移 | 独立 JSON 列 |
| 2 | deferred 是否统一用 42 | 固定 vs Job 可配置 | 平台固定 42，文档化 |
| 3 | `等待中` 是否算 Pipeline running | 是 / 单独 `waiting` | Pipeline 仍 running，步骤 waiting |
| 4 | output 与 task_state 双写 MVP | 仅 output / 双写 | MVP 双写，后拆 |
| 5 | `pause` 前先 max_retry 还是直接人审 | 直接 / 耗尽后再 pause | **耗尽后再 pause** |
| 6 | 人审「放行」落库态 | skip / success+warning | **skip** + audit 元数据 |
| 7 | Pipeline `paused` 独立 STATUS | 独立 / running 子态 | **保持 running**；列表软展示「暂停审核」+ `parked=audit` 筛选 |

---

## 15. 修订记录

| 日期 | 说明 |
|------|------|
| 2026-08-29 | 模板/运行 `notify_webhook_url`：按流水线配置 escalation 推送地址 |
| 2026-08-29 | escalation 产品化：列表/DAG/步骤面板「即将超时」；Mark* 清 stale；webhook 钩子 |
| 2026-08-29 | P3：`audit_roles` 人审分离；超时前 escalation（ratio + 钩子） |
| 2026-08-29 | P3 子集：`parked` 列表筛选；待审软展示「暂停审核」（不升格独立 STATUS） |
| 2026-08-29 | P2 产品化：运行列表 Waiting/Audit 徽标；Job 退出码速查 |
| 2026-08-29 | Callback：heartbeat/success/failure + token 消费；对齐 Step Functions |
| 2026-08-29 | 修复：Agent 回写 merge durable StatusExtras；Rerun 清 state；continue 跳过 max_retry；等待超时用 first_waiting_at |
| 2026-08-29 | Phase C：callback token、run_roles 人审、超时策略、大 state spill、产品化文案 |
| 2026-08-29 | 落地 Phase A/B 核心：退出码、等待中/待审核、wake、on_failure_policy、人审 API |
| 2026-08-28 | 补充 §8 失败传播三策略（block/continue/pause）+ 待审核 + exit 44 |
| 2026-08-28 | 初稿：退出码插件 API + 等待中平台语义 + 场景 A/B |
