/**
 * 在纯文本日志中查找匹配行（0-based 行号）。
 */
export function findLogMatchLines(content = '', query = '', { caseSensitive = false } = {}) {
  const q = String(query || '').trim()
  if (!q) return []

  const needle = caseSensitive ? q : q.toLowerCase()
  return String(content || '')
    .split('\n')
    .map((line, index) => {
      const hay = caseSensitive ? line : line.toLowerCase()
      return hay.includes(needle) ? index : -1
    })
    .filter((index) => index >= 0)
}

/** 过滤日志：保留命中行 ± context 行 */
export function filterLogByQuery(content = '', query = '', contextLines = 2) {
  const q = String(query || '').trim()
  if (!q) return { text: content, matchLineMap: [] }

  const lines = String(content || '').split('\n')
  const hitSet = new Set(findLogMatchLines(content, q))
  if (!hitSet.size) return { text: '', matchLineMap: [] }

  const keep = new Set()
  hitSet.forEach((lineNo) => {
    for (let i = Math.max(0, lineNo - contextLines); i <= Math.min(lines.length - 1, lineNo + contextLines); i += 1) {
      keep.add(i)
    }
  })

  const sorted = [...keep].sort((a, b) => a - b)
  const chunks = []
  const matchLineMap = []
  let prev = -2
  let filteredLineNo = 0

  sorted.forEach((lineNo) => {
    if (lineNo > prev + 1) {
      chunks.push('---')
      filteredLineNo += 1
    }
    if (hitSet.has(lineNo)) {
      matchLineMap.push(filteredLineNo)
    }
    chunks.push(lines[lineNo])
    filteredLineNo += 1
    prev = lineNo
  })

  return { text: chunks.join('\n'), matchLineMap }
}

export function normalizeMatchIndex(index, total) {
  if (!total) return 0
  return ((index % total) + total) % total
}

/** 在日志文本中高亮搜索词（ANSI），当前匹配行更亮 */
export function highlightLogContent(content = '', query = '', matchIndex = 0, { caseSensitive = false } = {}) {
  const q = String(query || '').trim()
  if (!q) return content

  const lines = String(content || '').split('\n')
  const matchLineNos = findLogMatchLines(content, q, { caseSensitive })
  if (!matchLineNos.length) return content

  const currentLineNo = matchLineNos[normalizeMatchIndex(matchIndex, matchLineNos.length)]
  const escaped = q.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const re = new RegExp(escaped, caseSensitive ? 'g' : 'gi')
  const bgCurrent = '\x1b[48;5;94m'
  const bgOther = '\x1b[48;5;238m'
  const reset = '\x1b[0m'

  return lines
    .map((line, lineNo) => {
      if (!matchLineNos.includes(lineNo)) return line
      const bg = lineNo === currentLineNo ? bgCurrent : bgOther
      return line.replace(re, (m) => `${bg}\x1b[1;37m${m}${reset}`)
    })
    .join('\n')
}
