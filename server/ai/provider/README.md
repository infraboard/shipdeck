# provider（LLM 出口）

OpenAI 兼容 `chat/completions` 客户端。由 `assistant` 消费；**不对** API Key 开放刷模型额度。

- IoC：`APP_NAME=ai_provider`（无独立 HTTP）
- 默认 `enabled=false` → `Complete` 返回 `ErrDisabled`，助手 fallback 规则引擎
- 生产：`api_key_secret_id`（Secret，`resource_kind=assistant`）
- 本机联调：`AI_PROVIDER_API_KEY`（勿入库）

详细配置与 LiteLLM 示例见 [PROVIDER.md](./PROVIDER.md)。
