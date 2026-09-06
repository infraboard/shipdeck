<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">Agent 管理</h1>
          <HelpTip :text="AGENT_TIPS.agent" aria-label="什么是 Agent" />
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          管理流水线执行 Agent：建档登记身份与能力，保持在线才能接到任务；系统会按环境和是否空闲来派活。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="flow.agent:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建 Agent
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索 Agent 名称或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterStatus"
              placeholder="全部状态"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="item in AGENT_STATUS_OPTIONS"
                :key="item.value"
                :value="item.value"
              >
                {{ item.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterEnabled"
              placeholder="启用状态"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option :value="true">已启用</a-option>
              <a-option :value="false">已禁用</a-option>
            </a-select>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="agentList"
              :pagination="false"
              row-key="id"
              class="agent-table"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.name }}
                  </a>
                  <a-tag
                    v-if="record.label?.env"
                    size="small"
                    color="arcoblue"
                    :title="AGENT_TIPS.envLabel"
                  >
                    {{ record.label.env }}
                  </a-tag>
                </div>
              </template>

              <template #status="{ record }">
                <a-badge
                  :status="statusBadge(record.status).status"
                  :text="statusBadge(record.status).text"
                />
              </template>

              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled ? 'success' : 'default'"
                  :text="record.enabled ? '已启用' : '已禁用'"
                />
              </template>

              <template #features-title>
                <span class="th-with-tip">
                  特性
                  <HelpTip :text="AGENT_TIPS.feature" />
                </span>
              </template>
              <template #features="{ record }">
                <a-space wrap>
                  <a-tag v-for="item in record.feature || []" :key="item" size="small">
                    {{ item }}
                  </a-tag>
                  <span v-if="!(record.feature || []).length" class="muted">-</span>
                </a-space>
              </template>

              <template #heartbeat-title>
                <span class="th-with-tip">
                  最近心跳
                  <HelpTip :text="AGENT_TIPS.heartbeat" />
                </span>
              </template>
              <template #heartbeat="{ record }">
                {{ formatTime(record.latest_heartbeat_at) }}
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.agent:manage">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          size="small"
                          :disabled="disabled"
                          @click="goEdit(record)"
                        >
                          <template #icon><icon-edit /></template>
                          编辑
                        </a-button>
                      </template>
                    </PermAction>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <PermAction code="flow.agent:manage">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="confirmDelete(record)">
                              <span class="actions-more-item actions-more-danger">
                                <icon-delete />
                                删除
                              </span>
                            </a-doption>
                          </template>
                        </PermAction>
                      </template>
                    </a-dropdown>
                  </a-space>
                </div>
              </template>

              <template #empty>
                <a-empty description="暂无 Agent">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个 Agent
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            v-model:current="pagination.current"
            :total="pagination.total"
            :page-size="pagination.pageSize"
            show-total
            show-jumper
            @change="handlePageChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { IconPlus, IconRefresh, IconEdit, IconMoreVertical, IconDelete } from '@arco-design/web-vue/es/icon'
import { Message, Modal } from '@arco-design/web-vue'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import HelpTip from '@/components/HelpTip.vue'
import {
  AGENT_STATUS_OPTIONS,
  agentStatusBadgeStatus,
  agentStatusLabel,
  ensureAgentCatalog,
} from '@/utils/agent'
import { AGENT_TIPS } from '@/utils/agentTips'

const router = useRouter()
const loading = ref(false)
const agentList = ref([])
const allAgents = ref([])
const searchKey = ref('')
const filterStatus = ref(undefined)
const filterEnabled = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 160 },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'status', width: 100, align: 'center' },
  { title: '启用', slotName: 'enabled', width: 90, align: 'center' },
  { title: '特性', slotName: 'features', width: 140 },
  { title: '最近心跳', slotName: 'heartbeat', width: 170 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const statusBadge = (status) => {
  const key = typeof status === 'string' ? status : 'OFFLINE'
  return {
    status: agentStatusBadgeStatus(key),
    text: agentStatusLabel(key),
  }
}

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const applyFilters = () => {
  let filtered = [...allAgents.value]

  if (searchKey.value) {
    const key = searchKey.value.toLowerCase()
    filtered = filtered.filter(
      (agent) =>
        agent.name?.toLowerCase().includes(key) ||
        agent.description?.toLowerCase().includes(key),
    )
  }

  if (filterStatus.value) {
    filtered = filtered.filter((agent) => agent.status === filterStatus.value)
  }

  if (filterEnabled.value !== undefined && filterEnabled.value !== null && filterEnabled.value !== '') {
    filtered = filtered.filter((agent) => agent.enabled === filterEnabled.value)
  }

  pagination.total = filtered.length
  const start = (pagination.current - 1) * pagination.pageSize
  agentList.value = filtered.slice(start, start + pagination.pageSize)
}

const loadAgents = async () => {
  try {
    loading.value = true
    const params = {
      page_size: 1000,
      page_number: 1,
    }
    if (filterStatus.value) params.status = filterStatus.value
    if (filterEnabled.value !== undefined && filterEnabled.value !== null && filterEnabled.value !== '') {
      params.enabled = filterEnabled.value
    }

    const resp = await API.flow.AgentList(params)
    allAgents.value = resp?.items || []
    applyFilters()
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadAgents()
}

const resetFilters = () => {
  searchKey.value = ''
  filterStatus.value = undefined
  filterEnabled.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  applyFilters()
}

const goCreate = () => {
  router.push({ name: 'AgentCreate' })
}

const goDetail = (record) => {
  router.push({ name: 'AgentDetail', params: { id: record.id } })
}

const goEdit = (record) => {
  router.push({ name: 'AgentEdit', params: { id: record.id } })
}

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除',
    content: `将断开「${record.name}」的连接，并清掉它名下正在占用的任务名额；档案删除后不可恢复。`,
    hideCancel: false,
    okText: '确认删除',
    cancelText: '返回',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      await API.flow.DeleteAgent(record.id)
      Message.success('Agent 已删除')
      await loadAgents()
    },
  })
}

onMounted(async () => {
  await ensureAgentCatalog()
  loadAgents()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.agent-table :deep(.arco-table-th:last-child),
.agent-table :deep(.arco-table-td:last-child) {
  text-align: center;
}

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.th-with-tip {
  display: inline-flex;
  align-items: center;
}

.muted {
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .list-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .list-toolbar .search-input {
    max-width: none;
  }
}
</style>
