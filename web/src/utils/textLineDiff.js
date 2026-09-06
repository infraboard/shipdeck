const EMPTY = '（空）'

export function splitTextLines(text) {
  if (text == null || text === '') return []
  return String(text)
    .replace(/\r\n/g, '\n')
    .replace(/\r/g, '\n')
    .split('\n')
}

function computeDiffOps(beforeLines, afterLines) {
  const n = beforeLines.length
  const m = afterLines.length
  const dp = Array.from({ length: n + 1 }, () => Array(m + 1).fill(0))

  for (let i = n - 1; i >= 0; i -= 1) {
    for (let j = m - 1; j >= 0; j -= 1) {
      if (beforeLines[i] === afterLines[j]) {
        dp[i][j] = dp[i + 1][j + 1] + 1
      } else {
        dp[i][j] = Math.max(dp[i + 1][j], dp[i][j + 1])
      }
    }
  }

  const ops = []
  let i = 0
  let j = 0
  while (i < n || j < m) {
    if (i < n && j < m && beforeLines[i] === afterLines[j]) {
      ops.push({ type: 'equal', line: beforeLines[i] })
      i += 1
      j += 1
    } else if (j < m && (i >= n || dp[i][j + 1] >= dp[i + 1][j])) {
      ops.push({ type: 'insert', line: afterLines[j] })
      j += 1
    } else {
      ops.push({ type: 'delete', line: beforeLines[i] })
      i += 1
    }
  }
  return ops
}

function groupChangeOps(ops) {
  const normalized = []
  let i = 0
  while (i < ops.length) {
    if (ops[i].type === 'equal') {
      normalized.push(ops[i])
      i += 1
      continue
    }
    const dels = []
    const adds = []
    while (i < ops.length && ops[i].type !== 'equal') {
      if (ops[i].type === 'delete') dels.push(ops[i])
      else adds.push(ops[i])
      i += 1
    }
    normalized.push(...dels, ...adds)
  }
  return normalized
}

function opsToDisplayLines(ops, context = 2) {
  const grouped = groupChangeOps(ops)
  const changed = new Set()
  grouped.forEach((op, idx) => {
    if (op.type !== 'equal') changed.add(idx)
  })
  if (!changed.size) return []

  const show = new Set()
  for (const idx of changed) {
    for (let k = Math.max(0, idx - context); k <= Math.min(grouped.length - 1, idx + context); k += 1) {
      show.add(k)
    }
  }

  const lines = []
  let i = 0
  while (i < grouped.length) {
    if (!show.has(i)) {
      let j = i
      while (j < grouped.length && !show.has(j)) j += 1
      const omitted = j - i
      if (omitted > 0 && lines.length > 0 && j < grouped.length) {
        lines.push({ type: 'gap', label: '', text: `… 省略 ${omitted} 行未变更内容 …` })
      }
      i = j
      continue
    }

    const op = grouped[i]
    if (op.type === 'equal') {
      lines.push({ type: 'ctx', label: '', text: op.line || EMPTY })
    } else if (op.type === 'delete') {
      lines.push({ type: 'del', label: '变更前', text: op.line || EMPTY })
    } else {
      lines.push({ type: 'add', label: '变更后', text: op.line || EMPTY })
    }
    i += 1
  }
  return lines
}

/**
 * 将两段文本按行 diff，仅展示变更行及少量上下文。
 * @returns {Array<{ type: 'del'|'add'|'ctx'|'gap', label: string, text: string }>}
 */
export function diffTextToLines(before, after, options = {}) {
  const context = options.context ?? 2

  if (before == null && after == null) return []
  if (before == null) {
    return splitTextLines(after).map((line) => ({
      type: 'add',
      label: '新增',
      text: line || EMPTY,
    }))
  }
  if (after == null) {
    return splitTextLines(before).map((line) => ({
      type: 'del',
      label: '删除',
      text: line || EMPTY,
    }))
  }

  const beforeText = String(before ?? '')
  const afterText = String(after ?? '')
  if (beforeText === afterText) return []

  const ops = computeDiffOps(splitTextLines(beforeText), splitTextLines(afterText))
  return opsToDisplayLines(ops, context)
}

export function buildTextDiffHunk(field, before, after, options = {}) {
  const lines = diffTextToLines(before, after, options)
  if (!lines.length) return null
  return { field, lines }
}

export function countDiffLineChanges(lines) {
  return (lines || []).filter((line) => line.type === 'del' || line.type === 'add').length
}
