# ChatOps 通道适配（P2）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §9.2

## 产品边界

| 有 | 无 |
|----|----|
| HTTP 入站 → 变更关联摘要 + **UI 深链** | 代执行放量 / 回滚 |
| Bot = 空间 `ai_reader` Key | 刷 `/assistant/chat`（平台模型额度） |
| text 轻量解析 `service_id=` / `env=` | 独立第三套助手人格 |
| 飞书 / Slack / Teams **信封解析 + 回贴载荷** | 官方 SDK / 长连接 Bot 托管 |

**首通道**：通用 **HTTP webhook**（`POST /chatops`）。  
**原生通道**：`POST /chatops/ingress` 接受飞书 / Slack / Teams 事件 JSON，返回 `channel_reply` 供中间层/Bot 回贴。签名校验与出站 HTTP 由 Bot 侧完成（本接口仍要求 Bearer）。

## API

### 统一契约

`POST /api/devops-server/v1/assistant/chatops`  
权限：`ai.assistant:read`（OpenAPI）

#### 请求

```json
{
  "namespace": "mobile_app",
  "channel": "webhook",
  "text": "service_id=svc-xxx environment_id=env-yyy 最近2小时有什么发布",
  "service_id": "",
  "environment_id": "",
  "window_end": "2026-09-09T01:00:00+08:00",
  "external_alert_id": "dd-123",
  "external_ticket_url": "https://ticket.example/1"
}
```

结构化字段优先；`text` 仅补全空字段。

#### 响应

```json
{
  "engine": "rules",
  "channel": "webhook",
  "reply_markdown": "## ChatOps · 告警→变更\n…",
  "deep_links": [
    {
      "kind": "release_session",
      "id": "sess-…",
      "label": "…",
      "ui_path": "/ops/release-sessions/sess-…",
      "digest": "sha256:…"
    }
  ],
  "parse_notes": ["从 text 解析 service_id"]
}
```

**A5**：响应含 `ticket_writeback`（`suggested_change_path` / `digest` / `paste_text`），回写工单即可。详见 [A5_ACCEPTANCE.md](./A5_ACCEPTANCE.md)。

### 飞书 / Slack / Teams ingress

`POST /api/devops-server/v1/assistant/chatops/ingress`

```json
{
  "channel": "feishu",
  "namespace": "mobile_app",
  "raw": { "type": "url_verification", "challenge": "…" }
}
```

Teams（Bot Framework Activity）示例：

```json
{
  "channel": "teams",
  "raw": {
    "type": "message",
    "text": "<at>ShipDeck</at> service_id=svc-x environment_id=env-y 最近2小时"
  }
}
```

| `handled_as` | 含义 |
|--------------|------|
| `verification` | URL 校验；读 `challenge` / `channel_reply.challenge`（飞书/Slack；Teams 少见） |
| `message` | 已解析 text → 同 `/chatops` 业务；含 `channel_reply` |
| `ignored` | 非文本事件（如 Teams `conversationUpdate`）；可忽略 |

`channel_reply` 示例：

- 飞书：`{ "msg_type": "text", "content": { "text": "…" } }`
- Slack：`{ "response_type": "in_channel", "text": "…", "blocks": […] }`
- Teams：`{ "type": "message", "text": "…", "textFormat": "markdown" }`

Bot 伪代码：收事件 →（本机验签 / JWT）→ `POST .../chatops/ingress`（Bearer `ai_reader`）→ 用 `channel_reply` 调厂商发消息 API。

## curl

```bash
# 统一 webhook
curl -sS -X POST "$BASE/api/devops-server/v1/assistant/chatops" \
  -H "Authorization: Bearer $SHIPDECK_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "feishu",
    "text": "service_id='"$SERVICE_ID"' environment_id='"$ENV_ID"' 最近2小时"
  }'

# 原生信封
curl -sS -X POST "$BASE/api/devops-server/v1/assistant/chatops/ingress" \
  -H "Authorization: Bearer $SHIPDECK_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "slack",
    "raw": {
      "type": "event_callback",
      "event": { "type": "app_mention", "text": "<@U1> service_id=svc-x environment_id=env-y 最近2小时" }
    }
  }'
```

## MCP

Tool：`chatops_ask` → 统一 `/chatops`（结构化 body）。原生信封走 HTTP ingress。

## 审计

`assistant.chatops`（channel / deep_link_count / subject；不存完整群聊全文）。
