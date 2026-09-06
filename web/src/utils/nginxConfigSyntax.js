/** @param {string} line */
function stripNginxComment(line) {
  let inSingle = false
  let inDouble = false
  for (let i = 0; i < line.length; i += 1) {
    const ch = line[i]
    if (ch === "'" && !inDouble) inSingle = !inSingle
    else if (ch === '"' && !inSingle) inDouble = !inDouble
    else if (ch === '#' && !inSingle && !inDouble) return line.slice(0, i)
  }
  return line
}

/** @param {string} line */
function nginxQuotesBalanced(line) {
  let inSingle = false
  let inDouble = false
  for (let i = 0; i < line.length; i += 1) {
    const ch = line[i]
    if (ch === "'" && !inDouble) inSingle = !inSingle
    else if (ch === '"' && !inSingle) inDouble = !inDouble
  }
  return !inSingle && !inDouble
}

/** @param {string} line */
function isNginxBraceOnlyLine(line) {
  const stripped = String(line || '').trim()
  if (!stripped) return false
  for (const ch of stripped) {
    if (ch !== '}' && ch !== ';' && ch !== ' ' && ch !== '\t') return false
  }
  return stripped.includes('}')
}

/** @param {string} line */
function nginxLineNeedsSemicolon(line) {
  if (line.includes('{')) return false
  if (isNginxBraceOnlyLine(line)) return false
  return true
}

/**
 * 基础 Nginx 配置语法校验
 * @param {string} text
 * @throws {Error}
 */
export function validateNginxConfig(text) {
  const raw = String(text || '')
  if (!raw.trim()) {
    throw new Error('Nginx 配置不能为空')
  }
  const lines = raw.split(/\r?\n/)
  let depth = 0
  for (let i = 0; i < lines.length; i += 1) {
    const lineNo = i + 1
    const line = stripNginxComment(lines[i]).trim()
    if (!line) continue

    if (!nginxQuotesBalanced(line)) {
      const err = new Error(`第 ${lineNo} 行：引号未闭合`)
      err.line = lineNo - 1
      throw err
    }

    for (const ch of line) {
      if (ch === '{') depth += 1
      else if (ch === '}') {
        depth -= 1
        if (depth < 0) {
          const err = new Error(`第 ${lineNo} 行：多余的 '}'`)
          err.line = lineNo - 1
          throw err
        }
      }
    }

    if (nginxLineNeedsSemicolon(line) && !line.endsWith(';')) {
      const err = new Error(`第 ${lineNo} 行：指令须以分号结尾`)
      err.line = lineNo - 1
      throw err
    }
  }
  if (depth > 0) {
    throw new Error(`大括号未闭合（缺少 ${depth} 个 '}'）`)
  }
}
