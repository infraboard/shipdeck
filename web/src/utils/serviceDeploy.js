/**
 * 部署记录（ServiceDeploy）展示与诊断工具。
 */

const TERMINAL_DEPLOY = new Set(['success', 'failed', 'cancelled', 'canceled', 'rolled_back'])

export function isTerminalDeployStatus(status) {
  return TERMINAL_DEPLOY.has(status)
}

export function canAdvanceDeploy(record) {
  if (!record) return false
  return (
    ['running', 'paused'].includes(record.status) &&
    ['sequential', 'blue_green', 'canary'].includes(record.strategy)
  )
}

export function canSyncDeploy(record) {
  if (!record || isTerminalDeployStatus(record.status)) return false
  if (record.pipeline_task_id) return true
  if (isNativeDeployExecution(record)) return true
  if (['pending', 'running'].includes(record.status)) return true
  return false
}

/** 失败的原生部署可同记录重试 */
export function canRetryDeploy(record) {
  if (!record || record.status !== 'failed') return false
  if (record.pipeline_task_id) return false
  return isNativeDeployExecution(record) || !record.pipeline_id
}

/** 失败的流水线部署需新建部署记录 */
export function canRedeployAfterFailure(record) {
  if (!record || record.status !== 'failed') return false
  return Boolean(record.pipeline_task_id || record.pipeline_id)
}

export function isNativeDeployExecution(record) {
  if (!record) return false
  if (record.spec_snapshot?.execution_mode === 'native') return true
  const msg = (record.message || '').toLowerCase()
  return msg.includes('native executor') || msg.includes('k8s deployment')
}

export function deployAttentionMessage(record) {
  if (!record) return ''
  if (record.status === 'failed') {
    return record.message || '部署失败'
  }
  if (record.status === 'pending') {
    if (isNativeDeployExecution(record)) {
      return '待启动：将通过 K8s 原生执行器发布，请点击同步启动'
    }
    if (!record.pipeline_id && !record.pipeline_task_id) {
      return '待启动：点击「同步」尝试 K8s 原生发布，或配置 Pipeline 模板'
    }
    const raw = (record.message || '').trim()
    if (!raw || raw === 'awaiting pipeline') {
      return '待启动：等待流水线或原生执行器启动'
    }
    return raw
  }
  if (record.status === 'paused') {
    return record.message || '已暂停：等待人工推进'
  }
  if (record.status === 'running') {
    return record.message || '进行中'
  }
  return ''
}

export const DEPLOY_STATUS_LABEL = {
  pending: '待启动',
  running: '进行中',
  paused: '已暂停',
  success: '成功',
  failed: '失败',
  cancelled: '已取消',
  rolled_back: '已回滚',
}

export const DEPLOY_STATUS_COLOR = {
  pending: 'gray',
  running: 'arcoblue',
  paused: 'gold',
  success: 'green',
  failed: 'red',
  cancelled: 'gray',
  rolled_back: 'orange',
}

export const DEPLOY_STRATEGY_LABEL = {
  rolling: '滚动',
  recreate: '重建',
  sequential: '分批',
  blue_green: '蓝绿',
  canary: '金丝雀',
  custom: '自定义',
}

export const DEPLOY_SOURCE_LABEL = {
  direct: '直发',
  blueprint: '蓝图',
  breakglass: '紧急上线',
}

export function deployStatusLabel(status) {
  return DEPLOY_STATUS_LABEL[status] || status || '-'
}

export function deployStatusColor(status) {
  return DEPLOY_STATUS_COLOR[status] || 'gray'
}

export function deployStrategyLabel(strategy) {
  return DEPLOY_STRATEGY_LABEL[strategy] || strategy || '-'
}

export function deploySourceLabel(source) {
  return DEPLOY_SOURCE_LABEL[source] || source || '-'
}

export function deployExecutionLabel(deploy) {
  if (isNativeDeployExecution(deploy)) return 'K8s 原生执行'
  if (deploy?.pipeline_task_id || deploy?.pipeline_id) return 'Pipeline 编排'
  return '未启动'
}

export function shortDeployId(id) {
  const s = String(id || '')
  if (!s) return '-'
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

export function formatDeployTime(raw) {
  if (!raw) return '-'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return String(raw)
  return d.toLocaleString('zh-CN', { hour12: false })
}

export function deployArtifactText(deploy) {
  if (!deploy) return '-'
  const ref = deploy.artifact_ref || ''
  const tag = deploy.artifact_tag || ''
  if (ref && tag) return `${ref}:${tag}`
  return tag || ref || deploy.artifact_id || '-'
}

export function diagnoseDeployIssue(deploy) {
  if (!deploy) return null
  const msg = String(deploy.message || deployAttentionMessage(deploy) || '').trim()
  const lower = msg.toLowerCase()

  if (deploy.status === 'failed' || lower.includes('not found')) {
    if (lower.includes('deployment') && lower.includes('not found')) {
      return {
        type: 'error',
        title: 'K8s Deployment 不存在',
        description:
          '集群中尚未创建目标 Deployment。可点击「重试部署」自动按环境部署模版渲染 YAML 并创建，再替换为本次制品镜像发布。',
        hints: [
          '优先点击「重试部署」再次执行（环境修复后通常可成功）',
          '检查部署单元「投放目标」中的 K8s 命名空间是否正确',
          '确认环境已配置 k8s/deployment 部署模版（无模版时使用内置起步模版）',
          '若确认无法继续，可在发布会话页「标记失败并结束会话」',
        ],
      }
    }
    if (lower.includes('credential') || lower.includes('凭证') || lower.includes('kubernetes 设施')) {
      return {
        type: 'error',
        title: 'Kubernetes 凭证未配置',
        description: '无法解析集群访问凭证。请先在环境「公共设施」登记 Kubernetes 并关联 kubeconfig Secret。',
        hints: ['环境详情 → 公共设施 → 新建/编辑 Kubernetes 集群', '完成连通性检查后重试同步'],
      }
    }
    if (msg) {
      return {
        type: 'error',
        title: '部署执行失败',
        description: msg,
        hints: ['可在详情页查看完整技术信息', '修复后可在部署单元重新发起快速部署'],
      }
    }
  }

  if (deploy.status === 'pending') {
    return {
      type: 'warning',
      title: '部署待启动',
      description: deployAttentionMessage(deploy) || '部署记录已创建，等待执行器或流水线启动。',
      hints: ['点击「同步状态」尝试启动原生执行', '若使用 Pipeline，请确认已配置 pipeline_template_id'],
    }
  }

  if (deploy.status === 'paused') {
    return {
      type: 'warning',
      title: '部署已暂停',
      description: msg || '等待人工推进下一批或切流。',
      hints: ['返回发布会话执行泳道级操作', '或在部署单元页推进本条记录'],
    }
  }

  return null
}

export function serviceDeployDetailRoute(id, query = {}) {
  return {
    name: 'ServiceDeployDetail',
    params: { id },
    query,
  }
}
