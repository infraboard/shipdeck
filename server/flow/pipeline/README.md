# Pipeline 编排（DAG）

基于 [`pipeline/dag`](./dag) 的异步流水线编排：`RunPipeline` 落库后调度首批可运行任务，Agent 上报终态后通过 `ReportTaskResult` 推进图。

## 编排流程

```text
RunPipeline → 保存 PipelineTask + 子 Task
           → BuildDAGFromTasks → GetNextRunnableTasks
           → InjectOutputParams → ResolveWorkspaceAffinity → task.RunTask（批量）
Agent 执行 → UpdateTaskStatus（终态）
           → ReportTaskResult → UpdateNodeStatus 语义
           → GetNextRunnableTasks → … → MapDAGStatus 终态
```

同步的 `NextTask` / `Run` 已移除，与 Agent 异步模型对齐。

## 隔离

- **仅用 `Namespace`**（API 默认取自 Token 当前空间）隔离

## 输入

- 内联 `Tasks`，或仅传 `TemplateId`（自动经 `template.ExpandToRunPipelineRequest` 展开并物化 Job）
- 物化约定：`NodeName`=DAG 节点名，`Name`=`job.runner_type`（Agent TaskRunner），`RefJobName`=Job 名；须含 `agent_lable.env_name`
- Crontab `pipeline_template` / Trigger Policy 均走同一展开路径

## 参数与变量

- 运行参数：`PipelineRunParams` = `[]{name,value}`，`ToAnyMap()` 供 when 表达式
- `TriggerSource` / `TriggerRefId`：触发来源与关联 ID（cron 定时任务、deploy 部署等），见 [PRODUCT_DESIGN.md](./PRODUCT_DESIGN.md)
- `InjectOutputParams`：合并运行入参到 `task.InputParams`，解析：
  - `${taskName.param}`：上游 `Output` / `InputParams`
  - `${param}` / `${run_by}`：运行入参与内置变量

## 共享目录与 Agent 亲和

本机 `shared/<pipelineTaskId>` 仅在**同一 Agent**上跨步骤可见。需要拉代码 / 本地构建 / 读 OCI 等步骤须声明 workspace 亲和，由编排钉死 `schedule_agent`。

详见 **[WORKSPACE_AFFINITY_DESIGN.md](./WORKSPACE_AFFINITY_DESIGN.md)**（设计定稿，待实现）。

## 流水线准入闸（模板锁 / 资源组）

同空间下按模板 / 并发组 / 模板+应用互斥；支持 `forbid | queue | allow | replace`、有界准入等待与指纹合并。

详见 **[ADMISSION_DESIGN.md](./ADMISSION_DESIGN.md)**（**A0–A9 已封口**）。实现见 `impl/concurrency.go`、`admission.go`。

要点：

- HTTP：waiting → **202**；busy/coalesced → **409**；queue_full → **429**
- 非 manual 的 `replace` 运行时降级为 `queue`
- 获锁落 DAG 用 `materializing`，禁止 Reconcile 空推进假成功
- 观测：`GET /pipeline_task/admission_stats`；文案区分「等待资源组」与「等执行节点」
- 触发侧：webhook/cron/蓝图派发成功且 waiting 时 Message 记「等待资源组」，**不当失败重试**

## 状态映射

| task.STATUS | dag.NodeStatus |
|-------------|----------------|
| 等待处理 | pending |
| 运行中 | running |
| 成功 | success |
| 失败 | failed |
| 忽略执行 | skipped |
| 取消 | canceled |

`IgnoreError=true` 且任务失败时，编排层改为 `忽略执行`，下游可继续。

## API（`pipeline_task`）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/` | RunPipeline |
| GET | `/` | QueryPipelineTask（`trigger_source`、`with_template_name`） |
| GET | `/catalog` | 状态与触发来源字典 |
| GET | `/{id}` | DescribePipelineTask（含水合子任务） |
| POST | `/sync` | SyncPipeline |
| POST | `/rerun` | RerunTask（不支持 clone） |
| POST | `/rerun_from_checkpoint` | 按 `dag.NodesBetween` 回退重跑 |

## 与 Blueprint

| 契约 | 说明 |
|------|------|
| `RunPipelineRequest.RefBlueprintId` | 蓝图入口写入；Expand 后必须保留 |
| `labels.blueprint_plan_key` | 与蓝图 `pipeline_plans` 对齐 |
| `AfterPipelineTerminal` | 流水线终态钩子（`hook.go`）；blueprint 包 init 挂载，impl 注册业务 handler |
| 查询 `ref_blueprint_id` | 蓝图详情水合已执行流水线 |

蓝图**不**替代本模块；只调用 `RunPipeline` 并消费终态回调。全流程见 [`../blueprint/README.md`](../blueprint/README.md)。

## 前端产品（运行态）

手动运行、运行记录、模板市场、DAG 运行详情见 **[PRODUCT_DESIGN.md](./PRODUCT_DESIGN.md)**。

## 包结构

- `dag/`：纯 DAG 引擎
- `dag_adapter.go`：`Task` → `DAGNoder`、状态映射、`BuildDAGFromTasks`
- `orchestrator.go`：推进逻辑（可单测注入 Runner/Persister）
- `hook.go`：终态可选回调（蓝图状态回写）
- `impl/`：CRUD + 编排落库
- `api/`：HTTP
