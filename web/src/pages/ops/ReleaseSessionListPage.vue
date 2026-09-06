<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">发布会话</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">{{ RELEASE_SESSION_TOOLTIP }}</p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="loadList">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建会话
            </a-button>
          </template>
        </PermAction>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button :disabled="disabled" @click="goReleaseProgramCreate">新建全链路发布</a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="status-chips">
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': !filterStatus }"
            @click="setStatusFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in RELEASE_SESSION_STATUS_OPTIONS"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterStatus === opt.value }"
            @click="setStatusFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索泳道 / 会话 ID / 备注"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-input
              v-model="filterLaneId"
              placeholder="泳道 ID"
              allow-clear
              style="width: 160px"
              @press-enter="handleSearch"
              @clear="handleSearch"
            />
            <a-select
              v-model="filterType"
              placeholder="会话类型"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in RELEASE_SESSION_TYPE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label"
              />
            </a-select>
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="list" :pagination="false" row-key="id">
              <template #lane="{ record }">
                <router-link
                  class="primary-link"
                  :to="releaseSessionDetailRoute(record.id)"
                >
                  {{ laneTitle(record) }}
                </router-link>
                <div class="muted-text">{{ releaseSessionTypeLabel(record.session_type) }}</div>
              </template>
              <template #service="{ record }">
                <router-link
                  v-if="serviceAppId(record.service_id)"
                  class="primary-link"
                  :to="{
                    name: 'AppServiceDetail',
                    params: { id: serviceAppId(record.service_id), serviceId: record.service_id },
                  }"
                >
                  {{ serviceLabel(record.service_id) }}
                </router-link>
                <span v-else>{{ serviceLabel(record.service_id) }}</span>
              </template>
              <template #environment="{ record }">
                <span>{{ environmentLabel(record.environment_id) }}</span>
              </template>
              <template #status="{ record }">
                <a-tag :color="releaseSessionStatusColor(record.status)">
                  {{ releaseSessionStatusLabel(record.status) }}
                </a-tag>
              </template>
              <template #pipeline="{ record }">
                <a
                  v-if="record.task_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goTask(record.task_id)"
                >
                  {{ shortId(record.task_id) }}
                </a>
                <a
                  v-else-if="record.pipeline_task_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goPipeline(record.pipeline_task_id)"
                >
                  {{ shortId(record.pipeline_task_id) }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #progress="{ record }">
                <div class="progress-cell">
                  <div class="progress-main">{{ releaseSessionProgressLabel(record) }}</div>
                  <div v-if="releaseSessionLedgerSummary(record)" class="muted-text ledger-summary">
                    {{ releaseSessionLedgerSummary(record) }}
                  </div>
                </div>
              </template>
              <template #create_at="{ record }">
                {{ formatReleaseSessionTime(record.create_at) }}
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <router-link
                    v-if="record.id"
                    :to="releaseSessionDetailRoute(record.id)"
                    class="workspace-link"
                  >
                    <icon-right />
                    工作区
                  </router-link>
                  <span v-else class="muted-text">-</span>
                </div>
              </template>
            </a-table>
          </div>
          <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
            <a-pagination
              :total="pagination.total"
              :current="pagination.page"
              :page-size="pagination.pageSize"
              show-total
              @change="onPageChange"
            />
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconPlus, IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  RELEASE_SESSION_STATUS_OPTIONS,
  RELEASE_SESSION_TOOLTIP,
  RELEASE_SESSION_TYPE_OPTIONS,
  ensureReleaseSessionCatalog,
  formatReleaseSessionTime,
  releaseSessionLedgerSummary,
  releaseSessionProgressLabel,
  releaseSessionStatusColor,
  releaseSessionStatusLabel,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'
import { releaseSessionDetailRoute } from '@/utils/releaseSessionRoutes'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterType = ref(undefined)
const filterStatus = ref(undefined)
const filterLaneId = ref('')
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })
const envNameMap = ref(new Map())
const serviceNameMap = ref(new Map())
const serviceAppMap = ref(new Map())

const columns = [
  { title: '泳道 / 类型', slotName: 'lane', width: 200 },
  { title: '服务', slotName: 'service', width: 140, ellipsis: true },
  { title: '环境', slotName: 'environment', width: 120, ellipsis: true },
  { title: '流水线', slotName: 'pipeline', width: 120 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '进度', slotName: 'progress', ellipsis: true },
  { title: '创建时间', slotName: 'create_at', width: 160 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const loadScopeNameMaps = async () => {
  const envMap = new Map()
  const svcMap = new Map()
  const appMap = new Map()
  try {
    const envResp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    for (const item of envResp?.items || []) {
      envMap.set(item.id, item.display_name || item.name || item.id)
    }
  } catch {
    /* ignore */
  }
  try {
    const appResp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    await Promise.all(
      (appResp?.items || []).map(async (app) => {
        const svcResp = await API.flow.AppServiceList(app.id, { page_size: 500, page_number: 1 })
        for (const svc of svcResp?.items || []) {
          svcMap.set(svc.id, svc.display_name || svc.name || svc.id)
          appMap.set(svc.id, app.id)
        }
      }),
    )
  } catch {
    /* ignore */
  }
  envNameMap.value = envMap
  serviceNameMap.value = svcMap
  serviceAppMap.value = appMap
}

const loadList = async () => {
  loading.value = true
  try {
    const resp = await API.mdeploy.ReleaseSessionList({
      page_number: pagination.page,
      page_size: pagination.pageSize,
      keywords: searchKey.value || undefined,
      session_type: filterType.value || undefined,
      status: filterStatus.value || undefined,
      lane_id: filterLaneId.value?.trim() || undefined,
    })
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const resetFilters = () => {
  searchKey.value = ''
  filterType.value = undefined
  filterStatus.value = undefined
  filterLaneId.value = ''
  pagination.page = 1
  loadList()
}

const handleSearch = () => {
  pagination.page = 1
  loadList()
}

const setStatusFilter = (status) => {
  filterStatus.value = status
  handleSearch()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'ReleaseSessionCreate' })
}

const goReleaseProgramCreate = () => {
  router.push({ name: 'ReleaseProgramCreate' })
}

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 10 ? `${s.slice(0, 8)}…` : s
}

const goTask = (taskId) => {
  if (!taskId) return
  router.push({ name: 'TaskDetail', params: { id: taskId } })
}

const goPipeline = (runId) => {
  if (!runId) return
  router.push({ name: 'PipelineTaskDetail', params: { id: runId } })
}

const laneTitle = (record) => {
  if (record.lane_id) return record.lane_id
  return serviceLabel(record.service_id)
}

const environmentLabel = (id) => envNameMap.value.get(id) || shortId(id)
const serviceLabel = (id) => serviceNameMap.value.get(id) || shortId(id)
const serviceAppId = (id) => serviceAppMap.value.get(id)

onMounted(async () => {
  const q = route.query || {}
  if (typeof q.lane_id === 'string' && q.lane_id.trim()) {
    filterLaneId.value = q.lane_id.trim()
  }
  await Promise.all([ensureReleaseSessionCatalog(), loadScopeNameMaps()])
  await loadList()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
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

.search-input {
  width: 240px;
  max-width: 100%;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}

.progress-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.progress-main {
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.4;
}

.ledger-summary {
  line-height: 1.35;
}

.list-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.actions-cell {
  display: flex;
  justify-content: center;
  overflow: visible;
}

.workspace-link {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 0 6px;
  height: 28px;
  color: rgb(var(--primary-6));
  font-size: 14px;
  line-height: 1;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
  border-radius: 0;
}

.workspace-link:hover {
  color: rgb(var(--primary-5));
  background: var(--color-fill-2);
}

:deep(.arco-table-td:last-child) {
  overflow: visible;
}
</style>
