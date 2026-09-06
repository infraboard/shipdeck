<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">我的申请</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看你在各项目空间提交的角色申请与审批进度（跨空间汇总，不受当前工作空间影响）。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction v-if="canCreateApply" code="mcenter.access_request:create">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="openCreate()">
              <template #icon><icon-plus /></template>
              提交申请
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <a-alert
          v-if="mineStatusBanner"
          class="mine-status-banner"
          :type="mineStatusBanner.type"
          :title="mineStatusBanner.title"
          show-icon
        >
          {{ mineStatusBanner.desc }}
          <template v-if="mineStatusBanner.showRefresh" #action>
            <a-button type="text" size="small" :loading="authzRefreshing" @click="refreshMyAuthz">
              刷新我的权限
            </a-button>
          </template>
        </a-alert>

        <div class="status-chips">
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': !filterNamespace }"
            @click="setNamespaceFilter(undefined)"
          >
            全部空间
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="ns in namespaceFilterOptions"
            :key="ns.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterNamespace === ns.value }"
            @click="setNamespaceFilter(ns.value)"
          >
            {{ ns.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-select
            v-model="filterStatus"
            placeholder="全部状态"
            allow-clear
            style="width: 140px"
            @change="reload"
          >
            <a-option
              v-for="s in statusFilterOptions"
              :key="s.value"
              :value="s.value"
            >
              {{ s.label }}
            </a-option>
          </a-select>
        </div>

        <a-table
          row-key="id"
          :loading="loading"
          :data="items"
          :pagination="pagination"
          @page-change="onPageChange"
        >
          <template #empty>
            <a-empty :description="emptyDesc">
              <PermAction v-if="canCreateApply" code="mcenter.access_request:create">
                <template #default="{ disabled }">
                  <a-button type="primary" :disabled="disabled" @click="openCreate()">
                    提交权限申请
                  </a-button>
                </template>
              </PermAction>
            </a-empty>
          </template>
          <template #columns>
            <a-table-column title="空间" :width="140">
              <template #cell="{ record }">
                {{
                  !record.namespace || record.namespace === '*'
                    ? '全局'
                    : record.namespace
                }}
              </template>
            </a-table-column>
            <a-table-column title="申请角色" :width="180">
              <template #cell="{ record }">
                <div class="name-cell">
                  <span>{{ roleLabel(record) }}</span>
                  <a-tag v-if="record.grant_type === 'temporary'" size="small" color="orangered">
                    临时
                  </a-tag>
                </div>
              </template>
            </a-table-column>
            <a-table-column title="到期" :width="160">
              <template #cell="{ record }">
                {{
                  record.grant_type === 'temporary' && record.expired_at
                    ? formatTime(record.expired_at)
                    : '—'
                }}
              </template>
            </a-table-column>
            <a-table-column title="状态" :width="100">
              <template #cell="{ record }">
                <a-tag :color="statusColor(record.status)">{{ statusLabel(record.status) }}</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="理由" data-index="reason" ellipsis tooltip />
            <a-table-column title="审批意见" :width="200">
              <template #cell="{ record }">
                <span v-if="record.status === 'pending'" class="muted">等待审批</span>
                <span v-else class="muted">{{ record.review_comment || '—' }}</span>
              </template>
            </a-table-column>
            <a-table-column title="操作" :width="200" align="center">
              <template #cell="{ record }">
                <a-space v-if="record.status === 'pending' && isSelf(record)">
                  <a-button type="text" size="small" @click="cancel(record)">
                    撤销
                  </a-button>
                </a-space>
                <a-button
                  v-else-if="isSelf(record) && record.status === 'approved'"
                  type="text"
                  size="small"
                  @click="goMyAuthzFresh"
                >
                  查看我的权限
                </a-button>
                <a-button
                  v-else-if="isSelf(record) && record.status === 'rejected' && canCreateApply"
                  type="text"
                  size="small"
                  @click="reapply(record)"
                >
                  重新申请
                </a-button>
                <span v-else class="muted">—</span>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </div>
    </div>

    <a-modal
      v-model:visible="createVisible"
      title="提交权限申请"
      :footer="false"
      unmount-on-close
      :width="selectedRoleCaps.length ? 820 : 560"
      class="access-apply-modal"
      @cancel="createVisible = false"
    >
      <div class="apply-layout" :class="{ 'has-preview': selectedRoleCaps.length }">
        <a-form :model="form" layout="vertical" class="apply-form">
          <a-form-item label="目标空间" required>
            <template v-if="isSelectedGlobalRole">
              <a-input :model-value="'全局（*）'" disabled />
              <div class="form-hint">已选全局角色：通过后写入全局授权，不绑定具体项目空间。</div>
            </template>
            <template v-else>
              <a-select
                v-model="form.namespace"
                placeholder="选择要申请权限的空间"
                allow-search
                :loading="nsLoading"
                @change="onApplyNamespaceChange"
              >
                <a-option
                  v-for="ns in applyNamespaceOptions"
                  :key="ns.code"
                  :value="ns.code"
                  :label="ns.name || ns.code"
                >
                  {{ ns.name || ns.code }}
                  <span class="muted"> · {{ ns.code }}</span>
                </a-option>
              </a-select>
              <div class="form-hint">
                可申请你已加入的项目空间角色；若下方选到全局角色，目标将自动变为全局。
              </div>
            </template>
          </a-form-item>
          <a-form-item label="申请角色" required>
            <a-select
              v-model="form.target_role_id"
              placeholder="选择角色"
              allow-search
              :loading="roleLoading"
              :disabled="!form.namespace"
            >
              <a-option v-for="r in roleOptions" :key="r.id" :value="r.id">
                {{ r.display_name || r.name }}
                <span class="muted"> · {{ scopeLabel(r.scope) }}</span>
              </a-option>
            </a-select>
            <div v-if="selectedRoleDesc" class="form-hint">{{ selectedRoleDesc }}</div>
          </a-form-item>
          <a-form-item label="授权时长">
            <div class="grant-cards">
              <button
                v-for="g in grantTypeOptions"
                :key="g.value"
                type="button"
                class="grant-card"
                :class="{ 'is-active': form.grant_type === g.value }"
                @click="form.grant_type = g.value"
              >
                <span class="grant-card-title">{{ g.label }}</span>
              </button>
            </div>
          </a-form-item>
          <a-form-item v-if="form.grant_type === 'temporary'" label="到期时间" required>
            <a-date-picker v-model="form.expired_at" show-time style="width: 100%" />
          </a-form-item>
          <a-form-item label="申请理由" required>
            <a-textarea
              v-model="form.reason"
              placeholder="说明你需要做什么，便于审批人理解（例如：负责本迭代发布）"
              :auto-size="{ minRows: 3, maxRows: 6 }"
            />
          </a-form-item>
        </a-form>

        <aside v-if="selectedRoleCaps.length" class="role-cap-panel">
          <div class="role-cap-panel-head">
            <div class="role-cap-head-text">
              <div class="role-cap-title">这个角色能做什么</div>
              <div class="role-cap-sub">提交前核对能力范围</div>
            </div>
            <a-tag size="small" color="purple">{{ selectedRoleCapCountLabel }}</a-tag>
          </div>
          <div class="role-cap-scroll">
            <div class="role-cap-chips">
              <span
                v-for="cap in visibleRoleCaps"
                :key="cap"
                class="role-cap-chip"
              >
                {{ cap }}
              </span>
            </div>
          </div>
          <div v-if="selectedRoleCaps.length > CAP_PREVIEW_LIMIT" class="role-cap-panel-foot">
            <a-button type="text" @click="capsExpanded = !capsExpanded">
              {{ capsExpanded ? '收起' : `展开全部 · ${selectedRoleCaps.length} 项` }}
            </a-button>
          </div>
        </aside>
      </div>
      <ModalSubmitFooter
        ok-text="提交申请"
        :loading="submitting"
        :block-reason="createBlockReason"
        @cancel="createVisible = false"
        @ok="submitCreateManual"
      />
    </a-modal>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import token from '@/stores/token'
import PermAction from '@/components/PermAction.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import { useAuthzStore } from '@/stores/authz'
import { goCurrentNamespaceMembers } from '@/utils/namespaceNav'
import {
  ACCESS_REQUEST_STATUS_OPTIONS,
  ACCESS_REQUEST_GRANT_TYPE_OPTIONS,
  accessRequestStatusLabel,
  accessRequestStatusColor,
  ensureAccessRequestCatalog,
} from '@/utils/accessRequest'

const route = useRoute()
const router = useRouter()
const authzStore = useAuthzStore()
const loading = ref(false)
const items = ref([])
const filterStatus = ref('')
const filterNamespace = ref(undefined)
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showTotal: true })

const createVisible = ref(false)
const submitting = ref(false)
const roleLoading = ref(false)
const roleOptions = ref([])
const nsLoading = ref(false)
const myNamespaces = ref([])
const CAP_PREVIEW_LIMIT = 8
const capsExpanded = ref(false)
const form = ref({
  namespace: undefined,
  target_role_id: undefined,
  grant_type: 'permanent',
  expired_at: undefined,
  reason: '',
})

const canReview = computed(() => authzStore.canReviewAccess())
const myUserId = computed(() => Number(token.value?.user_id || 0))
const canCreateApply = computed(() => authzStore.canCreateAccessRequest())

const applyNamespaceOptions = computed(() => {
  const list = [...(myNamespaces.value || [])]
  const current = token.value?.namespace_name
  if (current && !list.some((n) => n.code === current)) {
    list.unshift({ code: current, name: current })
  }
  return list
})

const namespaceFilterOptions = computed(() => {
  const map = new Map()
  for (const ns of myNamespaces.value || []) {
    map.set(ns.code, ns.name || ns.code)
  }
  for (const row of items.value || []) {
    const code = row.namespace
    if (code && code !== '*' && !map.has(code)) map.set(code, code)
  }
  return [...map.entries()].map(([value, label]) => ({ value, label }))
})

const statusFilterOptions = computed(() =>
  ACCESS_REQUEST_STATUS_OPTIONS.length
    ? ACCESS_REQUEST_STATUS_OPTIONS
    : [
        { value: 'pending', label: '待审批' },
        { value: 'approved', label: '已同意' },
        { value: 'rejected', label: '已拒绝' },
        { value: 'cancelled', label: '已撤销' },
      ],
)

const grantTypeOptions = computed(() =>
  ACCESS_REQUEST_GRANT_TYPE_OPTIONS.length
    ? ACCESS_REQUEST_GRANT_TYPE_OPTIONS
    : [
        { value: 'permanent', label: '长期' },
        { value: 'temporary', label: '临时（指定到期）' },
      ],
)

const emptyDesc = computed(() => '还没有权限申请记录')

/** 申请人视角：待审 / 已通过 / 已拒绝提示 */
const mineStatusBanner = computed(() => {
  if (!items.value.length) return null
  const pending = items.value.filter((r) => r.status === 'pending')
  const approved = items.value.filter((r) => r.status === 'approved')
  const rejected = items.value.filter((r) => r.status === 'rejected')
  if (pending.length) {
    return {
      type: 'info',
      title: `有 ${pending.length} 条申请待审批`,
      desc: '提交后由对应空间的负责人或空间管理员审批，通过后自动生效。',
      showRefresh: false,
    }
  }
  if (rejected.length && (!filterStatus.value || filterStatus.value === 'rejected')) {
    const last = rejected[0]
    const why = last.review_comment ? `拒绝原因：${last.review_comment}` : '可根据审批意见调整后重新提交。'
    return {
      type: 'warning',
      title: `有 ${rejected.length} 条申请未通过`,
      desc: why,
      showRefresh: false,
    }
  }
  if (approved.length && (!filterStatus.value || filterStatus.value === 'approved')) {
    return {
      type: 'success',
      title: '已有申请通过',
      desc: '授权已写入对应空间。若菜单或按钮仍不可用，可到「我的权限」查看并刷新。',
      showRefresh: true,
    }
  }
  return null
})

const authzRefreshing = ref(false)
const refreshMyAuthz = async () => {
  try {
    authzRefreshing.value = true
    await authzStore.load(token.value?.namespace_name)
    Message.success('权限已刷新')
    router.push({ name: 'MyAuthzPage' })
  } catch {
    Message.error('刷新权限失败')
  } finally {
    authzRefreshing.value = false
  }
}

const selectedRoleDesc = computed(() => {
  const hit = roleOptions.value.find((r) => Number(r.id) === Number(form.value.target_role_id))
  return hit?.description || ''
})

const isSelectedGlobalRole = computed(() => {
  const hit = roleOptions.value.find((r) => Number(r.id) === Number(form.value.target_role_id))
  return hit?.scope === 'global'
})

const selectedRoleCaps = computed(() => {
  const hit = roleOptions.value.find((r) => Number(r.id) === Number(form.value.target_role_id))
  const caps = hit?.capabilities
  if (Array.isArray(caps)) return caps.filter((c) => String(c || '').trim())
  if (typeof caps === 'string' && caps.trim()) return [caps.trim()]
  return []
})

const visibleRoleCaps = computed(() => {
  const all = selectedRoleCaps.value
  if (capsExpanded.value || all.length <= CAP_PREVIEW_LIMIT) return all
  return all.slice(0, CAP_PREVIEW_LIMIT)
})

const selectedRoleCapCountLabel = computed(() => {
  const total = selectedRoleCaps.value.length
  if (!total) return '0 项'
  if (!capsExpanded.value && total > CAP_PREVIEW_LIMIT) {
    return `预览 ${CAP_PREVIEW_LIMIT}/${total}`
  }
  return `${total} 项`
})

watch(
  () => form.value.target_role_id,
  () => {
    capsExpanded.value = false
  },
)

const createBlockReason = computed(() => {
  if (!form.value.namespace) return '请选择目标空间'
  if (!form.value.target_role_id) return '请选择要申请的角色'
  if (!form.value.reason?.trim()) return '请填写申请理由'
  if (form.value.grant_type === 'temporary' && !form.value.expired_at) {
    return '临时授权请选择到期时间'
  }
  return ''
})

const isSelf = (record) => Number(record?.applicant_id) === myUserId.value

const roleLabel = (record) =>
  record.target_role_display_name ||
  record.target_role_name ||
  roleOptions.value.find((r) => Number(r.id) === Number(record.target_role_id))?.display_name ||
  (record.target_role_id ? `#${record.target_role_id}` : '-')

const scopeLabel = (s) => (s === 'global' ? '全局角色' : '空间角色')

const statusLabel = accessRequestStatusLabel
const statusColor = accessRequestStatusColor

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const reload = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
      mine: true,
    }
    if (filterStatus.value) params.status = filterStatus.value
    if (filterNamespace.value) params.namespace = filterNamespace.value
    const data = await API.mcenter.AccessRequestList(params)
    items.value = data?.items || []
    pagination.total = data?.total || 0
  } finally {
    loading.value = false
  }
}

const setNamespaceFilter = (ns) => {
  filterNamespace.value = ns
  pagination.current = 1
  reload()
}

const onPageChange = (page) => {
  pagination.current = page
  reload()
}

const loadMyNamespaces = async () => {
  try {
    nsLoading.value = true
    const resp = await API.mcenter.MyNamespaceList()
    myNamespaces.value = resp?.items || []
  } catch {
    myNamespaces.value = []
  } finally {
    nsLoading.value = false
  }
}

const loadRoles = async () => {
  try {
    roleLoading.value = true
    const data = await API.mcenter.AccessRequestRoleOptions({
      namespace: form.value.namespace || undefined,
    })
    roleOptions.value = data?.items || []
  } catch {
    roleOptions.value = []
  } finally {
    roleLoading.value = false
  }
}

const onApplyNamespaceChange = async () => {
  form.value.target_role_id = undefined
  await loadRoles()
}

const resolvePrefillRoleId = (roleName) => {
  if (!roleName) return undefined
  const name = String(roleName).trim().toLowerCase()
  const hit = roleOptions.value.find(
    (r) =>
      String(r.name || '').toLowerCase() === name ||
      String(r.display_name || '').toLowerCase() === name,
  )
  return hit?.id
}

const openCreate = async (prefill = {}) => {
  if (!canCreateApply.value) {
    Message.warning('当前账号不能提交权限申请，请联系空间负责人或空间管理员在「项目成员」中授权')
    return
  }
  await loadMyNamespaces()
  const ns =
    prefill.namespace ||
    token.value?.namespace_name ||
    applyNamespaceOptions.value[0]?.code ||
    undefined
  form.value = {
    namespace: ns,
    target_role_id: undefined,
    grant_type: prefill.grant_type === 'temporary' ? 'temporary' : 'permanent',
    expired_at: prefill.expired_at || undefined,
    reason: prefill.reason || (prefill.perm ? `申请能力：${prefill.perm}` : ''),
  }
  await loadRoles()
  form.value.target_role_id =
    prefill.target_role_id || resolvePrefillRoleId(prefill.role) || undefined
  capsExpanded.value = false
  createVisible.value = true
}

const reapply = async (record) => {
  await openCreate({
    namespace: record.namespace,
    target_role_id: record.target_role_id,
    grant_type: record.grant_type,
    reason: record.reason
      ? `【重新申请】${record.reason}`
      : '根据上次拒绝意见重新申请',
  })
}

const clearApplyQuery = () => {
  if (!route.query.open && !route.query.role && !route.query.perm && !route.query.reason) {
    return
  }
  const query = { ...route.query }
  delete query.open
  delete query.role
  delete query.perm
  delete query.reason
  delete query.grant_type
  router.replace({ query })
}

const submitCreate = async () => {
  if (createBlockReason.value) {
    Message.error(createBlockReason.value)
    return false
  }
  try {
    submitting.value = true
    const payload = {
      namespace: isSelectedGlobalRole.value ? '*' : form.value.namespace,
      target_role_id: form.value.target_role_id,
      grant_type: form.value.grant_type,
      reason: form.value.reason.trim(),
    }
    if (form.value.grant_type === 'temporary' && form.value.expired_at) {
      payload.expired_at = new Date(form.value.expired_at).toISOString()
    }
    await API.mcenter.CreateAccessRequest(payload)
    Message.success(
      isSelectedGlobalRole.value
        ? '申请已提交，请等待系统管理员审批'
        : '申请已提交，请等待空间负责人或空间管理员审批',
    )
    clearApplyQuery()
    createVisible.value = false
    filterStatus.value = 'pending'
    reload()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

const submitCreateManual = async () => {
  await submitCreate()
}

const goMyAuthzFresh = async () => {
  try {
    await authzStore.load(token.value?.namespace_name)
  } catch {
    /* page will still open */
  }
  router.push({ name: 'MyAuthzPage' })
}

const cancel = (record) => {
  Modal.confirm({
    title: '撤销申请？',
    content: '撤销后如仍需要权限，请重新提交',
    onOk: async () => {
      await API.mcenter.CancelAccessRequest(record.id)
      Message.success('已撤销')
      reload()
    },
  })
}

onMounted(async () => {
  await ensureAccessRequestCatalog()
  // 审批人误入待审旧链接 → 当前空间成员审批台
  if (
    canReview.value &&
    route.query.mine !== 'true' &&
    (route.query.status === 'pending' || route.query.inbox === '1')
  ) {
    try {
      await goCurrentNamespaceMembers(router)
      return
    } catch {
      /* stay on mine list */
    }
  }
  if (typeof route.query.status === 'string' && route.query.status && route.query.mine === 'true') {
    filterStatus.value = route.query.status
  }
  await Promise.all([loadMyNamespaces(), reload()])
  if (route.query.open === '1' || route.query.role || route.query.perm || route.query.reason) {
    await openCreate({
      role: route.query.role,
      perm: route.query.perm,
      reason: route.query.reason,
      grant_type: route.query.grant_type,
      namespace: route.query.namespace,
    })
  }
})
</script>

<style scoped>
.muted {
  color: var(--color-text-3);
}

.status-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-2);
}

.status-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: var(--color-text-2);
  font-size: 13px;
  cursor: pointer;
}

.status-chip:hover {
  border-color: var(--color-primary-light-3);
  color: var(--color-text-1);
}

.status-chip.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
  color: rgb(var(--primary-6));
}

.status-chip-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.status-chip.is-active .status-chip-count {
  color: rgb(var(--primary-6));
}

.list-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.mine-status-banner {
  margin-bottom: 16px;
}
.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.primary-text {
  color: var(--color-text-1);
}
.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}
.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.apply-layout {
  display: block;
  margin-bottom: 8px;
}
.apply-layout.has-preview {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(280px, 0.9fr);
  gap: 20px;
  align-items: start;
}
.apply-form {
  min-width: 0;
  margin-bottom: 0;
}
.role-cap-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  max-height: 420px;
  padding: 0;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.role-cap-panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  flex-shrink: 0;
  padding: 14px 16px 10px;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}
.role-cap-head-text {
  min-width: 0;
}
.role-cap-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.4;
}
.role-cap-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}
.role-cap-scroll {
  flex: 1 1 auto;
  min-height: 0;
  max-height: 300px;
  overflow-x: hidden;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 12px 16px;
}
.role-cap-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-content: flex-start;
}
.role-cap-chip {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 6px 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-1);
  white-space: normal;
  word-break: keep-all;
  overflow-wrap: anywhere;
}
.role-cap-panel-foot {
  flex-shrink: 0;
  display: flex;
  justify-content: flex-start;
  padding: 4px 8px 8px;
  border-top: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}
.grant-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.grant-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}
.grant-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}
.grant-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
@media (max-width: 720px) {
  .apply-layout.has-preview {
    grid-template-columns: 1fr;
  }
  .role-cap-panel {
    max-height: 280px;
  }
}
</style>
