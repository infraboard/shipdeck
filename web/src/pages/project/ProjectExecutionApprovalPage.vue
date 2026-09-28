<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">执行审批</h1>
            <a-tag color="orangered" size="medium">通用</a-tag>
            <a-tag v-if="nsCode" color="purple" size="medium">{{ nsCode }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            标了「须执行审批」的高危 API：调用先 pending，人批准后拿到 ticket，再带
            <code>X-Execution-Approval</code> 重放原请求。与是否 AI 无关。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button :loading="loading" @click="load">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-alert type="info" show-icon class="mb-16">
            批准后请复制 ticket，对<strong>同一方法 / 路径 / Query / 请求体</strong>重放，并设置 Header：
            <code>X-Execution-Approval: {id}:{ticket}</code>。禁止用同一 API Key 自批。
          </a-alert>
          <a-radio-group
            v-model="statusFilter"
            type="button"
            size="small"
            class="mb-16"
            @change="onStatusChange"
          >
            <a-radio value="pending">待审批</a-radio>
            <a-radio value="">全部</a-radio>
            <a-radio value="approved">已批准</a-radio>
            <a-radio value="rejected">已拒绝</a-radio>
            <a-radio value="consumed">已消费</a-radio>
          </a-radio-group>
          <a-table
            :columns="columns"
            :data="items"
            :pagination="false"
            row-key="id"
            :row-class="rowClassName"
            :table-layout-fixed="true"
          >
            <template #api="{ record }">
              <div class="api-cell">
                <span class="api-title">{{ executionApprovalTitle(record) }}</span>
                <code>{{ shortApiPath(record.path) }}</code>
              </div>
            </template>
            <template #status="{ record }">
              <a-tag :color="statusColor(record.status)" size="small">{{ record.status }}</a-tag>
            </template>
            <template #actor="{ record }">
              <div class="actor-cell">
                <span>{{ record.actor_name || '—' }}</span>
                <span class="muted">{{ credentialKindLabel(record.credential_kind) }}</span>
              </div>
            </template>
            <template #actions="{ record }">
              <div v-if="record.status === 'pending'" class="actions-cell">
                <a-button type="text" size="small" status="success" @click="approve(record)">
                  批准
                </a-button>
                <a-button type="text" size="small" status="danger" @click="reject(record)">
                  拒绝
                </a-button>
              </div>
              <span v-else class="muted">—</span>
            </template>
            <template #empty>
              <a-empty description="暂无执行审批单" />
            </template>
          </a-table>
        </div>
      </div>
    </a-spin>

    <a-modal
      v-model:visible="ticketVisible"
      title="已批准 — 请重放请求"
      :footer="false"
      unmount-on-close
    >
      <p class="ticket-lead">将下列 Header 加到原请求后重新调用：</p>
      <pre class="ticket-pre">{{ ticketHeader }}</pre>
      <a-button type="primary" @click="copyTicket">复制 Header 值</a-button>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'
import { ensureInstanceOpsCatalog } from '@/utils/instanceOps'
import {
  credentialKindLabel,
  executionApprovalTitle,
  shortApiPath,
} from '@/utils/executionApproval'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const nsCode = ref('')
const loading = ref(false)
const items = ref([])
const ticketVisible = ref(false)
const ticketHeader = ref('')
const statusFilter = ref(
  typeof route.query.status === 'string' ? route.query.status : 'pending',
)
const { refresh: refreshPendingExecution } = usePendingExecutionApprovals()

const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: route.params.id },
  query: { tab: 'ai' },
})

const columns = [
  { title: 'Id', dataIndex: 'id', width: 72 },
  { title: '动作', slotName: 'api', width: 280 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '发起方', slotName: 'actor', width: 200 },
  { title: '过期', dataIndex: 'expire_at', width: 170 },
  { title: '操作', slotName: 'actions', width: 140, align: 'center' },
]

const statusColor = (s) => {
  if (s === 'pending') return 'orangered'
  if (s === 'approved') return 'arcoblue'
  if (s === 'consumed') return 'green'
  if (s === 'rejected') return 'red'
  return 'gray'
}

const onStatusChange = (v) => {
  const q = { ...route.query }
  if (v) q.status = v
  else delete q.status
  router.replace({ query: q })
}

const load = async () => {
  try {
    loading.value = true
    await ensureInstanceOpsCatalog()
    const ns = await API.mcenter.NamespaceDetail(nsId.value)
    nsCode.value = ns?.code || ''
    const params = {
      namespace: nsCode.value,
      page_size: 50,
      page_number: 1,
    }
    if (statusFilter.value) params.status = statusFilter.value
    const data = await API.mcenter.ExecutionApprovalList(params)
    items.value = data?.items || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query.status,
  (v) => {
    statusFilter.value = typeof v === 'string' ? v : ''
    load()
  },
)

const rowClassName = (record) => {
  const focus = route.query.focus
  if (focus != null && String(focus) === String(record?.id)) return 'is-focus-row'
  return ''
}

const approve = (record) => {
  Modal.warning({
    title: '批准执行',
    content: `批准「${executionApprovalTitle(record)}」？批准后需用 ticket 重放原请求才会真正执行。`,
    hideCancel: false,
    onOk: async () => {
      const res = await API.mcenter.ApproveExecutionApproval(record.id, {})
      const id = res?.id || record.id
      const ticket = res?.ticket
      if (ticket) {
        ticketHeader.value = `${id}:${ticket}`
        ticketVisible.value = true
      }
      Message.success('已批准')
      await load()
      await refreshPendingExecution()
    },
  })
}

const reject = (record) => {
  Modal.warning({
    title: '拒绝执行',
    content: `拒绝「${executionApprovalTitle(record)}」？`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.RejectExecutionApproval(record.id, {})
      Message.success('已拒绝')
      await load()
      await refreshPendingExecution()
    },
  })
}

const copyTicket = async () => {
  try {
    await navigator.clipboard.writeText(ticketHeader.value)
    Message.success('已复制')
  } catch {
    Message.error('复制失败')
  }
}

onMounted(load)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}
.mb-16 {
  margin-bottom: 16px;
}
.api-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.api-title {
  font-weight: 500;
  color: var(--color-text-1);
}
.api-cell code {
  font-size: 12px;
  color: var(--color-text-3);
}
.actor-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
}
.ticket-lead {
  margin: 0 0 8px;
  font-size: 13px;
  color: var(--color-text-2);
}
.ticket-pre {
  margin: 0 0 12px;
  padding: 10px 12px;
  background: var(--color-fill-2);
  font-size: 12px;
  word-break: break-all;
}
:deep(.is-focus-row) > td {
  background: rgb(var(--primary-1)) !important;
}
</style>
