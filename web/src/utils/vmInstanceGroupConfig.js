/**
 * VM 实例组部署配置：展示字段与默认 YAML。
 */
import { load as parseYaml } from 'js-yaml'
import { composeImageRef, formatExposureSummary, formatResourceSummary } from '@/utils/deployWorkloadConfig'

export function extractVmInstanceGroupView(unit) {
  if (!unit) return null
  const ws = unit.workload_spec || {}
  const ks = ws.kind_spec || {}
  const resources = ks.resources || parseVmResources(ws.manifest_yaml || ks.manifests?.instance_group) || {}
  const exp = unit.exposure || {}
  const hc = ks.healthcheck || {}

  return {
    replicas: ws.replicas ?? 1,
    image: composeImageRef(ws) || '-',
    resources,
    healthcheck: {
      type: hc.type || 'tcp',
      port: hc.port || exp.ports?.[0]?.target_port || exp.ports?.[0]?.port || 8080,
      path: hc.path || '',
      summary: formatHealthcheckSummary(hc, exp),
    },
    exposure: {
      enabled: !!exp.enabled,
      summary: formatExposureSummary(exp),
      type: exp.type || 'none',
      port: exp.ports?.[0]?.port,
      targetPort: exp.ports?.[0]?.target_port || exp.ports?.[0]?.port,
    },
    hostGroupId: unit.target?.host_group_id || '-',
    cpuArch: unit.target?.cpu_arch || '',
  }
}

export function formatHealthcheckSummary(healthcheck = {}, exposure = {}) {
  const type = healthcheck.type || 'tcp'
  const port = healthcheck.port || exposure.ports?.[0]?.target_port || exposure.ports?.[0]?.port
  const path = String(healthcheck.path || '').trim()
  if (type === 'http') {
    const shown = path || '/healthz'
    return port ? `HTTP ${shown} · 端口 ${port}` : `HTTP ${shown}`
  }
  if (!port) return `${type.toUpperCase()} 检查`
  return `${type.toUpperCase()} · 端口 ${port}`
}

export function parseVmResources(manifestYaml) {
  if (!manifestYaml?.trim()) return null
  try {
    const doc = parseYaml(manifestYaml)
    const res = doc?.spec?.resources || {}
    return {
      cpu_request: res.cpu_request || '',
      memory_request: res.memory_request || '',
    }
  } catch {
    return null
  }
}

export { formatResourceSummary }

export function buildDefaultVmInstanceGroupYaml({
  name = 'app',
  hostGroupId = '',
  image = 'app:latest',
  replicas = 1,
  cpuRequest = '',
  memoryRequest = '',
  healthcheckType = 'tcp',
  healthcheckPort = 8080,
  healthcheckPath = '',
} = {}) {
  const app = String(name || 'app').trim() || 'app'
  const hg = String(hostGroupId || '').trim()
  const imageRef = String(image || '').trim() || 'app:latest'
  const idx = imageRef.lastIndexOf(':')
  const ref = idx > 0 ? imageRef.slice(0, idx) : imageRef
  const tag = idx > 0 ? imageRef.slice(idx + 1) : 'latest'
  const reps = Number.isFinite(Number(replicas)) ? Math.max(0, Number(replicas)) : 1
  const hcPort = Number(healthcheckPort) || 8080
  const hcType = String(healthcheckType || 'tcp')
  const hcPath = String(healthcheckPath || '').trim()
  const hcPathLine = hcType === 'http' && hcPath ? `\n    path: ${hcPath}` : ''
  const resBlock =
    cpuRequest || memoryRequest
      ? `  resources:
    cpu_request: ${cpuRequest || ''}
    memory_request: ${memoryRequest || ''}
`
      : ''
  return `# 虚拟机 · 对等实例组
apiVersion: mdeploy.devops/v1
kind: VmInstanceGroup
metadata:
  name: ${app}
  labels:
    app.kubernetes.io/name: ${app}
spec:
  desired_count: ${reps}
  host_group_id: "${hg}"
  artifact:
    ref: ${ref}
    tag: ${tag}
  member:
    role: member
    equal: true
${resBlock}  healthcheck:
    type: ${hcType}
    port: ${hcPort}${hcPathLine}
`
}
