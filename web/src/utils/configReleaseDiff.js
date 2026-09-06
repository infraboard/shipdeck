import { buildTextDiffHunk, countDiffLineChanges } from '@/utils/textLineDiff'

/**
 * 对比两个生效配置（脱敏后的 EffectiveConfig）差异。
 * @returns {{ hunks: Array<{ field: string, lines: Array<{ type: string, label: string, text: string }> }>, summary: string }}
 */
export function diffEffectiveConfigs(fromEff, toEff) {
  const fromEnv = fromEff?.env || {}
  const toEnv = toEff?.env || {}
  const fromFiles = fromEff?.files || {}
  const toFiles = toEff?.files || {}
  const fromSecrets = new Set(fromEff?.secret_env_keys || [])
  const toSecrets = new Set(toEff?.secret_env_keys || [])

  const hunks = []
  const allEnvKeys = new Set([...Object.keys(fromEnv), ...Object.keys(toEnv)])
  const sortedEnv = [...allEnvKeys].sort()

  for (const key of sortedEnv) {
    const hasFrom = Object.prototype.hasOwnProperty.call(fromEnv, key)
    const hasTo = Object.prototype.hasOwnProperty.call(toEnv, key)
    const fromVal = hasFrom ? String(fromEnv[key] ?? '') : null
    const toVal = hasTo ? String(toEnv[key] ?? '') : null
    const secretHint =
      fromSecrets.has(key) || toSecrets.has(key) ? ' · secret' : ''

    if (!hasFrom && hasTo) {
      pushHunk(hunks, buildHunk(`env.${key}${secretHint}`, null, toVal))
    } else if (hasFrom && !hasTo) {
      pushHunk(hunks, buildHunk(`env.${key}${secretHint}`, fromVal, null))
    } else if (fromVal !== toVal) {
      pushHunk(hunks, buildHunk(`env.${key}${secretHint}`, fromVal, toVal))
    }
  }

  const allPaths = new Set([...Object.keys(fromFiles), ...Object.keys(toFiles)])
  const sortedPaths = [...allPaths].sort()
  for (const path of sortedPaths) {
    const hasFrom = Object.prototype.hasOwnProperty.call(fromFiles, path)
    const hasTo = Object.prototype.hasOwnProperty.call(toFiles, path)
    const fromText = hasFrom ? fileText(fromFiles[path]) : null
    const toText = hasTo ? fileText(toFiles[path]) : null
    if (!hasFrom && hasTo) {
      pushHunk(hunks, buildHunk(`file ${path}`, null, toText))
    } else if (hasFrom && !hasTo) {
      pushHunk(hunks, buildHunk(`file ${path}`, fromText, null))
    } else if (fromText !== toText) {
      pushHunk(hunks, buildHunk(`file ${path}`, fromText, toText))
    }
  }

  const lineChanges = hunks.reduce((sum, hunk) => sum + countDiffLineChanges(hunk.lines), 0)
  const summary = hunks.length
    ? lineChanges > 0
      ? `共 ${hunks.length} 处差异，${lineChanges} 行变更`
      : `共 ${hunks.length} 处差异`
    : '两个版本的生效配置一致'
  return { hunks, summary }
}

function fileText(blob) {
  if (blob == null) return ''
  if (typeof blob === 'string') return blob
  const format = blob.format ? `[${blob.format}]\n` : ''
  return `${format}${blob.content_text || ''}`
}

function buildHunk(field, before, after) {
  return buildTextDiffHunk(field, before, after)
}

function pushHunk(hunks, hunk) {
  if (hunk) hunks.push(hunk)
}

function sortReleasesByNo(releases) {
  return [...(releases || [])].sort(
    (a, b) => Number(a.release_no || 0) - Number(b.release_no || 0),
  )
}

function normalizeReleaseRecords(releases, selected) {
  const byId = new Map((releases || []).map((r) => [r.id, r]))
  return (selected || [])
    .map((item) => (typeof item === 'string' ? byId.get(item) : item))
    .filter(Boolean)
}

/** 是否存在上一版 release（按 release_no 升序） */
export function hasPreviousConfigRelease(releases, record) {
  if (!record?.id) return false
  const sorted = sortReleasesByNo(releases)
  const idx = sorted.findIndex((r) => r.id === record.id)
  return idx > 0
}

/**
 * 解析配置发布对比的两个版本。
 * - 选中 2 条：对比这两条（按 release_no 升序）
 * - 选中 1 条：与该条的上一版对比
 * - focus：指定记录与其上一版对比
 */
export function resolveConfigReleaseDiffPair(releases, { selected = [], focus = null } = {}) {
  const sorted = sortReleasesByNo(releases)
  if (focus?.id) {
    const idx = sorted.findIndex((r) => r.id === focus.id)
    if (idx <= 0) return null
    return [sorted[idx - 1], sorted[idx]]
  }
  const picked = normalizeReleaseRecords(releases, selected)
  if (picked.length === 2) {
    return sortReleasesByNo(picked)
  }
  if (picked.length === 1) {
    const idx = sorted.findIndex((r) => r.id === picked[0].id)
    if (idx <= 0) return null
    return [sorted[idx - 1], sorted[idx]]
  }
  return null
}
