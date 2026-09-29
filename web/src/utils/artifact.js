/**
 * 制品模块字典：GET /artifact/catalog
 */
import API from '@/api'
import { createCatalogLoader, labelOf, replaceArray } from '@/utils/catalogLoader'

export const ARTIFACT_TYPE_OPTIONS = []
export const ARTIFACT_STATUS_OPTIONS = []
export const ARTIFACT_EVIDENCE_KIND_OPTIONS = []
export const ARTIFACT_EVIDENCE_STATUS_OPTIONS = []
export const ARTIFACT_QUALITY_ON_FAIL_OPTIONS = []
export const ARTIFACT_DURATION_WINDOW_OPTIONS = []
export const ARTIFACT_EVAL_RESULT_OPTIONS = []
export const ARTIFACT_CRITICALITY_OPTIONS = []
export const ARTIFACT_VULN_FILTER_OPTIONS = []
export const ARTIFACT_VULN_HIST_OPTIONS = []
export const ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS = []
export const ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS = []

const loader = createCatalogLoader(
  () => API.flow.ArtifactCatalog(),
  (data) => {
    replaceArray(ARTIFACT_TYPE_OPTIONS, data?.types)
    replaceArray(ARTIFACT_STATUS_OPTIONS, data?.statuses)
    replaceArray(ARTIFACT_EVIDENCE_KIND_OPTIONS, data?.evidence_kinds)
    replaceArray(ARTIFACT_EVIDENCE_STATUS_OPTIONS, data?.evidence_statuses)
    replaceArray(ARTIFACT_QUALITY_ON_FAIL_OPTIONS, data?.quality_on_fails)
    replaceArray(ARTIFACT_DURATION_WINDOW_OPTIONS, data?.duration_windows)
    replaceArray(ARTIFACT_EVAL_RESULT_OPTIONS, data?.eval_results)
    replaceArray(ARTIFACT_CRITICALITY_OPTIONS, data?.criticalities)
    replaceArray(ARTIFACT_VULN_FILTER_OPTIONS, data?.vuln_filters)
    replaceArray(ARTIFACT_VULN_HIST_OPTIONS, data?.vuln_hist)
    replaceArray(ARTIFACT_CORE_EVIDENCE_KIND_OPTIONS, data?.core_evidence_kinds)
    replaceArray(ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS, data?.deploy_verify_kinds)
  },
)

export function ensureArtifactCatalog(force = false) {
  return loader.ensure(force)
}

export function artifactTypeLabel(v) {
  return labelOf(ARTIFACT_TYPE_OPTIONS, v) || v || ''
}

export function artifactStatusLabel(v) {
  return labelOf(ARTIFACT_STATUS_OPTIONS, v) || v || ''
}

export function evidenceKindLabel(v) {
  return labelOf(ARTIFACT_EVIDENCE_KIND_OPTIONS, v) || labelOf(ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS, v) || v || ''
}

const DEPLOY_VERIFY_FALLBACK = [
  { value: 'e2e', label: '端到端' },
  { value: 'integration', label: '集成' },
  { value: 'dast', label: '安全' },
  { value: 'loadtest', label: '压测' },
]

export function deployVerifyKindLabel(v) {
  const hit = ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS.find((item) => item.value === v)
  if (hit?.label) return hit.label
  const fallback = DEPLOY_VERIFY_FALLBACK.find((item) => item.value === v)
  return fallback?.label || v || ''
}

const VERIFY_MISC_LABEL = {
  functional: '功能',
  api: '接口',
  e2e: '端到端',
  integration: '集成',
  loadtest: '压测',
  dast: '安全',
}

const ENV_TYPE_LABEL = {
  dev: '开发',
  test: '测试',
  staging: '预发',
  prod: '生产',
  dr: '灾备',
}

export function verifyMiscKindLabel(kind) {
  return VERIFY_MISC_LABEL[kind] || deployVerifyKindLabel(kind) || kind || '验证'
}

function verifyCases(payload) {
  const raw = payload?.cases
  if (!Array.isArray(raw)) return []
  return raw
    .map((item) => ({
      name: String(item?.name || '').trim(),
      method: String(item?.method || 'GET').trim(),
      url: String(item?.url || '').trim(),
      displayUrl: String(item?.url || '').trim().replaceAll('/', '/\u200b'),
      expect: String(item?.expect || '').trim(),
      actual: String(item?.actual || '').trim(),
      passed: item?.passed === true || item?.passed === 1 || item?.passed === '1',
      elapsedMs: Number(item?.elapsed_ms) || 0,
      detail: String(item?.detail || '').trim(),
    }))
    .filter((item) => item.url || item.name)
}

/** 把一条 misc 验证证据整理成可读报告。有用例时列出每条接口的结果和执行日志。 */
export function verifyEvidenceReport(ev) {
  const metrics = ev?.metrics || {}
  const payload = metrics.payload && typeof metrics.payload === 'object' ? metrics.payload : {}
  const kind = metrics.misc_kind || payload.track_key || ''
  const text = String(payload.report || ev?.summary || '').trim()
  const cases = verifyCases(payload)
  const log = String(payload.log || '').trim()
  const passed = cases.filter((item) => item.passed).length
  const failed = cases.length - passed
  const headline = cases.length
    ? `通过 ${passed}，失败 ${failed}`
    : text.split('\n').find((line) => line.trim()) || '已上报'
  return {
    id: ev?.id || '',
    kind,
    title: `${verifyMiscKindLabel(kind)}报告`,
    text,
    cases,
    passed,
    failed,
    log,
    headline,
    targetUrl: payload.target_url || '',
    phase: payload.phase || '',
    environmentType: ENV_TYPE_LABEL[payload.environment_type] || payload.environment_type || '',
    gitSha: String(payload.git_sha || '').slice(0, 12),
    tool: ev?.tool || '',
    recordedAt: ev?.recorded_at || '',
    pipelineTaskId: ev?.pipeline_task_id || '',
  }
}

function deployVerifyOptionRows() {
  return ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS.length ? ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS : DEPLOY_VERIFY_FALLBACK
}

export function splitQualityRules(rules) {
  const options = deployVerifyOptionRows()
  const keys = new Set(options.map((item) => item.value).filter(Boolean))
  const kept = []
  const chosen = {}
  for (const rule of rules || []) {
    if (keys.has(rule.kind)) chosen[rule.kind] = !!rule.require
    else kept.push(rule)
  }
  return {
    rules: kept,
    deployVerify: options.map((item) => ({
      kind: item.value,
      require: !!chosen[item.value],
    })),
  }
}

export function mergeQualityRules(rules, deployVerify) {
  const allowed = new Set(ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS.map((item) => item.value).filter(Boolean))
  const extra = (deployVerify || [])
    .filter((rule) => rule.require && allowed.has(rule.kind))
    .map((rule) => ({ kind: rule.kind, require: true }))
  return [...(rules || []), ...extra]
}

export function evidenceStatusLabel(v) {
  return labelOf(ARTIFACT_EVIDENCE_STATUS_OPTIONS, v) || v || ''
}

export function qualityOnFailLabel(v) {
  return labelOf(ARTIFACT_QUALITY_ON_FAIL_OPTIONS, v) || v || ''
}

export function artifactStatusColor(s) {
  return (
    {
      available: 'green',
      pending: 'orangered',
      deprecated: 'gray',
      yanked: 'red',
    }[s] || 'gray'
  )
}

export function qualityEvalColor(result) {
  return (
    {
      pass: 'green',
      warn: 'orangered',
      fail: 'red',
      off: 'gray',
    }[result] || 'gray'
  )
}

export function qualityEvalLabel(result) {
  return labelOf(ARTIFACT_EVAL_RESULT_OPTIONS, result, result || '-')
}

export function shortDigest(d) {
  const s = String(d || '')
  if (!s) return '-'
  if (s.startsWith('sha256:') && s.length > 19) return `${s.slice(0, 19)}…`
  if (s.length > 16) return `${s.slice(0, 16)}…`
  return s
}

/** 去掉 sha256: 后的短 digest（列表/下拉副文案） */
export function shortDigestHex(d) {
  const x = String(d || '').replace(/^sha256:/i, '')
  if (!x) return '-'
  return x.length > 12 ? `${x.slice(0, 12)}…` : x
}

function looksLikeUuidPrefix(s) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-/i.test(String(s || '').trim())
}

/**
 * 镜像短名：repository / uri 最后一段（去掉 @digest 与 :tag）
 * 例 registry.../infraboard/devops-server@sha256:… → devops-server
 */
export function artifactImageName(a) {
  const raw = String(a?.repository || a?.uri || '').trim()
  if (!raw) return ''
  let path = raw.split('@')[0]
  const slash = path.lastIndexOf('/')
  const colon = path.lastIndexOf(':')
  if (colon > slash) path = path.slice(0, colon)
  const parts = path.split('/').filter(Boolean)
  return parts[parts.length - 1] || path
}

/**
 * 上线版本下拉 / 选中态展示：优先「镜像:tag」，避免把 UUID 当名称。
 */
export function artifactSelectLabel(a) {
  if (!a) return '-'
  const tag = String(a.tag || '').trim()
  const image = artifactImageName(a)
  if (tag && image) return `${image}:${tag}`
  if (tag) return tag

  const name = String(a.name || '').trim()
  if (name) {
    const head = name.includes(':') ? name.split(':')[0] : name
    if (!looksLikeUuidPrefix(head)) return name
  }

  if (image) {
    const d = shortDigestHex(a.digest)
    return d !== '-' ? `${image}@${d}` : image
  }
  const d = shortDigestHex(a.digest)
  if (d !== '-') return d
  const id = String(a.id || '').trim()
  return id ? `${id.slice(0, 8)}…` : '-'
}

/** 批量拉门禁摘要 → { [artifactId]: summary } */
export async function loadQualityEvalMap(artifactIds, environmentId) {
  const ids = [...new Set((artifactIds || []).map((x) => String(x || '').trim()).filter(Boolean))]
  if (!ids.length) return {}
  const map = {}
  // API 上限 50
  for (let i = 0; i < ids.length; i += 50) {
    const chunk = ids.slice(i, i + 50)
    try {
      const res = await API.flow.ArtifactQualityEvalBatch({
        artifact_ids: chunk,
        environment_id: environmentId || undefined,
      })
      for (const item of res?.items || []) {
        if (item?.artifact_id) map[item.artifact_id] = item
      }
    } catch {
      /* 列表徽章失败不阻断主流程 */
    }
  }
  return map
}
