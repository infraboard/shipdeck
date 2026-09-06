import { onUnmounted, ref, unref, watch } from 'vue'
import token from '@/stores/token'
import { isPipelineRunning } from '@/utils/pipelineTask'
import { pipelineTaskEventsUrl, readSSEStream } from '@/utils/sse'

const RECONNECT_MS = 3000

/**
 * 流水线运行详情 SSE 订阅（替代 running 态轮询）。
 */
export function usePipelineRunStream(runIdRef, options = {}) {
  const streaming = ref(false)
  let abortController = null
  let reconnectTimer = null
  let stopped = false

  const clearReconnect = () => {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  const stop = () => {
    stopped = true
    clearReconnect()
    abortController?.abort()
    abortController = null
    streaming.value = false
  }

  const scheduleReconnect = (runId) => {
    if (stopped || !runId) return
    clearReconnect()
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      if (!stopped) start()
    }, RECONNECT_MS)
  }

  const consumeStream = async (runId) => {
    const accessToken = token.value?.access_token
    if (!accessToken) {
      options.onError?.(new Error('未登录'))
      return
    }

    abortController = new AbortController()
    streaming.value = true

    let lastDetail = null

    const url = pipelineTaskEventsUrl(runId, {
      with_template_name: true,
      ...(unref(options.query) || {}),
    })

    try {
      await readSSEStream(url, {
        accessToken,
        signal: abortController.signal,
        onEvent: (event, data) => {
          if (event === 'snapshot') {
            try {
              lastDetail = JSON.parse(data)
              options.onSnapshot?.(lastDetail)
            } catch {
              /* ignore */
            }
            return
          }
          if (event === 'done') {
            try {
              const payload = JSON.parse(data)
              if (lastDetail) {
                if (payload?.status) lastDetail = { ...lastDetail, status: payload.status }
                options.onDone?.(lastDetail, String(payload?.status || lastDetail?.status || ''))
              }
            } catch {
              if (lastDetail) options.onDone?.(lastDetail, String(lastDetail?.status || ''))
            }
          }
        },
      })
    } catch (err) {
      if (err?.name === 'AbortError') return
      options.onError?.(err instanceof Error ? err : new Error(String(err?.message || err)))
    } finally {
      streaming.value = false
      if (!stopped && lastDetail && isPipelineRunning(lastDetail.status)) {
        scheduleReconnect(runId)
      }
    }
  }

  const start = () => {
    const runId = String(unref(runIdRef) || '').trim()
    const enabled = options.enabled == null ? true : unref(options.enabled)
    if (!runId || !enabled) {
      stop()
      return
    }
    stopped = false
    clearReconnect()
    abortController?.abort()
    consumeStream(runId)
  }

  watch(
    () => [String(unref(runIdRef) || ''), options.enabled == null ? true : unref(options.enabled)],
    () => start(),
    { immediate: true },
  )

  onUnmounted(stop)

  return { streaming, start, stop }
}
