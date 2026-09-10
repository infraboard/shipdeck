# HTTP API 文档检索（OpenAPI Search）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §8.1

## 分层

| 层 | 路径 | 用途 |
|----|------|------|
| 全量 spec | `GET /api/devops-server/v1/apidoc/openapi.json` | 人类 / 离线导入 |
| Key 可调用子集 | 同上 `?open_to_api_key=true` | AI 安全调用边界 |
| 精简检索 | `POST /api/devops-server/v1/assistant/openapi-search` | Pack / MCP 查接口 |

**不把整份 spec 塞进 Context Pack**；AI 通过 `search_openapi` 按需拉摘要。

## 检索 API

`POST /api/devops-server/v1/assistant/openapi-search`  
权限：`ai.assistant:read`（OpenAPI，可用 `ai_reader` Key）

### 请求

```json
{
  "query": "release_session",
  "tag": "AI 助手",
  "open_to_api_key_only": true,
  "limit": 20
}
```

| 字段 | 说明 |
|------|------|
| `query` | 关键词，匹配 path / summary / tag / perm 等 |
| `tag` | OpenAPI tag 过滤 |
| `path` + `method` | 同时传入时返回**单条详情**（含 parameters 摘要） |
| `open_to_api_key_only` | `true` 时只搜 `x-open-to-api-key` 接口；MCP 默认 true |
| `limit` | 默认 20，上限 50 |

无 `query` / `tag` 时返回 operation 列表（可配合 `open_to_api_key_only` 浏览）及 top tags。

### 响应（节选）

```json
{
  "query": "catalog",
  "open_to_api_key_only": true,
  "total": 1,
  "returned": 1,
  "spec_openapi_path": "/api/devops-server/v1/apidoc/openapi.json",
  "spec_open_to_api_key_path": "/api/devops-server/v1/apidoc/openapi.json?open_to_api_key=true",
  "items": [
    {
      "method": "GET",
      "path": "/api/devops-server/v1/assistant/catalog",
      "summary": "AI 助手字典",
      "open_to_api_key": true,
      "perm": "ai.assistant:read",
      "granted": true,
      "grant_blocker": ""
    }
  ],
  "granted_returned": 1,
  "credential": {
    "kind": "api_key",
    "scopes": ["ai.assistant:read", "flow.task:read"],
    "roles": ["ai_reader"]
  }
}
```

### `granted` / `grant_blocker`

| `grant_blocker` | 含义 | AI 应对 |
|-----------------|------|---------|
| （空） | 当前凭证可调用 | 直接调 HTTP 或 MCP |
| `not_open_to_api_key` | 路由未对 API Key 开放 | 勿用 Key 调；提示改用用户会话或 MCP 精选 Tool |
| `missing_role_perm` | SA 角色不含该 perm | 提示管理员改 SA 角色 |
| `missing_scope` | 角色有 perm 但 Key 未勾选 scope | 提示管理员编辑 Key scopes |
| `missing_perm` | 用户会话缺 perm | 提示申请角色（见 catalog.permission_guide） |

## Catalog

`GET /assistant/catalog` 另含：

- `openapi`：`search_path` / `spec_path` / `tool_name` 等
- **`credential`**：`kind` / `scopes` / `roles` / `permissions`（当前 Key 实际能力）
- **`permission_guide`**：扩权步骤（AI 可直接转述管理员）

## MCP

| Tool | 后端 |
|------|------|
| `search_openapi` | `POST /assistant/openapi-search` |

典型：先 `search_openapi`（`query=quality-eval`）确认 path 与 perm → 再调对应只读 API 或 `get_context_pack`。
