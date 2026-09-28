/**
 * 助手 / Agent 字典：从 GET /assistant/catalog 加载。
 * 用途档位 agent_purposes、硬禁能力等禁止前端再写死 OPTIONS。
 */
import { reactive, ref } from 'vue'
import API from '@/api'
import { createCatalogLoader, replaceArray } from '@/utils/catalogLoader'
import { fallbackAgentClientGuide } from '@/utils/agentClientGuides'

export const AI_AGENT_PURPOSE_OPTIONS = reactive([])
export const AI_AGENT_HARD_BAN_PERMS = reactive([])
export const AI_AGENT_CLIENT_OPTIONS = reactive([])
export const AI_AUDIENCE_OPTIONS = reactive([])
export const AI_RESOURCE_KIND_OPTIONS = reactive([])
export const AI_CONSUME_OPTIONS = reactive([])
export const AI_GRANT_HINT_OPTIONS = reactive([])
export const AI_RESOURCE_BUNDLE_OPTIONS = reactive([])
export const AI_SPACE_USAGE_PROMPTS = reactive([])
/** @type {import('vue').Reactive<Array<{client:string,label:string,all_path?:string,role_path?:string,skill_path?:string,mcp_path?:string,format?:string}>>} */
export const AI_PIN_LAYOUTS = reactive([])
/** @type {import('vue').Reactive<Array<{value:string,label:string,config_hint?:string,steps?:string[],note?:string}>>} */
export const AI_AGENT_CLIENT_GUIDES = reactive([])
/** @type {import('vue').Reactive<{binary_name:string,build_command:string,docs_path:string,hint:string,download_path:string,available:boolean}>} */
export const AI_MCP_INSTALL = reactive({
  binary_name: 'shipdeck-mcp',
  build_command: '', // 运维字段；控制台不向终端用户展示
  docs_path: 'server/ai/mcp/MCP.md',
  hint: '',
  download_path: '/api/devops-server/v1/assistant/mcp-binary',
  available: false,
  required_env: ['SHIPDECK_BASE_URL', 'SHIPDECK_API_KEY', 'SHIPDECK_NAMESPACE', 'SHIPDECK_CLIENT'],
})
/** 平台 [ai_agent] debug。关则不可绑 Ld，残留角色运行时不生效。 */
export const AI_AGENT_DEBUG_ENABLED = ref(false)

const state = reactive({
  loaded: false,
  pinLayoutsLoaded: false,
})

let pinLayoutsPromise = null

async function ensurePinLayouts(force = false) {
  if (!force && state.pinLayoutsLoaded && (AI_PIN_LAYOUTS || []).length) {
    return AI_PIN_LAYOUTS
  }
  if (!force && pinLayoutsPromise) return pinLayoutsPromise
  pinLayoutsPromise = (async () => {
    try {
      const data = await API.ai.GetAIResourceCatalog()
      replaceArray(AI_PIN_LAYOUTS, data?.pin_layouts || [])
      state.pinLayoutsLoaded = true
    } catch {
      // 落点说明可选；catalog 失败不挡主流程
    } finally {
      pinLayoutsPromise = null
    }
    return AI_PIN_LAYOUTS
  })()
  return pinLayoutsPromise
}

const TIER_SORT = {
  L0: 1,
  L1: 2,
  L2: 3,
  L2r: 4,
  Lt: 5,
  L3: 6,
  Ld: 7,
  Lx: 8,
}

const loader = createCatalogLoader(
  () => API.ai.Catalog(),
  (data) => {
    replaceArray(AI_AGENT_PURPOSE_OPTIONS, data?.agent_purposes || [])
    replaceArray(AI_AGENT_HARD_BAN_PERMS, data?.agent_hard_ban_perms || [])
    replaceArray(AI_AGENT_CLIENT_OPTIONS, data?.agent_clients || [])
    replaceArray(AI_AUDIENCE_OPTIONS, data?.ai_audiences || [])
    replaceArray(AI_RESOURCE_KIND_OPTIONS, data?.ai_resource_kinds || [])
    replaceArray(AI_CONSUME_OPTIONS, data?.ai_resource_consumes || [])
    replaceArray(AI_GRANT_HINT_OPTIONS, data?.ai_grant_hints || [])
    replaceArray(AI_RESOURCE_BUNDLE_OPTIONS, data?.space_ai_resources?.bundles || [])
    replaceArray(AI_SPACE_USAGE_PROMPTS, data?.space_ai_resources?.usage_prompts || [])
    replaceArray(
      AI_AGENT_CLIENT_GUIDES,
      (data?.agent_client_guides || []).map((g) => ({
        value: g?.value || g?.id || '',
        label: g?.label || g?.value || '',
        config_hint: g?.config_hint || '',
        steps: Array.isArray(g?.steps) ? g.steps : [],
        note: g?.note || '',
        story: g?.story || '',
        usage_prompts: Array.isArray(g?.usage_prompts) ? g.usage_prompts : [],
        boundaries: Array.isArray(g?.boundaries) ? g.boundaries : [],
      })),
    )
    const mcp = data?.mcp_install || {}
    AI_MCP_INSTALL.binary_name = mcp.binary_name || 'shipdeck-mcp'
    AI_MCP_INSTALL.build_command = mcp.build_command || ''
    AI_MCP_INSTALL.docs_path = mcp.docs_path || 'server/ai/mcp/MCP.md'
    AI_MCP_INSTALL.hint = mcp.hint || ''
    AI_MCP_INSTALL.download_path =
      mcp.download_path || '/api/devops-server/v1/assistant/mcp-binary'
    AI_MCP_INSTALL.available = !!mcp.available
    AI_MCP_INSTALL.required_env = Array.isArray(mcp.required_env) ? mcp.required_env : []
    AI_AGENT_DEBUG_ENABLED.value = !!data?.agent_debug_enabled
    state.loaded = true
  },
)

export async function ensureAiCatalog(force = false) {
  const data = await loader.ensure(force)
  // 旧缓存可能没有 agent_client_guides / consumes：强制再拉一次
  if (
    !force &&
    (!(AI_AGENT_CLIENT_GUIDES || []).length || !(AI_CONSUME_OPTIONS || []).length)
  ) {
    await loader.ensure(true)
  }
  await ensurePinLayouts(force)
  return data
}

/** 与后端 DefaultConsumeForKind 对齐；新建表单按类型预填，禁止前端再写 OPTIONS 文案。 */
export function defaultConsumeForKind(kind) {
  switch (String(kind || '').trim()) {
    case 'playbook':
    case 'knowledge':
      return 'live'
    case 'mcp_snippet':
      return 'pin'
    default:
      return 'both'
  }
}

export function pinLayoutForClient(client) {
  const c = String(client || '').trim() || 'cursor'
  return (
    (AI_PIN_LAYOUTS || []).find((l) => l?.client === c) ||
    (AI_PIN_LAYOUTS || []).find((l) => l?.client === 'cursor') ||
    null
  )
}

/** 根据 catalog.pin_layouts 生成钉盘示例 path；禁止前端硬编码 .cursor/... */
export function pinPathHintFor(client, { kind, audience, logicalName } = {}) {
  const layout = pinLayoutForClient(client)
  if (!layout) return ''
  const aud = String(audience || 'dev').trim() || 'dev'
  const name = String(logicalName || 'default').trim() || 'default'
  const expand = (tmpl) =>
    String(tmpl || '')
      .replaceAll('{audience}', aud)
      .replaceAll('{name}', name)
  switch (String(kind || '').trim()) {
    case 'mcp_snippet':
      return expand(layout.mcp_path)
    case 'skill':
      return expand(layout.skill_path)
    case 'standard':
    case 'playbook':
      return aud === 'all' ? expand(layout.all_path) : expand(layout.role_path)
    default:
      return ''
  }
}

export function purposeAllowed(purpose, policy) {
  const p = String(purpose || '').trim()
  if (!p) return true
  const meta = agentPurposeOf(p)
  if (meta?.admin_only) return true
  if (!policy || policy.unrestricted) return true
  return (policy.allowed_purposes || []).includes(p)
}

export function agentPurposeOf(value) {
  return (AI_AGENT_PURPOSE_OPTIONS || []).find((p) => p?.value === value) || null
}

export function agentClientOf(value) {
  const v = String(value || '').trim()
  if (!v) return null
  return (AI_AGENT_CLIENT_OPTIONS || []).find((p) => p?.value === v) || null
}

export function agentClientLabel(value) {
  return agentClientOf(value)?.label || value || ''
}

/** 按 SA.agent_client 取定制接入文档；catalog 优先，缺字段用 fallback 补齐。 */
export function agentClientGuideOf(value) {
  const v = String(value || '').trim() || 'cursor'
  const fb = fallbackAgentClientGuide(v)
  const fromCatalog = (AI_AGENT_CLIENT_GUIDES || []).find((g) => g?.value === v)
  const base =
    fromCatalog?.steps?.length || fromCatalog?.config_hint
      ? fromCatalog
      : (AI_AGENT_CLIENT_GUIDES || []).find((g) => g?.value === 'other') || null
  if (!base) return fb
  return {
    ...fb,
    ...base,
    steps: base.steps?.length ? base.steps : fb.steps,
    usage_prompts: base.usage_prompts?.length ? base.usage_prompts : fb.usage_prompts,
    boundaries: base.boundaries?.length ? base.boundaries : fb.boundaries,
    story: base.story || fb.story,
    note: base.note || fb.note,
    config_hint: base.config_hint || fb.config_hint,
  }
}

/**
 * 由 catalog.agent_purposes 反查角色档位（优先 default_role_names 单角色精确匹配）。
 */
export function agentRoleMeta(roleName) {
  const name = String(roleName || '').trim()
  if (!name) return { tier: '', recommended: false, sort: 100, risk: '' }
  let exact = null
  let partial = null
  for (const p of AI_AGENT_PURPOSE_OPTIONS || []) {
    const names = p?.default_role_names || []
    if (names.length === 1 && names[0] === name) {
      exact = p
      break
    }
    if (names.includes(name)) {
      if (!partial || names.length < (partial.default_role_names || []).length) {
        partial = p
      }
    }
  }
  const best = exact || partial
  if (!best) return { tier: '', recommended: false, sort: 100, risk: '', admin_only: false }
  const tier = String(best.value || '')
  return {
    tier,
    recommended: !!best.recommended,
    sort: TIER_SORT[tier] ?? 50,
    risk: best.risk || '',
    label: best.label || '',
    admin_only: !!best.admin_only,
  }
}

/** 绑定多角色时取最高档位摘要（列表 / Diff 旁展示）。 */
export function agentHighestPurpose(roleNames) {
  const names = (roleNames || []).filter(Boolean)
  if (!names.length) return null
  let best = null
  for (const n of names) {
    const meta = agentRoleMeta(n)
    if (!meta.tier) continue
    if (!best || (TIER_SORT[meta.tier] ?? 0) > (TIER_SORT[best.tier] ?? 0)) {
      best = meta
    }
  }
  if (names.length > 1 && best && best.tier !== 'Lx') {
    // 多角色组合视为自定义，但仍保留最高风险档提示
    return { ...best, combo: true }
  }
  return best
}
