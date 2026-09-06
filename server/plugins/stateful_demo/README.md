# stateful_demo

有状态步骤示范插件：短执行 + `exit 42` 等待中 / `exit 44` 待审核。方案见 [`STATEFUL_STEP_DESIGN.md`](../../flow/pipeline/STATEFUL_STEP_DESIGN.md)。

## 快速开始

```bash
cd server/plugins/stateful_demo
docker build -t stateful_demo:latest .
# 在 Job 管理导入 stateful_demo.json，编排进流水线后运行
```

## mode

| mode | 说明 |
|------|------|
| `ticket` | 创建假工单 → 轮询 `max_polls` 次后成功；可用 `force_status` |
| `batch` | `cursor` 按 `batch_size` 推进到 `total` |
| `gate` | 直接 `exit 44` 进入待审核 |

每次 deferred 写出 `_wake_after_sec`、`_progress`、`_log_mode=rotate_progress`。平台注入的 `_callback_token` 可用于：

```http
POST /api/devops-server/v1/pipeline_task/callback
Content-Type: application/json

{"token":"<callback_token>","action":"resume"}
```

| action | 说明 |
|--------|------|
| `resume` | 再调度跑一轮（默认，消费 token） |
| `heartbeat` | 续期等待，不消费 token |
| `success` / `failure` | 外部直接结案（消费 token） |