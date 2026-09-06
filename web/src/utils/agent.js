import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const AGENT_STATUS_OPTIONS = []
export const AGENT_ERROR_OPTIONS = []
export const AGENT_CANCEL_MODE_OPTIONS = []

const loader = createCatalogLoader(
  () => API.flow.AgentCatalog(),
  (data) => {
    replaceArray(AGENT_STATUS_OPTIONS, data.statuses || [])
    replaceArray(AGENT_ERROR_OPTIONS, data.errors || [])
    replaceArray(AGENT_CANCEL_MODE_OPTIONS, data.cancel_modes || [])
  },
)

export async function ensureAgentCatalog(force = false) {
  return loader.ensure(force)
}

export function agentStatusLabel(status) {
  return labelOf(AGENT_STATUS_OPTIONS, String(status || '').toUpperCase(), status || '-')
}

export function agentErrorLabel(code) {
  return labelOf(AGENT_ERROR_OPTIONS, code, code || '-')
}

export function agentCancelModeLabel(mode) {
  return labelOf(AGENT_CANCEL_MODE_OPTIONS, mode, mode || '-')
}

export function agentStatusBadgeStatus(status) {
  const key = String(status || '').toUpperCase()
  if (key === 'ONLINE') return 'success'
  return 'default'
}

export function agentStatusTagColor(status) {
  const key = String(status || '').toUpperCase()
  if (key === 'ONLINE') return 'green'
  return 'gray'
}
