# assistant（页内助手）

AI 域下的 **页内助手** 领域：Context Ref → Pack → 规则/LLM chat。

- IoC / URL：`APP_NAME=assistant` → `/api/devops-server/v1/assistant/...`
- 权限：`ai.assistant:read`（catalog / context-pack，可 API Key）；`ai.assistant:chat`（仅用户会话）
- P0：`GET /catalog`、`POST /context-pack`、`POST /chat`（规则引擎）
- P2/P3：见 [REPORT_EXCERPT.md](./REPORT_EXCERPT.md)、[GENERIC.md](./GENERIC.md)、[CHATOPS.md](./CHATOPS.md)、[RELEASE_SESSION.md](./RELEASE_SESSION.md)、[A5_ACCEPTANCE.md](./A5_ACCEPTANCE.md)、[P3_ACTIONS.md](./P3_ACTIONS.md)
- 审计：`assistant.context_pack` / `assistant.chat` / `assistant.correlate_changes` / `assistant.report_excerpt` / `assistant.chatops`
- 外部 Key：见 [AI_READER_SETUP.md](../AI_READER_SETUP.md)

设计见 [AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md)。
