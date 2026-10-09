import { deployModeFromCreateType } from '@/utils/deploySpec'

export function defaultReplicasForEnv(env) {
  if (!env) return 1
  if (env.is_production === true) return 2
  if (env.is_production === false) return 1
  const t = String(env.env_type || env.type || '').toLowerCase()
  return t === 'prod' || t === 'dr' ? 2 : 1
}

const DEFAULT_TARGET = {
  k8s_namespace: 'default',
  facility_ref: '',
  facility_pool: 'default',
  host_group_id: '',
  cpu_arch: '',
  region: '',
  account_ref: '',
}

const DEFAULT_WORKLOAD = {
  artifact_ref: '',
  artifact_tag: '',
  replicas: 1,
  manifest_yaml: '',
}

const DEFAULT_EXPOSURE = {
  type: 'none',
  port: 80,
  target_port: 8080,
  hosts: '',
}

/** @returns {object} */
export function createEmptyDeployUnitForm(overrides = {}) {
  return {
    name: '',
    description: '',
    platform: 'k8s',
    kind: 'deployment',
    spec_profile: 'general',
    deploy_spec_id: undefined,
    capacity_class: 'standard',
    release_shape: 'single',
    slot_role: 'stable',
    lane_id: '',
    intended_session_type: '',
    traffic_provider: '',
    gateway_facility_ref: '',
    gateway_ref: '',
    backend_ref: '',
    traffic_binding_is_active: false,
    registry_facility_ref: '',
    registry_service_name: '',
    registry_namespace_override: '',
    target: { ...DEFAULT_TARGET, ...(overrides.target || {}) },
    workload_spec: { ...DEFAULT_WORKLOAD, ...(overrides.workload_spec || {}) },
    exposure: { ...DEFAULT_EXPOSURE, ...(overrides.exposure || {}) },
    ...overrides,
    target: { ...DEFAULT_TARGET, ...(overrides.target || {}) },
    workload_spec: { ...DEFAULT_WORKLOAD, ...(overrides.workload_spec || {}) },
    exposure: { ...DEFAULT_EXPOSURE, ...(overrides.exposure || {}) },
  }
}

/**
 * @param {object} spec from buildReleaseProfileUnitSpecs
 * @param {{
 *   platform: string,
 *   kind: string,
 *   traffic_provider?: string,
 *   defaultReplicas?: number,
 * }} shared
 */
export function createUnitFormFromProfileSpec(spec, shared) {
  const platform = shared.platform || 'k8s'
  const form = createEmptyDeployUnitForm({
    name: spec.name,
    platform,
    kind: shared.kind || 'deployment',
    capacity_class: spec.capacity_class || 'standard',
    release_shape: spec.release_shape || 'single',
    slot_role: spec.slot_role || 'stable',
    lane_id: spec.lane_id || '',
    intended_session_type: spec.intended_session_type || '',
    traffic_provider: spec.traffic_binding?.provider || shared.traffic_provider || '',
    gateway_facility_ref: spec.traffic_binding?.gateway_facility_ref || shared.gateway_facility_ref || '',
    gateway_ref: spec.traffic_binding?.gateway_ref || '',
    backend_ref: spec.traffic_binding?.backend_ref || '',
    traffic_binding_is_active: !!spec.traffic_binding?.is_active,
    registry_facility_ref: spec.registry_binding?.registry_facility_ref || shared.registry_facility_ref || '',
    registry_service_name: spec.registry_binding?.registry_service_name || '',
    registry_namespace_override: spec.registry_binding?.registry_namespace_override || '',
    workload_spec: {
      replicas: shared.defaultReplicas ?? 1,
      artifact_ref: '',
      artifact_tag: '',
      manifest_yaml: '',
    },
    target: {
      k8s_namespace: 'default',
      facility_ref: '',
      facility_pool: platform === 'k8s' ? 'default' : '',
      host_group_id: '',
      cpu_arch: platform === 'vm' ? '' : '',
      region: '',
      account_ref: '',
    },
  })
  return form
}

export function releaseNeedsLane(releaseShape) {
  return releaseShape && releaseShape !== 'single'
}

export function resolveDeployMode(platform, createTypeId) {
  return deployModeFromCreateType(createTypeId, platform)
}

/**
 * @param {object} form unit form
 * @param {{
 *   app_id: string,
 *   service_id: string,
 *   environment_id: string,
 *   env_name?: string,
 *   placementMode?: string,
 *   appliedSpecResources?: object|null,
 * }} scope
 */
export function buildDeployUnitCreatePayload(form, scope) {
  const target = {}
  if (form.platform === 'k8s') {
    if (form.target.k8s_namespace) target.k8s_namespace = form.target.k8s_namespace
    const mode = scope.placementMode || 'pool'
    if (mode === 'facility') {
      if (form.target.facility_ref) {
        target.facility_ref = form.target.facility_ref
        target.cluster_ref = form.target.facility_ref
      }
    } else if (form.target.facility_pool) {
      target.facility_pool = form.target.facility_pool
      target.cluster_pool = form.target.facility_pool
    }
  } else if (form.platform === 'vm') {
    if (form.target.host_group_id) target.host_group_id = form.target.host_group_id
  } else if (form.platform === 'aws') {
    if (form.target.region) target.region = form.target.region
    if (form.target.account_ref) target.account_ref = form.target.account_ref
  }
  if (form.target.cpu_arch) target.cpu_arch = form.target.cpu_arch

  const kind_spec = {}
  if (form.platform === 'k8s' && form.workload_spec.manifest_yaml?.trim()) {
    kind_spec.manifest_yaml = form.workload_spec.manifest_yaml
    kind_spec.deployment_yaml = form.workload_spec.manifest_yaml
  }
  if (scope.appliedSpecResources && Object.keys(scope.appliedSpecResources).length) {
    kind_spec.resources = { ...scope.appliedSpecResources }
  }

  const workload_spec = {
    replicas:
      form.workload_spec.replicas === null || form.workload_spec.replicas === undefined
        ? undefined
        : form.workload_spec.replicas,
    kind_spec,
  }

  const hosts = String(form.exposure.hosts || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const exposure = {
    enabled: form.exposure.type !== 'none',
    type: form.exposure.type || 'none',
    ports: form.exposure.port
      ? [{
          name: 'http',
          port: form.exposure.port,
          target_port: form.exposure.target_port || form.exposure.port,
          protocol: 'TCP',
        }]
      : [],
    hosts,
  }

  const traffic_binding = form.traffic_provider || form.gateway_facility_ref || form.backend_ref || form.gateway_ref
    ? {
        provider: form.traffic_provider,
        is_active: !!form.traffic_binding_is_active,
        gateway_facility_ref: form.gateway_facility_ref || undefined,
        gateway_ref: form.gateway_ref || undefined,
        backend_ref: form.backend_ref || undefined,
      }
    : undefined

  const registry_binding =
    form.registry_facility_ref || form.registry_service_name || form.registry_namespace_override
      ? {
          registry_facility_ref: form.registry_facility_ref || undefined,
          registry_service_name: form.registry_service_name || undefined,
          registry_namespace_override: form.registry_namespace_override || undefined,
        }
      : undefined

  return {
    name: String(form.name || '').trim(),
    description: String(form.description || '').trim(),
    app_id: scope.app_id,
    service_id: scope.service_id,
    environment_id: scope.environment_id,
    env_name: scope.env_name || '',
    platform: form.platform,
    kind: form.kind,
    spec_profile: String(form.spec_profile || 'general').trim(),
    deploy_spec_id: form.deploy_spec_id || undefined,
    capacity_class: form.capacity_class || 'standard',
    release_shape: form.release_shape || 'single',
    slot_role: form.slot_role || 'stable',
    intended_session_type:
      form.release_shape === 'multi_slot'
        ? String(form.intended_session_type || '').trim() || undefined
        : undefined,
    lane_id: releaseNeedsLane(form.release_shape) ? String(form.lane_id || '').trim() : undefined,
    traffic_binding,
    registry_binding,
    target,
    workload_spec,
    exposure,
  }
}

export function validateDeployUnitCreatePayload(payload, { placementMode, platform }) {
  if (!payload.name) return '请填写单元名称'
  if (!payload.app_id || !payload.service_id || !payload.environment_id) return '请完善应用、服务与环境'
  if (!payload.spec_profile) return '请选择规格类型'
  if (releaseNeedsLane(payload.release_shape) && !payload.lane_id) return '请填写泳道 ID'
  if (payload.release_shape === 'multi_slot') {
    const intended = String(payload.intended_session_type || '').trim()
    if (!['canary', 'slot_rollout'].includes(intended)) {
      return '双槽单元须声明正式方式：金丝雀（stable + canary）或灰度滚动（slot_a + slot_b）'
    }
  }
  const provider = payload.traffic_binding?.provider || 'apisix'
  const needsBackend =
    provider === 'apisix' &&
    ['blue_green', 'multi_slot', 'gray'].includes(payload.release_shape)
  if (needsBackend && !String(payload.traffic_binding?.backend_ref || '').trim()) {
    return 'APISIX 泳道单元请填写节点（host:port）'
  }
  if (platform === 'k8s') {
    if (placementMode === 'facility' && !payload.target.facility_ref) {
      return '请选择公共设施，或切换为同构调度池'
    }
    if (placementMode === 'pool' && !payload.target.facility_pool) {
      return '请填写同构调度池，或切换为指定公共设施'
    }
    if (payload.target.facility_ref && payload.target.facility_pool) {
      return '公共设施与同构调度池只能二选一'
    }
    if (!payload.workload_spec.kind_spec?.manifest_yaml?.trim()) {
      return 'Workload YAML 为空，请先重新解析模版'
    }
  }
  if (platform === 'vm' && !payload.target.cpu_arch) return '虚拟机部署需选择目标架构'
  return ''
}
