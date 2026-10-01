import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import client from '@/api/client'
import { executionApprovalFromAxiosError } from '@/utils/executionApproval'
import { holdCopy } from '@/utils/executionApprovalHold'
import {
  clearExecutionReplay,
  executeStashedReplay,
  listExecutionReplays,
  readApprovalTicket,
  readExecutionReplayById,
  stashApprovalTicket,
  stashExecutionReplay,
} from '@/utils/executionApprovalReplay'
import { goCurrentNamespaceExecutionApprovals } from '@/utils/namespaceNav'

function headerFromClaim(claimed) {
  if (!claimed) return ''
  if (claimed.header_value) return String(claimed.header_value)
  if (claimed.id != null && claimed.ticket) return `${claimed.id}:${claimed.ticket}`
  return ''
}

/**
 * 发起页上的一条执行审批：暂存原请求、轮询结果、批准后再点一次重放。
 * @param {{ scopeKey?: string|(() => string), match?: (replay: object) => boolean, onExecuted?: (replay?: object) => Promise<void>|void }} options
 */
export function useExecutionApprovalHold(options = {}) {
  const route = useRoute()
  const router = useRouter()
  const holds = ref([])
  const executing = ref(false)
  const abandoning = ref(false)
  const refreshing = ref(false)
  let timer = null

  const scopeValue = () => {
    const key = options.scopeKey
    return typeof key === 'function' ? key() : key || ''
  }

  function matches(replay) {
    if (typeof options.match === 'function') return options.match(replay)
    const key = scopeValue()
    if (!key) return false
    return replay?.scopeKey === key
  }

  function syncFromStorage() {
    holds.value = listExecutionReplays()
      .filter((replay) => matches(replay))
      .map((replay) => {
        const phase =
          replay.phase && replay.phase !== 'pending'
            ? replay.phase
            : readApprovalTicket(replay.approvalId)
              ? 'approved'
              : 'pending'
        const copy = holdCopy(phase, replay.label)
        return {
          approvalId: replay.approvalId,
          phase,
          label: replay.label || '',
          actionKey: replay.actionKey || '',
          title: copy.title,
          message: copy.message,
        }
      })
  }

  const visible = computed(() => {
    return (
      holds.value.find((item) => item.phase === 'pending' || item.phase === 'approved') ||
      holds.value.find((item) => item.phase === 'rejected' || item.phase === 'expired' || item.phase === 'abandoned') ||
      null
    )
  })

  function blockReason(actionKey) {
    const hit = holds.value.find(
      (item) =>
        item.actionKey === actionKey && (item.phase === 'pending' || item.phase === 'approved'),
    )
    if (!hit) return ''
    return holdCopy(hit.phase, hit.label).block
  }

  function capture(error, entry) {
    const pending = executionApprovalFromAxiosError(error)
    if (!pending?.approval_id) return false
    stashExecutionReplay({
      approvalId: pending.approval_id,
      method: entry?.method || 'POST',
      url: entry?.url,
      body: entry?.body || {},
      label: entry?.label || '',
      actionKey: entry?.actionKey || '',
      scopeKey: entry?.scopeKey || scopeValue(),
      phase: 'pending',
      returnRoute: entry?.returnRoute || {
        name: route.name,
        params: { ...route.params },
        query: { ...route.query },
      },
    })
    syncFromStorage()
    return true
  }

  function persistPhase(approvalId, phase) {
    const replay = readExecutionReplayById(approvalId)
    if (!replay) return
    stashExecutionReplay({ ...replay, phase })
  }

  async function applyStatus(hold, status) {
    if (status === 'approved') {
      if (!readApprovalTicket(hold.approvalId)) {
        const claimed = await API.mcenter.ClaimExecutionApproval(hold.approvalId, {
          skipErrorMessage: true,
        })
        const header = headerFromClaim(claimed)
        if (header) stashApprovalTicket(hold.approvalId, header)
      }
      if ((readExecutionReplayById(hold.approvalId)?.phase || 'pending') !== 'approved') {
        persistPhase(hold.approvalId, 'approved')
        return 'approved'
      }
      persistPhase(hold.approvalId, 'approved')
      return ''
    }
    if (status === 'rejected' || status === 'expired' || status === 'abandoned') {
      const prev = readExecutionReplayById(hold.approvalId)?.phase || 'pending'
      persistPhase(hold.approvalId, status)
      return prev === status ? '' : status
    }
    if (status === 'consumed') {
      clearExecutionReplay(hold.approvalId)
      clearApprovalTicket(hold.approvalId)
      if (!executing.value && options.onExecuted) {
        Message.success(`「${hold.label || '该操作'}」已执行`)
        await options.onExecuted()
      }
      return 'consumed'
    }
    return ''
  }

  async function refresh() {
    const snapshot = holds.value.filter((item) => item.phase === 'pending' || item.phase === 'approved')
    const announced = []
    for (const hold of snapshot) {
      try {
        const data = await API.mcenter.ExecutionApprovalForActor(hold.approvalId, {
          skipErrorMessage: true,
        })
        const changed = await applyStatus(hold, String(data?.status || ''))
        if (changed === 'approved' || changed === 'rejected' || changed === 'expired' || changed === 'abandoned') {
          announced.push(changed)
        }
      } catch {
        /* 暂时读不到时保留本地审批条 */
      }
    }
    syncFromStorage()
    return announced
  }

  function announce(changed) {
    if (changed.includes('approved')) {
      Message.success('已批准。请在本页点「执行」或「放弃」。审批人不会替你执行。')
      return
    }
    if (changed.includes('abandoned')) {
      Message.info('已放弃，没有执行')
      return
    }
    if (changed.includes('rejected')) {
      Message.warning('审批已拒绝，没有执行')
      return
    }
    if (changed.includes('expired')) {
      Message.warning('审批已过期，没有执行')
    }
  }

  async function refreshNow() {
    if (refreshing.value) return
    refreshing.value = true
    const before = visible.value?.phase
    try {
      const changed = await refresh()
      if (changed.length) {
        announce(changed)
        return
      }
      if (before === 'pending') Message.info('仍在等待审批')
    } finally {
      refreshing.value = false
    }
  }

  async function execute() {
    const hold = visible.value
    if (!hold || hold.phase !== 'approved' || executing.value) return
    executing.value = true
    try {
      if (!readApprovalTicket(hold.approvalId)) {
        const claimed = await API.mcenter.ClaimExecutionApproval(hold.approvalId, {
          skipErrorMessage: true,
        })
        const header = headerFromClaim(claimed)
        if (header) stashApprovalTicket(hold.approvalId, header)
      }
      const { replay } = await executeStashedReplay(client, { approvalId: hold.approvalId })
      Message.success(`已执行：${replay?.label || '操作完成'}`)
      syncFromStorage()
      if (options.onExecuted) await options.onExecuted(replay)
    } catch (error) {
      Message.error(error?.message || error?.response?.data?.message || '执行失败')
    } finally {
      executing.value = false
    }
  }

  async function abandon() {
    const hold = visible.value
    if (!hold || hold.phase !== 'approved' || executing.value || abandoning.value) return
    abandoning.value = true
    try {
      await API.mcenter.AbandonExecutionApproval(hold.approvalId, { skipErrorMessage: true })
      clearExecutionReplay(hold.approvalId)
      clearApprovalTicket(hold.approvalId)
      Message.info(`已放弃「${hold.label || '该操作'}」，没有执行`)
      syncFromStorage()
    } catch (error) {
      Message.error(error?.message || error?.response?.data?.message || '放弃失败')
    } finally {
      abandoning.value = false
    }
  }

  function dismiss() {
    const hold = visible.value
    if (!hold) return
    if (hold.phase !== 'rejected' && hold.phase !== 'expired' && hold.phase !== 'abandoned') return
    clearExecutionReplay(hold.approvalId)
    clearApprovalTicket(hold.approvalId)
    syncFromStorage()
  }

  async function openApproval() {
    const id = visible.value?.approvalId
    try {
      await goCurrentNamespaceExecutionApprovals(router, {
        status: 'pending',
        ...(id ? { focus: String(id) } : {}),
      })
    } catch (error) {
      Message.error(error?.message || '打不开执行审批')
    }
  }

  onMounted(() => {
    syncFromStorage()
    refresh().then((changed) => {
      if (changed?.length) announce(changed)
    })
    timer = setInterval(() => {
      refresh().then((changed) => {
        if (changed?.length) announce(changed)
      })
    }, 5000)
  })

  onUnmounted(() => {
    if (timer) clearInterval(timer)
  })

  return reactive({
    holds,
    visible,
    executing,
    abandoning,
    refreshing,
    blockReason,
    capture,
    execute,
    abandon,
    dismiss,
    openApproval,
    refreshNow,
  })
}
