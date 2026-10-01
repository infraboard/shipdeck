/** Web 端执行审批：发起页按审批单暂存原请求，批准后再点一次重放。 */

const REPLAY_KEY = 'shipdeck.executionApproval.replay'
const REPLAY_MAP_KEY = 'shipdeck.executionApproval.replays'
const ticketKey = (approvalId) => `shipdeck.executionApproval.ticket:${approvalId}`

function safeParse(raw) {
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

function normalizeEntry(entry) {
  if (!entry?.approvalId || !entry?.url) return null
  return {
    approvalId: String(entry.approvalId),
    method: String(entry.method || 'POST').toUpperCase(),
    url: String(entry.url),
    body: entry.body && typeof entry.body === 'object' ? entry.body : {},
    returnRoute: entry.returnRoute || null,
    label: entry.label || '',
    actionKey: entry.actionKey || '',
    scopeKey: entry.scopeKey || '',
    phase: entry.phase || 'pending',
    createdAt: Number(entry.createdAt) || Date.now(),
  }
}

function readMap() {
  const map = {}
  try {
    const parsed = safeParse(sessionStorage.getItem(REPLAY_MAP_KEY))
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      for (const value of Object.values(parsed)) {
        const entry = normalizeEntry(value)
        if (entry) map[entry.approvalId] = entry
      }
    }
  } catch {
    /* private mode */
  }
  try {
    const legacy = normalizeEntry(safeParse(sessionStorage.getItem(REPLAY_KEY)))
    if (legacy && !map[legacy.approvalId]) map[legacy.approvalId] = legacy
  } catch {
    /* ignore */
  }
  return map
}

function latestOf(map) {
  const rows = Object.values(map)
  if (!rows.length) return null
  rows.sort((a, b) => b.createdAt - a.createdAt)
  return rows[0]
}

function writeMap(map) {
  try {
    sessionStorage.setItem(REPLAY_MAP_KEY, JSON.stringify(map))
    const latest = latestOf(map)
    if (latest) sessionStorage.setItem(REPLAY_KEY, JSON.stringify(latest))
    else sessionStorage.removeItem(REPLAY_KEY)
  } catch {
    /* private mode / quota */
  }
}

/**
 * @param {{
 *   approvalId: string|number,
 *   method: string,
 *   url: string,
 *   body: object,
 *   returnRoute?: { name?: string, params?: object, query?: object, path?: string },
 *   label?: string,
 *   actionKey?: string,
 *   scopeKey?: string,
 *   phase?: string,
 *   createdAt?: number,
 * }} entry
 */
export function stashExecutionReplay(entry) {
  const payload = normalizeEntry(entry)
  if (!payload) return
  const map = readMap()
  const prev = map[payload.approvalId]
  if (prev?.createdAt && !entry?.createdAt) payload.createdAt = prev.createdAt
  map[payload.approvalId] = payload
  writeMap(map)
}

export function readExecutionReplay() {
  return latestOf(readMap())
}

export function readExecutionReplayById(approvalId) {
  if (approvalId == null || approvalId === '') return null
  return readMap()[String(approvalId)] || null
}

export function listExecutionReplays() {
  return Object.values(readMap()).sort((a, b) => b.createdAt - a.createdAt)
}

export function clearExecutionReplay(approvalId) {
  try {
    if (approvalId == null || approvalId === '') {
      sessionStorage.removeItem(REPLAY_KEY)
      sessionStorage.removeItem(REPLAY_MAP_KEY)
      return
    }
    const map = readMap()
    delete map[String(approvalId)]
    writeMap(map)
  } catch {
    /* ignore */
  }
}

export function stashApprovalTicket(approvalId, headerValue) {
  if (approvalId == null || !headerValue) return
  try {
    sessionStorage.setItem(ticketKey(approvalId), String(headerValue))
  } catch {
    /* ignore */
  }
}

export function readApprovalTicket(approvalId) {
  if (approvalId == null) return ''
  try {
    return sessionStorage.getItem(ticketKey(approvalId)) || ''
  } catch {
    return ''
  }
}

export function clearApprovalTicket(approvalId) {
  if (approvalId == null) return
  try {
    sessionStorage.removeItem(ticketKey(approvalId))
  } catch {
    /* ignore */
  }
}

export function replayMatchesApproval(replay, approvalId) {
  if (!replay || approvalId == null) return false
  return String(replay.approvalId) === String(approvalId)
}

/** 用已批 ticket 重放暂存请求；成功后清掉这一条 stash。 */
export async function executeStashedReplay(client, { approvalId, headerValue } = {}) {
  const replay = approvalId != null ? readExecutionReplayById(approvalId) : readExecutionReplay()
  const id = approvalId ?? replay?.approvalId
  const header = headerValue || readApprovalTicket(id)
  if (!replay || !replayMatchesApproval(replay, id) || !header) {
    const err = new Error('没有可重放的已批请求，请回到原页面重新发起')
    err.code = 'REPLAY_MISSING'
    throw err
  }
  const method = String(replay.method || 'POST').toLowerCase()
  const config = {
    headers: { 'X-Execution-Approval': header },
    skipErrorMessage: true,
  }
  let out
  if (method === 'get') {
    out = await client.get(replay.url, { ...config, params: replay.body })
  } else if (method === 'put') {
    out = await client.put(replay.url, replay.body, config)
  } else if (method === 'patch') {
    out = await client.patch(replay.url, replay.body, config)
  } else if (method === 'delete') {
    out = await client.delete(replay.url, { ...config, data: replay.body })
  } else {
    out = await client.post(replay.url, replay.body, config)
  }
  clearApprovalTicket(id)
  clearExecutionReplay(id)
  return { out, replay }
}
