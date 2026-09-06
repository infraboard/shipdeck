/**
 * AWS Lambda 部署配置工具。
 */
import { composeImageRef } from '@/utils/deployWorkloadConfig'

export function extractLambdaView(unit) {
  if (!unit) return null
  const ws = unit.workload_spec || {}
  const ks = ws.kind_spec || {}
  const ls = ks.lambda || ks

  return {
    functionName: ls.function_name || unit.name || '-',
    runtime: ls.runtime || 'provided.al2023',
    handler: ls.handler || 'bootstrap',
    memorySize: ls.memory_size ?? 128,
    timeout: ls.timeout ?? 30,
    image: composeImageRef(ws) || '-',
    region: unit.target?.region || '-',
    accountRef: unit.target?.account_ref || '-',
  }
}

export function formatLambdaSummary(view = {}) {
  const parts = [view.runtime, `${view.memorySize || 128}MB`, `${view.timeout || 30}s`]
  return parts.filter(Boolean).join(' · ')
}

export function buildDefaultLambdaJson({
  name = 'app',
  functionName = '',
  runtime = 'provided.al2023',
  handler = 'bootstrap',
  memorySize = 128,
  timeout = 30,
  region = '',
  accountRef = '',
  artifactRef = 'app',
  artifactTag = 'latest',
} = {}) {
  const app = String(name || 'app').trim() || 'app'
  const fn = String(functionName || app).trim() || app
  const doc = {
    apiVersion: 'mdeploy.devops/v1',
    kind: 'AwsLambda',
    metadata: {
      name: app,
      labels: { 'app.kubernetes.io/name': app },
    },
    spec: {
      function_name: fn,
      runtime: String(runtime || 'provided.al2023'),
      handler: String(handler || 'bootstrap'),
      memory_size: Number(memorySize) || 128,
      timeout: Number(timeout) || 30,
      region: String(region || '').trim(),
      account_ref: String(accountRef || '').trim(),
      artifact: {
        ref: String(artifactRef || 'app').trim() || 'app',
        tag: String(artifactTag || 'latest').trim() || 'latest',
      },
    },
  }
  return `${JSON.stringify(doc, null, 2)}\n`
}
