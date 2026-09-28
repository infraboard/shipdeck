# 流水线运行耗时与分析大盘

## 归属

| 层 | 入口 | 谁用 | 职责 |
|----|------|------|------|
| 运行中心 · 流水线运行 | `/develop/pipeline-runs` | 值班 / 排障 | 一次 DAG 执行的操作面：状态、进度、**墙钟耗时**、时间窗、异常类型、按耗时排序、慢运行筛选 |
| 同一模块独立页 | `/develop/pipeline-runs/analytics` | 平台 / 空间运营 | 窗口内 P50/P95、慢模板排行、最慢运行、失败/取消/准入/审核等异常 |

**主入口只有「流水线运行」**。分析大盘不进侧栏，从列表 Hero「运行分析」进入；`activeMenu=PipelineTaskList`。禁止再拆 Tab。

与「任务执行分析」分工：任务页看 **Job/脚本**；本页看 **整条流水线**（模板、准入、整单超时、步骤驻留）。

## 耗时语义

流水线没有独立的 `scheduled_at`。`start_at` 在入队时就写入，**墙钟含准入等待**。

| 指标 | 计算 | 用途 |
|------|------|------|
| `run_ms` | `end_or_now - start_at` | 一次运行从入队到结束（或现在）的墙钟 |
| `live` | 非终态 | 仍在跑 / 仍在等 |

列表默认展示 `run_ms`。慢运行排序、筛选都按它。

## 异常（可拉回列表）

| kind | 含义 | 列表深链 |
|------|------|----------|
| `failed` | 运行失败 | `anomaly=failed` |
| `timeout` | 整单或准入等待超时（Message 含错误码） | `anomaly=timeout` |
| `canceled` | 已取消 | `anomaly=canceled` |
| `admission_wait` | 正在等资源组 | `anomaly=admission_wait` |
| `audit` | 含待审核步骤 | `anomaly=audit` |
| `waiting` | 含有状态等待步骤 | `anomaly=waiting` |
| `escalation` | 已打即将超时告警 | `anomaly=escalation&order_by=run_ms` |
| `live_slow` | 进行中且墙钟 ≥ 15 分钟 | `anomaly=live_slow&order_by=run_ms` |

列表工具栏「异常类型」与 catalog `anomaly_kinds` 同源。快捷状态（失败 / 待审核等）仍可用；点分析卡片走 `anomaly`，避免超时和普通失败混在一起。

## 分析大盘

- 时间窗（catalog `duration_windows`）：24h / 7d / 30d，当前空间。
- KPI：完成数、失败率、取消率、墙钟 P50/P95、进行中。
- 图表：墙钟耗时分布、结果构成、异常分布、慢模板墙钟 P95 vs 最长（点图拉回列表）。
- 慢模板排行表：按 P95 `run_ms`，点模板名回列表。
- 最慢运行 / 异常运行：点进详情。

样本上限 3000 条（按 `start_at` 新→旧）。百分位与分布桶在服务端算。耗时桶 catalog `duration_hist`（与任务执行分析同档）。不引入第二套时序库。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET /api/devops-server/v1/pipeline_task` | 列表。响应带 `duration`。`window=24h\|7d\|30d`（与 `since` 同时出现时 since 优先），`order_by=start_at\|run_ms`，`min_run_ms`，`anomaly` |
| `GET /api/devops-server/v1/pipeline_task/analytics?window=24h\|7d\|30d` | 分析快照。须注册在 `/{id}` 之前 |
| `GET /api/devops-server/v1/pipeline_task/catalog` | 含 `duration_windows` / `slow_filters` / `duration_sorts` / `duration_hist` / `anomaly_kinds` |

## 非目标

- 不在列表里做图表。
- 不把任务执行分析再复制一份进流水线 Tab。
- 不把 SLO 阈值做成系统设置（先观测）。
