# crontab

定时调度：按 cron 表达式触发 Job、流水线模板或 Webhook 触发策略。支持多实例分布式锁协调、Overlap / Misfire / History 策略，以及后台「定时任务」UI。

**设计文档**：[DESIGN.md](./DESIGN.md)

## 能力一览

| 能力 | 说明 |
|------|------|
| Schedule CRUD | 创建/更新计算 `next_triggered_at`；禁用则清空；删除级联 CronRecord |
| ManualTrigger | 写 `CronRecord(received)` 入本地执行池；HTTP 立即返回 |
| TickDueSchedules | 持锁扫描 + DB 乐观抢占 + misfire/overlap |
| 执行池 / Reaper | 有界队列；超时 `received` 回收为 failed |
| History Purge | 天数 + 条数 + `prefer_purge`/`protect` |
| 前端 | 流水线管理 → 定时任务（List / Form / Detail） |

表：`devops_pipeline_cron_schedules` / `devops_pipeline_cron_records`  
IOC：`crontab`  
API 前缀：`/api/devops-server/v1/crontab`

## 多实例与锁

- `[lock] provider = "redis"`（见 `server/etc/application.toml`）
- 锁键：`crontab:tick` / `crontab:purge` / `crontab:reaper`
- 硬保证：`UPDATE ... WHERE next_triggered_at = ?` 乐观抢占

## 配置（节选）

| Env | 默认 |
|-----|------|
| `CRONTAB_TICK_CRON` | `@every 1m` |
| `CRONTAB_EXEC_WORKERS` / `CRONTAB_EXEC_QUEUE` | 8 / 64 |
| `CRONTAB_RECEIVED_TIMEOUT_MINUTES` | 10 |
| `CRONTAB_HISTORY_RETENTION_DAYS` / `_MAX` | 30 / 500 |
| `CRONTAB_HISTORY_FAILED_PRIORITY` | `prefer_purge` |

完整项见 [DESIGN.md](./DESIGN.md) §7。

## Target JSON

### job

```json
{
  "job_id": "uuid-or-empty",
  "job_name": "build",
  "namespace": "default",
  "env_name": "dev",
  "input_params": { "BRANCH": "main" },
  "runner_values": { "image": "golang:1.22" },
  "timeout_second": 3600
}
```

需 `job_id` 或 `job_name`，以及 `env_name`（或 `agent_label.env_name`）。

**资源同步 Job（如 `tencent_domain_sync`）**：

- Job 与**定时任务**均放在 **system** 空间；调度 `labels.purpose=resource_sync`，`is_public=true`（业务空间列表可见）
- `target.namespace=system`；`labels.environment_namespace` 指向 Agent 所在空间（常为 `default`）
- `input_params` 覆盖：`environment`、`facility_ref`、`instance_ids`、`dry_run` 等
- 前端选中资源同步 Job 时自动写入上述归属；Task 归属 system，跨空间选 Agent
- 执行时允许跨域展开 Secret

### pipeline_template

```json
{
  "template_id": "tpl-uuid",
  "env_name": "dev",
  "params": { "branch": "main" },
  "agent_label": { "env_name": "dev" }
}
```

不强制 `env_name`（可由模板步骤提供）。

### trigger_policy

```json
{
  "policy_id": "trigger-policy-uuid",
  "env_name": "dev",
  "event_params": { "git_branch": "main" }
}
```

复用 Webhook 触发策略的模板与参数 overlay；流水线 `trigger_source=cron`。

## 与 Secret 轮转

Secret `rotation_policy.mode=automatic` 会回写 Schedule `labels`（`secret_id` / `purpose=secret_rotation` 等）。

运行时注入 / Rotation Token / Rotate API 的完整规格见 [`../secret/DESIGN.md`](../secret/DESIGN.md)「轮转运行时契约」；crontab DESIGN 中有执行点交叉说明。
