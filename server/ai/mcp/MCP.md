# ShipDeck MCP（项目智能体接入）

> 产品上位：[产品说明](../../../docs/产品说明.md) — 日常在 IDE 跟 AI 完成交付；要人点头时，再打开控制台。  
> 设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §8  
> Key 开通：[AI_READER_SETUP.md](../AI_READER_SETUP.md)  
> 空间资源：[TEAM_AI_PROFILE_DESIGN.md](../TEAM_AI_PROFILE_DESIGN.md)（中央托管 + 接入后检索/安装，待落地）  
> 适用客户端：Cursor、GitHub Copilot、Codex、Claude Desktop 等支持 MCP 的 Agent 平台（模型在客户端）。

## 产品边界

| 有 | 无 |
|----|----|
| 只读 Tool → Context Pack / task / 门禁 / 发布会话 / facility / events | `/assistant/chat`（模型在 Agent 客户端） |
| `ai_reader` API Key（**默认**） | Secret、自管 SA/Key |
| （P4）授权后直调 OpenAPI 写面；**标了 `required_approval` 的接口会 202 pending**，须人批后带 `X-Execution-Approval` 重放；响应含 `deep_links`（web / 可选飞书 stub） | 无审计危险写；详见 [AI_AGENT_AUTHZ_DESIGN.md](../AI_AGENT_AUTHZ_DESIGN.md) / [API_EXECUTION_APPROVAL.md](../../mcenter/API_EXECUTION_APPROVAL.md) |
| L1+ 直调或 `call_openapi` 写知识：`POST/DELETE /ai_knowledge`（已 `OpenAPI`+`RequiredAudit`） | 不为每个写 API 堆专用 MCP Tool；**不**走 `/assistant/chat` |

## 构建 / 安装

**终端用户**：在控制台工作台「本机接入」下载二进制 → `chmod +x` → `command` 填绝对路径（无需 Go / `make build-mcp`）。

**开发者自建**：

```bash
make build-mcp
# 等价：GOWORK=off go build -o dist/shipdeck-mcp ./server/ai/mcp/cmd/shipdeck-mcp
```

产物放 `dist/`（或 `SHIPDECK_MCP_BIN_DIR`）后，控制台可 `GET /assistant/mcp-binary?os=&arch=` 下载。

## Cursor 最短路径（实战）

1. 工作台签发 Key；本页「测连通」通过（只证明 Key，不等于 Cursor 已连上）。  
2. 下载二进制 + JSON 写入项目 `.cursor/mcp.json`（`command` 绝对路径；本地 `BASE_URL` 用后端 `:8080`）。  
3. `Cmd+Shift+P` → **Reload Window**。  
4. **Settings → Tools & MCP**：启用 shipdeck（若 Disabled 则打开开关）。  
5. **成功标志**：Configure shipdeck → Local = **Connected**，Tools 可见。  
6. 若 **Error**：Show Output → 重新下载二进制 → Configure 点 **Reload**。  
7. **日常使用**：开 **Agent** 对话，直接用中文提问（不必记 Tool 名）。  

注意：插件市场 **MCPs** 空态不是项目 `mcp.json` 配置页。

## 用户故事：接入之后怎么问

研发目标：在 Cursor 里像问同事一样问 ShipDeck 空间数据。

| 阶段 | 你做什么 | 怎样算过 |
|------|----------|----------|
| 签发 | 工作台签发只读 Key，明文只看一次 | 本页测连通成功 |
| 接入 | 下载 MCP、写 `.cursor/mcp.json`、Reload、启用 | Configure：Connected + Tools |
| 使用 | 新开 Agent 对话，自然语言提问 | Agent 实际调用了 shipdeck Tool 并返回数据 |

可直接复制的提问：

```text
用 shipdeck 的 get_my_capabilities 看我这把 Key 有哪些中文能力
用 shipdeck 查一下当前空间有哪些 Job（流水线插件）
用 shipdeck 查一下当前空间有哪些流水线模板，并说明每个模板用了哪些 Job
用 shipdeck 的 search_openapi 搜索关键词 job，看 granted 是否为 true
用 shipdeck 查最近 5 条审计事件，有没有 api_key 相关记录
任务 Id <填真实 Id> 失败了，用 get_context_pack（surface=pipeline_task_failed）总结原因
```

能力边界：

- 默认 **只读**；模型在客户端，不占页内助手额度。  
- 问「我有哪些能力」→ `get_my_capabilities`（中文 scope 说明）；查具体 HTTP → `search_openapi` 看 `granted`。  
- 发版单 / 发布会话 / 流量直调等 CD 写面已对具备 `mdeploy.release:write`（及对应 perm）的 Key 开放；切流等仍走 `required_approval`。  
- **AI Debug（Ld）**：须 `[ai_agent] debug=true` 且系统管理员绑 `ai_debug` 后，`credential.debug_surface=true`；关配置则残留角色不生效。  
- 问得越具体（空间、资源类型、Id），效果越好。  

## 环境变量

| 变量 | 说明 |
|------|------|
| `SHIPDECK_BASE_URL` | 控制面根，如 `https://devops.example.com`（自动补 `/api/devops-server/v1`）。**本地 Vite（:5173）开发时 MCP 须直连后端（默认 `http://127.0.0.1:8080`），不能填前端 origin** |
| `SHIPDECK_API_KEY` | 空间 `ai_reader` SA 的 API Key |
| `SHIPDECK_NAMESPACE` | 必须与 Key 绑定空间一致（启动时对照 `GET /assistant/catalog` 的 `bound_namespace`；不一致退出） |
| `SHIPDECK_CLIENT` | 目标客户端 `cursor` / `copilot` / `codex` / `claude` / `other`。工作台写入；`get_space_ai_apply_plan` 可省略 `client` |

## Cursor / Copilot / Codex / Claude Desktop 配置示例

同一 MCP 进程、**同一套 JSON env**（各客户端只是粘贴位置不同）：

```json
{
  "mcpServers": {
    "shipdeck": {
      "command": "shipdeck-mcp",
      "env": {
        "SHIPDECK_BASE_URL": "https://devops.example.com",
        "SHIPDECK_API_KEY": "<space-ai-reader-key>",
        "SHIPDECK_NAMESPACE": "mobile_app",
        "SHIPDECK_CLIENT": "cursor"
      }
    }
  }
}
```

规则（设计 M1～M3）：

1. Key **只**进本机 MCP 配置 / 密钥库；禁止提交仓库、禁止贴进 Web。  
2. `SHIPDECK_NAMESPACE` ≠ Key 绑定空间 → **拒绝启动**。  
3. Tool 枚举与能力以控制面 `/assistant/catalog` 及后端业务 catalog 为准。  
4. MCP 启动后读 `catalog.credential`（scopes / scope_capabilities / roles）与 `permission_guide`；问能力用 `get_my_capabilities`，查接口用 `search_openapi` 看 `granted`。

## Tool 一览（P1）

| Tool | 后端 |
|------|------|
| `get_my_capabilities` | `GET /assistant/catalog`（裁剪：credential / permission_guide / openapi / ai_audiences） |
| `search_space_ai_resources` | `POST /ai_resource/search` |
| `get_space_ai_resource` | `GET /ai_resource/{id}` |
| `get_space_ai_apply_plan` | `POST /ai_resource/apply-plan`（不写磁盘；指定 client + audience/bundle；onboarding 无角色只装全员；live 不钉；mcp_snippet 为 create_only） |
| `get_context_pack` | `POST /assistant/context-pack` |
| `get_pipeline_task` | `GET /task/{id}` |
| `get_quality_eval` | `GET /artifact/{id}/quality-eval` |
| `list_release_sessions` | `GET /release_session` |
| `resolve_facility` | `GET /facility?environment_id=&kind=`（需 `cmdb.facility:read`；该能力为**全局**，不在默认 `ai_reader` 包内，可能 403） |
| `correlate_changes` | `POST /assistant/correlate-changes` |
| `get_report_excerpt` | `POST /assistant/report-excerpt` |
| `list_uncovered_lines` | `POST /assistant/uncovered-lines` |
| `list_image_findings` | `POST /assistant/image-findings` |
| `list_sast_findings` | `POST /assistant/sast-findings` |
| `list_sca_findings` | `POST /assistant/sca-findings` |
| `chatops_ask` | `POST /assistant/chatops` |
| `search_openapi` | `POST /assistant/openapi-search`（默认 `open_to_api_key_only=true`） |
| `call_openapi` | 代理 HTTP 调业务 API（同 Key；`X-ShipDeck-Via: mcp`；禁 chat/Secret） |

典型：失败步骤诊断时先 `get_context_pack`（`surface=pipeline_task_failed`，`resource_id`=步骤 task id），再按需 `get_pipeline_task` / `get_quality_eval`。  
制品门禁：`get_context_pack`（`surface=artifact_quality`）→ 有 `has_report` 时再 `get_report_excerpt`。  
值班群：`chatops_ask` / `correlate_changes` → 把 `deep_links` 贴回工单。  
查平台 API：`search_openapi`（关键词或 tag）→ 看 `open_to_api_key` / `perm` / `granted` 再决定是否可直调或 `call_openapi`。  
空间规范：`search_space_ai_resources` 列出 → 「我是研发，安装研发套装」走 `get_space_ai_apply_plan`（`client` + 作业角色；猜不到角色用 `bundle=onboarding` 只装全员；`consume=live` 不钉盘；`mcp_snippet` 为 create_only；平台不写磁盘，确认后再由本机 Agent 按 path 写入）。

### L1：Agent 客户端写空间知识（授权后）

1. 空间把智能体升到 **L1**（角色 `ai_knowledge_writer`），签发含 `ai.knowledge:manage` 的 Key。  
2. MCP 仍用同一 `shipdeck-mcp`；先 `search_openapi`（如 `query=knowledge`）确认 `granted=true`。  
3. 任选：
   - **`call_openapi`**：`method=POST` `path=/ai_knowledge` + body  
   - **直调**（Bearer Key）：

```http
POST /api/devops-server/v1/ai_knowledge
Authorization: Bearer <L1_API_KEY>
Content-Type: application/json

{
  "namespace": "<space>",
  "title": "发布回滚 checklist",
  "inline_markdown": "## 步骤\n1. …",
  "surface": "generic"
}
```

删除：`DELETE /api/devops-server/v1/ai_knowledge/{id}?namespace=<space>`（或经 `call_openapi`）。  
写类调用会记审计；**不要**把 Key 放进浏览器。

## Agent 客户端说明

ShipDeck 按智能体档位供语境与（授权后的）写面，不代付模型费、不在 MCP 路径跑页内 `/chat`。  
在 Cursor / Copilot / Codex 等里对照代码改 Job / 查证据 / 写 Runbook 时：本机模型 + 本 MCP（读 / `call_openapi` 写）；页内「问助手」仍走用户会话。
