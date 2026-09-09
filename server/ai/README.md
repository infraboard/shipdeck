# AI 域（server/ai）

> 设计：[AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md)（**工程主线已闭合**）  
> 挂载：[`registry.go`](./registry.go)（同 `flow` / `mcenter`）；`main.go` blank-import `server/ai`

顶层 **`ai` 是业务模块（域聚合）**，下面按 **业务领域** 分包；不要把实现直接堆在 `server/ai` 根下。

## 领域规划

| 领域包 | 职责 | HTTP / 进程 |
|--------|------|-------------|
| [`assistant`](./assistant/) | Context Pack、规则/LLM chat、catalog、报告摘录、ChatOps | `/assistant` |
| [`provider`](./provider/) | OpenAI 兼容出口、配额、空间 LLM/配额 CRUD | `/ai_provider`（quota/llm）+ IoC |
| [`mcp`](./mcp/) | 外部 IDE MCP（方案 F） | 进程 `shipdeck-mcp` |
| [`knowledge`](./knowledge/) | 空间 Runbook，注入 Pack | `/ai_knowledge` |
| [`correlate`](./correlate/) | 告警 → 变更关联 | `POST /assistant/correlate-changes` |

依赖方向（冻结）：

```text
mcp / correlate / assistant  ──►  assistant Pack 契约
assistant                    ──►  provider（LLM，可禁用）
assistant                    ──►  knowledge（可空）
```

## 前端入口

空间详情 → Tab「**AI / 助手**」：

| 能力 | 路由 |
|------|------|
| LLM 配额 | `/project/:id/ai/quota/edit` |
| LLM 出口 | `/project/:id/ai/llm/edit` |
| Runbook | `/project/:id/ai/knowledge` |

页内对话：顶栏「助手」+ 各业务详情 CTA → `AssistantDrawer`。

## 文档

| 文档 | 内容 |
|------|------|
| [AI_READER_SETUP.md](./AI_READER_SETUP.md) | 空间开通 `ai_reader` SA + API Key |
| [provider/PROVIDER.md](./provider/PROVIDER.md) | LLM / 配额 / 空间覆盖 |
| [knowledge/KNOWLEDGE.md](./knowledge/KNOWLEDGE.md) | Runbook API + 前端 |
| [mcp/MCP.md](./mcp/MCP.md) | IDE MCP |
| [assistant/](./assistant/) | Pack / chat / ChatOps / P3 / A5 |
