# LLM Provider（页内模型接入）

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

## 名词速查（配置页同步提示）

| 词 | 含义 |
|----|------|
| 模型接入 | 一条可复用的大模型连接（名称 + 地址 + 模型 + Secret 引用） |
| OpenAI 兼容 | 只认一种协议：Chat Completions；DeepSeek / 通义兼容 / LiteLLM 均可 |
| Base URL | 上游 HTTP 根地址（可无 `/v1`）；不是网页控制台 URL |
| Model | 上游模型名字符串，须与厂商文档一致；常见厂商由 catalog `vendor_presets` 下发推荐列表 |
| Secret Id | 密钥管理中的 Id；值才是 API Key，表单不明文 |
| fallback | `rules` 回落规则回答（推荐）/ `error` 直接报错 |

## 平台模型接入目录（多条 + 默认）

- **协议不变**：仍为 OpenAI 兼容 `chat/completions`；目录项是命名配置，不是多厂商 SDK。
- **CRUD**：`GET/POST /platform/providers`，`GET/PUT/DELETE /platform/providers/{id}`，`POST /platform/providers/{id}/default`
  - 字段：`name` / `enabled` / `base_url` / `model` / `api_key_secret_id` / `fallback` / `is_default`
  - 表：`ai_provider_llms`；约 15s 缓存；首条自动默认；删默认则转交最新一条。
- **生效**：`PlatformLLMConfig()` = **默认 Provider**（绝对配置）；无目录则回退 **启动配置**（toml/env）。
- **总览**：`GET /platform/llm`（bootstrap + providers + effective）；旧 `PUT/DELETE /platform/llm` 仍兼容写入/删除默认项。
- **枚举**：`GET /ai_provider/catalog` → `space_llm_modes` + `vendor_presets`（厂商地址、推荐模型、官方文档；前端禁止本地 OPTIONS）。
- **前端**：系统设置 → **模型接入**（列表 `/settings/ai-provider` + 新建/编辑页）。

```bash
# 登记 DeepSeek 并设默认
curl -sS -X POST "$BASE/api/devops-server/v1/ai_provider/platform/providers" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"DeepSeek","enabled":true,"is_default":true,"base_url":"https://api.deepseek.com","model":"deepseek-v4-flash","api_key_secret_id":"sec_xxx"}'
```

旧单例表 `ai_provider_platform_llms` 在目录为空时会自动迁移为一条「控制台默认」Provider。

## 空间大模型选用（设计 §7.3）

- **三档 mode**：`platform_default` | `provider_ref` | `custom`
  - `platform_default`：跟随平台默认（DELETE 或 PUT mode）
  - `provider_ref`：必填 `provider_id`（平台目录）
  - `custom`：字段级覆盖（`enabled`/`base_url`/…，null=继承平台生效值）
- API：`GET/PUT/DELETE /api/devops-server/v1/ai_provider/llm`
- 读：`ai.assistant:read`；写：`ai.quota:manage`；表 `ai_provider_space_llms`。
- GET 视图附带 `providers` 选项列表，便于空间下拉。

```bash
# 选用平台某一接入
curl -sS -X PUT "$BASE/api/devops-server/v1/ai_provider/llm" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"namespace":"'"$NS"'","mode":"provider_ref","provider_id":"prv_xxx"}'

# 空间自定义
curl -sS -X PUT "$BASE/api/devops-server/v1/ai_provider/llm" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"namespace":"'"$NS"'","mode":"custom","enabled":true,"base_url":"https://litellm.space/v1","model":"qwen-plus"}'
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
