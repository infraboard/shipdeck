# ShipDeck MCP（方案 F）

> 设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §8  
> Key 开通：[AI_READER_SETUP.md](../AI_READER_SETUP.md)

## 产品边界

| 有 | 无 |
|----|----|
| 只读 Tool → Context Pack / task / 门禁 / 发布会话 / facility / events | `/assistant/chat`（模型在 IDE） |
| `ai_reader` API Key（**默认**） | Secret、自管 SA/Key |
| （P4）授权后直调 OpenAPI 写面；**标了 `required_approval` 的接口会 202 pending**，须人批后带 `X-Execution-Approval` 重放；响应含 `deep_links`（web / 可选飞书 stub） | 无审计危险写；详见 [AI_AGENT_AUTHZ_DESIGN.md](../AI_AGENT_AUTHZ_DESIGN.md) / [API_EXECUTION_APPROVAL.md](../../mcenter/API_EXECUTION_APPROVAL.md) |
| L1+ 直调或 `call_openapi` 写知识：`POST/DELETE /knowledge`（已 `OpenAPI`+`RequiredAudit`） | 不为每个写 API 堆专用 MCP Tool；**不**走 `/assistant/chat` |

## 构建

```bash
GOWORK=off go build -o dist/shipdeck-mcp ./server/ai/mcp/cmd/shipdeck-mcp
# 或 make build-mcp
```

将 `dist/shipdeck-mcp` 放到 PATH，或在 MCP 配置里写绝对路径。

## 环境变量

| 变量 | 说明 |
|------|------|
| `SHIPDECK_BASE_URL` | 控制面根，如 `https://devops.example.com`（自动补 `/api/devops-server/v1`） |
| `SHIPDECK_API_KEY` | 空间 `ai_reader` SA 的 API Key |
| `SHIPDECK_NAMESPACE` | 必须与 Key 绑定空间一致（启动时对照 `GET /assistant/catalog` 的 `bound_namespace`；不一致退出） |

## Cursor / Claude Desktop 配置示例

```json
{
  "mcpServers": {
    "shipdeck": {
      "command": "shipdeck-mcp",
      "env": {
        "SHIPDECK_BASE_URL": "https://devops.example.com",
        "SHIPDECK_API_KEY": "<space-ai-reader-key>",
        "SHIPDECK_NAMESPACE": "mobile_app"
      }
    }
  }
}
```

规则（设计 M1～M3）：

1. Key **只**进本机 MCP 配置 / 密钥库；禁止提交仓库、禁止贴进 Web。  
2. `SHIPDECK_NAMESPACE` ≠ Key 绑定空间 → **拒绝启动**。  
3. Tool 枚举与能力以控制面 `/assistant/catalog` 及后端业务 catalog 为准。  
4. MCP 启动后读 `catalog.credential`（scopes/roles）与 `permission_guide`；查接口用 `search_openapi` 看 `granted`。

## Tool 一览（P1）

| Tool | 后端 |
|------|------|
| `get_context_pack` | `POST /assistant/context-pack` |
| `get_pipeline_task` | `GET /task/{id}` |
| `get_quality_eval` | `GET /artifact/{id}/quality-eval` |
| `list_release_sessions` | `GET /release_session` |
| `resolve_facility` | `GET /facility?environment_id=&kind=`（需 `cmdb.facility:read`；该能力为**全局**，不在默认 `ai_reader` 包内，可能 403） |
| `correlate_changes` | `POST /assistant/correlate-changes` |
| `get_report_excerpt` | `POST /assistant/report-excerpt` |
| `chatops_ask` | `POST /assistant/chatops` |
| `search_openapi` | `POST /assistant/openapi-search`（默认 `open_to_api_key_only=true`） |
| `call_openapi` | 代理 HTTP 调业务 API（同 Key；`X-ShipDeck-Via: mcp`；禁 chat/Secret） |

典型：失败步骤诊断时先 `get_context_pack`（`surface=pipeline_task_failed`，`resource_id`=步骤 task id），再按需 `get_pipeline_task` / `get_quality_eval`。  
制品门禁：`get_context_pack`（`surface=artifact_quality`）→ 有 `has_report` 时再 `get_report_excerpt`。  
值班群：`chatops_ask` / `correlate_changes` → 把 `deep_links` 贴回工单。  
查平台 API：`search_openapi`（关键词或 tag）→ 看 `open_to_api_key` / `perm` / `granted` 再决定是否可直调或 `call_openapi`。

### L1：Cursor 写空间知识（授权后）

1. 空间把机器人升到 **L1**（角色 `ai_knowledge_writer`），签发含 `ai.knowledge:manage` 的 Key。  
2. MCP 仍用同一 `shipdeck-mcp`；先 `search_openapi`（如 `query=knowledge`）确认 `granted=true`。  
3. 任选：
   - **`call_openapi`**：`method=POST` `path=/knowledge` + body  
   - **直调**（Bearer Key）：

```http
POST /api/devops-server/v1/knowledge
Authorization: Bearer <L1_API_KEY>
Content-Type: application/json

{
  "namespace": "<space>",
  "title": "发布回滚 checklist",
  "inline_markdown": "## 步骤\n1. …",
  "surface": "generic"
}
```

删除：`DELETE /api/devops-server/v1/knowledge/{id}?namespace=<space>`（或经 `call_openapi`）。  
写类调用会记审计；**不要**把 Key 放进浏览器。

## IDE 侧说明

ShipDeck 按机器人档位供语境与（授权后的）写面，不代付模型费、不在 MCP 路径跑页内 `/chat`。  
在 Cursor 里对照代码改 Job / 查证据 / 写 Runbook 时：本机模型 + 本 MCP（读 / `call_openapi` 写）；页内「问助手」仍走用户会话。
