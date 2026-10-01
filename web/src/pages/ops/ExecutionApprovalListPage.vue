<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">执行审批</h1>
            <a-tag v-if="items.length" color="orangered" size="medium">{{ items.length }}</a-tag>
            <a-tag v-if="nsCode" color="purple" size="medium">{{ nsCode }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            这里只审批，不执行。通过后由发起人回到来源页点「执行」或「放弃」。执行失败由发起人处理。脚本 /
            Agent 在批准后自行领取票据并重放。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button :loading="loading" @click="load">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <a-alert type="info" show-icon class="mb-16">
            批准只表示允许。发起人回到来源页执行或放弃；审批人不要代为执行。脚本 / Agent 作为发起方，在批准后用
            <code>X-Execution-Approval</code> 重放。禁止同一 API Key 自批。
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
                <router-link
                  v-if="originOf(record)"
                  class="api-origin"
                  :to="originOf(record)"
                >
                  查看来源
                </router-link>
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
      v-model:visible="approvedVisible"
      title="已批准"
      :footer="false"
      unmount-on-close
    >
      <p class="ticket-lead">
        「{{ approvedLabel }}」已允许执行，但还没有执行。请发起人回到来源页点「执行」或「放弃」。审批人不执行，也不处理执行失败。
      </p>
      <div class="ticket-actions">
        <a-button type="primary" @click="approvedVisible = false">知道了</a-button>
        <a-button v-if="approvedOrigin" type="outline" @click="goApprovedOrigin">查看来源</a-button>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'
import token from '@/stores/token'
import { ensureInstanceOpsCatalog } from '@/utils/instanceOps'
import {
  credentialKindLabel,
  executionApprovalTitle,
  shortApiPath,
} from '@/utils/executionApproval'
import { executionApprovalOriginPath } from '@/utils/executionApprovalHold'

const route = useRoute()
const router = useRouter()
const nsCode = computed(() => String(token.value?.namespace_name || '').trim())
const loading = ref(false)
const items = ref([])
const approvedVisible = ref(false)
const approvedLabel = ref('')
const approvedOrigin = ref('')
const statusFilter = ref(
  typeof route.query.status === 'string' ? route.query.status : 'pending',
)
const { refresh: refreshPendingExecution } = usePendingExecutionApprovals()

const originOf = (record) => executionApprovalOriginPath(record)

const goApprovedOrigin = () => {
  const path = approvedOrigin.value
  approvedVisible.value = false
  if (!path) return
  router.push(path)
}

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
    if (!nsCode.value) {
      items.value = []
      return
    }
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

watch(nsCode, () => {
  load()
})

const rowClassName = (record) => {
  const focus = route.query.focus
  if (focus != null && String(focus) === String(record?.id)) return 'is-focus-row'
  return ''
}

const approve = (record) => {
  const title = executionApprovalTitle(record)
  Modal.warning({
    title: '批准',
    content: `批准「${title}」？批准只表示允许，不会执行。发起人须回到来源页自行执行或放弃。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.ApproveExecutionApproval(record.id, {})
      approvedLabel.value = title
      approvedOrigin.value = originOf(record)
      approvedVisible.value = true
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
.api-origin {
  font-size: 12px;
  color: rgb(var(--primary-6));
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
.ticket-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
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
