# Crontab 模块设计

> 状态：**已落地实施**（2026-07-27）。对外能力摘要见 [README.md](./README.md)。

## 1. 目标与范围

在现有 Schedule / CronRecord / Job·流水线模板触发能力之上，补齐**生产级多实例**与**策略化调度**，并交付后台「定时任务」完整 UI。

| 纳入本阶段 | 说明 |
|------------|------|
| 分布式锁协调 tick/purge/reaper | mcube `lock.L()`，默认 Redis，可切 etcd provider |
| DB 乐观抢占 | `UPDATE ... WHERE next_triggered_at=?` 防双触发 |
| Overlap / Misfire | 重叠与漏跑策略 |
| History 清理 | 保留天数 + 最多条数 + 失败条保护 |
| 本地有界执行池 + stuck reaper | tick 不堵死；崩溃可回收 |
| 前端「定时任务」 | 流水线管理下 List/Form/Detail |

| 明确不做 | 说明 |
|----------|------|
| 自研锁表 / 直连 Redis API | 一律走 mcube lock |
| 独立选主框架 | 用分布式锁即可 |
| IsPublic 跨 NS 查询 | 字段可保留，本阶段不强化 |
| 失败自动重试队列 | record failed 即止 |
| Manual 同步等待终态 | HTTP 返回 `received`，前端刷新 |
| 与下游 Task 状态机深度对齐 | 有 task_id 可跳转查看 |

---

## 2. 现状诊断（为何要改）

当前**不是无状态服务**：

| 层 | 现状 | 问题 |
|----|------|------|
| 调度真相 | MySQL `Schedule` / `CronRecord` | 共享状态正确，但需多实例协议 |
| Tick | **每个实例**各自 mcron 扫描 | 扫描 QPS×N；抢占仅 `WHERE id=?`，有双跑风险 |
| 执行 | 进程内**同步** `executeTarget` | 下游慢会堵住整轮 due 扫描 |
| 故障 | 无 stuck 回收 | 若先推 next 再失败，可能丢触发或卡在中间态 |

目标形态：**DB 为调度真相（shared-state）+ mcube 锁减负选主 + DB 乐观抢占兜底 + 本机有界池快提交 + Reaper/Purge**。

```text
┌──────────────┐  TryLock crontab:tick   ┌─────────┐
│ instance A/B │ ───────────────────────►│ Redis*  │
│  (仅持锁方扫) │                         └─────────┘
└──────┬───────┘
       │ UPDATE next WHERE next=planned
       ▼
┌──────────────┐     RunTask / RunPipeline（快提交）
│    MySQL     │ ◄─────────────────────────────── 本地 Exec Pool
│ Schedule +   │
│ CronRecord   │ ◄── Reaper / Purge（各自持锁）
└──────────────┘
* lock provider 可切 etcd（mcube 支持后只改配置）
```

---

## 3. 多实例协调

### 3.1 分布式锁（mcube）

用法对齐 Agent 注册：

```go
l := lock.L().New("crontab:tick", ttl)
if err := l.TryLock(ctx); err != nil {
    return nil // 本实例跳过本轮
}
defer l.UnLock(ctx)
// 长任务可按需 Refresh
```

配置（[`server/etc/application.toml`](../../../etc/application.toml)）：

```toml
[redis]
  endpoints = ["127.0.0.1:6379"]

[lock]
  provider = "redis"   # 生产默认；本地单机可 gocache；日后可 etcd
```

**锁键**

| Key | 建议 TTL | 职责 |
|-----|----------|------|
| `crontab:tick` | ≈ `2 × tick 周期`（如 120s） | 仅持锁实例执行 `TickDueSchedules` |
| `crontab:purge` | 10m | 历史清理选主 |
| `crontab:reaper` | 2m | stuck `received` 回收选主 |
| `crontab:schedule:{id}` | 可选 | 单调度互斥增强；默认不强制，靠 DB 抢占 |

禁止业务代码直接调 Redis；换 etcd 只改 `[lock].provider`。

### 3.2 DB 乐观抢占（硬保证）

Tick 路径（持锁实例内）：

1. 读取 due 行，快照 `planned = next_triggered_at`
2. 按 Misfire 计算新 `next` 与待执行 `fireTimes`
3. 执行：

```sql
UPDATE devops_pipeline_cron_schedules
SET last_triggered_at = ?, next_triggered_at = ?
WHERE id = ? AND enabled = true AND next_triggered_at = ?;  -- = planned
```

`RowsAffected == 0` → 放弃（不写 record、不入队）。

ManualTrigger：**不修改** `next_triggered_at`；可更新 `last_triggered_at`；仍走 Overlap。

| 机制 | 职责 |
|------|------|
| 分布式锁 | 降扫描/清理 QPS，多实例「一个干活」 |
| DB 条件更新 | 防双触发硬保证（Manual、锁边界、双活） |

---

## 4. 执行模型

### 4.1 顺序：先占钟，再投递

```text
claim(next) 成功
  → 写 CronRecord(received|skipped)
  → 需执行则入本机有界池
  → worker: RunTask/RunPipeline → 回写 success/failed
```

时钟推进与下游执行解耦，避免慢流水线堵住 tick。

### 4.2 本地执行池

| 配置 | 默认 | 说明 |
|------|------|------|
| `CRONTAB_EXEC_WORKERS` | 8 | worker 数 |
| `CRONTAB_EXEC_QUEUE` | 64 | 队列长度 |

- 队列满：该 record 立即 `failed`，message=`exec queue full`，tick 继续  
- Manual：同样入队；HTTP **立即返回** `status=received`  
- 池为**进程内**状态；崩溃靠 Reaper 补偿（下游 Task/Pipeline 本身已落库排队）

### 4.3 Stuck Reaper

持锁 `crontab:reaper`：

- 条件：`status=received AND triggered_at < now - CRONTAB_RECEIVED_TIMEOUT`（默认 **10m**）
- 动作：`UPDATE ... SET status=failed, message='exec timeout or instance lost' WHERE id=? AND status=received`
- 已有 `task_id` / `pipeline_task_id`：触发侧仍标 failed；下游可继续，UI 可跳转查看

---

## 5. 调度策略

### 5.1 OverlapPolicy（重叠）

| 值 | 语义 | 默认 |
|----|------|------|
| `forbid` | 存在 in-flight 则本次写 `skipped`，时钟仍推进 | ✓（对齐 K8s CronJob，防堆积） |
| `allow` | 允许与未完成触发并发 | |

**in-flight**：该 `schedule_id` 存在 `status=received` 的 CronRecord。  
Manual 同样遵守。

#### 与流水线准入闸（模板 `overlap_policy`）的关系

两层独立，勿混为一谈。矩阵见 [`../pipeline/ADMISSION_DESIGN.md`](../pipeline/ADMISSION_DESIGN.md) §7.6：

| Crontab | 模板 | 说明 |
|---------|------|------|
| `forbid` | * | cron 层先挡叠触发 |
| `allow` | `forbid` | 可 409；cron record 记失败 |
| `allow` | `queue` | 允许但危险：cron 可 SUCCESS 且 Message 含「等待资源组」；靠 waiting 深度监控 |
| `allow` | `replace` | 系统触发 **强制降级 queue**（仅 manual 可真正 replace） |

建议：高频 cron 用 crontab `forbid`；避免 `allow + queue + coalesce=none`。

### 5.2 MisfirePolicy（漏跑）

对齐 Quartz 一类语义：

| 值 | 语义 | 默认 |
|----|------|------|
| `skip` | 从 **now** 算 next；中间槽位不补跑 | ✓ |
| `fire_once` | 补跑 **1** 次，再从 now 算 next | |
| `fire_all` | 从原 `planned` 起按 cron 迭代补跑至 now；条数 ≤ `max_catch_up`（默认 **5**） | |

字段：`misfire_policy`、`max_catch_up`。

Manual：**忽略 misfire**（恰好 1 次），不改 next。

`fire_all` 截断时在最后一条 record.message 注明 `truncated`。

### 5.3 History 清理策略（行业对齐）

触发审计表增长快；业界常见 **时间 + 条数**（Jenkins Discard old builds），K8s CronJob 则偏条数并区分成功/失败。

**本模块采用：Jenkins 式双维度 + 失败处理策略（可保护 / 可优先清理）。**

#### 行业里「失败」怎么对待？

| 场景 | 常见做法 |
|------|----------|
| **构建/Job 产物历史**（Jenkins、K8s CronJob） | 多数 **多留失败**：失败更有排障价值；K8s 甚至单独设 `failedJobsHistoryLimit` |
| **高频触发审计 / 投递日志**（本模块 CronRecord） | 大量 `failed` 常常是「Job 不存在、队列满、参数错」等重复噪声；**默认场景下优先丢掉失败、留成功链路** 是合理产品选择，但不是「行业唯一标准」 |

因此做成 **可配置**，而不是写死某一种：

- 默认偏运维省心：可选「优先清理失败」  
- 需要排障的调度：改为「保护失败」并提高 `history_keep_failed_max`

#### 字段（Schedule 级，可覆盖全局）

| 字段 | 语义 | `0` | `-1` / 其它 |
|------|------|-----|-------------|
| `history_retention_days` | 保留多久 | 用全局默认 | `-1`：不按时间删 |
| `history_retention_max` | 最多保留条数 | 用全局默认 | `-1`：不按条数删 |
| `history_failed_priority` | 失败记录在清理时的优先级 | — | 见下表 |
| `history_keep_failed_max` | 在 `protect` 模式下至少保留最近失败条数 | 用全局默认 | `-1`：不特殊保护 |

`history_failed_priority`：

| 值 | 语义 | 建议默认 |
|----|------|----------|
| `prefer_purge` | **优先清理** `failed` / `skipped`：超限时先删失败类，再删更早的成功 | ✓ 适合本模块默认（触发审计噪声多） |
| `protect` | **优先保留** 失败：超限删除时跳过最近 `keep_failed_max` 条 `failed`（偏 Jenkins/K8s 排障习惯） | 排障型调度选用 |

全局默认（IOC / env）：

| Env | 默认 |
|-----|------|
| `CRONTAB_HISTORY_RETENTION_DAYS` | 30 |
| `CRONTAB_HISTORY_RETENTION_MAX` | 500 |
| `CRONTAB_HISTORY_FAILED_PRIORITY` | `prefer_purge` |
| `CRONTAB_HISTORY_KEEP_FAILED_MAX` | 20 |

> 当 `failed_priority=prefer_purge` 时，`keep_failed_max` **仍生效**：表示「再激进也至少留最近 N 条失败」的安全阀（可配 `0` 表示失败也可删光）。默认建议 N=5～20，避免偶发故障完全无痕迹。

#### 删除语义（Purge，对每个 schedule）

1. 解析生效配置（字段 `0` → 全局）  
2. **`received` 永不因清理删除**（交给 Reaper）  
3. **按时间**：`days != -1` 时，超过天数的进入「可删候选」  
4. **按条数**：`max != -1` 时，按 `triggered_at DESC` 排名 `> max` 的进入「可删候选」  
5. **失败优先级**（在可删候选上排序真正删除顺序）：  
   - `prefer_purge`：候选内先删 `failed`/`skipped`，再删 `success`；但最近 `keep_failed_max` 条 `failed` 移出候选（安全阀）  
   - `protect`：候选内最近 `keep_failed_max` 条 `failed` 移出候选，其余按时间从旧到新删  
6. **双 -1**（days 与 max 均不限制）：跳过该 schedule  
7. 分批 DELETE

时间与条数仍是 **并集构成候选**；`failed_priority` 决定候选内删谁、谁豁免。

Purge：持锁 `crontab:purge`；按 schedule 分批（`CRONTAB_PURGE_BATCH`，默认 5000）；周期 `CRONTAB_PURGE_CRON`（默认 `@every 6h`）。

删除 Schedule：**级联删除**其全部 CronRecord。

#### UI（清理策略区块）

- 保留天数 / 最多条数  
- **失败处理**：优先清理失败（默认）｜保护失败  
- 至少保留失败条数（两种模式下都显示；`prefer_purge` 下文案为「安全阀：至少留 N 条失败」）  
- 说明：触发失败多为投递噪声时可优先清理；需要对照失败原因时改「保护失败」

---

## 6. 数据模型增量

表：`devops_pipeline_cron_schedules` / `devops_pipeline_cron_records`（现有）。

`ScheduleSpec` 新增：

```text
overlap_policy            // allow | forbid
misfire_policy            // skip | fire_once | fire_all
max_catch_up              // default 5
history_retention_days    // 见 §5.3
history_retention_max
history_failed_priority   // prefer_purge | protect
history_keep_failed_max
```

已有重要字段：`enabled`、`cron_expr`、`timezone`、`target_type`、`target`、`labels`（含 Secret 轮转互链）、`next_triggered_at`、`last_triggered_at`。

`CronRecord.status`：`received` | `success` | `failed` | `skipped`（skipped 本阶段真正写入）。

### 推荐索引

```text
(enabled, next_triggered_at)           -- due 扫描
(schedule_id, status)                  -- overlap / in-flight
(schedule_id, triggered_at)            -- 列表与按条数清理
(schedule_id, status, triggered_at)    -- 失败保护查询
```

---

## 7. 配置一览

| Env / 字段 | 默认 | 说明 |
|------------|------|------|
| `CRONTAB_TICK_CRON` | `@every 1m` | 扫描周期 |
| `CRONTAB_TICK_BATCH` | 100 | 每轮最多处理 due 条数 |
| `CRONTAB_TICK_LOCK_TTL` | 120s | tick 锁 TTL |
| `CRONTAB_EXEC_WORKERS` | 8 | 执行池 |
| `CRONTAB_EXEC_QUEUE` | 64 | 执行队列 |
| `CRONTAB_RECEIVED_TIMEOUT` | 10m | stuck 判定 |
| `CRONTAB_PURGE_CRON` | `@every 6h` | 清理周期 |
| `CRONTAB_PURGE_BATCH` | 5000 | 单批删除上限 |
| `CRONTAB_HISTORY_RETENTION_*` | 见上 | 全局清理默认 |
| `[lock].provider` | `redis` | mcube 锁后端 |

---

## 8. 审计与 API

- Tick / Manual 均记录领域事件 `cron_schedule.triggered`（label 含 `cron_schedule_id`、`trigger_source`）  
- Create/Update：从 token 写 `Creator` / `CreatorUserId`  
- 既有 HTTP：`/api/devops-server/v1/crontab`（CRUD、trigger、records）保持兼容并承接新字段  

### Target（不变）

- `job`：`job_id`/`job_name` + `env_name` → `RunTask`  
- `pipeline_template`：`template_id` + params → `RunPipeline`  
- `trigger_policy`：挂已有触发策略 → `FirePolicy`（准入 waiting 时 CronRecord.Message 须含「等待资源组」）

### 与 Secret 轮转

Secret `rotation_policy.mode=automatic` 会回写 Schedule `labels`：

- `secret_id` / `secret_name` / `purpose=secret_rotation`
- 要求 `target_type=job` 且 `target.job_id` 匹配
- **同 namespace**：Secret / Job / Schedule 必须一致（禁止跨空间公开 Job）

**运行时（待实施）**：execute 检测到上述 labels 时，mint Rotation Token、强制注入 Job 入参（`rotation_token` / `secret_id` / `rotation_api_base` / `ROTATION_STEP=all` 等），再 `RunTask`。Job 凭 token 调 `POST /secrets/rotate` 回写。完整契约见 [`../secret/DESIGN.md`](../secret/DESIGN.md)「轮转运行时契约」。

详见 [`../secret/DESIGN.md`](../secret/DESIGN.md)。

---

## 9. 前端 UI（实施阶段）

- 菜单：流水线管理 → **定时任务**（Job 与「运行任务」之间）  
- 路由：`/develop/schedules`、`create`、`:id/edit`、`:id`  
- 页面：Hero 列表 / 表单 / 详情（触发记录 Tab + 操作日志）  
- 表单策略区：Overlap、Misfire、`max_catch_up`、清理策略（天数/条数/**失败优先清理或保护**/保留失败数）  
- 规约：list-page-hero、detail-page-hero、footprint-back、ui-square  

---

## 10. 验收清单（实施后）

- [ ] 两实例同时 tick：仅一侧持锁扫描；同一 `next` 仅一侧 claim 成功  
- [ ] `forbid` 下连续触发可见 `skipped`  
- [ ] `fire_all` 补跑 ≤ `max_catch_up`，next 正确  
- [ ] 执行池满：record=`failed`，tick 不堵死  
- [ ] 杀进程后：超时 `received` 被 reaper 标 `failed`  
- [ ] 超天数或超条数被 purge；`prefer_purge` 时失败先于成功被删；`protect` 时失败条在 keep_failed 内保留  
- [ ] UI CRUD / 启停 / 手动触发可用；Secret 轮转仍可选 Schedule  

---

## 11. 实施顺序（评审通过后）

1. 本文定稿 + README 指向  
2. `[lock] provider=redis` + 锁封装 tick/purge/reaper  
3. 模型字段 / 枚举 / 索引 / 乐观抢占 / misfire / overlap  
4. 执行池 + reaper + history purge  
5. API Creator、级联删、事件补齐  
6. 前端菜单 + 三页 + API client  

---

## 12. 修订记录

| 日期 | 说明 |
|------|------|
| 2026-07-27 | 初稿：多实例锁+DB 抢占、misfire/overlap、历史双维度清理、执行池、UI 范围；待评审 |
| 2026-07-27 | 清理策略补 `history_failed_priority`（prefer_purge / protect）；默认优先清理失败噪声 |
| 2026-07-27 | 落地实施：锁 tick/purge/reaper、乐观抢占、执行池、级联删、前端三页 |
