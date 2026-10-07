/**
 * Lua 语法检查（前端侧，Lua 5.1 / OpenResty 方言）。
 *
 * 为什么是"保守检查"而不是完整解析器 ✗：浏览器里没有现成的 Lua 解析器依赖（不为此新增包 ✓），
 * 而**误报的代价是"正确配置存不进去"** ✗（真实踩到：`.conf` 被当成 nginx ⇒ redis 配置被卡住 ✗）。
 * 所以这里只报**明确错误**（未闭合的字符串/长括号/括号、多余的 end/until、EOF 缺 end），
 * 遇到看不懂的写法一律放过 ✓ —— **权威校验在后端** ✓（`deploy_config/luavalidate.go` 用真正的
 * Lua 5.1 解析器 `gopher-lua/parse` 只解析不执行 ✓），前端这层的作用是"边写边给波浪线"✓。
 *
 * 手写扫描必须处理的 Lua 语法（否则必然误报 ✓）：
 *   · 块收尾有 5 类用 `end`（function / if / do / for / while ✓），`repeat` 用 `until` ✓；
 *   · `for … do` / `while … do` 里的 `do` **不再额外计一个 end** ✓；
 *   · 长字符串 `[[…]]` / `[==[…]==]`、长注释 `--[[…]]` 里可以塞任意 `end` / `}` ✓；
 *   · 短字符串里的 `--`、`}`、`end` 都不是语法 ✓。
 */

const KEYWORDS = new Set([
  'and', 'break', 'do', 'else', 'elseif', 'end', 'false', 'for', 'function',
  'goto', 'if', 'in', 'local', 'nil', 'not', 'or', 'repeat', 'return', 'then',
  'true', 'until', 'while',
])

/** 长括号定界符长度：`[[` ⇒ 0，`[==[` ⇒ 2；不是长括号返回 -1 */
function longBracketLevel(text, i) {
  if (text[i] !== '[') return -1
  let j = i + 1
  let level = 0
  while (text[j] === '=') {
    level += 1
    j += 1
  }
  return text[j] === '[' ? level : -1
}

function longBracketClose(level) {
  return `]${'='.repeat(level)}]`
}

/** 是不是标识符字符（用于判断 `end` 是不是独立关键字） */
const isIdentChar = (ch) => /[A-Za-z0-9_]/.test(ch)

/** @throws {Error} */
function fail(message, line) {
  const err = new Error(`第 ${line} 行：${message}`)
  err.line = line - 1
  throw err
}

/**
 * 基础 Lua 语法校验。
 * @param {string} text
 * @throws {Error}
 */
export function validateLuaConfig(text) {
  const raw = String(text || '')
  if (!raw.trim()) {
    throw new Error('Lua 配置不能为空')
  }

  const src = raw
  const len = src.length
  let i = 0
  let line = 1
  // 块计数：`endCount` 由 function/if/do/for/while 累加，`repeatCount` 只由 repeat 累加
  let endCount = 0
  let repeatCount = 0
  // `for … do` / `while … do` 的 `do` 不再计一个 end：置位后由下一个 `do` 消费
  let pendingDo = false
  const brackets = [] // { ch, line }

  const advanceLine = (count) => {
    line += count
  }

  while (i < len) {
    const ch = src[i]
    const next = src[i + 1]

    // ---- 换行 ----
    if (ch === '\n') {
      advanceLine(1)
      i += 1
      continue
    }
    if (ch === ' ' || ch === '\t' || ch === '\r' || ch === '\f' || ch === '\v') {
      i += 1
      continue
    }

    // ---- 注释：`--…` 行注释 / `--[[…]]` 长注释 ----
    if (ch === '-' && next === '-') {
      const level = longBracketLevel(src, i + 2)
      if (level >= 0) {
        const close = longBracketClose(level)
        const end = src.indexOf(close, i + 4 + level)
        if (end < 0) {
          fail('长注释未闭合（`--[[` 缺少配对的 `]]`）', line)
        }
        advanceLine(src.slice(i, end).split('\n').length - 1)
        i = end + close.length
        continue
      }
      const nl = src.indexOf('\n', i)
      i = nl < 0 ? len : nl
      continue
    }

    // ---- 字符串：短字符串 / 长字符串 ----
    if (ch === '"' || ch === "'") {
      let j = i + 1
      let closed = false
      while (j < len) {
        const c = src[j]
        if (c === '\\') {
          // `\` + 换行是合法续行
          if (src[j + 1] === '\n') advanceLine(1)
          j += 2
          continue
        }
        if (c === '\n') break // Lua 短字符串不能跨裸换行
        if (c === ch) {
          closed = true
          j += 1
          break
        }
        j += 1
      }
      if (!closed) {
        fail('字符串未闭合', line)
      }
      i = j
      continue
    }

    if (ch === '[') {
      const level = longBracketLevel(src, i)
      if (level >= 0) {
        const close = longBracketClose(level)
        const end = src.indexOf(close, i + 2 + level)
        if (end < 0) {
          fail('长字符串未闭合（`[[` 缺少配对的 `]]`）', line)
        }
        advanceLine(src.slice(i, end).split('\n').length - 1)
        i = end + close.length
        continue
      }
    }

    // ---- 括号配对 ----
    if (ch === '(' || ch === '[' || ch === '{') {
      brackets.push({ ch, line })
      i += 1
      continue
    }
    if (ch === ')' || ch === ']' || ch === '}') {
      const open = brackets.pop()
      const expect = { ')': '(', ']': '[', '}': '{' }[ch]
      if (!open || open.ch !== expect) {
        fail(`多余的 '${ch}'`, line)
      }
      i += 1
      continue
    }

    // ---- 标识符 / 关键字 ----
    if (isIdentChar(ch) && !/^\d/.test(ch)) {
      let j = i
      while (j < len && isIdentChar(src[j])) j += 1
      const word = src.slice(i, j)
      i = j
      if (!KEYWORDS.has(word)) continue

      switch (word) {
        case 'function':
        case 'if':
        case 'for':
        case 'while':
          endCount += 1
          // `for … do` / `while … do` 的 do 不再计一次
          if (word === 'for' || word === 'while') pendingDo = true
          break
        case 'do':
          if (pendingDo) pendingDo = false
          else endCount += 1
          break
        case 'repeat':
          repeatCount += 1
          break
        case 'end':
          endCount -= 1
          if (endCount < 0) fail("多余的 'end'", line)
          break
        case 'until':
          repeatCount -= 1
          if (repeatCount < 0) fail("多余的 'until'（没有配对的 repeat）", line)
          break
        default:
          break // then/else/elseif/local/… 不影响块计数
      }
      continue
    }

    // ---- 数字与其他字符（`;`、运算符、`:`…）不影响结构 ----
    i += 1
  }

  if (brackets.length) {
    const first = brackets[0]
    fail(`'${first.ch}' 未闭合`, first.line)
  }
  if (endCount > 0) {
    fail(`语句未写完：缺少 ${endCount} 个 'end'`, line)
  }
  if (repeatCount > 0) {
    fail(`'repeat' 缺少配对的 'until'`, line)
  }
}
