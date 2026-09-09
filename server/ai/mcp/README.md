# mcp（外部工具 / 方案 F）

独立进程 **`shipdeck-mcp`**（stdio MCP）：模型在客户端；用空间 `ai_reader` API Key 拉只读语境。

| 路径 | 说明 |
|------|------|
| [`cmd/shipdeck-mcp`](./cmd/shipdeck-mcp) | MCP Server 入口 |
| [`mcpclient`](./mcpclient) | 控制面 HTTP 客户端（Bearer Key） |
| [`mcpserver`](./mcpserver) | Tool 注册（§8.1 P1） |
| IoC `ai_mcp` | 控制面侧 Tool 名录（catalog 对齐） |

文档：[MCP.md](./MCP.md) · 开通 Key：[AI_READER_SETUP.md](../AI_READER_SETUP.md)

**禁止**经 MCP 调用 `/assistant/chat`。
