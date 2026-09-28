# 流水线准入闸（Admission）设计

> **状态**：长期方案定稿；**A0–A9 已封口**（核心 + 平台化；见 §13）。  
> **真源**：本文。实现不得另起「模板队列」子系统或把准入等待塞进 Agent 容量队列。  
> **关联**：[`README.md`](./README.md)、[`PRODUCT_DESIGN.md`](./PRODUCT_DESIGN.md)、[`impl/concurrency.go`](./impl/concurrency.go)、[`../agent/DISPATCH_DESIGN.md`](../agent/DISPATCH_DESIGN.md)（执行层队列）、[`../crontab/DESIGN.md`](../crontab/DESIGN.md)（Overlap 语义对齐）。

---

## 1. 一句话

**谁跟谁互斥、撞锁怎么办、积压如何自愈**——三件事都在**流水线准入闸**解决；Agent 队列只负责「有没有槽跑」，不管「能不能开这一条流水线」。

shop-web 与 shop-api 争同一模板锁 → 今天直接 409，是准入问题。长期方案给出：**锁作用域 + 重叠策略 + 硬边界**，让「串行等待」可控，而不是无界排队拖死系统。

---

## 2. 两层模型（禁止串味）

```text
触发（手动 / webhook / cron / 蓝图）
        │
        ▼
┌──────────────────────────────────────────────┐
│  L-Admission  流水线准入闸                      │
│  锁键、重叠策略、准入等待、深度/时限/合并          │
│  真相：PipelineTask（含 admission_* 字段）       │
└──────────────────────────────────────────────┘
        │ 获准后 Advance
        ▼
┌──────────────────────────────────────────────┐
│  L-Execution  Agent 容量队列（已有）            │
│  (ns, env) 槽位、Task.queued、wake              │
│  见 DISPATCH_DESIGN                            │
└──────────────────────────────────────────────┘
```

| | 准入闸（本设计） | Agent 容量队列（已有） |
|--|------------------|------------------------|
| 问什么 | 「这条流水线能不能开跑 / 要不要等上一把锁」 | 「有没有 Agent 槽跑步骤」 |
| 单元 | **PipelineTask** | **Task（步骤）** |
| 满了怎么办 | 拒绝 / 等待 / 合并 / 替换（见 §4） | 步骤 `queued` 或 `QUEUE_FULL` |
| 禁止 | 把「等模板锁」记成 Task.queued | 在 Select 里再查模板锁 |

**铁律**：准入未通过时，**不得**领取步骤、不得占 Agent 槽、不得写 workspace。等待中的运行在 UI 上必须一眼看出是「等锁」，不是「Agent 忙」。

---

## 3. 锁作用域（Lock Scope）——谁跟谁互斥

准入闸的互斥键：

```text
admission_key = hash(
  namespace,
  scope_kind,      // template | group | template_app
  scope_id           // template_id | concurrency_group | template_id + app_key
)
```

同一 `namespace` + 同一 `admission_key` 下，**持锁运行数 ≤ max_concurrent**（v1 固定为 **1**；预留字段，见 §9）。

### 3.1 作用域枚举

| `lock_scope` | 锁键 | 默认 | 何时用 |
|--------------|------|------|--------|
| `template` | `ns + template_id` | ✓（`concurrency_group` 为空时） | 同一模板定义全局串行 |
| `group` | `ns + concurrency_group` | 填了并发组时 | 多模板共用一套互斥资源（集群、发布目标） |
| `template_app` | `ns + template_id + app_key` | 模板显式开启 | **同一模板、不同应用并行**（shop-web ∥ shop-api） |

`app_key` 解析顺序（Expand / Run 时写入运行记录，禁止运行中改）：

1. labels / params：`service_id` / `service_name` / `service`（同一 Application 下多服务可并行）  
2. 否则：`application_id` / `application` / `blueprint_entity` / `app_id` / `app`  
3. 否则：`blueprint_plan_key`  
4. 都缺 → **降级为 `template`**，写入 label `admission_app_key_missing=1`，并在备注说明「无 app_key，按整模板串行」

### 3.2 与现有 `concurrency_group` 的关系

| 字段 | 角色 |
|------|------|
| `concurrency_group` | **资源组名**（GitLab `resource_group` / Jenkins lockable resource） |
| `lock_scope` | 如何用组名 / 模板 id / 应用键拼锁 |

兼容：

- `concurrency_group` 非空 → 行为等价 `lock_scope=group`（跨模板互斥）  
- `concurrency_group` 空且未开 `template_app` → `lock_scope=template`（现状）  
- 开了 `template_app` 且无 group → 同模板不同应用可并行  

**禁止**：在同一把锁上「允许多个并行」却仍叫串行资源组——那是 `overlap_policy=allow` 或提高 `max_concurrent`，不是 scope 魔术。

---

## 4. 重叠策略（Overlap Policy）——撞锁怎么办

对齐 crontab `overlap_policy` 与 Argo/K8s 语义，模板级配置（运行请求可只读覆盖，默认跟模板）：

| `overlap_policy` | 锁被占用时 | 默认 | 典型场景 |
|------------------|------------|------|----------|
| `forbid` | **立即拒绝**（409 / 触发侧记 skipped） | ✓（与现状、CronJob forbid 一致） | 人工点跑、明确不要叠 |
| `queue` | **准入等待**：落 PipelineTask，获锁后再 Advance | 可选 | Webhook / 蓝图要「自动排在后面」 |
| `allow` | **跳过互斥检查** | 显式 opt-in | 确认无共享副作用 |
| `replace` | **取消当前持锁运行，本请求立即获锁** | 显式 opt-in；**仅 manual** | 「只保留最新一次」的人工抢跑 |

### 4.1 `queue` 不是新队列产品

产品文案用：**准入等待 / 等待资源组**。  
实现：PipelineTask 进入 `pending` + `admission_state=waiting`，**不**新建「模板队列」服务、**不**占用 Agent 等待索引。

**明确不做** Redis 热索引（`pipeline:admission_wait:*` ZSET）。真相永远是 MySQL 行；Kick / 排位以 DB 扫描为准。

### 4.2 `replace` 边界

- 只取消 **同一 admission_key** 上的持锁运行（running/pending 已获锁；含 `materializing`）  
- **不**取消其它应用的锁  
- 被替换方：`canceled`，原因码 `ADMISSION_REPLACED`  
- 若持锁方已进入人工门禁（待审核）且 `replace_after_gate=false` → **降级为 queue**（不定 forbid，保证可观测排队）  
- **权限**：仅 `trigger_source=manual` 允许真正 replace。webhook / cron / API Key / blueprint / deploy 等系统触发若模板配了 replace，运行时 **强制降级为 queue**，并打 label `admission_replace_degraded=1`  
- 锁空闲但已有 waiting 时：manual replace **可插队获锁**（紧急通道）；须审计；非 manual 已降级为 queue 则 FIFO

---

## 5. 稳定性：硬边界（防「永远跑不完」）

**无界 `queue` 禁止入库。** 下列边界全部强制；模板可收紧，**不可放宽过全局上限**（`min(模板值, 全局 cap)`）。

### 5.1 深度（Depth）

| 限额 | 默认 | 含义 |
|------|------|------|
| `max_admission_waiting_per_key` | **20** | 同一 `admission_key` 上最多多少条「等锁」 |
| `max_admission_waiting_per_namespace` | **200** | 单空间准入等待总上限 |
| `max_admission_waiting_global` | **5000** | 全平台准入等待总上限 |

超出 → **拒绝入队**（稳定码 `ADMISSION_QUEUE_FULL`，HTTP **429**），触发侧记 failed/skipped，**禁止静默丢弃无痕迹**。

### 5.2 时限（Deadline）

| 字段 | 默认 | 行为 |
|------|------|------|
| `admission_wait_sec` | **3600**（1h） | 入队时写入 `admission_deadline` |
| 看门狗 | 与流水线超时扫描同进程 | 到期 → 运行 `failed`，码 `ADMISSION_WAIT_TIMEOUT` |

到期**不得**无限续期。模板可配更长，受全局 `PIPELINE_ADMISSION_WAIT_SEC_CAP`（默认 86400）钳制。

### 5.3 合并（Coalesce）——打爆发的第一道闸

| `coalesce_policy` | 语义 | 默认建议 |
|-------------------|------|----------|
| `none` | 每次触发一条等待 | 人工 / 低频 |
| `same_fingerprint` | 同 key + 同指纹已有 waiting → **拒绝新建**（409 `ADMISSION_COALESCED`） | Webhook / 蓝图可选 |
| `keep_latest` | 同指纹只保留**最新**等待；旧 waiting → `canceled` `ADMISSION_COALESCED` | 高频推送推荐 |

**指纹**至少包含：`admission_key + trigger_source + coalesce_dims`。  
`coalesce_dims` 模板可配并快照到运行行；常用 `application_id` / `git_ref` / `commit_sha`；缺省见 `DefaultCoalesceDims()`。

**原则**：只合并未获锁的 waiting；**绝不**合并已 running / materializing。

### 5.4 入队公平与饿死

- 等待集按 `admission_enqueued_at ASC` FIFO 获锁  
- **禁止** VIP 插队字段（v1）  
- `keep_latest` 淘汰不算饿死；manual replace 插队须审计  

### 5.5 获锁后仍可能堵在 Agent——两段等待要分开看

```text
[admission waiting] → materializing → acquired → pending/running → 步骤可能再 [agent queued]
```

| 现象 | 用户看到 | 运维动作 |
|------|----------|----------|
| 准入等待堆积 | 「等资源组 / 上一趟未结束」 | 查谁持锁、是否该 replace/拆 scope |
| Agent 排队堆积 | 「等执行节点」 | 扩 Agent / 调 env 并发 |

**禁止**把两者合成一个「队列长度」大盘。

---

## 6. 状态机（PipelineTask）

### 6.1 字段与语义

现状：`pending | running | success | failed | canceled`。

| `admission_state` | 语义 |
|----------------|------|
| `none` | 未参与互斥（allow / 无 key）或终态清空；**不是**持锁标记 |
| `waiting` | 等资源组；无步骤、不占 Agent |
| `materializing` | 已 CAS 获锁、正在落 DAG；**算持锁**；Reconcile **不得** Advance |
| `acquired` | 已获锁且步骤已落库（或正在推进） |

其它字段：`admission_key` / `admission_enqueued_at` / `admission_deadline` / `admission_waits_on` / `admission_fingerprint` / `tasks_snapshot` / `coalesce_dims`（运行快照）。

状态流转：

```text
RunPipeline
  ├─ allow / 无 key ──► admission_state=none → 落步骤 Advance
  ├─ forbid + 锁忙 ──► 不建等待行 → 409
  ├─ queue + 未超限 ──► pending + waiting（不 Advance）
  ├─ queue + 超限 ──► 429 ADMISSION_QUEUE_FULL
  ├─ same_fingerprint 撞车 ──► 409 ADMISSION_COALESCED
  └─ replace（仅 manual）──► 取消持锁方(skipKick) → materializing → acquired → Advance
      └─ 非 manual ──► 降级 queue

waiting ──(Kick FIFO)──► materializing ──(落步骤)──► acquired → Advance
waiting ──(deadline)──► failed(ADMISSION_WAIT_TIMEOUT)
waiting ──(用户取消)──► canceled
waiting ──(keep_latest)──► canceled(ADMISSION_COALESCED)

materializing 且空 DAG ──► failed(ADMISSION_EMPTY_DAG) → Kick 下一名
materializing 卡住（进入 materializing 后 >5m 仍无步骤，按 update_at）──► 看门狗 FailStuckMaterializing → failed + Kick
持锁过久（>30m）──► 看门狗 Warn（不自动杀）
```

### 6.2 与「流水线 pending」展示

- 列表标签：`等待资源组`（waiting）vs `进行中`（acquired / materializing）  
- 详情：排位、持锁 id、截止时间  

### 6.3 并发穿透防护

| 风险 | 防护 |
|------|------|
| 锁刚释放、waiting 未晋升时新请求抢跑 | **有 waiting 禁止抢锁**：queue→入队；forbid→409；仅 manual replace 可插队 |
| 双请求同时见锁空闲双 Create | 落库后 `ensureSoleAdmissionHolder`；败者 forbid 回滚 / queue 降级 waiting |
| Kick 晋升与 Reconcile 交叉 | 晋升 CAS → **materializing**；Reconcile 跳过 waiting/materializing/无步骤 pending |
| coalesce / 深度 check-then-act | 入队后 reconcile；取消/超时 CAS |
| replace 取消后 Kick 抢跑 | **skipKick** |
| 空 snapshot 假成功 | `materializeAndStart` 空 DAG → **failed**，禁止 MarkedSuccess |

持锁方终态 → `KickAdmissionWait(admission_key)`。

---

## 7. 真实场景与异常清单

### 7.1 爆发触发（webhook 风暴）

| 风险 | 机制 |
|------|------|
| 等待条数爆炸 | per-key / per-ns / global cap → **429** |
| 同内容重复等 | coalesce |
| 触发方疯狂重试 | forbid→409；queue→**202**；queue_full→**429** 退避 |

Webhook 新建模板建议值：`overlap_policy=queue` + `coalesce_policy=keep_latest`（不强制改存量）。

### 7.2 持锁运行卡死 / 僵尸

流水线超时 / escalate；orphan Kick；等待方 deadline；持锁过久 Warn（看门狗）。

### 7.3–7.5

见历史条款：FIFO、拆 `template_app`、蓝图单 plan API——`QUEUE_FULL` 仅失败该 plan，**调用方负责继续其它 plan**（编排层不自动批跑）。

### 7.6 Cron + 模板锁双重策略（矩阵）

| Crontab `overlap_policy` | 模板 `overlap_policy` | 行为 |
|--------------------------|----------------------|------|
| `forbid` | * | cron 层先挡叠触发 |
| `allow` | `forbid` | 可 409；cron record failed/skipped |
| `allow` | `queue` | **允许但危险**：cron 仍可 SUCCESS，但 Message 须含「等待资源组」；靠 waiting 深度监控 |
| `allow` | `replace` | 系统触发 **降级 queue**（§4.2） |

建议：高频 cron 用 crontab `forbid`；避免 `allow + queue + coalesce=none` 堆积。详见 [`../crontab/DESIGN.md`](../crontab/DESIGN.md) §5.1 附注。

### 7.7–7.10

取消 waiting/持锁 → Kick；无 VIP 插队；DB 为真相；双 Kick CAS；入队失败禁止半套状态。  
审计：enqueue / acquire / wait_timeout / coalesced / replaced / queue_full / empty_dag 一等公民事件。  
waiting 期间不重 Expand；获锁用入队快照。

---

## 8. API / 触发契约

### 8.1 RunPipeline / RunBlueprintPipeline 响应

| 策略结果 | HTTP | Body |
|----------|------|------|
| 立即获锁并启动 | 200 | PipelineTask |
| 进入准入等待 | **202** | `admission_state=waiting` |
| forbid / busy / coalesced | **409** | 稳定码 |
| 队列满（key/ns/global） | **429** | `ADMISSION_QUEUE_FULL` |
| replace 成功（manual） | 200 | 新运行；旧 canceled |

Webhook / cron / 蓝图：**必须**识别 202，记「等待资源组」，禁止当失败重打。

### 8.2 查询

- 列表可筛 `admission_state=waiting`  
- Describe 带 `admission_queue_position`  
- `GET /pipeline_task/admission_stats`：waiting/holding + 进程计数  

### 8.3 Catalog

前端禁止写死枚举：**以 pipeline catalog 为准**（`GET /pipeline_task/catalog`）。模板编辑器复用该 catalog；不要求 template catalog 再镜像一份。

---

## 9. 配置面（模板字段）

| 字段 | 类型 | 默认 |
|------|------|------|
| `lock_scope` | `template` \| `group` \| `template_app` | 见 §3.2 |
| `concurrency_group` | string | 空 |
| `overlap_policy` | `forbid` \| `queue` \| `allow` \| `replace` | `forbid` |
| `coalesce_policy` | `none` \| `same_fingerprint` \| `keep_latest` | `none`；Webhook 建议 `keep_latest` |
| `coalesce_dims` | string[] | 默认 dims；运行行持久化快照 |
| `max_admission_waiting` | int | 0=全局默认；**clamp ≤ 全局 per-key cap** |
| `admission_wait_sec` | int | 0=3600；**clamp ≤ WAIT_SEC_CAP** |
| `replace_after_gate` | bool | true |
| `max_concurrent` | — | **v1 不实现 >1** |

全局（IOC / env）：

| Env | 默认 |
|-----|------|
| `PIPELINE_ADMISSION_MAX_WAITING_PER_KEY` | 20 |
| `PIPELINE_ADMISSION_MAX_WAITING_PER_NS` | 200 |
| `PIPELINE_ADMISSION_MAX_WAITING_GLOBAL` | 5000 |
| `PIPELINE_ADMISSION_WAIT_SEC` | 3600 |
| `PIPELINE_ADMISSION_WAIT_SEC_CAP` | 86400 |

---

## 10. 观测与告警

- DB：`waiting_depth` / `holding_count`（holding 谓词与 `listAdmissionHolders` 一致：含 `acquired`/`materializing`/兼容 `none`）  
- 进程：`reject_*`（含 replaced）/ `enqueue_total` / `acquire_wait_avg_ms`  
- 看门狗：超时 + orphan Kick；**按活跃 namespace** 扫近 cap（≥80%）Warn；持锁过久 Warn  
- 前端：列表/详情区分「等待资源组」/「落步骤中」；运维只读展示 `admission_stats`（waiting_depth + holding_count）  
- catalog：`admission_presets`（如 webhook=queue+keep_latest）与 `coalesce_dim_presets` 为配置面真源  
- **禁止**与 Agent queued 合成一张「队列长度」大盘  

---

## 11. 明确不做

- 独立「模板队列」中间件 / Redis 准入索引  
- 准入等待占用 Agent `agent:wait:*`  
- 无 deadline、无深度上限的 queue  
- waiting 期间静默换成新模板定义再跑  
- 跨 namespace 资源组  
- v1 的 `max_concurrent>1`  
- waiting VIP 插队  

---

## 12. 与 shop-web / shop-api 的长期落点

| 目标 | 配置 |
|------|------|
| 两应用并行 | `lock_scope=template_app` + 各带 service/application 键 |
| 同环境串行排队 | 同一 `concurrency_group` + `queue` + `keep_latest` |
| 只保留最新（打断进行中） | **manual** `replace`；系统触发用 `queue+keep_latest` |

---

## 13. 分期实现

| 阶段 | 交付 | 状态 |
|------|------|------|
| **A0 模型** | 字段 + catalog + 锁键 | ✅ 核心 |
| **A1 queue** | waiting / 深度 / deadline / Kick / 202 | ✅ 核心 |
| **A2 coalesce** | fingerprint + keep_latest / same_fingerprint | ✅ 核心 |
| **A3 template_app** | lock_scope + app_key | ✅ 核心 |
| **A4 replace** | skipKick + 门禁降级 queue | ✅ 核心 |
| **A5 观测** | 列表筛 / 排位 / stats API / orphan Kick | ✅ |
| **A6 正确性与安全** | materializing、空 DAG 失败、非 manual replace→queue | ✅ 已评审封口 |
| **A7 契约与配置** | 429/202、env clamp、dims/caps UI、文档去歧义 | ✅ 已评审封口 |
| **A8 跨层矩阵** | cron×模板矩阵、webhook 建议、蓝图 202 | ✅ 已评审封口 |
| **A9 观测审计** | 一等公民事件、holding 谓词、多 ns 近 cap、前端 stats | ✅ 已评审封口 |

出门标准回顾：每阶段先对照本文评审，修偏差后再进下一阶段；禁止零散补丁绕过真源。

---

## 14. 决策摘要

1. **两层**：准入闸 ≠ Agent 队列。  
2. **两旋钮**：`lock_scope` + `overlap_policy`。  
3. **queue 必须有界**：深度 + deadline + 合并 + 全局 clamp。  
4. **爆发靠合并，不靠无限排队。**  
5. **replace 仅 manual**；系统触发降级 queue。  
6. **HTTP**：busy/coalesced=409；queue_full=429；waiting=202。  
7. **获锁落 DAG 用 materializing**，禁止 Reconcile 空推进假成功。  
8. **不发明「模板队列」品牌**；DB 真相 + 有限等待 + Kick。
