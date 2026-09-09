# P3：建议写操作深链（人在环确认）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §6.2 / §10 P3

## 产品边界

| 有 | 无 |
|----|----|
| `suggested_actions` 标 `requires_confirm` + `confirm_message` | 服务端代执行重跑 / 切流量 |
| Drawer 二次确认后再 `router.push` | 无确认态写 API（本片收窄不做） |
| 业务页消费 `?action=` 打开既有确认流 | Bot/API Key 触发写操作 |

## 契约

```json
{
  "id": "rerun_task",
  "label": "重跑失败步骤",
  "ui_path": "/develop/pipeline-runs/{runId}?step={stepId}&action=rerun",
  "requires_confirm": true,
  "confirm_message": "将跳转到任务页并请求重跑…"
}
```

| 深链 | 页面行为 |
|------|----------|
| `?action=rerun`（流水线运行） | `PipelineTaskDetail` → 步骤重跑 Modal |
| `/develop/tasks/{id}/rerun` | 任务重新运行页 |
| 发布会话 `?action=complete\|cancel\|fail\|…` | 既有 `doAction` / `onActionClick` |

## 规则引擎

- `pipeline_task_failed`：打开详情 + 重跑（确认）  
- `release_session`：按 `available_actions` 生成写操作深链（确认）  

## 路径修正

流水线运行详情真实路由为 **`/develop/pipeline-runs/:id`**（旧 `/develop/pipelines/tasks` 已废弃）。
