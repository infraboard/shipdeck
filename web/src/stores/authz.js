import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import API from '@/api'
import tokenStore from '@/stores/token'
import { ensurePermissionCatalog } from '@/utils/perm'

/**
 * 当前空间有效授权（与 GET /authz/me 对齐）。
 * 登录后 / 切空间后调用 load()。
 */
export const useAuthzStore = defineStore('authz', () => {
  const namespace = ref('')
  const roles = ref([])
  const roleDetails = ref([])
  const permissions = ref([])
  const uiActions = ref({})
  const menuTree = ref([])
  const isAdmin = ref(false)
  const isNamespaceOwner = ref(false)
  const canReviewAccessFlag = ref(false)
  const canCreateAccessFlag = ref(false)
  const loaded = ref(false)
  /** 当前空间待审批权限申请数（审批人可见） */
  const pendingAccessCount = ref(0)
  /** 当前空间待执行审批数（可管 SA 者可见） */
  const pendingExecutionCount = ref(0)

  const permSet = computed(() => new Set(permissions.value || []))

  function hasPerm(code) {
    if (!code) return true
    if (isAdmin.value) return true
    if (permSet.value.has('*')) return true
    if (permSet.value.has(code)) return true
    if (uiActions.value && uiActions.value[code]) return true
    return false
  }

  function hasAnyPerm(...codes) {
    return codes.some((c) => hasPerm(c))
  }

  /** 与后端 AccessRequest 审批人规则一致（含空间负责人） */
  function canReviewAccess() {
    if (canReviewAccessFlag.value || isAdmin.value || isNamespaceOwner.value) return true
    return hasAnyPerm('mcenter.access_request:review', 'mcenter.namespace:member_manage')
  }

  function canCreateAccessRequest() {
    if (canCreateAccessFlag.value || isAdmin.value) return true
    return hasPerm('mcenter.access_request:create')
  }

  function canReviewExecution() {
    if (isAdmin.value || isNamespaceOwner.value) return true
    return hasPerm('mcenter.service_account:manage')
  }

  async function refreshPendingExecution() {
    if (!loaded.value || !canReviewExecution()) {
      pendingExecutionCount.value = 0
      return 0
    }
    const ns = tokenStore.value?.namespace_name
    if (!ns) {
      pendingExecutionCount.value = 0
      return 0
    }
    try {
      const data = await API.mcenter.ExecutionApprovalList({
        status: 'pending',
        namespace: ns,
        page_number: 1,
        page_size: 1,
      })
      pendingExecutionCount.value = Number(data?.total || 0)
    } catch {
      pendingExecutionCount.value = 0
    }
    return pendingExecutionCount.value
  }

  async function refreshPendingAccess() {
    if (!loaded.value || !canReviewAccess()) {
      pendingAccessCount.value = 0
      return 0
    }
    const ns = tokenStore.value?.namespace_name
    if (!ns) {
      pendingAccessCount.value = 0
      return 0
    }
    try {
      const data = await API.mcenter.AccessRequestList({
        status: 'pending',
        namespace: ns,
        page_number: 1,
        page_size: 1,
      })
      pendingAccessCount.value = Number(data?.total || 0)
    } catch {
      pendingAccessCount.value = 0
    }
    return pendingAccessCount.value
  }

  async function load(ns) {
    const target = ns || tokenStore.value?.namespace_name || ''
    const [data] = await Promise.all([
      API.mcenter.AuthzMe(target ? { namespace: target } : undefined),
      ensurePermissionCatalog(),
    ])
    namespace.value = data?.namespace || target
    roles.value = data?.roles || []
    roleDetails.value = data?.role_details || []
    permissions.value = data?.permissions || []
    uiActions.value = data?.ui_actions || {}
    menuTree.value = data?.menu_tree || []
    isAdmin.value = !!data?.is_admin
    isNamespaceOwner.value = !!data?.is_namespace_owner
    canReviewAccessFlag.value = !!data?.can_review_access
    canCreateAccessFlag.value = !!data?.can_create_access_request
    loaded.value = true
    await Promise.all([refreshPendingAccess(), refreshPendingExecution()])
    return data
  }

  function reset() {
    namespace.value = ''
    roles.value = []
    roleDetails.value = []
    permissions.value = []
    uiActions.value = {}
    menuTree.value = []
    isAdmin.value = false
    isNamespaceOwner.value = false
    canReviewAccessFlag.value = false
    canCreateAccessFlag.value = false
    loaded.value = false
    pendingAccessCount.value = 0
    pendingExecutionCount.value = 0
  }

  return {
    namespace,
    roles,
    roleDetails,
    permissions,
    uiActions,
    menuTree,
    isAdmin,
    isNamespaceOwner,
    loaded,
    pendingAccessCount,
    pendingExecutionCount,
    hasPerm,
    hasAnyPerm,
    canReviewAccess,
    canCreateAccessRequest,
    canReviewExecution,
    refreshPendingAccess,
    refreshPendingExecution,
    load,
    reset,
  }
})
