# Blueprint：多流水线编排（全流程设计）

> **状态：Frozen（2026-08-30）** — 原为「每应用发布流水线」方案预留；产品主路径已改为 **[应用发布](../../mdeploy/apprelease/DESIGN.md)**（构建与发布分离）。  
> **策略**：不扩展能力、不做前端、新需求不进本模块；代码与 API 暂留兼容。阶段准入 / 关单等**概念**由发版单承接。  
> 与 [`../README.md`](../README.md) 分层架构一致。下文保留为实现备忘，**不再作为产品权威**。

## StageSpec（核心阶段配置）

蓝图内嵌 `stage_specs []StageSpec`，作为阶段**核心模型对象**（code / title / order / env_field / owner / completion / admission / freeze / param_keys / extras）。

- 读路径：`EffectiveStageSpecs()` 优先 `stage_specs`，否则由 `stages[]` + ScenarioContract 派生
- 写路径：`HydrateStageSpecsOnWrite` 在 Create/Update 时双向同步 `stages` ↔ `stage_specs`
- 运行态仍是 `EntityStageState`（挂 `stage=code`），与配置分离

兼容旧客户端：只传 `stages: ["dev","test","prod"]` 仍可用。

---

## 1. 定位

Blueprint 解决「一次发布多个应用、分阶段推进、人工确认后执行」——是 **编排层**，不是第二套执行引擎。

| | Blueprint | Pipeline |
|--|-----------|----------|
| 粒度 | 发布单 / 多计划 | 单次 DAG 运行 |
| 创建时 | 只生成 `pipeline_plans` | 立即调度任务 |
| 执行 | 按 `plan_key` 调用 `RunPipeline` | Orchestrator + Agent |
| 状态 | draft/running/closed + outcome | pending/running/success/failed |

Trigger / Crontab 仍是「单模板自动跑」；与蓝图正交，**不经蓝图**。

---

## 2. 端到端数据流

```text
┌──────────────┐   ExpandScenarioPlans    ┌─────────────────────┐
│ input_params │ ───────────────────────► │ pipeline_plans[]    │
│ + scenario   │   （同步，校验模板场景）    │ TemplateId+Labels   │
└──────────────┘                          │ +Params（快照）      │
                                          └──────────┬──────────┘
                                                     │ RunBlueprintPipeline
                                                     ▼
                                          ┌─────────────────────┐
                                          │ BuildPlanRunRequest │
                                          │ · Namespace         │
                                          │ · RefBlueprintId    │
                                          │ · plan labels       │
                                          │ · param_overrides   │
                                          └──────────┬──────────┘
                                                     │
                          ┌──────────────────────────┼──────────────────────────┐
                          ▼                          ▼                          ▼
                   ValidateStageGate      template.Expand（LabelOverlay）   pipeline.RunPipeline
                   （上一阶段/准入）         保留 RefBlueprintId              写 ref_blueprint_id
                                                     │
                                                     ▼
                                          Agent 执行 → ReportTaskResult
                                                     │
                                                     ▼
                                          Orchestrator.finalize 终态
                                                     │
                                                     ▼
                                          AfterPipelineTerminal 钩子
                                                     │
                          ┌──────────────────────────┴──────────────────────────┐
                          ▼                                                     ▼
                 SyncEntityStageStateFromRun（P2）              ComputeBlueprintStatus
                 推进态 awaiting_confirm / passed                 Stats + Status
                          │
                          ▼
                 CompleteEntityStage（P2）→ Close → Outcome
```

---

## 3. 与各模块的契约

### 3.1 Template

| 契约 | 说明 |
|------|------|
| `blueprint_scenarios` | 创建/校验时必须包含当前场景；空 = 不支持蓝图 |
| Expand | Run 时仅传 `TemplateId`+`Params`+`Labels`；Tasks 由 Expand 物化 |
| `LabelOverlay` | 计划 labels（plan_key/entity/stage/role）覆盖进运行记录 |
| `run_roles` | 谁可 Run；**不**走 stage owner |

### 3.2 Pipeline

| 契约 | 说明 |
|------|------|
| `RefBlueprintId` | Expand 后必须保留（`expandFromTemplate` 已保证） |
| `labels.blueprint_plan_key` | 计划与 run 对齐的唯一键 |
| `AfterPipelineTerminal` | 终态且有 RefBlueprintId → blueprint 回写 |
| 查询 | `ref_blueprint_id` 过滤；可选填充 `BlueprintName` |

### 3.3 Application

| 契约 | 说明 |
|------|------|
| `input_params.apps[].app_id` | 建议校验属于当前 Namespace（软 FK） |
| 无强绑定 | 元数据展示可 Describe；执行不依赖 application 服务 |

### 3.4 Event

| 事件 | 时机 |
|------|------|
| `blueprint.created/updated/closed` | CRUD / 关单 |
| `blueprint.pipeline_run` | RunBlueprintPipeline |
| Label | `blueprint_id` + `pipeline_task_id` |

### 3.5 Trigger / Crontab

不调用蓝图。若未来「Webhook 触发某蓝图计划」，应显式 `RunBlueprintPipeline`，而非绕过门禁直接 `RunPipeline`。

`RunBlueprintPipeline` 为单 plan：`admission_state=waiting` → HTTP **202**；`ADMISSION_QUEUE_FULL`（429）仅失败**该 plan**，调用方须自行继续其它 plan（见 [`../pipeline/ADMISSION_DESIGN.md`](../pipeline/ADMISSION_DESIGN.md) §7.5）。

---

## 4. 状态机（清晰分层）

### 4.1 蓝图状态（MVP）

```text
draft ──首次 Run──► running ──Close──► closed(+outcome)
                      ▲
                      └── 全部 plan 终态仍为 running（须关单）
```

| 状态 | 条件 |
|------|------|
| `draft` | 无关联流水线 |
| `running` | 有关联流水线（含已全部终态未关单） |
| `closed` | 已关单 |

### 4.2 Outcome（关单时）

| 值 | 用户文案 | MVP 条件 | Phase 2 |
|----|----------|----------|---------|
| `success` | 发布成功 | 路径上最新 run 均 success | 全路径 stage `passed` |
| `failed` | 发布失败 | 存在 failed | 存在 stage `failed` |
| `aborted` | 发布终止 | 其余 | 未完成且无 failed |

关单：`快照 → Cancel 进行中 → ResolveOutcome → status=closed`。

### 4.3 推进态 EntityStageState（Phase 2）

与流水线执行态分离：

```text
not_started → running → awaiting_confirm → passed
                ↘ failed
打回：needs_reverify / rolled_back
准入：AdmissionStatus 字段（none/pending/passed/failed）
```

MVP 门禁可不落推进态表，直接扫 `RefPipelineTasks`（见 `ValidateStageGate`）。

---

## 5. Plan Key 与 Labels

| Label | 必需 | 说明 |
|-------|------|------|
| `blueprint_plan_key` | ✓ | `{entity}@{stage}` 或 `{entity}@{stage}-admission` |
| `blueprint_entity` | 阶段场景 ✓ | 应用名等 |
| `blueprint_stage` | 阶段场景 ✓ | dev/test/prod |
| `blueprint_plan_role` | | `main` / `admission` |
| `blueprint_scenario` | ✓ | 场景名 |

顺序可调；对齐只靠 plan_key。同 key 多次 Run：展示取最新（或 `active_run_id`）。

---

## 6. 场景契约 ScenarioContract

内置 `multi_app`（`DefaultMultiAppContract`）：

- `supports_stages` + 默认三阶段  
- `stage_owners`：dev/test/prod → 负责人字段 + NamespaceRoles  
- `stage_admission_policy`：prod **必选**准入模板（仅路径含 prod 时校验）  
- `stage_completion_default.mode=manual`  
- `stage_param_keys` / `stage_freeze`（更新不变性）

展开：`apps × stages` 主计划 + 可选 `-admission` 计划。

---

## 7. 关键 API 流程（实现清单）

### MVP（必须闭环）✅

1. `impl`：Create（Expand+校验+落库）/ Query / Describe（含水合 refs）/ Update（Immutability）/ Close / Run / Preview / ComputeStatus  
2. `api` + `registry` 注册（含 `_ "blueprint"` 以挂终态钩子）  
3. `RegisterPipelineTerminalHandler` → `ApplyTerminalEventToBlueprint`（Stats/Status）  
4. AutoMigrate `devops_pipeline_blueprints`  
5. 事件：`blueprint.created/updated/closed/pipeline_run`；终态回写失败另发 `blueprint.terminal_sync_failed`  
6. Pipeline `WithBlueprintName` 水合（带 Namespace）  
7. P1：强制 Namespace、Update 校验 plans、Describe 默认水合 refs、Preview 补齐字段、Query.app_type

### Phase 2 ✅

- `EntityStageState` 表 + `CompleteEntityStage` + 门禁/Preview 读推进态  
- Stage owner 鉴权（Update / Complete / 配置写）+ `ValidateStageOwnerAssignments`  
- Outcome 关单按推进态推断；终态钩子同步推进态  

### Phase 3 ✅

- 打回 CRUD / Unwind / Revoke(24h ADMIN) / Metrics  
- generation + `needs_reverify` / `PATCH stage-params` / `PATCH stage-env`  
- 详见 [`docs/`](./docs/)

---

## 8. 核心代码地图

| 文件 | 职责 |
|------|------|
| `model.go` / `interface.go` | 模型与服务面 |
| `scenario.go` / `contract.go` | 展开与契约 |
| `plan_preview.go` / `plan_run.go` | 预览 / 构造 Run 请求 |
| `plan_key.go` / `stage_gate.go` | 键与门禁 |
| `outcome.go` / `sync.go` | 关单推断 / 终态同步 |
| `notify.go` | 挂 `pipeline.AfterPipelineTerminal` |
| `immutability.go` | 更新时 plan-key / stage_freeze |
| `entity_stage.go` / `stage_rollback.go` / `stage_owner.go` | P2/P3 类型 |

---

## 9. 明确边界

| 做 | 不做 |
|----|------|
| 仅 Namespace 隔离 | 跨空间共享、无隔离 |
| 同步 ExpandScenarioPlans | Agent 异步 expanding（枚举保留） |
| 人工按条 Run | 创建即全自动跑完所有 plan |
| 与 Trigger 同构的 Expand→Run | 蓝图内自建 DAG 引擎 |
| 终态钩子回写 | 轮询扫描补状态（仅 API 兜底 ComputeStatus） |

---

## 10. 验收标准（MVP）

1. 创建 `multi_app` 蓝图 → plans 含正确 plan_key / template_id  
2. prod 路径无 `admission_templates.prod` → 拒绝创建  
3. Run `pay@dev` → `PipelineTask.ref_blueprint_id` 有值且 labels 含 plan_key  
4. 流水线 success → handler 注册后蓝图 Stats/Status 更新  
5. 未跑 test 时 Run `pay@test` → Gate 拦截  
6. Close → outcome 符合成功/失败/终止语义  
