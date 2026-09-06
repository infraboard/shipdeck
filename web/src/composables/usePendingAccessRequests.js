import { storeToRefs } from 'pinia'
import { useAuthzStore } from '@/stores/authz'

/**
 * 当前空间待审批的权限申请数（审批人可见；数据挂在 authz store）。
 */
export function usePendingAccessRequests() {
  const authz = useAuthzStore()
  const { pendingAccessCount: count } = storeToRefs(authz)

  return {
    count,
    refresh: () => authz.refreshPendingAccess(),
    canReview: () => authz.canReviewAccess(),
  }
}
