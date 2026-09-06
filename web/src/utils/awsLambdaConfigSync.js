/**
 * AWS Lambda：可视化 ↔ JSON 同步。
 */
import { buildDefaultLambdaJson } from '@/utils/awsLambdaConfig'

export function parseLambdaJson(jsonText) {
  if (!jsonText?.trim()) throw new Error('Lambda JSON 不能为空')
  const doc = JSON.parse(jsonText)
  if (String(doc?.kind || '').toLowerCase() !== 'awslambda') {
    throw new Error('请提供有效的 AwsLambda 文档')
  }
  const spec = doc.spec || {}
  const artifact = spec.artifact || {}
  return {
    function_name: spec.function_name || doc.metadata?.name || '',
    runtime: spec.runtime || 'provided.al2023',
    handler: spec.handler || 'bootstrap',
    memory_size: spec.memory_size ?? 128,
    timeout: spec.timeout ?? 30,
    artifact_ref: artifact.ref || '',
    artifact_tag: artifact.tag || '',
  }
}

export function renderLambdaJson(unit, visual) {
  return buildDefaultLambdaJson({
    name: unit?.name || 'app',
    functionName: visual.function_name,
    runtime: visual.runtime,
    handler: visual.handler,
    memorySize: visual.memory_size,
    timeout: visual.timeout,
    region: unit?.target?.region,
    accountRef: unit?.target?.account_ref,
    artifactRef: visual.artifact_ref,
    artifactTag: visual.artifact_tag,
  })
}

export function applyJsonToVisual(visualModel, _unit, jsonText) {
  const parsed = parseLambdaJson(jsonText)
  visualModel.function_name = parsed.function_name
  visualModel.runtime = parsed.runtime
  visualModel.handler = parsed.handler
  visualModel.memory_size = parsed.memory_size
  visualModel.timeout = parsed.timeout
  visualModel.artifact_ref = parsed.artifact_ref
  visualModel.artifact_tag = parsed.artifact_tag
  return { ok: true }
}

export function syncVisualToJsonRef(unit, visual, jsonRef) {
  jsonRef.value = renderLambdaJson(unit, visual)
}

export function buildWorkloadSpecPayload(visualModel) {
  return {
    artifact_ref: visualModel.artifact_ref,
    artifact_tag: visualModel.artifact_tag,
    kind_spec: {
      lambda: {
        function_name: visualModel.function_name,
        runtime: visualModel.runtime,
        handler: visualModel.handler,
        memory_size: visualModel.memory_size,
        timeout: visualModel.timeout,
      },
    },
  }
}

export function applyDeploySpecResources(visualModel, specRow) {
  const s = specRow?.spec || specRow || {}
  if (s.memory_mb != null) visualModel.memory_size = s.memory_mb
  if (s.timeout_sec != null) visualModel.timeout = s.timeout_sec
  return s
}

export function lintLambdaDocument(jsonText) {
  const errors = []
  const warnings = []
  if (!jsonText?.trim()) {
    errors.push({ doc_kind: 'AwsLambda', message: '文档内容不能为空' })
    return { errors, warnings }
  }
  let doc
  try {
    doc = JSON.parse(jsonText)
  } catch (e) {
    errors.push({ doc_kind: 'AwsLambda', message: `JSON 解析失败: ${e.message}` })
    return { errors, warnings }
  }
  if (!doc?.metadata?.name) errors.push({ doc_kind: 'AwsLambda', message: 'metadata.name 不能为空' })
  if (!doc?.spec?.function_name) errors.push({ doc_kind: 'AwsLambda', message: 'spec.function_name 不能为空' })
  if (!doc?.spec?.runtime) errors.push({ doc_kind: 'AwsLambda', message: 'spec.runtime 不能为空' })
  if (!doc?.spec?.handler) errors.push({ doc_kind: 'AwsLambda', message: 'spec.handler 不能为空' })
  if (!doc?.spec?.region) warnings.push('[AwsLambda] 建议填写 spec.region')
  return { errors, warnings }
}

export function buildYamlDocumentsPayload(jsonText) {
  return [{ kind: 'AwsLambda', yaml: jsonText }]
}
