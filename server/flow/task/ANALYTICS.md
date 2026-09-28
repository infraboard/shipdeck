# 任务执行耗时与分析大盘

## 归属

| 层 | 入口 | 谁用 | 职责 |
|----|------|------|------|
| 运行中心 · 任务执行 | `/develop/tasks` | 值班 / 排障 | 每次执行的操作面：状态、Agent、**耗时**、时间窗、排队原因、按耗时排序、慢任务筛选 |
| 同一模块独立页 | `/develop/tasks/analytics` | 平台 / 空间运营 | 窗口内 P50/P95、排队 vs 执行、慢 Job 排行、最慢任务清单 |

**主入口只有「任务执行」**。分析大盘不进侧栏，从列表 Hero「执行分析」进入；`activeMenu=TaskList`。禁止再拆 Tab。

## 耗时语义（对齐 CI 行业）

GitHub Actions / GitLab / Jenkins / Buildkite 把一次 Job 拆成 **排队** 与 **执行**。本平台：

| 指标 | 计算 | 用途 |
|------|------|------|
| `queue_ms` | `run_anchor - create_at` | 等 Agent / 占槽 / 下发，优化调度与容量 |
| `run_ms` | `end_or_now - run_anchor` | 脚本真正跑了多久，优化 Job / 镜像 / 脚本 |
| `total_ms` | `end_or_now - create_at` | 端到端，看流水线墙钟 |

`run_anchor` = `scheduled_at`（已派给 Agent）否则 `start_at`。运行中用当前时间，`live=true`。

列表默认展示 **执行耗时**（`run_ms`），Tooltip 拆开排队。慢任务排序、筛选都按 `run_ms`。

## 分析大盘

- 时间窗（catalog `duration_windows`）：24h / 7d / 30d，当前空间。
- KPI：完成数、失败率、执行 P50/P95、排队 P95。
- 图表：执行/排队耗时分布、结果构成、慢 Job 执行 P95 vs 排队 P95、慢 Agent 排队 P95 vs 执行 P95（点图拉回列表）。
- 慢 Job 排行表：按 P95 `run_ms`，可跳回列表（`ref_job_name` + `order_by=run_ms`）。
- 慢 Agent 排行表：按 P95 `queue_ms`，可跳回列表（`scheduled_agent_id` + `order_by=queue_ms`）。
- 最慢任务清单：点进任务详情。

样本上限 8000 条（按 `create_at` 新→旧），百分位与分布桶在服务端算。耗时桶 catalog `duration_hist`。不引入第二套时序库。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET /api/devops-server/v1/tasks` | 列表。响应每条带 `duration`。`window=24h\|7d\|30d`（与 `since` 同时出现时 since 优先），`order_by=run_ms\|queue_ms\|total_ms`，`min_run_ms` / `min_queue_ms` 拉出慢任务/长排队，`wait_reason`、`scheduled_agent_id` 拉出容量问题 |
| `GET /api/devops-server/v1/tasks/analytics?window=24h\|7d\|30d` | 分析快照。须注册在 `/{id}` 之前 |
| `GET /api/devops-server/v1/tasks/catalog` | 含 `duration_windows` / `slow_filters` / `slow_queue_filters` / `duration_sorts` / `duration_hist` / `wait_reasons` |

## 非目标

- 不在列表里做图表。
- 不按环境复制一份分析入口。
- 不把阈值配置做成系统设置（先观测，再谈 SLO）。
