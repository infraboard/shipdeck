> **状态**：Phase 2 设计归档；以实现以 [../README.md](../README.md) 为准；打回为 Phase 3。

# 蓝图 Stage 完成确认与准入（Completion & Admission）方案

> **状态**：**已确认 frozen**（v0.5.2）  
> **适用范围**：Pipeline Center · 所有启用 `supports_stages` 的蓝图场景；首期落地 **`multi_app`（应用批量发布）**  
> **关联文档**：`docs/stage-rollback-design.md`、`docs/stage-owner-auth-design.md`、`plugins/bpm_audit/README.md`  
> **关联系统**：`server/flow/blueprint`（后端）、发布中心前端

---

## 0. 用户心智模型（先读本节）

### 0.1 三个动作

| 动作 | 何时 | 说明 |
|------|------|------|
| **执行** | 每个 stage | Run 流水线；生产若配置了 **准入模板**，先 Run 准入再 Run 发布 |
| **确认完成** | 流水线成功后 | 负责人确认 + 可选填写 **交接文档 / 链接** |
| **关闭发布单** | 结束整张单 | 系统自动 Cancel 进行中任务，并标注 **发布成功 / 发布失败 / 发布终止** |

无「废弃」按钮；**关闭即结束**。

### 0.2 两个模板（创建蓝图时）

与现有「按阶段选主模板」并列，多一个可选下拉：

| 配置 | 必填 | 说明 |
|------|------|------|
| **主模板** `default_templates.{stage}` | dev/test/prod 必选 | 阶段发布流水线 |
| **准入模板** `admission_templates.{stage}` | **生产必选**；提测可选 | 未配置 = 该阶段无准入；配置后多一条 `-admission` 计划 |

### 0.3 发布结果（关单自动推断）

| 系统值 | 用户文案 | 含义 |
|--------|----------|------|
| `success` | **发布成功** | 路径上全部应用×阶段均已确认完成（`passed`） |
| `failed` | **发布失败** | 至少一个阶段流水线/准入 **失败**（stage `failed`） |
| `aborted` | **发布终止** | 未全完成，且 **无** 流水线失败（需求取消、未跑完、未确认等） |

三者结构对等：**发布** + **结果**（用户文案）。系统字段 `aborted` 表示发布流程被终止/未走完，**不是** pipeline 执行失败（那是 `failed`）。

统计建议：失败率 = `failed / (success + failed)`；`aborted` 单独统计，不进失败率分母。

### 0.4 生产阶段典型路径

```
[执行准入] → BPM 审批 → [执行发布] → [确认完成] → … → 全部完成后可自动关单（发布成功）
```

开发 / 提测（未配准入模板）：`[执行] → [确认完成]`。

---

## 1. 背景与目标

### 1.1 业务问题

| # | 问题 | 期望 |
|---|------|------|
| 1 | 流水线 success 即 stage 完成 | 默认须 **确认完成** + 交接 |
| 2 | 生产 Run 前无 BPM 等准入 | 蓝图配置 **准入模板**；生产必选 |
| 3 | 关单只有 `closed` 字符串 | **关闭**时按 stage 推断 **success / failed / aborted** |

### 1.2 设计目标

- **完成与执行分离**：主 plan success → `awaiting_confirm`；确认 → `passed`
- **完成确认默认 manual**；`auto` 仅 contract 预留，**首期不暴露 UI**
- **准入 = 配准入模板**；未配置 = 无准入
- **关单一站式**：仅 `POST .../close`；无 terminate / abort API
- **状态机精简**：主状态 ~6 个；准入进度用 **`AdmissionStatus` 字段**
- **与 rollback / stage_owner / run_roles 正交**

### 1.3 非目标

- Gate 内同步轮询 BPM
- 提测质量 Job 具体选型（可放在主模板或可选准入模板）
- 自动 Run 下一阶段
- 首期 `completion.mode=auto`

---

## 2. 现状与缺口

### 2.1 现有模型

- `EntityStageState.status`：`passed` 由 pipeline success 自动写入（`SyncEntityStageStateFromRun`）
- `stage_gate_v2`：上一 stage pipeline success / `passed` 即可启动下一阶段
- 关单：`ComputeBlueprintStatus` 可在全部 pipeline terminal 时 `closed` + `all_pipelines_completed`
- multi_app：按 `default_templates` 展开 `{entity}@{stage}` plan

### 2.2 缺口

| 缺口 | 影响 |
|------|------|
| 无确认完成 | 流水线成功即视为 stage 结束 |
| 无 handoff | 阶段间上下文不可查 |
| 无准入 plan | 生产可在无 BPM 下 Run |
| 关单无 outcome | 无法区分发布成功 / 发布失败 / 发布终止 |

---

## 3. 概念模型

### 3.1 正交规则

| 规则 | 回答问题 |
|------|----------|
| **Stage 负责人** | 谁可 **确认完成** |
| **run_roles** | 谁可 **Run** |
| **Stage gate** | 上一 stage 是否 **passed**；准入 plan 是否 success |
| **Stage completion** | success 后是否须确认（默认 **manual**） |
| **Blueprint outcome** | 关单后的发布结果 |

### 3.2 准入 vs 流水线内检查

| 类型 | 配置 | Blueprint gate |
|------|------|----------------|
| **准入** | `admission_templates.{stage}` 有值 | Run **主 plan** 前须 `-admission` plan success |
| **流水线内检查** | 主模板 Task | 不 gate |

### 3.3 主 Stage 状态（用户可见 · 6 个）

```go
const (
    EntityStageNotStarted       EntityStageStatus = "not_started"
    EntityStageRunning          EntityStageStatus = "running"           // 主 plan 或（见下）含准入执行中
    EntityStageAwaitingConfirm  EntityStageStatus = "awaiting_confirm" // 主 plan success，待确认
    EntityStagePassed           EntityStageStatus = "passed"
    EntityStageFailed           EntityStageStatus = "failed"            // 准入或主 plan 失败
    EntityStageNeedsReverify    EntityStageStatus = "needs_reverify"   // 打回（沿用）
    EntityStageRolledBack       EntityStageStatus = "rolled_back"      // 打回（沿用）
)
```

**说明**：`needs_reverify` / `rolled_back` 为打回专用，与 rollback 设计一致；关单推断时视为「未完成、非 failed」→ 倾向 `aborted`（除非已恢复全 passed）。

### 3.4 准入进度（字段 · 非主状态）

仅当配置了 `admission_templates` 时使用：

```go
type AdmissionStatus string

const (
    AdmissionNone    AdmissionStatus = "none"     // 未配置或无 admission plan
    AdmissionPending AdmissionStatus = "pending"  // admission plan 运行中
    AdmissionPassed  AdmissionStatus = "passed"   // admission plan success
    AdmissionFailed  AdmissionStatus = "failed"   // admission plan 失败 → 同步主 status=failed
)
```

**UI 映射**：

| AdmissionStatus | 主 status | 用户看到 |
|-----------------|-----------|----------|
| `pending` | `not_started` 或保持 | 「准入审批中」 |
| `passed` | `not_started` | 「待发布」/ 可 Run 主 plan |
| `none` | — | 无准入步骤 |

Run 主 plan 后：`AdmissionStatus` 保持 `passed`（或 `none`），主 status → `running`。

### 3.5 主 Stage 生命周期

```mermaid
stateDiagram-v2
  [*] --> not_started
  not_started --> running: Run 主 plan\n(准入已通过或无准入)
  running --> awaiting_confirm: 主 plan success\n(completion=manual)
  running --> passed: 主 plan success\n(completion=auto，首期不用)
  running --> failed: fail/cancel
  awaiting_confirm --> passed: 确认完成
  passed --> needs_reverify: rollback
  failed --> running: 重试
  needs_reverify --> running: 重新 Run
```

准入（字段 `AdmissionStatus`）：`none → pending → passed | failed`；**不增加** `admission_in_progress` 等主状态。

### 3.6 Handoff

| 字段 | 说明 |
|------|------|
| `completion_doc` | Markdown 正文 |
| `completion_links` | `[{title, url}]`，`http(s)://` |

`doc_required=true`（contract）时，确认 API 要求 doc 或 links **至少一项非空**。

---

## 4. 配置

### 4.1 ScenarioContract

```json
{
  "stage_completion_default": {
    "mode": "manual",
    "authorize": "stage_owner",
    "doc_required": false
  },
  "stage_admission_policy": {
    "dev": { "enabled": false },
    "test": { "enabled": true, "required": false },
    "prod": { "enabled": true, "required": true }
  }
}
```

- **`stage_admission_policy`**：仅服务端校验（哪些 stage 允许/必须配准入模板）
- **`stage_completion`**：首期可不配 per-stage；全局 default **manual** 即可
- **`mode: auto`**：contract 可预留，**Phase 1–3 不实现 UI/API**

### 4.2 蓝图 input_params（multi_app）

```json
{
  "default_templates": {
    "dev": "tpl-dev-xxx",
    "test": "tpl-test-xxx",
    "prod": "tpl-prod-xxx"
  },
  "admission_templates": {
    "prod": "tpl-prod-bpm-admission-xxx"
  }
}
```

创建校验：

- `prod` + policy.required + 无 `admission_templates.prod` → **拒绝创建**
- `dev` + policy.enabled=false + 填了 admission → **拒绝**
- 未配 `admission_templates.test` → 正常，无准入

Per-app 覆盖：`apps[].admission_templates` / `apps[].templates`（与现网一致）。

---

## 5. Plan 展开

### 5.1 规则

对每个 `{entity} × {stage}`：

1. 主 plan：`{entity}@{stage}` ← `default_templates`
2. 若 `EffectiveAdmissionTemplate(entity, stage) != ""`：  
   准入 plan：`{entity}@{stage}-admission` ← `admission_templates`

**Labels（简化 · 不引入 `prod-admission` stage key）**：

```
blueprint_plan_key = payment-api@prod-admission
blueprint_stage    = prod              # 与主 plan 相同 stage key
blueprint_entity   = payment-api
plan_role          = admission         # 区分主 plan（main 或缺省）
```

主 plan：`blueprint_plan_role=main`（或省略）。Gate / sync 通过 **`blueprint_plan_role` + plan_key 后缀** 识别准入 run。

### 5.2 生产路径

```mermaid
flowchart TD
  A[创建蓝图] --> B[主模板 + 准入模板 prod]
  B --> C[展开 app@prod-admission + app@prod]
  C --> D[test 全 passed]
  D --> E[Run prod-admission]
  E --> F[AdmissionStatus passed]
  F --> G[Run prod]
  G --> H[awaiting_confirm]
  H --> I[确认完成 → passed]
  I --> J[全路径 passed → 关单 success]
```

---

## 6. 数据模型

### 6.1 EntityStageState 字段

```go
type EntityStageState struct {
    // 现有：BlueprintID, Entity, Stage, Generation, Status, Active*, LastSuccess*, Rollback*

    // 准入（有 admission 模板时）
    AdmissionStatus   AdmissionStatus
    AdmissionPlanKey  string
    AdmissionRunID    string
    AdmissionApplyID  string
    AdmissionApplyURL string
    AdmissionPassedAt *time.Time

    // 确认 / Handoff
    ConfirmedBy     string
    ConfirmedAt     *time.Time
    CompletionDoc   string
    CompletionLinks JSONArray

    // 关单快照（close 时写入，供 outcome 审计）
    ClosedSnapshotStatus EntityStageStatus // 关单瞬间的主 status
}
```

### 6.2 终态同步（`SyncEntityStageStateFromRun`）

| Run | pipeline 终态 | 更新 |
|-----|---------------|------|
| `blueprint_plan_role=admission` | success | `AdmissionStatus=passed` + Admission*；主 status 仍 `not_started` |
| `blueprint_plan_role=admission` | fail/cancel | `AdmissionStatus=failed`；主 status=`failed` |
| 主 plan | success | 主 status=`awaiting_confirm`（manual） |
| 主 plan | fail/cancel | 主 status=`failed` |

Run 主 plan 开始：`UpsertOnRunStart` → 主 status=`running`。

### 6.3 Blueprint outcome（关单 · 仅 `POST .../close`）

#### 推断顺序

```go
func ResolveOutcomeOnClose(rec *Blueprint, states []*EntityStageState) BlueprintOutcome {
    keys := ReleasePathPlanKeys(rec) // 见 6.3.2
    snap := snapshotStatesForClose(states, keys) // 先快照再 Cancel

    if allStatus(snap, EntityStagePassed) {
        return OutcomeSuccess
    }
    if anyStatus(snap, EntityStageFailed) {
        return OutcomeFailed
    }
    return OutcomeAborted
}
```

| outcome（系统值） | 条件 | 用户文案 |
|-------------------|------|----------|
| `success` | 路径上 **全部** entity×stage 为 `passed` | 发布成功 |
| `failed` | 路径上 **任一** 主 status 为 `failed` | 发布失败 |
| `aborted` | 其余 | **发布终止** |

```go
type BlueprintOutcome string

const (
    OutcomeSuccess BlueprintOutcome = "success"   // 用户文案：发布成功
    OutcomeFailed  BlueprintOutcome = "failed"    // 用户文案：发布失败
    OutcomeAborted BlueprintOutcome = "aborted"   // 用户文案：发布终止
)
```

#### 发布路径 `ReleasePathPlanKeys`

- 取自蓝图 `stages` × 全部 `entity`（multi_app 为 apps 列表）
- **Hotfix / 免测**（`publish_type` 2/4）：路径为 `dev→prod`，**不含 test**
- **部分 entity**：每个 entity 独立 state；**任一** entity 在路径上 failed → 整单 `failed`

#### 关闭 API

`POST /v1/blueprints/{id}/close`

1. **快照**各 entity×stage 主 status（及 AdmissionStatus）
2. **Cancel** 所有进行中 pipeline
3. 未 `passed` 且非快照 failed 的活跃 stage，快照记为「关闭时未完成」
4. `ResolveOutcomeOnClose` → 写 `outcome`、`close_reason`、`close_note`
5. `status=closed`

**无** `POST .../abort`、`POST .../terminate`。

自动关单：仅当全路径 `passed` → `outcome=success`（与手动 close 同规则）。

#### close_reason 示例

| outcome | close_reason |
|---------|--------------|
| success | `all_stages_passed` |
| failed | `stage_pipeline_failed` |
| aborted | `closed_incomplete` / `draft_closed` / `publish_aborted` |

---

## 7. 门禁（Gate）

Run **主 plan** `{entity}@{stage}`：

1. **Admission**：若存在 `-admission` plan → ref task success 且 `AdmissionRunID` 与 generation 一致
2. **Sequential**：上一 stage 主 status == `passed`
3. **Execution**：当前非 `running` / 非 `passed` / 打回阻塞等（沿用 gate v2）

Run **admission plan**：仅 Sequential + 自身未 `AdmissionPending`。

Preview 增加：`admission_blocked`、`admission_apply_url`、`awaiting_confirmation`。

---

## 8. API（首期）

| API | 说明 |
|-----|------|
| `POST .../entity-stages/complete` | 确认完成 + handoff；`awaiting_confirm` → `passed` |
| `POST .../close` | 唯一关单；Cancel + outcome |
| `POST .../run-pipeline` | 不变 |

**StageAction 新增**：`confirm_complete`（走 stage_owner）。

**不新增**：`terminate_stage`、`abort`。

---

## 9. Rollback

| 事件 | 处理 |
|------|------|
| 打回涉及 stage S | S 及下游：`Admission*` 清空、`AdmissionStatus=none`；handoff 清空；须重跑 admission（若配置） |
| generation +1 | 旧 admission / 旧 awaiting_confirm 不放行 gate |

---

## 10. 前端 UX

### 10.1 创建页

- 主模板（按 stage）
- **准入模板**：prod 必选；test 可选（文案：「配置后发布前须先完成准入流水线」）

### 10.2 Stage 卡片

- **无准入**：`执行` → `待确认` → `已完成`
- **有准入**：`执行准入` → `准入通过` → `执行发布` → `待确认` → `已完成`

### 10.3 列表

筛选：`outcome` = **发布成功 / 发布失败 / 发布终止**。

关单：一个按钮 **「关闭发布单」**；关闭前可填原因（`close_note`）。

---

## 11. 分阶段实施（严格顺序）

### Phase 1 — 完成确认（P0）

- 主 status：`awaiting_confirm`、`passed`
- `POST entity-stages/complete`、handoff 字段
- Gate：sequential 认 `passed`
- Contract：`stage_completion_default.manual`
- **不含**：admission、outcome、auto completion

### Phase 2 — 准入（P0）

- `admission_templates`、展开 `-admission` plan（`blueprint_plan_role`）
- `AdmissionStatus` 字段 + gate + rollback 作废
- prod 准入模板（BPM Job）
- **依赖 Phase 1**

### Phase 3 — 关单 outcome（P0）

- `outcome` 列、`ResolveOutcomeOnClose`、`ReleasePathPlanKeys`
- 扩展 `POST .../close`（快照 + Cancel + 推断）
- 列表筛选与用户文案
- **依赖 Phase 1、2**

### Phase 4 — 提测可选准入等（P2）

- 配 `admission_templates.test` 即可；新场景加 policy

---

## 12. 测试要点

| 场景 | 预期 |
|------|------|
| manual completion | success → `awaiting_confirm` → confirm → `passed` |
| 上一 stage 未 passed | 下一 stage gate 拦截 |
| prod 无 admission 模板 | 创建失败 |
| prod 全链路 | admission → main → confirm → passed |
| 打回 prod | admission 清空，须重跑 |
| multi-app：app-A prod failed，app-B passed，close | outcome=**failed** |
| hotfix dev→prod，prod passed，close | outcome=**success**（不算 test） |
| 末 stage failed，close | outcome=**failed** |
| 需求取消，awaiting_confirm 未 confirm，close | outcome=**aborted**（展示：发布终止） |
| draft close，从未 Run | outcome=**aborted**（展示：发布终止） |
| 全 passed | 自动或手动 close → **success** |

---

## 13. 决策记录

| 决策 | 理由 |
|------|------|
| 主状态 ~6 个 + `AdmissionStatus` 字段 | 用户不区分准入/发布状态机 |
| 无 terminate/abort API | 关闭一站式，概念更少 |
| outcome 三值 | 系统：`success` / `failed` / `aborted`；用户文案：发布成功 / 发布失败 / **发布终止** |
| 准入 = 准入模板配置 | 与主模板并列；test 可选 |
| completion 默认 manual，首期无 auto | 避免回到 pipeline success=passed |
| `blueprint_plan_role` + 后缀，不新增 stage key | 不污染 blueprintstage 枚举 |
| close 前快照 state | 避免 Cancel 回调篡改 outcome |

---

## 14. 关联文件

| 路径 | 变更 |
|------|------|
| `entity_stage_state.go` | status 枚举、AdmissionStatus、handoff |
| `entity_stage_state_sync.go` | plan_role 分支 |
| `stage_gate_v2.go` | passed + admission |
| `stage_admission.go` | **新增** |
| `stage_completion.go` | **新增** |
| `blueprint_outcome.go` | **新增** ResolveOutcomeOnClose |
| `scenario_contract.go` | completion default、admission policy |
| `impl/blueprint.go` | close、ComputeStatus |
| `scenarios/multi_app/` | 展开、input_schema |
| migrations | entity_stage_states、blueprints.outcome |

---

## 15. 确认清单

- [x] §0 用户心智模型（三动作、两模板、三结果）
- [x] outcome：系统值 `aborted`，用户文案 **发布终止**
- [x] Phase 1 完成确认（v0.5.2 frozen）
- [x] 主状态收缩 + `AdmissionStatus` 字段
- [x] 无 terminate/abort，仅 close
- [x] multi-entity / hotfix 路径与 outcome
- [x] `blueprint_plan_role` 识别准入 plan（无 `prod-admission` stage label）
- [x] Phase 1→2→3 串行

---

**文档版本**：v0.5.2 **frozen** · Phase 1–3 已实施。