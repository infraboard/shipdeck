/**
 * AWS CloudFormation Stack：可视化 ↔ JSON 同步。
 */
import { buildDefaultCfnStackJson } from '@/utils/awsCfnStackConfig'

export function parseCfnStackJson(jsonText) {
  if (!jsonText?.trim()) throw new Error('Stack JSON 不能为空')
  const doc = JSON.parse(jsonText)
  if (String(doc?.kind || '').toLowerCase() !== 'awscfnstack') {
    throw new Error('请提供有效的 AwsCfnStack 文档')
  }
  const spec = doc.spec || {}
  return {
    stack_name: spec.stack_name || doc.metadata?.name || '',
    template_url: spec.template_url || '',
    parameters_json: JSON.stringify(spec.parameters || {}, null, 2),
  }
}

export function renderCfnStackJson(unit, visual) {
  let parameters = {}
  try {
    parameters = JSON.parse(visual.parameters_json || '{}')
  } catch {
    parameters = {}
  }
  return buildDefaultCfnStackJson({
    name: unit?.name || 'app',
    stackName: visual.stack_name,
    region: unit?.target?.region,
    accountRef: unit?.target?.account_ref,
    templateUrl: visual.template_url,
    parameters,
  })
}

export function applyJsonToVisual(visualModel, _unit, jsonText) {
  const parsed = parseCfnStackJson(jsonText)
  visualModel.stack_name = parsed.stack_name
  visualModel.template_url = parsed.template_url
  visualModel.parameters_json = parsed.parameters_json
  return { ok: true }
}

export function syncVisualToJsonRef(unit, visual, jsonRef) {
  jsonRef.value = renderCfnStackJson(unit, visual)
}

export function buildWorkloadSpecPayload(visualModel) {
  let parameters = {}
  try {
    parameters = JSON.parse(visualModel.parameters_json || '{}')
  } catch {
    parameters = {}
  }
  return {
    kind_spec: {
      cfn_stack: {
        stack_name: visualModel.stack_name,
        template_url: visualModel.template_url,
      },
      parameters,
    },
  }
}

export function lintCfnStackDocument(jsonText) {
  const errors = []
  const warnings = []
  if (!jsonText?.trim()) {
    errors.push({ doc_kind: 'AwsCfnStack', message: '文档内容不能为空' })
    return { errors, warnings }
  }
  let doc
  try {
    doc = JSON.parse(jsonText)
  } catch (e) {
    errors.push({ doc_kind: 'AwsCfnStack', message: `JSON 解析失败: ${e.message}` })
    return { errors, warnings }
  }
  if (!doc?.metadata?.name) errors.push({ doc_kind: 'AwsCfnStack', message: 'metadata.name 不能为空' })
  if (!doc?.spec?.stack_name) errors.push({ doc_kind: 'AwsCfnStack', message: 'spec.stack_name 不能为空' })
  if (!doc?.spec?.template_url) errors.push({ doc_kind: 'AwsCfnStack', message: 'spec.template_url 不能为空' })
  if (!doc?.spec?.region) warnings.push('[AwsCfnStack] 建议填写 spec.region')
  return { errors, warnings }
}

export function buildYamlDocumentsPayload(jsonText) {
  return [{ kind: 'AwsCfnStack', yaml: jsonText }]
}
