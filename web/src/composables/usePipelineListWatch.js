import { computed, onUnmounted, ref, unref, watch } from 'vue'
import token from '@/stores/token'
import { isPipelineRunning } from '@/utils/pipelineTask'
import { pipelineListWatchUrl, readSSEStream } from '@/utils/sse'

const RECONNECT_MS = 3000

/**
 * 运行列表页 SSE：单连接订阅当前页所有 running/pending 记录。
 *
 * @param {import('vue').Ref<object[]>} listRef
 * @param {{ onPatch?: (item: object) => void }} options
 */
export function usePipelineListWatch(listRef, options = {}) {
  const streaming = ref(false)
  let abortController = null
  let reconnectTimer = null
  let stopped = false

  const runningIds = computed(() =>
    (unref(listRef) || [])
      .filter((item) => isPipelineRunning(item.status))
      .map((item) => String(item.id || '').trim())
      .filter(Boolean),
  )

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

  const scheduleReconnect = () => {
    if (stopped || !runningIds.value.length) return
    clearReconnect()
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      if (!stopped) start()
    }, RECONNECT_MS)
  }

  const consumeStream = async (ids) => {
    const url = pipelineListWatchUrl(ids)
    if (!url) return

    const accessToken = token.value?.access_token
    if (!accessToken) return

    abortController = new AbortController()
    streaming.value = true

    try {
      await readSSEStream(url, {
        accessToken,
        signal: abortController.signal,
        onEvent: (event, data) => {
          if (event === 'patch') {
            try {
              options.onPatch?.(JSON.parse(data))
            } catch {
              /* ignore */
            }
            return
          }
          if (event === 'done') {
            try {
              const payload = JSON.parse(data)
              if (payload?.id) {
                options.onPatch?.({ id: payload.id, status: payload.status })
              }
            } catch {
              /* ignore */
            }
          }
        },
      })
    } catch (err) {
      if (err?.name === 'AbortError') return
    } finally {
      streaming.value = false
      if (!stopped && runningIds.value.length) {
        scheduleReconnect()
      }
    }
  }

  const start = () => {
    const ids = runningIds.value
    if (!ids.length) {
      stop()
      return
    }
    stopped = false
    clearReconnect()
    abortController?.abort()
    consumeStream(ids)
  }

  watch(runningIds, (ids) => {
    if (!ids.length) {
      stop()
      return
    }
    start()
  })

  onUnmounted(stop)

  return { streaming, runningIds, start, stop }
}
