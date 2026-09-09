# LLM Provider（页内大模型出口）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §7

## 行为

| 项 | 说明 |
|----|------|
| 协议 | 仅 OpenAI 兼容 `POST {base_url}/v1/chat/completions` |
| 默认 | `enabled=false` → 助手走规则引擎 |
| 失败 | `fallback=rules`（默认）静默回落；`fallback=error` 聊天接口返回错误 |
| 密钥 | **优先** `api_key_secret_id`（Secret，`resource_kind=assistant`）；本地可用 env `AI_PROVIDER_API_KEY`（勿入库） |
| 身份 | 仅用户会话 `/assistant/chat`；**不对** API Key 开放 |

## 配置（环境变量 / IoC）

| 变量 | 含义 |
|------|------|
| `AI_PROVIDER_ENABLED` | `true` 启用 |
| `AI_PROVIDER_BASE_URL` | 如 `https://litellm.internal` 或 `https://api.openai.com`（自动补 `/v1`） |
| `AI_PROVIDER_API_KEY_SECRET_ID` | Secret Id（推荐） |
| `AI_PROVIDER_API_KEY` | 明文（仅本机联调） |
| `AI_PROVIDER_MODEL` | 如 `gpt-4o-mini` / `qwen-plus` |
| `AI_PROVIDER_TIMEOUT_SEC` | 默认 60 |
| `AI_PROVIDER_MAX_TOKENS` | 默认 2048 |
| `AI_PROVIDER_TEMPERATURE` | 默认 0.2 |
| `AI_PROVIDER_FALLBACK` | `rules` \| `error` |
| `AI_PROVIDER_SPACE_RPM` | 每空间每分钟 LLM 调用上限；`0`=不限 |
| `AI_PROVIDER_SPACE_DAILY_TOKENS` | 每空间每日 token（UTC 日）；`0`=不限 |
| `AI_PROVIDER_MAX_INFLIGHT_SPACE` | 每空间并发 LLM；`0`=不限（建议 2～5） |
| `AI_PROVIDER_MAX_INFLIGHT_USER` | 每用户并发 LLM；`0`=不限 |
| `AI_PROVIDER_QUOTA_BACKEND` | `memory`（默认）\| `redis`（多副本共享；用平台 `[redis]`） |

`application.toml` 示例：

```toml
[ai_provider]
  enabled = false
  base_url = "https://litellm.internal"
  api_key_secret_id = "sec_xxx"
  model = "gpt-4o-mini"
  timeout_sec = 60
  fallback = "rules"
  space_rpm = 30
  space_daily_tokens = 500000
  max_inflight_per_space = 3
  max_inflight_per_user = 2
  quota_backend = "redis"
```

## 空间配额（设计 §7.7）

- 平台默认阈值（上表）；按 **namespace** 独立计数；catalog `limits` 透出当前策略与 `quota_backend`。
- **空间覆盖**：`GET/PUT/DELETE /api/devops-server/v1/ai_provider/quota`
  - 字段 `null` = 继承平台；`0` = 不限额；全部 null / DELETE = 清除覆盖。
  - 读：`ai.assistant:read`（OpenAPI）；写：`ai.quota:manage`（仅用户会话）。
  - 表：`ai_provider_space_quotas`；热路径 30s 内存缓存。
- 超限：`/assistant/chat` **不 5xx**，`engine=rules`，并附 `quota_hint`。
- **后端**：
  - `memory`：单进程（默认）。
  - `redis`：多副本共享（键前缀 `ai:llm:`）。Init Ping 失败 → `memory`；运行时瞬时失败 → 放行该次。

```bash
# 查询生效配额
curl -sS "$BASE/api/devops-server/v1/ai_provider/quota?namespace=$NS" \
  -H "Authorization: Bearer $TOKEN"

# 覆盖 rpm（其余继承）
curl -sS -X PUT "$BASE/api/devops-server/v1/ai_provider/quota" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"namespace":"'"$NS"'","space_rpm":10}'
```

## 空间 LLM 出口（设计 §7.3）

- **空间覆盖**：`GET/PUT/DELETE /api/devops-server/v1/ai_provider/llm`
  - 可覆盖：`enabled` / `base_url` / `model` / `api_key_secret_id` / `fallback`；`null`=继承平台。
  - `enabled=true` 时生效 `base_url` 不得为空（空间或平台）。
  - 读：`ai.assistant:read`；写：`ai.quota:manage`；表 `ai_provider_space_llms`。
  - 页内 `/assistant/chat` 按 Pack `namespace` 合并后调用 `Complete`（Key 仍走 Secret，非浏览器 Key）。

```bash
curl -sS -X PUT "$BASE/api/devops-server/v1/ai_provider/llm" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"namespace":"'"$NS"'","enabled":true,"base_url":"https://litellm.space/v1","model":"qwen-plus"}'
```

前端：空间详情 → Tab「AI / 助手」→ `/project/:id/ai/quota/edit` · `/project/:id/ai/llm/edit`（写权限 `ai.quota:manage`）。

## Secret 开通（生产）

1. 在运维域创建 Secret（建议 L1 `ACCESS_OPEN`，或 allowlist `resource_kind=assistant`）。  
2. 值 = 上游/网关 API Key。  
3. 配置 `api_key_secret_id`；**不要**把明文写进仓库或 DB 配置表。  
4. 轮换走 Secret 版本 / 生命周期。

## LiteLLM / 直连

```bash
# LiteLLM 网关
export AI_PROVIDER_ENABLED=true
export AI_PROVIDER_BASE_URL=https://litellm.internal
export AI_PROVIDER_API_KEY_SECRET_ID=<secret-id>
export AI_PROVIDER_MODEL=gpt-4o-mini

# 直连通义 / OpenAI 兼容端点（同字段）
export AI_PROVIDER_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode
export AI_PROVIDER_MODEL=qwen-plus
```

ShipDeck **不**内嵌各厂商官方 SDK；换厂商只改 `base_url` + `model` + Secret。
