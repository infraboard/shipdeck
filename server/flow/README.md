# Flow 流水线工程

DevOps 流水线域：从 **Job / Template** 定义，经 **Pipeline DAG** 异步执行，到 **Trigger / Crontab** 自动触发。Blueprint 已 **冻结**。  
应用发布发版单在 **mdeploy/apprelease**（权威设计：[../mdeploy/apprelease/DESIGN.md](../mdeploy/apprelease/DESIGN.md)）。

## 分层架构

```text
┌─────────────────────────────────────────────────────────────────┐
│ 触发层                                                            │
│   Trigger(Webhook/Manual)   Crontab(job|pipeline_template)       │
├─────────────────────────────────────────────────────────────────┤
│ 执行层（唯一 Pipeline 运行时）                                     │
│   Pipeline.RunPipeline → Orchestrator → Task → Agent             │
│   职责：构建 / 推送登记制品 / 可选 release_*_open|approval_wait    │
├─────────────────────────────────────────────────────────────────┤
│ 定义层                                                            │
│   Template(Expand)  Job(BuildTaskFromJob)                        │
├─────────────────────────────────────────────────────────────────┤
│ 资源层                                                            │
│   Application / Artifact / Secret / Agent / Node / Event         │
└─────────────────────────────────────────────────────────────────┘

应用发布发版单（ApplicationRelease）在 **mdeploy/apprelease**，不在本包。
冻结：Blueprint。发布执行面：mdeploy Session/Program。
```

**铁律**：所有「跑一条流水线」最终都走 `template.ExpandToRunPipelineRequest`（若仅有 TemplateId）→ `pipeline.RunPipeline`。Trigger / Crontab /（冻结的）Blueprint **不得**另建执行引擎。  
**发布铁律**：发版状态机在 mdeploy；流水线不做发布编排器。

## 模块职责

| 模块 | 职责 | 不负责 |
|------|------|--------|
| **job** | Runner 定义与物化 `BuildTaskFromJob` | 编排 |
| **template** | 可复用 DAG + 参数声明；Expand | 运行实例 |
| **pipeline** | 单次运行实例 + DAG 异步编排 | 发版阶段状态机、放量细节 |
| **task / agent** | 子任务执行与上报 | 发版单状态 |
| **trigger** | 事件匹配 → Expand → Run | 发版编排 |
| **crontab** | 定时 job 或 template | 发版编排 |
| **blueprint** | **Frozen** 历史多 plan 编排 | 新需求、产品 UI |
| **application** | 应用/服务元数据 | 某次发版、流水线执行 |
| **artifact** | 制品登记 · 质量门 | 怎么发、发几次 |
| **event** | 审计事件 | 业务状态机 |

## 统一约定

| 约定 | 说明 |
|------|------|
| 隔离 | 仅 `Namespace` |
| 表前缀 | `devops_*` / `mflow_*`（application） |
| Agent 任务 | `Task.Name`=runner_type；DAG 名=`NodeName`；须 `agent_lable.env_name` |
| 蓝图关联 | `PipelineTask.ref_blueprint_id` + `labels.blueprint_plan_key` |
| 终态回写 | `pipeline.AfterPipelineTerminal` → blueprint handler |

## 三条入口路径

```text
① 直接 API
   POST /pipeline_task  → RunPipeline

② 自动触发
   Webhook/Cron → Expand(template) → RunPipeline
   labels: trigger_* / cron_*

③ 应用发布（mdeploy，非本包入口）
   ApplicationRelease → 绑定制品 / 打开 Session|Program
   构建与晋升仍走 ①②；本包只被 apprelease 调用
```

> 历史路径「蓝图按 plan_key Run」仍可用但 **Frozen**，新产品勿依赖。

## 包注册

见 [`registry.go`](./registry.go)。Blueprint 仍注册（兼容），但产品层已冻结：

```go
_ "devops/server/flow/blueprint"      // Frozen: AfterPipelineTerminal 钩子
_ "devops/server/flow/blueprint/api"
_ "devops/server/flow/blueprint/impl"
```

## 文档索引

| 模块 | README |
|------|--------|
| [pipeline](./pipeline/README.md) | DAG 编排 |
| [template](./template/README.md) | Expand |
| [trigger](./trigger/README.md) | Webhook |
| [crontab](./crontab/README.md) | 定时 |
| [../mdeploy/apprelease/DESIGN.md](../mdeploy/apprelease/DESIGN.md) | **应用发布**（mdeploy/apprelease） |
| [application](./application/README.md) | 应用 / 服务元数据 |
| [space_build_policy](../mdeploy/SPACE_DELIVERY_SETTINGS.md) | 空间构建策略（与 mdeploy 发版策略并列） |
| [artifact](./artifact/DESIGN.md) | 制品与质量门 |
| [blueprint](./blueprint/README.md) | **Frozen** 多计划编排 |
| [job](./job/README.md) | Job |
