# 告警 → 变更关联（P2）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §9.1

## API

`POST /api/devops-server/v1/assistant/correlate-changes`  
权限：`ai.assistant:read`（OpenAPI，可用 `ai_reader` Key）

### 请求

```json
{
  "namespace": "mobile_app",
  "service_id": "svc-xxx",
  "environment_id": "env-xxx",
  "window_start": "2026-09-09T00:30:00+08:00",
  "window_end": "2026-09-09T01:00:00+08:00",
  "external_alert_id": "dd-123",
  "external_ticket_url": "https://…"
}
```

- `service_id` 与 `environment_id` **至少一个**  
- 缺省时间窗：`window_end`（或现在）前 **2h**；跨度上限 **24h**  
- **不**拉取外部 metrics/logs  

### 响应

`alert_change` Context Pack：`resources.alert` + `resources.candidates[]`（近→远），含 session 状态、digest、SCM、`ui_path`（`/ops/release-sessions/{id}`）。

## 对接示例

### Datadog / 自建 webhook（伪代码）

```bash
curl -sS -X POST "$BASE/api/devops-server/v1/assistant/correlate-changes" \
  -H "Authorization: Bearer $SHIPDECK_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "mobile_app",
    "service_id": "'"$SERVICE_ID"'",
    "environment_id": "'"$ENV_ID"'",
    "window_end": "'"$ALERT_TS"'",
    "external_alert_id": "'"$ALERT_ID"'",
    "external_ticket_url": "'"$TICKET_URL"'"
  }'
```

将返回 Pack 中 `resources.ticket_writeback`（或首条 `candidates[].ui_path`）回写工单「疑似变更」字段即可。  
验收：[A5_ACCEPTANCE.md](../assistant/A5_ACCEPTANCE.md)。

### MCP

Tool：`correlate_changes`（见 `server/ai/mcp/MCP.md`）。

## 范围说明（本阶段）

| 有 | 暂无 |
|----|------|
| 发布会话候选 + 制品 SCM | 专用更窄告警入站凭据 |
| Facility 入口 URL（可选） | — |
| 审计 `assistant.correlate_changes` | — |
| ChatOps 通道 → [`../assistant/CHATOPS.md`](../assistant/CHATOPS.md) | — |
