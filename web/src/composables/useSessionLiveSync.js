/**
 * 发布会话「现场」自动同步：子部署进度 + 单元 Ready/Desired（蓝绿含权重）。
 * 手动「立即同步 / 同步运行态」仅作兜底；正常观察期由本 composable 轮询 ACTION sync_live。
 */
import { computed, onUnmounted, ref, watch } from 'vue'
import API from '@/api'
import { sessionNeedsLiveSync } from '@/utils/sessionLiveSync'

export { sessionNeedsLiveSync, unitReplicasSettled } from '@/utils/sessionLiveSync'

export const SESSION_LIVE_POLL_MS = 5000

/**
 * @param {object} opts
 * @param {() => string} opts.sessionId
 * @param {import('vue').Ref} opts.session
 * @param {import('vue').Ref} opts.deployRows
 * @param {import('vue').Ref} opts.laneUnits
 * @param {(args?: { quiet?: boolean }) => Promise<void>} opts.reloadSession
 * @param {number} [opts.intervalMs]
 */
export function useSessionLiveSync({
  sessionId,
  session,
  deployRows,
  laneUnits,
  reloadSession,
  intervalMs = SESSION_LIVE_POLL_MS,
}) {
  const liveSyncing = ref(false)
  let timer = null
  let inFlight = false

  const needsSync = computed(() =>
    sessionNeedsLiveSync({
      session: session?.value,
      deployRows: deployRows?.value,
      laneUnits: laneUnits?.value,
    }),
  )

  const pageVisible = () =>
    typeof document === 'undefined' || document.visibilityState !== 'hidden'

  const stop = () => {
    if (!timer) return
    clearInterval(timer)
    timer = null
  }

  const tick = async () => {
    if (inFlight || !needsSync.value || !pageVisible()) {
      if (!needsSync.value) stop()
      return
    }
    const sid = typeof sessionId === 'function' ? sessionId() : sessionId?.value
    if (!sid) return
    inFlight = true
    liveSyncing.value = true
    try {
      const out = await API.mdeploy.ReleaseSessionAction(
        sid,
        { action: 'sync_live' },
        { skipErrorMessage: true },
      )
      if (out?.session) {
        session.value = out.session
      }
      if (typeof reloadSession === 'function') {
        await reloadSession({ quiet: true })
      }
    } catch {
      /* 下一轮再试；手动同步仍可用 */
    } finally {
      inFlight = false
      liveSyncing.value = false
      if (!needsSync.value) stop()
    }
  }

  const start = () => {
    if (timer || !needsSync.value || !pageVisible()) return
    timer = setInterval(tick, intervalMs)
    tick()
  }

  const onVisibility = () => {
    if (pageVisible()) {
      if (needsSync.value) start()
    } else {
      stop()
    }
  }

  watch(
    needsSync,
    (need) => {
      if (need) start()
      else stop()
    },
    { immediate: true },
  )

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', onVisibility)
  }

  onUnmounted(() => {
    stop()
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', onVisibility)
    }
  })

  return {
    needsLiveSync: needsSync,
    liveSyncing,
    startLiveSync: start,
    stopLiveSync: stop,
    tickLiveSync: tick,
  }
}
