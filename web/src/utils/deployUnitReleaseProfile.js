import {
  getSessionTypeGuide,
  releaseSessionTypeLabel,
  sessionTypeNeedsLane,
} from '@/utils/releaseSession'

/** @typedef {{
 *   sessionType: string,
 *   label: string,
 *   hint: string,
 *   unitCount: number,
 *   needsLane: boolean,
 *   platformDefault: string,
 *   kindDefault: string,
 *   lockPlatform?: boolean,
 * }} ReleaseProfileMeta */

export const RELEASE_PROFILE_SESSION_ORDER = [
  'direct',
  'blue_green',
  'slot_rollout',
  'canary',
  'gray',
  'sequential',
]

/** @returns {ReleaseProfileMeta[]} */
export function releaseProfileOptions() {
  return RELEASE_PROFILE_SESSION_ORDER.map((sessionType) => {
    const guide = getSessionTypeGuide(sessionType)
    const meta = PROFILE_META[sessionType] || {}
    return {
      sessionType,
      label: releaseSessionTypeLabel(sessionType),
      hint: guide?.tagline || meta.hint || '',
      unitCount: meta.unitCount || 1,
      needsLane: sessionTypeNeedsLane(sessionType),
      platformDefault: meta.platformDefault || 'k8s',
      kindDefault: meta.kindDefault || 'deployment',
      lockPlatform: meta.lockPlatform || false,
      deploySummary: guide?.deploy_unit_spec?.count_summary || '',
      supportedPlatforms: meta.supportedPlatforms || ['k8s'],
    }
  })
}

/** @param {'k8s'|'vm'} platform @returns {ReleaseProfileMeta[]} */
export function releaseProfileOptionsForPlatform(platform) {
  const key = String(platform || '').trim()
  return releaseProfileOptions().filter((opt) => opt.supportedPlatforms.includes(key))
}

export const RELEASE_PROFILE_PLATFORM_LABELS = {
  k8s: 'K8s 部署',
  vm: '虚拟机部署',
}

const PROFILE_META = {
  direct: {
    unitCount: 1,
    platformDefault: 'k8s',
    kindDefault: 'deployment',
    supportedPlatforms: ['k8s', 'vm'],
  },
  blue_green: {
    unitCount: 2,
    platformDefault: 'k8s',
    kindDefault: 'deployment',
    supportedPlatforms: ['k8s', 'vm'],
  },
  canary: {
    unitCount: 2,
    platformDefault: 'k8s',
    kindDefault: 'deployment',
    supportedPlatforms: ['k8s', 'vm'],
  },
  slot_rollout: {
    unitCount: 2,
    platformDefault: 'k8s',
    kindDefault: 'deployment',
    supportedPlatforms: ['k8s', 'vm'],
  },
  gray: {
    unitCount: 1,
    platformDefault: 'k8s',
    kindDefault: 'deployment',
    supportedPlatforms: ['k8s', 'vm'],
  },
  sequential: {
    unitCount: 1,
    platformDefault: 'vm',
    kindDefault: 'instance_group',
    lockPlatform: true,
    supportedPlatforms: ['vm'],
  },
}

const KIND_BY_PLATFORM = {
  k8s: { deployment: 'deployment', default: 'deployment' },
  vm: { instance_group: 'instance_group', process: 'process', default: 'process' },
}

/** @param {'k8s'|'vm'} platform @param {string} sessionType */
export function defaultKindForPlatform(platform, sessionType) {
  const meta = PROFILE_META[sessionType]
  if (meta?.lockPlatform && meta.platformDefault === platform) {
    return meta.kindDefault
  }
  if (platform === 'vm' && sessionType !== 'sequential') {
    return 'process'
  }
  return KIND_BY_PLATFORM[platform]?.default || meta?.kindDefault || 'deployment'
}

/**
 * 根据发布会话类型生成将创建的部署单元规格（预览与提交共用）。
 * @param {{
 *   sessionType: string,
 *   namePrefix: string,
 *   servingLane: string,
 *   validateLane: string,
 *   includePreRelease: boolean,
 *   trafficProvider?: string,
 * }} opts
 */
export function buildReleaseProfileUnitSpecs(opts) {
  const prefix = String(opts.namePrefix || '').trim()
  const servingLane = String(opts.servingLane || '').trim()
  const validateLane = String(opts.validateLane || '').trim()
  const trafficProvider = opts.trafficProvider || 'apisix'
  const gatewayFacilityRef = opts.gatewayFacilityRef || ''
  const sessionType = opts.sessionType
  const units = []

  const tb = (isActive) => ({
    provider: trafficProvider,
    is_active: !!isActive,
    gateway_facility_ref: gatewayFacilityRef || undefined,
  })

  switch (sessionType) {
    case 'direct':
      units.push({
        key: 'stable',
        name: prefix,
        slot_role: 'stable',
        release_shape: 'single',
        capacity_class: 'standard',
        lane_id: '',
        traffic_binding: tb(true),
        roleLabel: '直发单槽',
      })
      break
    case 'blue_green':
      units.push({
        key: 'blue',
        name: `${prefix}-blue`,
        slot_role: 'blue',
        release_shape: 'blue_green',
        capacity_class: 'standard',
        lane_id: servingLane,
        traffic_binding: tb(true),
        roleLabel: '蓝集群（主版本）',
      })
      units.push({
        key: 'green',
        name: `${prefix}-green`,
        slot_role: 'green',
        release_shape: 'blue_green',
        capacity_class: 'standard',
        lane_id: servingLane,
        traffic_binding: tb(false),
        roleLabel: '绿集群（对侧）',
      })
      break
    case 'canary':
    case 'slot_rollout': {
      // multi_slot 的两个子形态，槽位角色语义化、互不混用：
      //   - 金丝雀 canary：stable（主版本池）+ canary（金丝雀验证槽），两槽不对等；
      //   - 灰度滚动 slot_rollout：slot_a + slot_b，对等、可交替。
      const isCanary = sessionType === 'canary'
      const intended = isCanary ? 'canary' : 'slot_rollout'
      const base = {
        release_shape: 'multi_slot',
        capacity_class: 'standard',
        intended_session_type: intended,
        lane_id: servingLane,
      }
      if (isCanary) {
        units.push({
          ...base,
          key: 'stable',
          name: `${prefix}-stable`,
          slot_role: 'stable',
          traffic_binding: tb(true),
          roleLabel: 'stable（主版本池）',
        })
        units.push({
          ...base,
          key: 'canary',
          name: `${prefix}-canary`,
          slot_role: 'canary',
          traffic_binding: tb(false),
          roleLabel: 'canary（金丝雀验证槽）',
        })
      } else {
        units.push({
          ...base,
          key: 'slot_a',
          name: `${prefix}-slot-a`,
          slot_role: 'slot_a',
          traffic_binding: tb(false),
          roleLabel: 'slot_a（对等槽）',
        })
        units.push({
          ...base,
          key: 'slot_b',
          name: `${prefix}-slot-b`,
          slot_role: 'slot_b',
          traffic_binding: tb(false),
          roleLabel: 'slot_b（对等槽）',
        })
      }
      break
    }
    case 'gray':
      units.push({
        key: 'gray',
        name: `${prefix}-gray`,
        slot_role: 'gray',
        release_shape: 'gray',
        capacity_class: 'validation',
        intended_session_type: 'gray',
        lane_id: validateLane || servingLane,
        traffic_binding: tb(false),
        roleLabel: '灰度验证槽',
      })
      break
    case 'sequential':
      units.push({
        key: 'vm',
        name: prefix,
        slot_role: 'stable',
        release_shape: 'single',
        capacity_class: 'standard',
        lane_id: servingLane,
        traffic_binding: tb(true),
        roleLabel: 'VM 实例组',
      })
      break
    default:
      break
  }

  if (opts.includePreRelease) {
    units.push({
      key: 'pre_release',
      name: `${prefix}-pre-release`,
      slot_role: 'pre_release',
      release_shape: 'pre_release',
      capacity_class: 'validation',
      lane_id: validateLane,
      traffic_binding: { provider: 'manual', is_active: false },
      roleLabel: '预发槽（validation）',
      isPreRelease: true,
    })
  }

  return units
}

export function suggestServingLaneId(service, env) {
  const svcSlug = sanitizeSlug(service?.name || service?.display_name)
  const envSlug = sanitizeSlug(env?.name || env?.display_name || env?.id)
  if (!svcSlug || !envSlug) return ''
  return `${svcSlug}-${envSlug}-serving`
}

export function suggestValidateLaneId(service, env) {
  const svcSlug = sanitizeSlug(service?.name || service?.display_name)
  const envSlug = sanitizeSlug(env?.name || env?.display_name || env?.id)
  if (!svcSlug || !envSlug) return ''
  return `${svcSlug}-${envSlug}-validate`
}

export function sanitizeSlug(value) {
  return String(value || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, '-')
    .replace(/-+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 48)
}
