/** AI 模型接入配置页：核心术语提示（UI 旁注 / tooltip，非业务枚举） */
export const AI_PROVIDER_TERM_HINTS = {
  provider:
    '一条可复用的大模型接入（名称 + 地址 + 模型 + 密钥引用）。平台可登记多条并指定全站默认；项目可选用或自定义。',
  openai_compatible:
    '只对接一种协议：OpenAI 风格的 Chat Completions。DeepSeek、通义兼容模式、LiteLLM 等只要提供兼容地址即可，无需换厂商 SDK。',
  base_url:
    '模型服务的 HTTP 根地址，例如 https://api.deepseek.com。可不带 /v1，系统调用时会自动补全。不是网页控制台地址。',
  model:
    '上游要求的模型名称字符串，须与厂商文档一致。常见厂商可下拉选择；也可自行输入。填错会导致上游 4xx。',
  secret_id:
    '平台「密钥管理」里某条 Secret 的 Id，不是 API Key 明文。页内助手用服务端持有的密钥调上游，浏览器拿不到 Key。',
  fallback:
    '上游超时、报错或未启用时的行为。rules：静默改用内置规则回答（推荐）；error：直接向用户报失败。',
  platform_default:
    '本空间不单独配置，跟随平台「模型接入」里标记为默认的那一条；若无目录则用启动配置（toml/env）。',
  provider_ref: '从平台已接入的模型中选一条，适合空间要换模型但不想自己填地址/密钥。',
  custom: '本空间自行填写连接参数；留空的字段仍继承当前平台默认生效值。',
  enabled:
    '关闭后：目录里仍可见，但空间不能选用；页内助手若落到该接入则不走大模型（按失败策略处理）。',
  is_default: '全站页内助手在「未做空间覆盖」时使用的接入。同时只能有一条默认。',
}

export const AI_PROVIDER_GLOSSARY = [
  { term: '模型接入', hint: AI_PROVIDER_TERM_HINTS.provider },
  { term: 'OpenAI 兼容', hint: AI_PROVIDER_TERM_HINTS.openai_compatible },
  { term: 'Base URL', hint: AI_PROVIDER_TERM_HINTS.base_url },
  { term: 'Model', hint: AI_PROVIDER_TERM_HINTS.model },
  { term: 'Secret Id', hint: AI_PROVIDER_TERM_HINTS.secret_id },
  { term: '失败策略', hint: AI_PROVIDER_TERM_HINTS.fallback },
]
