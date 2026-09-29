/**
 * VM 实例组：可视化 ↔ YAML 双向转换与同步。
 */
import { load as parseYaml } from 'js-yaml'
import { buildDefaultVmInstanceGroupYaml } from '@/utils/vmInstanceGroupConfig'

export function parseImageRef(image = '') {
  const raw = String(image || '').trim()
  if (!raw) return { artifact_ref: '', artifact_tag: '' }
  if (!raw.includes(':')) return { artifact_ref: raw, artifact_tag: '' }
  const idx = raw.lastIndexOf(':')
  return { artifact_ref: raw.slice(0, idx), artifact_tag: raw.slice(idx + 1) }
}

export function parseVmInstanceGroupYaml(yamlText) {
  if (!yamlText?.trim()) {
    throw new Error('实例组 YAML 不能为空')
  }
  const doc = parseYaml(yamlText)
  if (!doc || String(doc.kind || '').toLowerCase() !== 'vminstancegroup') {
    throw new Error('请提供有效的 VmInstanceGroup 文档')
  }
  const artifact = doc.spec?.artifact || {}
  const { artifact_ref, artifact_tag } = parseImageRef(
    artifact.tag ? `${artifact.ref || ''}:${artifact.tag}` : artifact.ref,
  )
  const res = doc.spec?.resources || {}
  const hc = doc.spec?.healthcheck || {}
  return {
    replicas: doc.spec?.desired_count ?? 1,
    artifact_ref: artifact_ref || artifact.ref || '',
    artifact_tag: artifact_tag || artifact.tag || '',
    resources: {
      cpu_request: res.cpu_request || '',
      memory_request: res.memory_request || '',
    },
    healthcheck: {
      type: hc.type || 'tcp',
      port: hc.port || 8080,
      path: hc.path || '',
    },
  }
}

export function renderVmInstanceGroupYaml(unit, visual) {
  const ref = String(visual.artifact_ref || '').trim()
  const tag = String(visual.artifact_tag || '').trim()
  let image = 'app:placeholder'
  if (ref) {
    image = tag && !ref.includes(':') ? `${ref}:${tag}` : ref
  }
  return buildDefaultVmInstanceGroupYaml({
    name: unit?.name || 'app',
    hostGroupId: unit?.target?.host_group_id || '',
    image,
    replicas: visual.replicas ?? 1,
    cpuRequest: visual.resources?.cpu_request,
    memoryRequest: visual.resources?.memory_request,
    healthcheckType: visual.healthcheck?.type || 'tcp',
    healthcheckPort: visual.healthcheck?.port || visual.exposure?.target_port || 8080,
    healthcheckPath: visual.healthcheck?.path || '',
  })
}

export function applyYamlToVisual(visualModel, _unit, yamlText) {
  const parsed = parseVmInstanceGroupYaml(yamlText)
  visualModel.replicas = parsed.replicas
  visualModel.artifact_ref = parsed.artifact_ref
  visualModel.artifact_tag = parsed.artifact_tag
  Object.assign(visualModel.resources, parsed.resources)
  if (!visualModel.healthcheck) {
    visualModel.healthcheck = { type: 'tcp', port: 8080, path: '' }
  }
  visualModel.healthcheck.type = parsed.healthcheck.type
  visualModel.healthcheck.port = parsed.healthcheck.port
  visualModel.healthcheck.path = parsed.healthcheck.path || ''
  return { ok: true }
}

export function syncVisualToYamlRef(unit, visual, yamlRef) {
  yamlRef.value = renderVmInstanceGroupYaml(unit, visual)
}

export function buildExposurePayload(visualModel) {
  const enabled = !!visualModel.exposure?.enabled
  return {
    enabled,
    type: enabled ? visualModel.exposure.type || 'host_port' : 'none',
    ports: enabled
      ? [
          {
            port: visualModel.exposure.port,
            target_port: visualModel.exposure.target_port,
            protocol: 'TCP',
          },
        ]
      : [],
    hosts: [],
    path_prefix: '',
    external_url: String(visualModel.exposure.external_url || '').trim(),
  }
}

export function buildWorkloadSpecPayload(visualModel) {
  return {
    replicas: visualModel.replicas,
    artifact_ref: visualModel.artifact_ref,
    artifact_tag: visualModel.artifact_tag,
    kind_spec: {
      resources: { ...visualModel.resources },
      healthcheck: { ...visualModel.healthcheck },
    },
  }
}

export function applyDeploySpecResources(visualModel, specRow) {
  const s = specRow?.spec || specRow || {}
  if (s.cpu_request) visualModel.resources.cpu_request = s.cpu_request
  if (s.memory_request) visualModel.resources.memory_request = s.memory_request
  if (s.replicas != null) visualModel.replicas = s.replicas
  return s
}

export function lintVmInstanceGroupDocument(yamlText) {
  const errors = []
  const warnings = []
  if (!yamlText?.trim()) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: '文档内容不能为空' })
    return { errors, warnings }
  }
  let doc
  try {
    doc = parseYaml(yamlText)
  } catch (e) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: `YAML 解析失败: ${e.message}` })
    return { errors, warnings }
  }
  if (!doc?.apiVersion) warnings.push('[VmInstanceGroup] 建议填写 apiVersion')
  if (!doc?.metadata?.name) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: 'metadata.name 不能为空' })
  }
  if (!doc?.spec?.host_group_id) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: 'spec.host_group_id 不能为空' })
  }
  if (!doc?.spec?.artifact?.ref) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: 'spec.artifact.ref 不能为空' })
  }
  if ((doc?.spec?.desired_count ?? 0) < 0) {
    errors.push({ doc_kind: 'VmInstanceGroup', message: 'spec.desired_count 不能为负数' })
  }
  return { errors, warnings }
}

export function buildYamlDocumentsPayload(yamlText) {
  return [{ kind: 'VmInstanceGroup', yaml: yamlText }]
}
