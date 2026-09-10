/**
 * 助手 / Agent 字典：从 GET /assistant/catalog 加载。
 * 用途档位 agent_purposes、硬禁能力等禁止前端再写死 OPTIONS。
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, replaceArray } from '@/utils/catalogLoader'

export const AI_AGENT_PURPOSE_OPTIONS = reactive([])
export const AI_AGENT_HARD_BAN_PERMS = reactive([])

const state = reactive({
  loaded: false,
})

const loader = createCatalogLoader(
  () => API.ai.Catalog(),
  (data) => {
    replaceArray(AI_AGENT_PURPOSE_OPTIONS, data?.agent_purposes || [])
    replaceArray(AI_AGENT_HARD_BAN_PERMS, data?.agent_hard_ban_perms || [])
    state.loaded = true
  },
)

export async function ensureAiCatalog(force = false) {
  return loader.ensure(force)
}

export function agentPurposeOf(value) {
  return (AI_AGENT_PURPOSE_OPTIONS || []).find((p) => p?.value === value) || null
}
