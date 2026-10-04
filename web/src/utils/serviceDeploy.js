/**
 * 部署记录（ServiceDeploy）展示与诊断工具。
 * 状态/意图/来源中文标签来自 GET /service_deploy/catalog。
 */

import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, colorOf, replaceArray } from '@/utils/catalogLoader'

const TERMINAL_DEPLOY = new Set([
  'success',
  'failed',
  'cancelled',
  'canceled',
  'rolled_back',
  'rollback_success',
  'rollback_failed',
  'rollback_cancelled',
])

export function isTerminalDeployStatus(status) {
  return TERMINAL_DEPLOY.has(status)
}

export function canAdvanceDeploy(record) {
  if (!record) return false
  return (
    ['running', 'paused', 'rolling_back', 'rollback_paused'].includes(record.status) &&
    ['sequential', 'blue_green', 'canary'].includes(record.strategy)
  )
}

export function canSyncDeploy(record) {
  if (!record || isTerminalDeployStatus(record.status)) return false
  if (record.pipeline_task_id) return true
  if (isNativeDeployExecution(record)) return true
  if (['pending', 'running', 'rollback_pending', 'rolling_back'].includes(record.status)) return true
  return false
}

/** 同步后 Toast：终态给明确成败，进行中带上最新说明，避免「已同步但仍回滚中」像坏了。 */
export function syncDeployToast(record) {
  const status = record?.status || ''
  const msg = String(record?.message || '').trim()
  if (status === 'rollback_failed' || status === 'failed') {
    return { type: 'warning', text: msg || (status === 'rollback_failed' ? '同步后判定回滚失败' : '同步后判定部署失败') }
  }
  if (status === 'rollback_success' || status === 'success') {
    return { type: 'success', text: msg || (status === 'rollback_success' ? '回滚已完成' : '部署已完成') }
  }
  if (status === 'rollback_cancelled' || status === 'cancelled' || status === 'canceled') {
    return { type: 'success', text: msg || '已取消' }
  }
  if (msg) {
    return { type: 'success', text: `已同步（仍进行中）：${msg}` }
  }
  return { type: 'success', text: '已同步部署状态' }
}

/** 失败的原生升级可同记录重试；回滚失败须重新发起 */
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
  if (record.status === 'failed' || record.status === 'rollback_failed') {
    return record.message || (record.status === 'rollback_failed' ? '回滚失败' : '部署失败')
  }
  if (record.status === 'pending' || record.status === 'rollback_pending') {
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
  if (record.status === 'paused' || record.status === 'rollback_paused') {
    return record.message || '已暂停：等待人工推进'
  }
  if (record.status === 'running' || record.status === 'rolling_back') {
    return record.message || '进行中'
  }
  return ''
}

/** 发布会话视角：优先展示蓝绿容量 Remark，避免只剩 rollout complete。 */
export function deploySessionFacingMessage(record) {
  if (!record) return ''
  const remark = String(record.remark || '').trim()
  const msg = String(record.message || '').trim()
  const attention = deployAttentionMessage(record)
  if (remark && (remark.includes('蓝绿') || remark.includes('缩主侧') || remark.includes('对侧'))) {
    if (attention && attention !== msg) return `${remark} · ${attention}`
    if (msg && !msg.includes(remark) && !/rollout complete|native executor|updated \(native/i.test(msg)) {
      return `${remark} · ${msg}`
    }
    return remark
  }
  if (msg && msg.includes('蓝绿')) return msg
  return attention || msg || ''
}

export const DEPLOY_STATUS_OPTIONS = reactive([])
export const DEPLOY_INTENT_OPTIONS = reactive([])
export const DEPLOY_SOURCE_OPTIONS = reactive([])

const serviceDeployCatalog = createCatalogLoader(
  () => API.mdeploy.ServiceDeployCatalog(),
  (data) => {
    replaceArray(DEPLOY_STATUS_OPTIONS, data.statuses || [])
    replaceArray(DEPLOY_INTENT_OPTIONS, data.intents || [])
    replaceArray(DEPLOY_SOURCE_OPTIONS, data.deploy_sources || [])
  },
)

export function ensureServiceDeployCatalog(force = false) {
  return serviceDeployCatalog.ensure(force)
}

const FALLBACK_STATUS_LABEL = {
  pending: '待升级',
  running: '升级中',
  paused: '升级暂停',
  success: '升级成功',
  failed: '升级失败',
  cancelled: '升级已取消',
  rolled_back: '已回滚（废弃）',
  rollback_pending: '待回滚',
  rolling_back: '回滚中',
  rollback_paused: '回滚暂停',
  rollback_success: '回滚成功',
  rollback_failed: '回滚失败',
  rollback_cancelled: '回滚已取消',
}

const FALLBACK_STATUS_COLOR = {
  pending: 'gray',
  running: 'arcoblue',
  paused: 'gold',
  success: 'green',
  failed: 'red',
  cancelled: 'gray',
  rolled_back: 'orangered',
  rollback_pending: 'gray',
  rolling_back: 'arcoblue',
  rollback_paused: 'gold',
  rollback_success: 'orangered',
  rollback_failed: 'red',
  rollback_cancelled: 'gray',
}

export const DEPLOY_STATUS_LABEL = FALLBACK_STATUS_LABEL
export const DEPLOY_STATUS_COLOR = FALLBACK_STATUS_COLOR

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
  application_release: '发版单',
  operate: '运行面维护',
  rollback: '版本回滚',
}

export function deployStatusLabel(status) {
  return labelOf(DEPLOY_STATUS_OPTIONS, status, FALLBACK_STATUS_LABEL[status] || status || '-')
}

export function deployStatusColor(status) {
  return colorOf(DEPLOY_STATUS_OPTIONS, status, FALLBACK_STATUS_COLOR[status] || 'gray')
}

export function deployStrategyLabel(strategy) {
  return DEPLOY_STRATEGY_LABEL[strategy] || strategy || '-'
}

export function deploySourceLabel(source) {
  return labelOf(DEPLOY_SOURCE_OPTIONS, source, DEPLOY_SOURCE_LABEL[source] || source || '-')
}

export function shortArtifactDigest(digest) {
  const s = String(digest || '').trim()
  if (!s) return ''
  return s.length > 19 ? `${s.slice(0, 19)}…` : s
}

export function deployArtifactText(record) {
  if (!record) return '-'
  const tag = record.artifact_tag || '-'
  const dig = shortArtifactDigest(record.spec_snapshot?.artifact_digest || record.artifact_digest)
  if (dig) return `${tag} · ${dig}`
  const ref = record.artifact_ref
  if (ref) return `${ref}:${tag}`
  return tag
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
          '若确认无法继续，可在发布会话页点「发布失败」',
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
      description: msg || '分批升级暂停中：继续下一批实例，或做切流。',
      hints: ['返回发布会话点「继续下一批」或切流', '直发成功后应确认验证，再点「发布成功」'],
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
