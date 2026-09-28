/**
 * 从应用 repo_url + commit/分支 + 文件路径，生成 GitHub / GitLab / Gitee 等「浏览源码」链接。
 * 供 SAST / 增量覆盖抽屉「在仓库打开」使用。
 */

/**
 * @param {string} repoUrl
 * @returns {{ webBase: string, host: string, kind: 'github'|'gitlab'|'gitee'|'bitbucket'|'unknown' } | null}
 */
export function parseRepoWebBase(repoUrl) {
  const raw = String(repoUrl || '').trim()
  if (!raw) return null

  let host = ''
  let path = ''

  if (raw.startsWith('git@')) {
    const cut = raw.indexOf(':')
    if (cut < 0) return null
    host = raw.slice(4, cut)
    path = raw.slice(cut + 1)
  } else {
    try {
      const u = new URL(raw.includes('://') ? raw : `https://${raw}`)
      host = u.hostname
      path = (u.pathname || '').replace(/^\//, '')
    } catch {
      return null
    }
  }

  path = path.replace(/\.git$/i, '').replace(/^\/+|\/+$/g, '')
  if (!host || !path) return null

  const kind = detectScmKind(host)
  return {
    webBase: `https://${host}/${path}`,
    host,
    kind,
  }
}

/**
 * 报告里常带 CI 本地 file://，不能跳转；优先用能解析成网页的地址（应用 repo_url）。
 */
export function pickBrowsableRepoUrl(...candidates) {
  const urls = candidates.map((u) => String(u || '').trim()).filter(Boolean)
  for (const u of urls) {
    if (parseRepoWebBase(u)) return u
  }
  return urls[0] || ''
}

export function detectScmKind(host) {
  const h = String(host || '').toLowerCase()
  if (h === 'github.com' || h.endsWith('.github.com')) return 'github'
  if (h === 'gitlab.com' || h.includes('gitlab')) return 'gitlab'
  if (h === 'gitee.com' || h.endsWith('.gitee.com')) return 'gitee'
  if (h.includes('bitbucket')) return 'bitbucket'
  // 自建多数是 GitLab 风格
  return 'gitlab'
}

/**
 * 把 CI 容器绝对路径收成相对仓库根路径。
 * @param {string} filePath
 * @param {{ workspace?: string, servicePath?: string }} [opts]
 */
export function toRepoRelativePath(filePath, opts = {}) {
  let p = String(filePath || '').replace(/\\/g, '/').trim()
  if (!p) return ''
  p = p.replace(/^file:\/\//, '')

  const shared = p.match(/^\/?workspace\/shared\/[^/]+\/(.+)$/i)
  if (shared) {
    p = shared[1]
  } else {
    const ws = String(opts.workspace || '').replace(/\\/g, '/').replace(/\/+$/, '')
    const prefixes = [ws, '/workspace'].filter(Boolean)
    let stripped = false
    for (const pref of prefixes) {
      if (p === pref) {
        p = ''
        stripped = true
        break
      }
      if (p.startsWith(`${pref}/`)) {
        p = p.slice(pref.length + 1)
        stripped = true
        break
      }
    }
    if (!stripped && p.startsWith('/')) {
      const parts = p.split('/').filter(Boolean)
      const wi = parts.findIndex((x) => x.toLowerCase() === 'workspace')
      if (wi >= 0) {
        let rest = parts.slice(wi + 1)
        if (rest[0] === 'shared' && rest.length >= 2) rest = rest.slice(2)
        p = rest.join('/')
      } else {
        // 仍绝对：去掉前导 /，避免拼成错误 URL
        p = parts.join('/')
      }
    }
  }

  p = p.replace(/^\.\//, '').replace(/^\/+/, '')
  return p
}

/**
 * 拼上服务在仓库内的子路径（monorepo：workspace 挂在服务根时，报告路径不含 service.path）。
 */
export function joinServicePath(relPath, servicePath) {
  const sp = String(servicePath || '')
    .replace(/\\/g, '/')
    .replace(/^\/+|\/+$/g, '')
  let p = String(relPath || '')
    .replace(/\\/g, '/')
    .replace(/^\/+/, '')
  if (!sp || sp === '.') return p
  if (!p) return sp
  if (p === sp || p.startsWith(`${sp}/`)) return p
  return `${sp}/${p}`
}

/**
 * @param {{
 *   repoUrl?: string
 *   ref?: string
 *   path?: string
 *   line?: number
 *   lineEnd?: number
 *   workspace?: string
 *   servicePath?: string
 * }} opts
 * @returns {string} 空串表示无法生成
 */
export function buildSourceBrowseUrl(opts = {}) {
  const parsed = parseRepoWebBase(opts.repoUrl)
  if (!parsed) return ''
  const ref = String(opts.ref || '').trim()
  if (!ref) return ''

  let rel = toRepoRelativePath(opts.path, {
    workspace: opts.workspace,
    servicePath: opts.servicePath,
  })
  rel = joinServicePath(rel, opts.servicePath)
  if (!rel) {
    // 仅打开仓库该 commit 根目录（若有 servicePath 则进子目录）
    if (opts.servicePath) {
      const sub = joinServicePath('', opts.servicePath)
      if (sub) {
        return buildBlobOrTree(parsed, ref, sub, 0, 0, true)
      }
    }
    return buildTreeUrl(parsed, ref)
  }

  return buildBlobOrTree(parsed, ref, rel, opts.line, opts.lineEnd, false)
}

function buildBlobOrTree(parsed, ref, rel, line, lineEnd, forceTree) {
  const encPath = rel
    .split('/')
    .map((s) => encodeURIComponent(s))
    .join('/')
  const encRef = encodeURIComponent(ref).replace(/%2F/gi, '/')
  const ln = Number(line) > 0 ? Number(line) : 0
  const lnEnd = Number(lineEnd) > 0 ? Number(lineEnd) : 0

  if (forceTree) {
    switch (parsed.kind) {
      case 'gitlab':
        return `${parsed.webBase}/-/tree/${encRef}/${encPath}`
      case 'bitbucket':
        return `${parsed.webBase}/src/${encRef}/${encPath}`
      default:
        return `${parsed.webBase}/tree/${encRef}/${encPath}`
    }
  }

  let url = ''
  switch (parsed.kind) {
    case 'gitlab':
      url = `${parsed.webBase}/-/blob/${encRef}/${encPath}`
      if (ln) url += lnEnd && lnEnd !== ln ? `#L${ln}-${lnEnd}` : `#L${ln}`
      break
    case 'bitbucket':
      url = `${parsed.webBase}/src/${encRef}/${encPath}`
      if (ln) url += `#lines-${ln}`
      break
    case 'github':
    case 'gitee':
    default:
      url = `${parsed.webBase}/blob/${encRef}/${encPath}`
      if (ln) url += lnEnd && lnEnd !== ln ? `#L${ln}-L${lnEnd}` : `#L${ln}`
      break
  }
  return url
}

function buildTreeUrl(parsed, ref) {
  const encRef = encodeURIComponent(ref).replace(/%2F/gi, '/')
  switch (parsed.kind) {
    case 'gitlab':
      return `${parsed.webBase}/-/tree/${encRef}`
    case 'bitbucket':
      return `${parsed.webBase}/src/${encRef}/`
    default:
      return `${parsed.webBase}/tree/${encRef}`
  }
}

/**
 * 选跳转用的 ref：优先完整/短 SHA，其次分支名。
 */
export function pickBrowseRef({ gitSha, gitRef, repoBranch } = {}) {
  const sha = String(gitSha || '').trim()
  if (sha) return sha
  const ref = String(gitRef || '').trim()
  if (ref) return ref
  return String(repoBranch || '').trim()
}

/**
 * 一站式：给 UI 用的链接 + 展示用相对路径。
 */
export function resolveSourceLink({
  repoUrl,
  gitSha,
  gitRef,
  repoBranch,
  path,
  line,
  lineEnd,
  workspace,
  servicePath,
} = {}) {
  const ref = pickBrowseRef({ gitSha, gitRef, repoBranch })
  let relPath = toRepoRelativePath(path, { workspace, servicePath })
  relPath = joinServicePath(relPath, servicePath)
  const url = buildSourceBrowseUrl({
    repoUrl,
    ref,
    path: relPath,
    line,
    lineEnd,
    workspace,
    servicePath: '', // 已 join，避免二次拼接
  })
  return {
    url,
    ref,
    relPath: relPath || String(path || '').replace(/^\/+/, ''),
    canBrowse: Boolean(url),
  }
}

const GENERIC_LOC_RE =
  /(?:\/[\w.+@-]+)+\.[A-Za-z][\w.+-]*(?::\d+)?|(?:[\w.-]+\/)+[\w.-]+\.[A-Za-z][\w.+-]*(?::\d+)?/g

function parseLocToken(raw) {
  const token = String(raw || '')
  const colon = token.lastIndexOf(':')
  if (colon > 0 && /^\d+$/.test(token.slice(colon + 1))) {
    return { path: token.slice(0, colon), line: Number(token.slice(colon + 1)) }
  }
  return { path: token, line: 0 }
}

/**
 * 把文案里的 file[:line] 拆成文本 / 源码位置片段，供抽屉内联成可跳转链接。
 * @param {string} text
 * @param {{ path?: string, line?: number }} [known]
 * @returns {{ type: 'text'|'loc', text?: string, path?: string, line?: number }[]}
 */
export function splitTextSourceLocs(text, known = {}) {
  const s = String(text || '')
  if (!s) return []

  const hits = []
  const addHit = (start, end, path, line) => {
    if (start < 0 || end <= start || !path) return
    for (const h of hits) {
      if (!(end <= h.start || start >= h.end)) return
    }
    hits.push({ start, end, path, line: Number(line) || 0 })
  }

  const knownPath = String(known.path || '').trim()
  if (knownPath) {
    const knownLine = Number(known.line) || 0
    const needles = knownLine > 0 ? [`${knownPath}:${knownLine}`, knownPath] : [knownPath]
    for (const needle of needles) {
      let from = 0
      while (from < s.length) {
        const i = s.indexOf(needle, from)
        if (i < 0) break
        let line = knownLine
        let end = i + needle.length
        if (!needle.includes(':') && s[end] === ':') {
          const m = s.slice(end + 1).match(/^\d+/)
          if (m) {
            line = Number(m[0])
            end += 1 + m[0].length
          }
        }
        addHit(i, end, knownPath, line)
        from = end
      }
    }
  }

  GENERIC_LOC_RE.lastIndex = 0
  let m
  while ((m = GENERIC_LOC_RE.exec(s))) {
    const lead = s.slice(Math.max(0, m.index - 8), m.index)
    if (/https?:$/i.test(lead) || lead.endsWith('://')) continue
    const parsed = parseLocToken(m[0])
    addHit(m.index, m.index + m[0].length, parsed.path, parsed.line)
  }

  hits.sort((a, b) => a.start - b.start)
  const parts = []
  let cur = 0
  for (const h of hits) {
    if (h.start > cur) parts.push({ type: 'text', text: s.slice(cur, h.start) })
    parts.push({ type: 'loc', path: h.path, line: h.line })
    cur = h.end
  }
  if (cur < s.length) parts.push({ type: 'text', text: s.slice(cur) })
  if (!parts.length) parts.push({ type: 'text', text: s })
  return parts
}
