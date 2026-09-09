# ShipDeck MCP（方案 F）

> 设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §8  
> Key 开通：[AI_READER_SETUP.md](../AI_READER_SETUP.md)

## 产品边界

| 有 | 无 |
|----|----|
| 只读 Tool → Context Pack / task / 门禁 / 发布会话 / facility / events | `/assistant/chat`（模型在 IDE） |
| `ai_reader` API Key | Secret、写操作、代执行 |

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

典型：失败步骤诊断时先 `get_context_pack`（`surface=pipeline_task_failed`，`resource_id`=步骤 task id），再按需 `get_pipeline_task` / `get_quality_eval`。  
制品门禁：`get_context_pack`（`surface=artifact_quality`）→ 有 `has_report` 时再 `get_report_excerpt`。  
值班群：`chatops_ask` / `correlate_changes` → 把 `deep_links` 贴回工单。

## IDE 侧说明

ShipDeck **只供可信只读语境**，不代付模型费、不在 MCP 路径跑页内 `/chat`。  
在 Cursor 里对照代码改 Job / 查证据时：本机模型 + 本 MCP；页内「问助手」仍走用户会话。
