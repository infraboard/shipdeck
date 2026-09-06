import { onUnmounted, ref, unref, watch } from 'vue'
import token from '@/stores/token'
import { readSSEStream, taskLogEventsUrl } from '@/utils/sse'

const RECONNECT_MS = 3000

import { isTaskActiveStatus } from '@/utils/pipelineRunDag'

const isRunningStatus = (status) => isTaskActiveStatus(status)

/**
 * 任务日志 SSE 订阅（替代 PipelineStepLogPanel 轮询）。
 *
 * @param {import('vue').MaybeRefOrGetter<string>} taskIdRef
 * @param {{
 *   enabled?: import('vue').MaybeRefOrGetter<boolean>,
 *   onSnapshot?: (payload: { items: object[], total: number, upload_done: boolean }) => void,
 *   onAppend?: (item: object) => void,
 *   onDone?: () => void,
 *   onError?: (error: Error) => void,
 * }} options
 */
export function useTaskLogStream(taskIdRef, options = {}) {
  const streaming = ref(false)
  const uploadDone = ref(false)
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

  const scheduleReconnect = (taskId) => {
    if (stopped || !taskId || uploadDone.value) return
    clearReconnect()
    reconnectTimer = window.setTimeout(() => {
      reconnectTimer = null
      if (!stopped) start()
    }, RECONNECT_MS)
  }

  const consumeStream = async (taskId) => {
    const accessToken = token.value?.access_token
    if (!accessToken) {
      options.onError?.(new Error('未登录'))
      return
    }

    abortController = new AbortController()
    streaming.value = true

    try {
      await readSSEStream(taskLogEventsUrl(taskId), {
        accessToken,
        signal: abortController.signal,
        onEvent: (event, data) => {
          if (event === 'snapshot') {
            try {
              const payload = JSON.parse(data)
              uploadDone.value = !!payload?.upload_done
              options.onSnapshot?.(payload)
            } catch {
              /* ignore */
            }
            return
          }
          if (event === 'append') {
            try {
              options.onAppend?.(JSON.parse(data))
            } catch {
              /* ignore */
            }
            return
          }
          if (event === 'done') {
            uploadDone.value = true
            options.onDone?.()
          }
        },
      })
    } catch (err) {
      if (err?.name === 'AbortError') return
      options.onError?.(err instanceof Error ? err : new Error(String(err?.message || err)))
    } finally {
      streaming.value = false
      if (!stopped && !uploadDone.value) {
        scheduleReconnect(taskId)
      }
    }
  }

  const start = () => {
    const taskId = String(unref(taskIdRef) || '').trim()
    const enabled = options.enabled == null ? true : unref(options.enabled)
    if (!taskId || !enabled) {
      stop()
      return
    }
    stopped = false
    uploadDone.value = false
    clearReconnect()
    abortController?.abort()
    consumeStream(taskId)
  }

  watch(
    () => [String(unref(taskIdRef) || ''), options.enabled == null ? true : unref(options.enabled)],
    () => start(),
    { immediate: true },
  )

  onUnmounted(stop)

  return { streaming, uploadDone, start, stop, isRunningStatus }
}

export { isRunningStatus }
