/**
 * 从部署单元解析 K8s 部署配置展示字段（期望态，供可视化 View 使用）。
 */
import { load as parseYaml } from 'js-yaml'

export function composeImageRef(workloadSpec = {}) {
  const ref = String(workloadSpec.artifact_ref || '').trim()
  const tag = String(workloadSpec.artifact_tag || '').trim()
  if (!ref && !tag) return ''
  if (!tag || ref.includes(':')) return ref
  return `${ref}:${tag}`
}

export function parseWorkloadResources(manifestYaml) {
  if (!manifestYaml?.trim()) return null
  try {
    const doc = parseYaml(manifestYaml)
    const containers = doc?.spec?.template?.spec?.containers || []
    const c0 = containers[0] || {}
    const req = c0.resources?.requests || {}
    const lim = c0.resources?.limits || {}
    return {
      cpu_request: req.cpu || '',
      cpu_limit: lim.cpu || '',
      memory_request: req.memory || '',
      memory_limit: lim.memory || '',
    }
  } catch {
    return null
  }
}

export function parseDeploymentResources(manifestYaml) {
  return parseWorkloadResources(manifestYaml)
}

export function workloadManifestStorageKey(kind = 'deployment') {
  return String(kind || 'deployment').toLowerCase() === 'statefulset' ? 'statefulset' : 'deployment'
}

export function k8sWorkloadDocKind(kind = 'deployment') {
  return String(kind || 'deployment').toLowerCase() === 'statefulset' ? 'StatefulSet' : 'Deployment'
}

export function extractK8sDeploymentView(unit) {
  if (!unit) return null
  const ws = unit.workload_spec || {}
  const ks = ws.kind_spec || {}
  const mKey = workloadManifestStorageKey(unit.kind)
  const resources =
    ks.resources ||
    parseWorkloadResources(ws.manifest_yaml || ks.manifests?.[mKey] || ks.manifests?.deployment) ||
    {}
  const exp = unit.exposure || {}
  const port = exp.ports?.[0]

  return {
    replicas: ws.replicas ?? 1,
    image: composeImageRef(ws) || '-',
    resources,
    exposure: {
      enabled: !!exp.enabled,
      summary: formatExposureSummary(exp),
      type: exp.type || 'none',
      port: port?.port,
      targetPort: port?.target_port || port?.port,
    },
    namespace: unit.target?.k8s_namespace || 'default',
    facility:
      unit.target?.facility_ref || unit.target?.cluster_ref || unit.target?.facility_pool || '',
  }
}

export function formatExposureSummary(exposure = {}) {
  if (!exposure.enabled) return '未开启对外访问'
  const typeLabels = {
    none: '未配置',
    cluster_ip: '集群内访问',
    node_port: '节点端口',
    load_balancer: '负载均衡',
    ingress: '域名入口',
    host_port: '主机端口',
    external_name: '外部名称',
  }
  const typeLabel = typeLabels[exposure.type] || exposure.type || '已开启'
  const port = exposure.ports?.[0]
  const hostPart =
    exposure.type === 'ingress' && (exposure.hosts || []).length
      ? ` · ${(exposure.hosts || []).join(', ')}`
      : ''
  if (port?.port) {
    const tp = port.target_port || port.port
    return `${typeLabel} · ${port.port}→${tp}${hostPart}`
  }
  return `${typeLabel}${hostPart}`
}

export function formatResourceSummary(resources = {}) {
  const cpu = resources.cpu_request || resources.cpu_limit
  const mem = resources.memory_request || resources.memory_limit
  if (!cpu && !mem) return '未设置'
  const parts = []
  if (cpu) parts.push(`${cpu} 核`)
  if (mem) parts.push(mem)
  return `${parts.join(' · ')}（每台）`
}

export function buildDefaultServiceYaml({
  name = 'app',
  namespace = 'default',
  type = 'ClusterIP',
  port = 80,
  targetPort = 8080,
} = {}) {
  const app = String(name || 'app').trim() || 'app'
  const ns = String(namespace || 'default').trim() || 'default'
  return `apiVersion: v1
kind: Service
metadata:
  name: ${app}
  namespace: ${ns}
  labels:
    app.kubernetes.io/name: ${app}
spec:
  type: ${type}
  selector:
    app.kubernetes.io/name: ${app}
  ports:
    - name: http
      port: ${port}
      targetPort: ${targetPort}
      protocol: TCP
`
}

export function buildDefaultIngressYaml({
  name = 'app',
  namespace = 'default',
  hosts = ['example.com'],
  pathPrefix = '/',
  servicePort = 80,
} = {}) {
  const app = String(name || 'app').trim() || 'app'
  const ns = String(namespace || 'default').trim() || 'default'
  let path = String(pathPrefix || '/').trim() || '/'
  if (!path.startsWith('/')) path = `/${path}`
  const hostList = (Array.isArray(hosts) ? hosts : String(hosts || '').split(/[,，\s]+/))
    .map((h) => String(h || '').trim())
    .filter(Boolean)
  const effectiveHosts = hostList.length ? hostList : ['example.com']
  const rules = effectiveHosts
    .map(
      (host) => `    - host: ${host}
      http:
        paths:
          - path: ${path}
            pathType: Prefix
            backend:
              service:
                name: ${app}
                port:
                  number: ${servicePort}`,
    )
    .join('\n')
  return `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: ${app}
  namespace: ${ns}
  labels:
    app.kubernetes.io/name: ${app}
spec:
  rules:
${rules}
`
}

export function exposureTypeToServiceType(type) {
  const map = {
    cluster_ip: 'ClusterIP',
    node_port: 'NodePort',
    load_balancer: 'LoadBalancer',
    ingress: 'ClusterIP',
    host_port: 'ClusterIP',
    external_name: 'ExternalName',
    none: 'ClusterIP',
  }
  return map[type] || 'ClusterIP'
}

export function serviceTypeToExposureType(svcType) {
  const map = {
    ClusterIP: 'cluster_ip',
    NodePort: 'node_port',
    LoadBalancer: 'load_balancer',
    ExternalName: 'external_name',
  }
  return map[svcType] || 'cluster_ip'
}

export function workloadConfigRegistryKey(platform, kind) {
  return `${String(platform || '').toLowerCase()}:${String(kind || '').toLowerCase()}`
}
