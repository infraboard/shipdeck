# 流水线运行（PipelineTask）产品设计方案

> **状态**：P1–P18 核心已实施（2026-08-29）；含有状态步骤（exit 42 / 等待中）与失败策略。  
> **关联**：[`README.md`](./README.md)（编排引擎）、[`../template/DESIGN.md`](../template/DESIGN.md)（模板编排 UI）、[`../flow/README.md`](../flow/README.md)（铁律：统一走 RunPipeline）。

---

## 1. 背景与目标

### 1.1 现状

| 层 | 已有能力 | 缺口 |
|----|----------|------|
| 后端 | `RunPipeline`、`QueryPipelineTask`、`DescribePipelineTask`、DAG 编排、模板 Expand、`trigger_source`、`run_roles` 鉴权 | 并发组、审批门禁 |
| 前端 | 流水线模板 CRUD + DAG 编辑器、手动运行、运行记录、运行详情、模板市场 | 运行产物 UI |
| 运行中心 | 「任务执行」展示扁平 `Task`（含流水线子步骤）+ **PipelineTask** 聚合列表 | — |

### 1.2 产品目标

1. 用户从**模板**发起运行，填写**运行参数**，产生 **PipelineTask** 执行记录。
2. **运行中心 → 流水线运行** 可浏览历史、查看 DAG 运行态、下钻子 Task。
3. **模板市场式选模板**（类比插件市场 + 插件货架），降低「发起运行」心智成本。
4. 模板编辑器支持 **运行参数（`TemplateSpec.params`）** 声明，与 Expand 校验对齐。
5. **trigger_source** 落库，列表/详情可准确展示触发来源（非前端猜测）。

### 1.3 已定决策（2026-08-28）

| # | 议题 | 决策 |
|---|------|------|
| 1 | 菜单名 | **流水线运行** |
| 2 | 发起入口 | **模板列表 + 运行中心** 均可「发起运行」；运行中心侧为**模板市场选模板** |
| 3 | 详情 DAG | **P1 即包含**只读 DAG 图（节点按步骤状态着色） |
| 4 | 任务执行列表 | **保持扁平 Task 列表**，增加所属流水线链接 |
| 5 | 触发来源 | **后端新增 `trigger_source` 字段** |
| 6 | 模板运行参数 | **P1 同步做**模板编辑器「运行参数」区块 |

---

## 2. 信息架构

### 2.1 菜单与路由

```text
研发交付
├─ 编排配置
│  ├─ 插件市场          /develop/jobs
│  └─ 流水线模板        /develop/pipeline
│
└─ 运行中心
   ├─ 流水线运行        /develop/pipeline-runs          ← 新增
   ├─ 任务执行          /develop/tasks                  ← 增强 pipeline 链接
   └─ 操作记录          /develop/operation-logs
```

| 路由 name | Path | 页面 | 说明 |
|-----------|------|------|------|
| `PipelineTaskList` | `/develop/pipeline-runs` | `PipelineTaskListPage` | 运行记录列表 |
| `PipelineTaskAnalytics` | `/develop/pipeline-runs/analytics` | `PipelineTaskAnalyticsPage` | 运行分析大盘（耗时 / 异常） |
| `PipelineTaskDetail` | `/develop/pipeline-runs/:id` | `PipelineTaskDetailPage` | 运行详情 + DAG |
| `PipelineRun` | `/develop/pipeline/:templateId/run` | `PipelineRunPage` | 填写参数并运行 |
| `PipelineTemplateMarket` | `/develop/pipeline/market` | `PipelineTemplateMarketPage` | 选模板（运行中心入口） |

**现有路由保持不变**：`PipelineManage`、`PipelineTemplateCreate/Edit`。

### 2.2 概念分层（对标 GitLab Pipeline / Jenkins Build）

```text
插件市场 (Job)           → 单插件定义
流水线模板 (Template)    → 可复用 DAG 定义 + 运行参数声明
流水线运行 (PipelineTask) → 一次完整 DAG 执行记录
任务执行 (Task)          → 单步执行（含 pipeline 子步骤 + Job 调试）
```

---

## 3. 用户流程

### 3.1 主流程

```mermaid
flowchart TB
  subgraph entry [发起入口]
    A1[流水线模板列表 · 运行]
    A2[运行中心 · 发起运行]
    A3[定时任务 / 发布 / Webhook]
  end

  subgraph pick [选模板]
    B[模板市场页 / 运行页]
  end

  subgraph run [运行]
    C[PipelineRunPage 填参]
    D["POST /pipeline_task"]
  end

  subgraph observe [观测]
    E[PipelineTaskDetail DAG]
    F[TaskDetail 单步日志]
    G[流水线运行列表]
  end

  A1 --> C
  A2 --> B --> C
  A3 --> D
  C --> D --> E
  E --> F
  G --> E
```

### 3.2 入口说明

| 入口 | 行为 | trigger_source |
|------|------|----------------|
| 模板列表「运行」 | 跳转 `/develop/pipeline/:id/run` | `manual` |
| 运行中心「发起运行」 | 跳转模板市场 → 选模板 → 运行页 | `manual` |
| 定时任务 | 现有 crontab execute | `cron` |
| Trigger Webhook | 现有 trigger impl | `webhook` |
| 服务发布 | service_deploy bindAndRunPipeline | `deploy` |
| 蓝图计划 | blueprint RunPipeline | `blueprint` |
| API 直调 RunPipeline | 管理/集成 | `api`（可选，默认 `manual`） |

---

## 4. 模板市场（选模板）

### 4.1 产品定位

类比关系：

| 概念 | 插件侧 | 流水线侧 |
|------|--------|----------|
| 市场 | **插件市场**（Job 列表，含草案/发布） | **模板市场**（可选模板，侧重「可运行」） |
| 货架 | 编辑器内 **插件货架**（已发布 Job） | 运行中心 **模板市场**（已启用 Template） |
| 编排 | Job 表单 / 调试 | 模板 DAG 编辑器 |

模板市场 **不是** 第二套模板 CRUD，而是面向「我要跑一条流水线」的**挑选 + 预览 + 运行**视图。

### 4.2 页面：`PipelineTemplateMarketPage`

**Hero**

- 标题：选择流水线模板
- 描述：挑选已启用的模板，填写运行参数后发起一次流水线运行
- 操作：管理模板（链到 `/develop/pipeline`）

**布局**（复用插件市场/list-hero 规约）

```text
Hero
└─ list-panel
   ├─ toolbar：搜索、catalog 技术栈筛选、启用状态（默认仅 enabled）
   └─ 卡片网格 / 表格（推荐卡片，视觉冲击）
        每卡：名称、描述、步骤数、catalog 标签、最近运行（P2）、[运行] [查看编排]
```

**卡片操作**

- **运行** → `/develop/pipeline/:id/run`（需 `enabled` + run_roles 权限）
- **查看编排** → `/develop/pipeline/:id/edit`（只读或编辑按角色）

**数据**：`GET /pipeline_template`（现有），前端过滤 `enabled !== false`。

**与编排配置列表差异**

| | 编排配置 · 流水线模板 | 运行中心 · 模板市场 |
|--|----------------------|---------------------|
| 心智 | 管理、编辑 | 挑选、运行 |
| 主操作 | 新建 / 编排 | 运行 |
| 默认筛选 | 全部 | 仅启用 |
| 展示 | 表格为主 | 卡片为主（可切换表格） |

---

## 5. 运行页 `PipelineRunPage`

独立表单页（遵循 `independent-form-page` 规约，不用 Modal）。

### 5.1 布局（Phase 13 产品化重设计）

```text
detail-hero
├─ 返回（足迹）
├─ 标题：{模板名}（资源名第一视觉）
├─ Tag：发起运行 / 未启用
└─ 操作：查看编排 / 取消 / 开始运行（disabled 带原因）

run-metrics（四格指标）
├─ 步骤 · 运行参数 · 命名空间 · 最近运行

run-workbench（双栏）
├─ run-main（左）
│  ├─ 运行说明
│  ├─ 运行参数（RunParamsEditor + 必填计数）
│  └─ 高级选项（storage_priority）
└─ run-aside（右 sticky）
   ├─ 编排预览（PipelineTemplateDagPreview 只读 DAG）
   ├─ 执行顺序（拓扑序步骤列表）
   └─ 最近运行（可跳转详情）
```

**组件**：`PipelineTemplateDagPreview.vue` — 运行前只读 DAG，锁定交互、隐藏首尾悬空 Handle。

### 5.2 提交

```http
POST /api/devops-server/v1/pipeline_task
Content-Type: application/json

{
  "template_id": "<uuid>",
  "description": "manual: 标准 Go 构建",
  "params": [{ "name": "branch", "value": "main" }],
  "storage_priority": 1,
  "trigger_source": "manual"
}
```

成功后：`router.replace({ name: 'PipelineTaskDetail', params: { id } })`。

### 5.3 校验

- 前端：必填 `RunParam.required`（与 JobDebug 一致）
- 后端：`ValidateResolvedPipelineRunParams`（Expand 时已存在）

---

## 6. 运行记录列表 `PipelineTaskListPage`

### 6.1 Hero

- 标题：**流水线运行**
- 数量 Tag
- 描述：查看流水线 DAG 的一次完整执行记录，可下钻到各步骤任务
- 主操作：**发起运行** → `/develop/pipeline/market`

### 6.2 工具栏

| 筛选项 | API 参数 | 数据源 |
|--------|----------|--------|
| 关键词 | `keywords` | — |
| 状态 | `status` | catalog `pipeline_task_statuses` |
| 模板 | `template_id` | PipelineTemplateList |
| 触发来源 | `trigger_source` | catalog `trigger_sources` |
| 重置 | — | — |

列表请求：`GET /pipeline_task?with_template_name=true`

### 6.3 表格列

| 列 | 字段 | 说明 |
|----|------|------|
| 运行 ID | `id` | 短 ID 展示，点击进详情 |
| 模板 | `template_name` | 无则回退 `template_id` |
| 状态 | `status` | pending/running/success/failed/canceled |
| 进度 | 计算 | `success+skipped / total` 步骤 |
| 触发 | `trigger_source` | catalog 文案 |
| 发起人 | `run_by` | |
| 开始时间 | `start_at` | |
| 耗时 | `end_at - start_at` | running 显示「进行中」 |
| 操作 | — | 详情；running 时「同步」 |

### 6.4 列表增强（P2）

- running 行 SSE 批量订阅（P2 已实现 `GET /pipeline_task/watch`）
- 最近运行时间回写到模板市场卡片（P2）

---

## 7. 运行详情 `PipelineTaskDetailPage`

### 7.1 Hero

- 运行 ID + 状态 Tag + 模板名 Tag + 运行中「实时」Tag（SSE）
- 描述 / message（失败时）
- 操作：**同步状态**、**取消运行**（running/pending）、**从检查点重跑**（failed）

### 7.2 Tab 锚定（`?tab=`）

| Tab | 内容 |
|-----|------|
| `run`（默认，兼容旧 `overview`） | **主从运行视图**：DAG + 步骤详情面板 |
| `steps` | 子 Task 表格（批量浏览，可跳转运行视图） |
| `params` | 运行级 `params` + `output` + 基本信息 |

### 7.3 运行视图（产品核心：DAG 主视野 + 节点视图）

**不可变的产品结构**：

```text
┌─ 运行概览（指标 + 进度条）──────────────────┐
├─ 执行 DAG（全宽主视野，clamp 380–640px 高）──┤  ← 复杂 DAG 优先保证宽度与高度
│  · 工具栏：跟随运行中 / 适应画布 / 上一步下一步 │
│  · 搜索 + 状态筛选 + 定位失败（非命中节点淡化）  │
│  · 水平步骤条（不占 DAG 宽度，可横向滚动）      │
│  · MiniMap + Controls（复杂图导航）            │
├─ 节点视图 PipelineStepDetailPanel（全宽）─────┤  ← 选中节点后出现，默认运行日志 Tab
└──────────────────────────────────────────────┘
```

| 项 | 说明 |
|----|------|
| DAG 主视野 | `PipelineRunDagView primary`，全宽，`height: clamp(380px, 50vh, 640px)` |
| 节点视图 | 点击 DAG / 步骤条 / 进度条 → 下方「节点视图」，默认 `logs` Tab |
| 步骤导航 | 水平 `PipelineRunStepStrip`（非左侧竖栏，避免挤占 DAG 宽度） |
| 选中聚焦 | 选中节点后画布 `setCenter` 滚到该节点 |
| 适应画布 | 工具栏一键 `fitView` |
| 默认选中 | URL `?step=` > 运行中步骤 > 失败步骤 > 首步骤 |
| 步骤锚定 | `?step=<task_id>`、`?stepTab=logs|info|params|output` |
| 切换步骤 | 自动回到「运行日志」Tab |
| 跟随运行中 | SSE 时自动选中活跃步骤并聚焦 DAG |
| DAG 搜索 | 节点名 / 插件 / 任务 ID；状态 chip 筛选；「定位失败」 |
| 日志搜索 | 节点视图默认 Tab 内：关键词、上/下匹配、仅显示匹配行 |
| 键盘 | `←` / `→` 切换步骤；日志搜索 `Enter` / `Shift+Enter` |

**组件**：

- `PipelineRunDagView.vue` — 只读 DAG（`clearSelectionOnPaneClick=false` 保持选中）
- `PipelineStepDetailPanel.vue` — 步骤详情壳 + 多 Tab
- `PipelineStepLogPanel.vue` — 日志区（SSE，`embedded` 模式嵌入面板）

### 7.4 只读 DAG

**组件**：`PipelineRunDagView.vue`

| 项 | 说明 |
|----|------|
| 基础 | 复用 `@vue-flow/core` + `Background` + `Controls` + `MiniMap` |
| 节点 | `PipelineRunFlowNode.vue` |
| 布局 | 子 Task `extras.ui_x/ui_y`；缺失时自动布局 |
| 边 | `depends_tasks` → smoothstep |
| 着色 | pending 灰 / running 蓝脉冲 / success 绿 / failed 红 / skipped 橙 / canceled 灰 |
| 交互 | 点击节点 → 下方步骤面板；禁止拖拽编辑 |
| 刷新 | running 时 SSE（`GET /pipeline_task/{id}/events`） |

### 7.5 步骤面板 Tab

| stepTab | 内容 |
|---------|------|
| `logs` | 终端风格运行日志（SSE `GET /task_log/tasks/{id}/events`） |
| `info` | Agent、调度、耗时、依赖、消息 |
| `params` | 步骤 `input_params` |
| `output` | 步骤 `output` |

### 7.6 步骤列表 Tab

表格列：节点名、插件、状态、Agent、开始、耗时、操作（查看日志 / 任务 / 重跑）。

---

## 8. 模板编辑器：运行参数（P1）

### 8.1 位置

`PipelineTemplateEditorPage` 元信息区下方或独立「运行参数」卡片（与步骤配置分离）。

### 8.2 交互

- 复用 Job 入参编辑模式（或抽 `RunParamsEditor.vue`）
- 字段：`name`、`name_desc`、`value_type`、`required`、`example`、`value`（默认）、`enum_options`、`is_hidden`
- 保存：`TemplateSpec.params` 写入 `buildPayload()`
- 校验：name 唯一、required 名非空（对齐后端 `TemplateSpec.Validate`）

### 8.3 与步骤入参关系

| 层级 | 字段 | 用途 |
|------|------|------|
| 模板级 | `params[]` | 一次运行填一次；供 `when`、步骤 `${param}` 引用 |
| 步骤级 | `TaskSpec.input_params` | 模板内固定覆盖 |

---

## 9. 任务执行列表增强

**保持扁平列表**，新增：

| 增强 | 说明 |
|------|------|
| 列「所属流水线」 | `pipeline_task_id` 有值时显示短 ID 链接 → PipelineTaskDetail |
| TaskDetail Hero | 若 `pipeline_task_id` 存在，展示「所属流水线运行 →」 |

不改默认筛选逻辑（仍展示所有 Task）。

---

## 10. 后端设计

### 10.1 新增字段 `trigger_source`

**表**：`devops_pipeline_records`  
**列**：`trigger_source VARCHAR(32) NOT NULL DEFAULT 'manual'`

**Go 枚举**（`server/flow/pipeline/enum.go` 或新文件）：

```go
type TRIGGER_SOURCE string

const (
    TRIGGER_SOURCE_MANUAL   TRIGGER_SOURCE = "manual"
    TRIGGER_SOURCE_CRON     TRIGGER_SOURCE = "cron"
    TRIGGER_SOURCE_WEBHOOK  TRIGGER_SOURCE = "webhook"
    TRIGGER_SOURCE_DEPLOY   TRIGGER_SOURCE = "deploy"
    TRIGGER_SOURCE_BLUEPRINT TRIGGER_SOURCE = "blueprint"
    TRIGGER_SOURCE_API      TRIGGER_SOURCE = "api"
)
```

**嵌入位置**：`PipelineTask` 顶层字段（与 `run_by` 同级），**不要**只放 labels。

```go
TriggerSource TRIGGER_SOURCE `gorm:"column:trigger_source;type:varchar(32);not null;default:'manual'" json:"trigger_source"`
```

### 10.2 写入时机

| 调用方 | 文件 | trigger_source |
|--------|------|----------------|
| HTTP RunPipeline | `pipeline/api/pipeline.go` | 请求体，默认 `manual` |
| Crontab execute | `crontab/impl/execute.go` | `cron` |
| Trigger webhook | `trigger/impl/webhook.go` | `webhook` |
| Service deploy | `service_deploy/impl/service_deploy.go` | `deploy` |
| Blueprint run | `blueprint/impl/blueprint.go` | `blueprint` |

`RunPipeline` 内统一：`if in.TriggerSource == "" { in.TriggerSource = manual }`，写入 `PipelineTask`。

**可选关联字段（P1 不强制）**：`trigger_ref_id`（cron_record_id / deploy_id）留 P2。

### 10.3 Catalog API

`GET /pipeline_task/catalog`（或扩展现有 catalog 端点）返回：

```json
{
  "statuses": [...],
  "trigger_sources": [
    { "value": "manual", "label": "手动运行" },
    { "value": "cron", "label": "定时任务" },
    ...
  ]
}
```

遵循 **backend-catalog** 规约：前端禁止硬编码 OPTIONS。

### 10.4 Query 扩展

`QueryPipelineTaskRequest` 增加：

```go
TriggerSource TRIGGER_SOURCE `form:"trigger_source" json:"trigger_source"`
```

### 10.5 Describe 扩展

已有 `with_template_name`；P1 确保 `tasks[]` 含 `extras.ui_x/ui_y`（来自模板展开落库到子 Task）。

### 10.6 迁移

- GORM AutoMigrate 或手写 migration
- 历史数据：`trigger_source = 'manual'`；有 `ref_blueprint_id` 可批量修为 `blueprint`（可选脚本，非阻塞）

---

## 11. 前端 API（`web/src/api/flow.js`）

```javascript
// 新增
PipelineTaskCatalog()
PipelineTaskList(params)
PipelineTaskDetail(id, params)
RunPipeline(body)
SyncPipeline(body)
CancelPipeline(body)
PipelineTaskRerun(body)
PipelineTaskRerunFromCheckpoint(body)
```

---

## 12. 权限与按钮

| 操作 | 规则 |
|------|------|
| 运行模板 | 模板 `enabled` + Token 角色 ∈ `run_roles`（空则空间成员） |
| 查看运行记录 | 空间内可见（与现有 pipeline_task 查询一致） |
| 同步 / 重跑 / 取消 | 与 RunPipeline 相同或 ROLE 写权限 |

disabled 按钮必须 Tooltip 原因（`disabled-button-reason` 规约）。

---

## 13. 分阶段实施计划

> **原则**：每阶段可独立验收；先后端契约 → 运行闭环 → 列表/市场 → 详情 DAG → 增强。

### Phase 0：设计冻结与本文件 ✅

- 输出本文档
- 更新 `template/DESIGN.md` 交叉引用

**验收**：评审通过。

---

### Phase 1：后端 `trigger_source` + Catalog

**范围**

- [x] `pipeline` 包：`TRIGGER_SOURCE` 枚举、model 字段、AutoMigrate
- [x] `RunPipelineRequest.TriggerSource`
- [x] `RunPipeline` 落库；各调用方传值
- [x] `QueryPipelineTask` 按 `trigger_source` 过滤
- [x] `GET /pipeline_task/catalog`（status + trigger_sources）
- [x] 单元测试 / 现有 test 补断言

**验收**

- `POST /pipeline_task` 带 `trigger_source: manual` 可查
- Cron 触发的记录为 `cron`
- Catalog 可 GET

**预估**：小（1–2 天）

---

### Phase 2：模板运行参数 + 运行页闭环

**范围**

- [x] `RunParamsEditor.vue`（或内嵌编辑器）
- [x] `PipelineTemplateEditorPage` 保存 `params`
- [x] `PipelineManage.vue` 操作列「运行」
- [x] `PipelineRunPage.vue` + `utils/pipelineRun.js`
- [x] `flow.js`：`RunPipeline`、`PipelineTemplateDetail`
- [x] 路由 `PipelineRun`

**验收**

- 模板可声明运行参数并保存
- 从模板列表点运行 → 填参 → 产生 PipelineTask → 跳转详情（详情可先占位页）

**预估**：中（2–3 天）

---

### Phase 3：运行中心 + 模板市场 + 运行列表

**范围**

- [x] `PipelineTemplateMarketPage.vue`
- [x] `PipelineTaskListPage.vue`
- [x] 菜单 `PipelineTaskList` under 运行中心
- [x] 路由 `/develop/pipeline-runs`、`/develop/pipeline/market`
- [x] `flow.js`：`PipelineTaskList`、`PipelineTaskCatalog`
- [x] `MENU_SCHEMA_VERSION` bump

**验收**

- 运行中心可「发起运行」进模板市场
- 列表筛选 status / template / trigger_source
- 名称列进详情

**预估**：中（2–3 天）

---

### Phase 4：运行详情 + 只读 DAG（P1 视觉核心）

**范围**

- [x] `PipelineTaskDetailPage.vue`（Hero + Tab 锚定）
- [x] `PipelineRunDagView.vue` + `PipelineRunFlowNode.vue`
- [x] `utils/pipelineRunDag.js`（tasks → nodes/edges + 状态色）
- [x] 步骤 Tab、参数 Tab
- [x] running SSE 实时刷新（详情页）
- [x] `SyncPipeline` 按钮

**验收**

- 详情默认 Tab 展示 DAG，节点颜色随 Task 状态变化
- 点击节点进 TaskDetail
- 运行中自动刷新至终态

**预估**：大（3–4 天）

---

### Phase 5：任务执行联动 + 操作增强

**范围**

- [x] `TaskList` 增加「所属流水线」列
- [x] `TaskDetailPage` 增加 pipeline 链接
- [x] 详情页：检查点重跑、Rerun（按 API 能力逐步开）
- [x] Cron 详情 `pipeline_task_id` → PipelineTaskDetail
- [x] 修复已知错误：`ServiceDeployDetailPage` 用 task_id 而非 pipeline_task_id 跳转

**验收**

- Task ↔ PipelineTask 双向可导航
- Cron 触发历史可进流水线详情

**预估**：小中（1–2 天）

---

### Phase 6（可选）：体验 polish

- [x] 模板市场「最近运行」
- [x] 列表 running SSE 批量订阅（`GET /pipeline_task/watch?ids=`，替代 8s 轮询）
- [x] 详情页聚合失败步骤日志摘要
- [x] `trigger_ref_id` 关联 cron/deploy 详情
- [x] 步骤日志内嵌面板（SSE：`GET /task_log/tasks/{id}/events`）

### Phase 7：产品力强化（2026-08-28）

**详情页 `PipelineTaskDetailPage`**

- [x] 三栏运行工作台：步骤轨 + DAG + 步骤面板（GitLab / GHA 主从布局）
- [x] 分段进度条 `PipelineRunProgressStrip`（点击定位步骤）
- [x] 步骤轨 `PipelineRunStepRail`（拓扑序、状态点、耗时）
- [x] 「跟随运行中」开关 + SSE 自动切步
- [x] 步骤 ← / → 键盘导航 + 面板内上一步/下一步
- [x] 运行中实时耗时、复制运行 ID、再次运行

**列表页 `PipelineTaskListPage`**

- [x] 本页运行中/失败/成功统计 chips
- [x] 快捷状态筛选（全部 / 运行中 / 失败 / 成功）
- [x] 进度列可视化进度条 + 步骤比
- [x] 模板名点击筛选同模板运行；操作列「再运行」
- [x] 列表规约对齐（名称链详情、去冗余「详情」按钮、list-table-wrap）

### Phase 8：诊断与筛选增强（2026-08-28）

**详情页**

- [x] `PipelineFailedStepsPanel`：失败步骤可展开末 N 行日志摘要 + 一键展开全部
- [x] DAG 节点 Tooltip / 标签展示耗时、环境
- [x] 步骤日志复制 / 下载

**列表页 + 后端**

- [x] `QueryPipelineTask` 增加 `run_by` 精确筛选
- [x] 关键词搜索覆盖 `run_by`
- [x] 列表「我发起的」快捷筛选（当前登录用户）

### Phase 9：DAG 与日志搜索（2026-08-28）

**DAG 主视野（终端能力 1）**

- [x] 工具栏搜索：节点名 / 插件名 / 任务 ID，非命中节点淡化、边线弱化
- [x] 状态筛选：全部 / 失败 / 运行中 / 成功 / 等待 / 跳过
- [x] 「定位失败」：自动切失败筛选并选中首个失败步骤 + 适应画布
- [x] 左下角状态图例 `PipelineRunDagLegend`
- [x] 搜索命中节点橙色描边高亮

**节点视图 · 运行日志（终端能力 2）**

- [x] 日志搜索框：Enter 下一个、Shift+Enter 上一个
- [x] 匹配计数 `当前/总数` + 上/下一条
- [x] 「仅显示匹配行」（保留 ±2 行上下文，段间 `---` 分隔）
- [x] 匹配行滚动定位（xterm `scrollToLine`，无额外 addon 依赖）
- [x] 工具栏保留：刷新 / 复制 / 下载 / 到底部

**工具**

- [x] `utils/logSearch.js` — 行匹配、过滤、索引归一
- [x] `utils/pipelineDagSearch.js` — DAG 节点/任务搜索与失败定位

### Phase 10：日志与 DAG 修复增强（2026-08-28）

**DAG**

- [x] 修复 hover Tooltip 在 Vue Flow transform 下错位（Teleport + getBoundingClientRect）
- [x] Tooltip 随 mousemove 更新；滚轮/缩放时自动隐藏
- [x] 图例移至画布底部居中，避免与左下角 Controls 重叠
- [x] 搜索/状态筛选后自动 `fitView` 到可见节点

**日志**

- [x] 搜索词 ANSI 高亮（当前匹配更亮）
- [x] 「仅显示匹配行」模式下正确滚动定位
- [x] 「跟随最新」开关（搜索时自动关闭，到底部恢复）
- [x] SSE 实时追加 + 跟随最新时自动滚底
- [x] ⌘F / Ctrl+F 聚焦日志搜索框

### Phase 11：终端能力深化（2026-08-28）

**DAG**

- [x] 「定位运行中」：筛选运行中 + 选中当前活跃步骤
- [x] 指向运行中节点的边线紫色动画高亮
- [x] 键盘 `/` 聚焦 DAG 搜索，`Esc` 清除筛选

**日志**

- [x] 快捷筛选 chips：ERROR / FAIL / WARN / SUCCESS
- [x] 全屏查看（Modal fullscreen）
- [x] 失败步骤「查看完整日志」自动预填 ERROR 搜索
- [x] `TaskDetailPage` 统一复用 `PipelineStepLogPanel`

### Phase 12：产品化打磨（2026-08-28）

**日志工具栏**

- [x] 压成单行：搜索 + 快捷 chip + 跟随/计数 + 图标操作（刷新/复制/下载/到底/全屏）
- [x] 文案按钮改为图标 + Tooltip，降低视觉噪音

**DAG**

- [x] 起点隐藏入边 Handle、终点隐藏出边 Handle，去掉首尾「悬空连线」观感
- [x] 过滤源/目标节点不存在的边，避免画到原点
- [x] **默认锁定画布**：滚轮不缩放、不拖拽平移，避免页面滚动误触
- [x] Controls 自定义锁定按钮（锁/解锁）+ 右上角「画布已锁定」提示
- [x] 边默认取消全程动画，仅运行中目标边动画

### Phase 13：运行页产品化重设计（2026-08-28）

**PipelineRunPage `/develop/pipeline/:templateId/run`**

- [x] Hero：模板名为主标题 +「发起运行」标签
- [x] 四格指标：步骤 / 参数 / 命名空间 / 最近运行
- [x] 双栏：左配置（说明 + 参数 + 高级）/ 右预览（DAG + 执行顺序 + 最近运行）
- [x] `PipelineTemplateDagPreview` 只读 DAG 预览
- [x] 拓扑序步骤列表替代简单文本预览
- [x] 主按钮 disabled 原因（未启用 / 缺必填参数）
- [x] 快捷跳转：查看编排、最近运行详情

### Phase 14：运行页交互深化（2026-08-28）

- [x] 最近运行指标可点击跳转详情（无历史时禁用）
- [x] 步骤 / 参数指标点击滚动定位到对应区块
- [x] 运行参数分组：必填常显 + 可选折叠（`RunParamsEditor grouped`）
- [x] 高级选项默认折叠
- [x] 运行前二次确认 Modal：模板 / 说明 / 参数摘要 / 存储等级
- [x] 确认 Modal 使用 `ModalSubmitFooter`（禁用原因可见）

### Phase 15：取消、兜底与自动重试（2026-08-28）

对标 GitLab CI / GitHub Actions / Jenkins 的**终态一致性**与**卡住回收**能力。

#### 15.1 状态机与终态

| 实体 | 终态 | 可取消态 |
|------|------|----------|
| PipelineTask | success / failed / **canceled** | pending / running |
| Task（步骤） | 成功 / 失败 / 取消 / 忽略执行 | 等待处理 / 运行中 |

**原则**

1. 取消先落库 Pipeline `canceled`，阻止 `Advance` 续调度
2. 对运行中步骤向 Agent 下发 `task_cancel`（kill 进程组）
3. 取消后迟到的 Agent 结果**忽略**，不再推进 DAG
4. 手动重跑 / 检查点重跑仍为显式操作（P5 已有）

#### 15.2 取消 API

```http
POST /api/devops-server/v1/pipeline_task/cancel
{ "pipeline_task_id": "<uuid>", "reason": "用户取消" }

POST /api/devops-server/v1/pipeline_task/{id}/cancel
```

- 蓝图关单复用同一 `CancelPipeline`（替代内联 DB 取消）
- 前端运行详情 Hero：**取消运行**（disabled 带原因）

#### 15.3 看门狗（`flow_watchdog`，默认 `@every 1m`）

| 检查项 | 条件 | 动作 |
|--------|------|------|
| 调度超时 | 运行中 + 未确认 + 超过 TTL | 标失败 → `ReportTaskResult` |
| 孤儿回收 | 运行中 + `log_upload_done_at` 已有 | 标失败（结果回写丢失） |
| 执行超时 | 已确认 + 超过 `timeout_second` | 标失败 |
| Agent 离线 | 运行中 + 调度 Agent OFFLINE + grace | 标失败 |
| 卡住流水线 | Pipeline 非终态 + 无 running 步骤 | `Advance` 补齐终态 |

配置项：`FLOW_WATCHDOG_CRON` / `SCHEDULE_TIMEOUT_SECONDS` / `OFFLINE_GRACE_SECONDS`

#### 15.4 自动重试（Job.max_retry）

- 插件 `max_retry > 0` 时，物化 Task 写入 `status_extras.max_retry`
- 步骤失败且 `retry_count < max_retry`：**自动 Reset + RunTask**，不落库 failed
- 超过次数或调度失败才终态 failed
- 与手动「重跑步骤 / 检查点重跑」并存

#### 15.5 非目标（本 Phase）

- 取消排队中的外部系统（K8s Job 等）深度级联 — 仅 Agent 脚本进程
- 指数退避重试策略 — 立即重试，次数由 max_retry 控制
- 运行中修改 DAG

**验收**

- [x] 运行详情可取消 pending/running 流水线
- [x] Agent 收到 cancel 后 kill 脚本
- [x] 看门狗每分钟回收调度/执行/离线/卡住场景
- [x] Job 配置 max_retry 后步骤失败自动重试

### Phase 16：步骤运行前状态细化 + 调度日志（2026-08-28）

对标 GitLab **preparing/scheduled**、GitHub Actions **queued/in_progress**、Jenkins **blocked/queued/building** 的可观测性。

#### 16.1 步骤状态机（Task.STATUS）

| 状态 | 含义 | 进入条件 |
|------|------|----------|
| 等待处理 | 已创建，等依赖或编排领取 | Pipeline 物化 / 依赖未满足 |
| 排队中 | 编排器 CAS 领取成功 | `ClaimTaskRunning` pending→queued |
| 调度中 | 选择 Agent、展开 Secret | `RunTask` 开始 |
| 已下发 | 任务已送达 Agent，待确认 | WS/bus 下发成功 |
| 运行中 | Agent 确认，脚本执行 | `ConfirmSchedule` |
| 终态 | 成功/失败/取消/忽略 | 与 P15 一致 |

DAG 着色：排队/调度/下发/运行 → **running 色系**；等待 → pending。

#### 16.2 调度日志并入运行日志

- `Task.AttachTaskLog`：`LogInfo/LogError/LogSuccess` → `task_log` + SSE
- 编排领取、Agent 筛选、下发、确认等关键节点写 `[INFO]`/`[SUCCESS]` 行
- 前端日志 Tab 从步骤进入 **queued** 起即可看到调度过程（不再只有 Agent 脚本 stdout）

#### 16.3 Catalog

- `GET /tasks/catalog` → `statuses`（backend-catalog，Task 列表筛选项唯一数据源）

**验收**

- [x] 步骤状态区分等待/排队/调度/下发/运行
- [x] 调度过程日志出现在步骤运行日志 SSE 流
- [x] DAG 图例与节点 Tooltip 展示 raw_status
- [x] Task 列表状态筛选走 catalog

### Phase 17：模板 run_roles 鉴权 + 运行快照（2026-08-28）

对标 GitLab **protected environments** / Jenkins **Role-based authorization**：控制**谁可以手动/API 触发**模板运行。

#### 17.1 规则

| 场景 | enabled | run_roles |
|------|---------|-----------|
| 手动运行 / API | 必须 true | 空 = 空间成员（已通过 Namespace 路由）；非空 = 用户须拥有**任一**列名角色 |
| Cron / Webhook / Deploy / Blueprint | 展开时仍校验 enabled | **跳过** run_roles（系统触发器） |

#### 17.2 后端

- `pipeline/run_auth.go`：`AuthorizeTemplateRun`、`SnapshotRunRoles`
- `RunPipeline` 模板展开后鉴权，落库 `PipelineTask.run_roles` 快照
- 展开后保留调用方 `trigger_source` / `run_by` / `storage_priority`
- 孤儿回收：`ReclaimOrphanRunningTasks` 覆盖全部 `ActiveStatuses()`（含排队/调度/已下发）

#### 17.3 前端

- 模板编辑器：**可运行角色** 多选（留空 = 空间成员）
- 运行页 / 模板市场：disabled 按钮 + Tooltip 说明缺角色或未启用
- `utils/pipelineRunAuth.js` 与后端语义对齐

**验收**

- [x] 无 run_roles 时空间成员可运行
- [x] 配置 run_roles 后非授权用户后端 403、前端按钮 disabled 带原因
- [x] Cron 等系统触发不受 run_roles 限制
- [x] 运行记录落库 run_roles 快照

### Phase 18：有状态步骤（Stateful Step）— 已落地核心

> **完整方案见** [`STATEFUL_STEP_DESIGN.md`](./STATEFUL_STEP_DESIGN.md)。

**摘要**

- **插件 API**：保留退出码约定（`0` 成功 / `1` 失败 / `2` 同 phase 重试 / **`42` deferred 继续** / `44` 门禁）
- **平台语义**：Agent 将 `42` 译为 deferred → Task **`等待中`**，释放 Agent；watchdog 按 `wake_at` Resume
- **状态载体**：`output_params` + `task_state` / `wake_at`；Resume 注入 `_state`
- **失败策略**：Job 级 `on_failure_policy`（`block` / `continue` / `pause`），节点可覆盖；兼容 `ignore_error`
- **人审**：`待审核` + `POST /pipeline_task/audit`（approve/retry/reject）+ 手动 `resume_waiting`
- **Callback Token**：`POST /pipeline_task/callback` 支持 `resume` / `heartbeat` / `success` / `failure`；结案类动作消费 token
- **大 state**：超限 spill 至 `devops_task_state_blobs`，`task_state` 留 `_state_artifact`
- **轮询日志**：`_log_mode=rotate_progress` 唤醒前清空并写 `[PROGRESS]` 摘要
- **超时**：等待默认 fail（可 `_on_wait_timeout=wake`）；审核用 Job `audit_timeout_sec`
- **权限**：人审优先 `audit_roles` 快照，空则回退 `run_roles`；手动唤醒仅 `run_roles`
- **Escalation**：接近等待/审核超时（默认 elapsed≥80%）写任务日志与 extras；推送优先流水线 `notify_webhook_url`，回退 `FLOW_ESCALATION_WEBHOOK_URL`
- **UI**：DAG / 步骤列表 / 节点视图展示 `_progress`、`wake_at`、审核原因文案；运行列表 Waiting/Audit 徽标与 `parked` 筛选；待审软展示「暂停审核」；Job 表单退出码速查；插件市场「开发手册」

**验收**：见 STATEFUL_STEP_DESIGN.md §12。

---


## 14. 文件清单（预计新增/修改）

### 后端

| 文件 | Phase |
|------|-------|
| `pipeline/enum.go`（trigger_source） | P1 |
| `pipeline/model.go` | P1 |
| `pipeline/interface.go` | P1 |
| `pipeline/impl/pipeline.go` | P1 |
| `pipeline/api/catalog.go` | P1 |
| `crontab/impl/execute.go` | P1 |
| `trigger/impl/webhook.go` | P1 |
| `service_deploy/impl/service_deploy.go` | P1 |
| `blueprint/impl/blueprint.go` | P1 |

### 前端

| 文件 | Phase |
|------|-------|
| `pages/develop/PipelineRunPage.vue` | P2 |
| `pages/develop/PipelineTemplateMarketPage.vue` | P3 |
| `pages/develop/PipelineTaskListPage.vue` | P3 |
| `pages/develop/PipelineTaskDetailPage.vue` | P4 |
| `pages/develop/pipeline/PipelineRunDagView.vue` | P4 |
| `pages/develop/pipeline/PipelineRunFlowNode.vue` | P4 |
| `components/RunParamsEditor.vue` | P2 |
| `utils/pipelineRun.js` | P2 |
| `utils/pipelineRunDag.js` | P4 |
| `api/flow.js` | P2+ |
| `router/index.ts` | P2+ |
| `stores/app.js` | P3 |
| `PipelineManage.vue` | P2 |
| `PipelineTemplateEditorPage.vue` | P2 |
| `TaskList.vue` / `TaskDetailPage.vue` | P5 |

---

## 15. 测试计划

### 后端

- `RunPipeline` 写入 `trigger_source`
- 各调用方集成路径 smoke
- Query  filter `trigger_source`
- Expand + params required 校验回归

### 前端

- 模板 params 保存 / 运行页渲染 / 提交
- 市场筛选仅 enabled
- 列表筛选与分页
- DAG 节点状态与 Task 一致
- TaskDetail pipeline 链接

### E2E 手测路径

1. 新建模板 → 声明 params → 编排 2 步 DAG → 保存  
2. 模板列表 → 运行 → 填参 → 详情 DAG 见步骤执行  
3. 运行中心 → 发起运行 → 市场选模板 → 同上  
4. 任务执行 → 点所属流水线 → 回到详情  
5. Cron 触发 pipeline_template → 列表 trigger_source=cron  

---

## 16. 非目标（本方案不做）

- 模板版本历史 / 回滚
- 运行中修改 DAG
- 独立 Blueprint 运行 UI（仍走现有蓝图入口）
- 替换「任务执行」为仅子 Task 视图
- 新建独立微服务或执行引擎

---

## 17. 修订记录

| 日期 | 说明 |
|------|------|
| 2026-09-13 | 运行分析异常卡片经 catalog `anomaly` 拉回列表（超时 / 即将超时 / 进行中过久） |
| 2026-09-13 | 运行分析大盘：墙钟耗时、慢模板、失败/准入/审核等异常（见 ANALYTICS.md） |
| 2026-08-29 | Phase 18：模板 `notify_webhook_url` 按流水线配置 escalation 推送 |
| 2026-08-29 | Phase 18 P3：`audit_roles` + 超时前 escalation |
| 2026-08-29 | Phase 18 P3 子集：`parked=audit|waiting` 列表筛选；暂停审核软展示 |
| 2026-08-29 | Phase 18 P2：运行列表 Waiting/Audit 徽标；Job 退出码速查 |
| 2026-08-28 | Phase 18 草案：有状态步骤（见 STATEFUL_STEP_DESIGN.md） |
| 2026-08-28 | Phase 17：run_roles 鉴权、运行快照、孤儿回收扩展 |
| 2026-08-28 | Phase 16：步骤状态细化 + 调度日志 |
| 2026-08-28 | Phase 15：取消传播、看门狗、max_retry 自动重试 |
