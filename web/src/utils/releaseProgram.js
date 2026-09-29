import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader } from '@/utils/catalogLoader'

export const RELEASE_PROGRAM_STATUS_OPTIONS = reactive([])
export const RELEASE_PROGRAM_PHASE_OPTIONS = reactive([])
export const RELEASE_PROGRAM_MEMBER_STATUS_OPTIONS = reactive([])
export const RELEASE_PROGRAM_LINK_TEMPLATES = reactive([])
export const DYE_IDENTITY_OPTIONS = reactive([])
export const DYE_STRATEGY_OPTIONS = reactive([])

const loader = createCatalogLoader(
  () => API.mdeploy.ReleaseProgramCatalog(),
  (data) => {
    replaceOptions(RELEASE_PROGRAM_STATUS_OPTIONS, data.statuses)
    replaceOptions(RELEASE_PROGRAM_PHASE_OPTIONS, data.phases)
    replaceOptions(RELEASE_PROGRAM_MEMBER_STATUS_OPTIONS, data.member_statuses)
    replaceOptions(DYE_IDENTITY_OPTIONS, data.dye_identities)
    replaceStrategyOptions(DYE_STRATEGY_OPTIONS, data.dye_strategies)
    replaceLinkTemplates(RELEASE_PROGRAM_LINK_TEMPLATES, data.link_templates)
  },
)

function replaceOptions(target, items) {
  target.splice(0, target.length, ...(items || []).map((o) => ({ value: o.value, label: o.label })))
}

function replaceStrategyOptions(target, items) {
  target.splice(0, target.length, ...(items || []).map((o) => ({
    value: o.value,
    label: o.label,
    description: o.description || '',
    disabled: !!o.disabled,
  })))
}

function replaceLinkTemplates(target, items) {
  target.splice(0, target.length, ...(items || []))
}

export function findReleaseProgramLinkTemplate(id) {
  return RELEASE_PROGRAM_LINK_TEMPLATES.find((t) => t.id === id)
}

export async function ensureReleaseProgramCatalog(force = false) {
  return loader.ensure(force)
}

export function releaseProgramStatusLabel(status) {
  const hit = RELEASE_PROGRAM_STATUS_OPTIONS.find((o) => o.value === status)
  return hit?.label || status || '-'
}

export function releaseProgramStatusColor(status) {
  switch (status) {
    case 'running':
      return 'arcoblue'
    case 'completed':
      return 'green'
    case 'cancelled':
      return 'gray'
    case 'failed':
      return 'red'
    default:
      return 'gray'
  }
}

export function releaseProgramPhaseLabel(phase) {
  if (!phase) return '—'
  const hit = RELEASE_PROGRAM_PHASE_OPTIONS.find((o) => o.value === phase)
  return hit?.label || phase
}

export function releaseProgramMemberStatusLabel(status) {
  const hit = RELEASE_PROGRAM_MEMBER_STATUS_OPTIONS.find((o) => o.value === status)
  return hit?.label || status || '-'
}

export function releaseProgramMemberStatusColor(status) {
  switch (status) {
    case 'active':
      return 'arcoblue'
    case 'verified':
      return 'purple'
    case 'completed':
      return 'green'
    case 'failed':
      return 'red'
    case 'cancelled':
      return 'gray'
    case 'pending':
      return 'orangered'
    default:
      return 'gray'
  }
}
