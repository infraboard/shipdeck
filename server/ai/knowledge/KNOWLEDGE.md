# 空间知识 / Runbook（P1.5）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §9.3

## API

前缀：`/api/devops-server/v1/ai_knowledge`

| 方法 | 路径 | 权限 |
|------|------|------|
| GET | `?namespace=&surface=` | `ai.assistant:read`（OpenAPI） |
| POST | `/` upsert | `ai.knowledge:manage` |
| DELETE | `/{id}?namespace=` | `ai.knowledge:manage` |

## 前端

空间详情 → Tab「AI / 助手」→ **Runbook / 知识**：

- 列表：`/project/:id/ai/knowledge`
- 新建 / 编辑：`…/create` · `…/:entryId/edit`

写权限：`ai.knowledge:manage`。

## 条目契约

```json
{
  "namespace": "mobile_app",
  "title": "Agent 离线排障",
  "surfaces": ["pipeline_task_failed"],
  "tags": ["agent", "pipeline"],
  "inline_markdown": "1. 检查 Agent 心跳…",
  "uri": ""
}
```

- `surfaces` 空：按 tags 与 surface 默认标签求交（如 `pipeline_task_failed` → pipeline/agent/fail…）  
- `surfaces: ["*"]`：匹配全部  
- `inline_markdown` 与 `uri` 至少一项；正文注入 Pack 前脱敏 + 单条 ≤4KiB，合计 ≤16KiB  

## Pack / 规则

`BuildPack` → `knowledge[]`；失败解释规则引擎在回答中引用并加 `citations.kind=runbook`。
