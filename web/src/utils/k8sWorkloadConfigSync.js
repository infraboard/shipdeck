/**
 * K8s 部署配置：可视化 ↔ YAML 双向转换与同步。
 */
import { load as parseYaml } from 'js-yaml'
import { buildDefaultDeploymentYaml, buildDefaultStatefulSetYaml } from '@/utils/deployUnit'
import {
  buildDefaultIngressYaml,
  buildDefaultServiceYaml,
  exposureTypeToServiceType,
  k8sWorkloadDocKind,
  serviceTypeToExposureType,
  workloadManifestStorageKey,
} from '@/utils/deployWorkloadConfig'

export function parseImageRef(image = '') {
  const raw = String(image || '').trim()
  if (!raw) return { artifact_ref: '', artifact_tag: '' }
  if (!raw.includes(':')) return { artifact_ref: raw, artifact_tag: '' }
  const idx = raw.lastIndexOf(':')
  return { artifact_ref: raw.slice(0, idx), artifact_tag: raw.slice(idx + 1) }
}

function parseProbe(probe) {
  if (!probe?.httpGet) return null
  return {
    enabled: true,
    path: probe.httpGet.path || '/health',
    port: probe.httpGet.port || 8080,
  }
}

function defaultProbes() {
  return {
    readiness: { enabled: false, path: '/health', port: 8080 },
    liveness: { enabled: false, path: '/health', port: 8080 },
  }
}

export function parseWorkloadYaml(yamlText, expectedKind = 'deployment') {
  if (!yamlText?.trim()) {
    throw new Error('工作负载 YAML 不能为空')
  }
  const doc = parseYaml(yamlText)
  const kind = String(doc?.kind || '').toLowerCase()
  const want = String(expectedKind || 'deployment').toLowerCase()
  const allowed = want === 'statefulset' ? ['statefulset'] : ['deployment']
  if (!doc || !allowed.includes(kind)) {
    throw new Error(`请提供有效的 ${k8sWorkloadDocKind(want)} 文档`)
  }
  const containers = doc?.spec?.template?.spec?.containers || []
  if (!containers.length) {
    throw new Error(`${k8sWorkloadDocKind(want)} 至少需要一个容器`)
  }
  const c0 = containers[0]
  const req = c0.resources?.requests || {}
  const lim = c0.resources?.limits || {}
  const { artifact_ref, artifact_tag } = parseImageRef(c0.image)
  const probes = defaultProbes()
  const readiness = parseProbe(c0.readinessProbe)
  const liveness = parseProbe(c0.livenessProbe)
  if (readiness) {
    probes.readiness = readiness
  }
  if (liveness) {
    probes.liveness = liveness
  }
  return {
    replicas: doc.spec?.replicas ?? 1,
    artifact_ref,
    artifact_tag,
    resources: {
      cpu_request: req.cpu || '100m',
      cpu_limit: lim.cpu || '1',
      memory_request: req.memory || '128Mi',
      memory_limit: lim.memory || '512Mi',
    },
    containerPort: c0.ports?.[0]?.containerPort || 8080,
    probes,
  }
}

export function parseDeploymentYaml(yamlText) {
  return parseWorkloadYaml(yamlText, 'deployment')
}

export function parseServiceYaml(yamlText) {
  if (!yamlText?.trim()) {
    return {
      enabled: false,
      type: 'cluster_ip',
      port: 80,
      target_port: 8080,
    }
  }
  const doc = parseYaml(yamlText)
  if (!doc || String(doc.kind || '').toLowerCase() !== 'service') {
    throw new Error('访问 YAML 必须是 Service 文档')
  }
  const port = doc.spec?.ports?.[0] || {}
  const targetPort = port.targetPort ?? port.port ?? 8080
  return {
    enabled: true,
    type: serviceTypeToExposureType(doc.spec?.type),
    port: port.port || 80,
    target_port: typeof targetPort === 'number' ? targetPort : Number(targetPort) || 8080,
  }
}

export function parseIngressYaml(yamlText) {
  if (!yamlText?.trim()) {
    return { hosts: '', path_prefix: '' }
  }
  const doc = parseYaml(yamlText)
  if (!doc || String(doc.kind || '').toLowerCase() !== 'ingress') {
    throw new Error('Ingress YAML 必须是 Ingress 文档')
  }
  const rules = doc.spec?.rules || []
  const hosts = rules.map((r) => r.host).filter(Boolean)
  const path = rules[0]?.http?.paths?.[0]?.path || ''
  return {
    hosts: hosts.join(', '),
    path_prefix: path,
  }
}

export function renderWorkloadYaml(unit, visual, workloadKind = 'deployment') {
  const name = unit?.name || 'app'
  const ns = unit?.target?.k8s_namespace || 'default'
  const ref = String(visual.artifact_ref || '').trim()
  const tag = String(visual.artifact_tag || '').trim()
  let image = 'app:placeholder'
  if (ref) {
    image = tag && !ref.includes(':') ? `${ref}:${tag}` : ref
  }
  const common = {
    name,
    namespace: ns,
    image,
    replicas: visual.replicas ?? 1,
    containerPort: visual.exposure?.target_port || visual.containerPort || 8080,
    cpuRequest: visual.resources?.cpu_request,
    cpuLimit: visual.resources?.cpu_limit,
    memoryRequest: visual.resources?.memory_request,
    memoryLimit: visual.resources?.memory_limit,
    probes: visual.probes,
  }
  if (String(workloadKind).toLowerCase() === 'statefulset') {
    return buildDefaultStatefulSetYaml(common)
  }
  return buildDefaultDeploymentYaml(common)
}

export function renderDeploymentYaml(unit, visual) {
  return renderWorkloadYaml(unit, visual, 'deployment')
}

export function renderServiceYaml(unit, visual) {
  if (!visual.exposure?.enabled) return ''
  return buildDefaultServiceYaml({
    name: unit?.name || 'app',
    namespace: unit?.target?.k8s_namespace || 'default',
    type: exposureTypeToServiceType(visual.exposure.type),
    port: visual.exposure.port,
    targetPort: visual.exposure.target_port,
  })
}

export function renderIngressYaml(unit, visual) {
  if (!visual.exposure?.enabled || visual.exposure.type !== 'ingress') return ''
  return buildDefaultIngressYaml({
    name: unit?.name || 'app',
    namespace: unit?.target?.k8s_namespace || 'default',
    hosts: visual.exposure.hosts,
    pathPrefix: visual.exposure.path_prefix,
    servicePort: visual.exposure.port || 80,
  })
}

/** YAML → 可视化；Ingress 元数据从 Ingress 文档解析。 */
export function applyYamlToVisual(visualModel, _unit, workloadYaml, serviceYaml, ingressYaml = '', workloadKind = 'deployment') {
  const preserved = {
    external_url: visualModel.exposure?.external_url || '',
  }
  const wl = parseWorkloadYaml(workloadYaml, workloadKind)
  visualModel.replicas = wl.replicas
  visualModel.artifact_ref = wl.artifact_ref
  visualModel.artifact_tag = wl.artifact_tag
  Object.assign(visualModel.resources, wl.resources)
  if (!visualModel.probes) {
    visualModel.probes = defaultProbes()
  }
  Object.assign(visualModel.probes, wl.probes)
  const svc = parseServiceYaml(serviceYaml)
  visualModel.exposure.enabled = svc.enabled
  visualModel.exposure.type = svc.type
  visualModel.exposure.port = svc.port
  visualModel.exposure.target_port = svc.target_port || wl.containerPort
  if (ingressYaml?.trim()) {
    const ing = parseIngressYaml(ingressYaml)
    visualModel.exposure.hosts = ing.hosts
    visualModel.exposure.path_prefix = ing.path_prefix
    if (svc.enabled) {
      visualModel.exposure.type = 'ingress'
    }
  }
  visualModel.exposure.external_url = preserved.external_url
  return { ok: true }
}

export function syncVisualToYamlRefs(unit, visual, yamlWorkload, yamlService, yamlIngress, workloadKind = 'deployment') {
  yamlWorkload.value = renderWorkloadYaml(unit, visual, workloadKind)
  yamlService.value = renderServiceYaml(unit, visual)
  if (yamlIngress) {
    yamlIngress.value = renderIngressYaml(unit, visual)
  }
}

export function buildExposurePayload(visualModel) {
  const hosts = String(visualModel.exposure?.hosts || '')
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  return {
    enabled: !!visualModel.exposure.enabled,
    type: visualModel.exposure.type || 'cluster_ip',
    ports: visualModel.exposure.enabled
      ? [
          {
            port: visualModel.exposure.port,
            target_port: visualModel.exposure.target_port,
            protocol: 'TCP',
          },
        ]
      : [],
    hosts,
    path_prefix: String(visualModel.exposure.path_prefix || '').trim(),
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
      probes: visualModel.probes ? JSON.parse(JSON.stringify(visualModel.probes)) : undefined,
    },
  }
}

export function applyDeploySpecResources(visualModel, specRow) {
  const s = specRow?.spec || specRow || {}
  if (s.cpu_request) visualModel.resources.cpu_request = s.cpu_request
  if (s.cpu_limit) visualModel.resources.cpu_limit = s.cpu_limit
  if (s.memory_request) visualModel.resources.memory_request = s.memory_request
  if (s.memory_limit) visualModel.resources.memory_limit = s.memory_limit
  if (s.replicas != null) visualModel.replicas = s.replicas
  return s
}

export function resolveWorkloadYamlFromManifests(manifests = {}, unitKind = 'deployment') {
  const mKey = workloadManifestStorageKey(unitKind)
  return manifests[mKey] || manifests.deployment || ''
}

/** 客户端 K8s 文档结构校验（保存前补充提示）。 */
export function lintK8sManifestDocuments(docs = []) {
  const errors = []
  const warnings = []
  for (const doc of docs) {
    const kind = String(doc?.kind || '').trim()
    const yamlText = String(doc?.yaml || '').trim()
    if (!yamlText) {
      errors.push({ doc_kind: kind || 'Unknown', message: '文档内容不能为空' })
      continue
    }
    let parsed
    try {
      parsed = parseYaml(yamlText)
    } catch (e) {
      errors.push({ doc_kind: kind || 'Unknown', message: `YAML 解析失败: ${e.message}` })
      continue
    }
    const actualKind = String(parsed?.kind || kind || '').trim()
    if (!parsed?.apiVersion) {
      warnings.push(`[${actualKind || kind}] 建议填写 apiVersion`)
    }
    if (!parsed?.metadata?.name) {
      errors.push({ doc_kind: actualKind || kind, message: 'metadata.name 不能为空' })
    }
    const lower = actualKind.toLowerCase()
    if (lower === 'deployment' || lower === 'statefulset') {
      if (!parsed?.spec?.selector?.matchLabels) {
        errors.push({ doc_kind: actualKind, message: 'spec.selector.matchLabels 不能为空' })
      }
      const containers = parsed?.spec?.template?.spec?.containers || []
      if (!containers.length) {
        errors.push({ doc_kind: actualKind, message: '至少需要一个容器' })
      } else if (!containers[0]?.image) {
        errors.push({ doc_kind: actualKind, message: '容器 image 不能为空' })
      }
      if (lower === 'statefulset' && !parsed?.spec?.serviceName) {
        errors.push({ doc_kind: actualKind, message: 'spec.serviceName 不能为空' })
      }
    } else if (lower === 'service') {
      if (!parsed?.spec?.ports?.length) {
        errors.push({ doc_kind: 'Service', message: 'spec.ports 不能为空' })
      }
    } else if (lower === 'ingress') {
      if (!parsed?.spec?.rules?.length) {
        errors.push({ doc_kind: 'Ingress', message: 'spec.rules 不能为空' })
      }
    }
  }
  return { errors, warnings }
}

export function buildYamlDocumentsPayload({
  workloadKind = 'deployment',
  yamlWorkload = '',
  yamlService = '',
  yamlIngress = '',
  exposureType = 'cluster_ip',
}) {
  const docs = [{ kind: k8sWorkloadDocKind(workloadKind), yaml: yamlWorkload }]
  if (yamlService.trim()) {
    docs.push({ kind: 'Service', yaml: yamlService })
  }
  if (exposureType === 'ingress' && yamlIngress.trim()) {
    docs.push({ kind: 'Ingress', yaml: yamlIngress })
  }
  return docs
}
