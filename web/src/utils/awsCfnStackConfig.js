/**
 * AWS CloudFormation Stack 部署配置工具。
 */

export function extractCfnStackView(unit) {
  if (!unit) return null
  const ks = unit.workload_spec?.kind_spec || {}
  const cs = ks.cfn_stack || ks
  const params = ks.parameters || cs.parameters || {}

  return {
    stackName: cs.stack_name || unit.target?.stack_name || unit.name || '-',
    templateUrl: cs.template_url || '-',
    parametersSummary: Object.keys(params).length
      ? `${Object.keys(params).length} 个参数`
      : '未配置',
    region: unit.target?.region || '-',
    accountRef: unit.target?.account_ref || '-',
  }
}

export function buildDefaultCfnStackJson({
  name = 'app',
  stackName = '',
  region = '',
  accountRef = '',
  templateUrl = '',
  parameters = {},
} = {}) {
  const app = String(name || 'app').trim() || 'app'
  const stack = String(stackName || app).trim() || app
  const doc = {
    apiVersion: 'mdeploy.devops/v1',
    kind: 'AwsCfnStack',
    metadata: {
      name: app,
      labels: { 'app.kubernetes.io/name': app },
    },
    spec: {
      stack_name: stack,
      region: String(region || '').trim(),
      account_ref: String(accountRef || '').trim(),
      template_url: String(templateUrl || '').trim(),
      parameters: parameters && typeof parameters === 'object' ? parameters : {},
    },
  }
  return `${JSON.stringify(doc, null, 2)}\n`
}
