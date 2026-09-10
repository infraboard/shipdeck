import { storeToRefs } from 'pinia'
import { useAuthzStore } from '@/stores/authz'

/**
 * 当前空间待处理的高危 API 执行审批数（可管服务账号者可见）。
 */
export function usePendingExecutionApprovals() {
  const authz = useAuthzStore()
  const { pendingExecutionCount: count } = storeToRefs(authz)

  return {
    count,
    refresh: () => authz.refreshPendingExecution(),
    canReview: () => authz.canReviewExecution(),
  }
}
