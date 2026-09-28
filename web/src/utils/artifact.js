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
  return labelOf(ARTIFACT_EVIDENCE_KIND_OPTIONS, v) || v || ''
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
