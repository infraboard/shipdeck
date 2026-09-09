# 开通空间「AI 只读」服务账号

> 设计：[AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md) §3  
> 角色：内置 `ai_reader`（展示名「AI 只读」）

用于 **Cursor / MCP / 告警入站 / ChatOps Bot** 等外部工具拉取只读语境。  
**不要**把该 API Key 写进浏览器或页内助手；页内助手走用户会话。

## 权限边界

`ai_reader` 包（摘要）：

| 有 | 无 |
|----|----|
| `flow.pipeline/task/task_log/job/application/artifact/template/event:read` | 一切 `*:run` / `*:manage` / 流量写 |
| `mdeploy.release/deploy/discovery:read` | `flow.secret:*` |
| `ai.assistant:read`（可调 `POST /assistant/context-pack`） | `ai.assistant:chat`（页内对话仅用户会话） |
| （可选另授）`cmdb.facility:read` 等全局读 — 不在默认包 | |

模型密钥在 **客户端**（IDE）；ShipDeck 只供 Context Pack / 只读 API。

## 步骤（控制台）

1. 以 **空间管理员**（`ns_admin`）或具备 `mcenter.service_account:manage` 的身份进入目标空间。  
2. **创建服务账号**：`primary_namespace` = 本空间；名称建议如 `cursor-ai-reader`。  
3. **绑定角色**：给该 SA 绑定内置角色 **`ai_reader`**（不要绑 `biz_dev` / `biz_ops`）。  
4. **创建 API Key**：归属该 SA；`scopes[]` 可再缩小，但须 ⊆ SA 有效权限。  
5. 将 Key 仅配置到 IDE MCP / 自动化密钥库；轮换与吊销走现有 API Key 流程。

## 调用约定

- Base：`/api/devops-server/v1`  
- 鉴权：`Authorization: Bearer <api_key>`（与现有 OpenAPI Key 一致）  
- 组装语境：`POST /assistant/context-pack`（需 `ai.assistant:read`）  
- **禁止**：`POST /assistant/chat` 对 API Key 开放（服务端持 LLM 钥；外部模型自备）  
- **IDE**：见 [mcp/MCP.md](./mcp/MCP.md)（`shipdeck-mcp` + Cursor 配置）

示例 Body（失败步骤）：

```json
{
  "surface": "pipeline_task_failed",
  "namespace": "<space>",
  "resource_id": "<failed_step_task_id>"
}
```

## 运维注意

- 重启服务后内置角色 / 权限包由 Ensure 同步；已有空间若未见 `ai_reader`，确认后端版本已含该角色并完成启动 Ensure。  
- 审计：`assistant.context_pack` / `assistant.chat` 写入操作日志（chat 仅会话路径）。  
- 过渡方案（旧环境未升级角色时）：可用 `member` 绑 SA，但语义不清且易误扩权；**升级后请改绑 `ai_reader`**。
