/**
 * 解析 SSE 文本块（event + data）。
 * @param {string} chunk
 * @returns {{ event: string, data: string }[]}
 */
export function parseSSEChunk(chunk) {
  const events = []
  const blocks = String(chunk || '').split('\n\n')
  blocks.forEach((block) => {
    const lines = block.split('\n').filter((line) => line && !line.startsWith(':'))
    if (!lines.length) return
    let event = 'message'
    const dataLines = []
    lines.forEach((line) => {
      if (line.startsWith('event:')) {
        event = line.slice(6).trim()
      } else if (line.startsWith('data:')) {
        dataLines.push(line.slice(5).trim())
      }
    })
    if (dataLines.length) {
      events.push({ event, data: dataLines.join('\n') })
    }
  })
  return events
}

/** 流水线运行列表批量 SSE URL */
export function pipelineListWatchUrl(ids = []) {
  const unique = [...new Set((ids || []).map((id) => String(id || '').trim()).filter(Boolean))]
  if (!unique.length) return ''
  const qs = new URLSearchParams({ ids: unique.join(',') })
  return `/api/devops-server/v1/pipeline_task/watch?${qs.toString()}`
}

/** 流水线运行详情 SSE URL */
export function pipelineTaskEventsUrl(id, params = {}) {
  const qs = new URLSearchParams()
  Object.entries(params || {}).forEach(([key, value]) => {
    if (value != null && value !== '') qs.set(key, String(value))
  })
  const query = qs.toString()
  return `/api/devops-server/v1/pipeline_task/${encodeURIComponent(String(id || ''))}/events${query ? `?${query}` : ''}`
}

/** 任务步骤日志 SSE URL */
export function taskLogEventsUrl(taskId) {
  return `/api/devops-server/v1/task_log/tasks/${encodeURIComponent(String(taskId || ''))}/events`
}

/**
 * 基于 fetch 读取 SSE 流（支持 Authorization）。
 */
export async function readSSEStream(url, { accessToken, signal, onEvent }) {
  const resp = await fetch(url, {
    method: 'GET',
    headers: {
      Authorization: `Bearer ${accessToken}`,
      Accept: 'text/event-stream',
    },
    signal,
  })
  if (!resp.ok) {
    let message = `SSE 连接失败 (${resp.status})`
    try {
      const body = await resp.json()
      message = body?.message || message
    } catch {
      /* ignore */
    }
    throw new Error(message)
  }

  const reader = resp.body?.getReader()
  if (!reader) throw new Error('浏览器不支持流式响应')

  const decoder = new TextDecoder()
  let buffer = ''
  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const lastSep = buffer.lastIndexOf('\n\n')
    if (lastSep < 0) continue
    const chunk = buffer.slice(0, lastSep + 2)
    buffer = buffer.slice(lastSep + 2)
    parseSSEChunk(chunk).forEach(({ event, data }) => onEvent?.(event, data))
  }
}
