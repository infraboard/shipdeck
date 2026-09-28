<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">操作记录</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看当前空间内的资源变更与操作审计记录
          <template v-if="actorKindPreset">
            · 已筛选<strong>服务账号</strong>主体（项目智能体 / API Key）
          </template>
        </p>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="filterKeywords"
            placeholder="按资源名称过滤"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterType"
              placeholder="全部操作"
              allow-clear
              allow-search
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in EVENT_TYPE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-input
              v-model="filterOperator"
              placeholder="操作人"
              allow-clear
              style="width: 140px"
              @press-enter="handleSearch"
              @change="handleSearch"
              @clear="handleSearch"
            />
            <a-select
              v-model="filterActorKind"
              placeholder="全部主体"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="user">用户</a-option>
              <a-option value="service_account">服务账号</a-option>
            </a-select>
            <a-select
              v-model="filterKind"
              placeholder="全部资源"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="application">应用</a-option>
              <a-option value="app_service">服务</a-option>
              <a-option value="job">Job</a-option>
              <a-option value="secret">Secret</a-option>
              <a-option value="environment">环境</a-option>
              <a-option value="facility">公共设施</a-option>
              <a-option value="agent">Agent</a-option>
              <a-option value="blueprint">蓝图</a-option>
              <a-option value="cron_schedule">定时调度</a-option>
            </a-select>
            <a-range-picker
              v-model="filterTimeRange"
              allow-clear
              style="width: 260px"
              @change="handleSearch"
            />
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
              :data="filteredItems"
              :pagination="false"
              :table-layout-fixed="true"
              :expandable="expandable"
              row-key="id"
            >
              <template #expand-icon="{ expanded }">
                <icon-right :style="{ transform: expanded ? 'rotate(90deg)' : 'none' }" />
              </template>
              <template #expand-row="{ record }">
                <EventDiffView :record="record" />
              </template>
              <template #time="{ record }">
                {{ formatEventTime(record.time || record.created_at) }}
              </template>
              <template #operator="{ record }">
                {{ eventOperator(record) }}
              </template>
              <template #type="{ record }">
                <a-tag size="small" color="arcoblue">
                  {{ eventTypeLabel(record.type) }}
                </a-tag>
              </template>
              <template #kind="{ record }">
                {{ eventKindLabel(record.resource_kind) }}
              </template>
              <template #resource="{ record }">
                <div class="name-cell">
                  <a
                    v-if="canOpenEventResource(record)"
                    class="primary-link"
                    href="javascript:;"
                    @click.prevent="openResource(record)"
                  >
                    {{ record.resource_name || '-' }}
                  </a>
                  <span v-else class="primary-text">{{ record.resource_name || '-' }}</span>
                  <span class="muted-text">{{ eventSummary(record) }}</span>
                </div>
              </template>
              <template #diff="{ record }">
                <a-tag v-if="record.is_diff" size="small" color="orangered">有差异</a-tag>
                <span v-else class="muted-text">-</span>
              </template>
              <template #empty>
                <a-empty description="暂无操作记录">
                  <p class="empty-hint">调整筛选条件或稍后再试</p>
                </a-empty>
              </template>
            </a-table>
          </div>

          <div class="list-pagination">
            <a-pagination
              :total="pagination.total"
              :current="pagination.current"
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
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EventDiffView from '@/components/EventDiffView.vue'
import {
  EVENT_TYPE_OPTIONS,
  canOpenEventResource,
  ensureEventCatalog,
  eventKindLabel,
  eventOperator,
  eventResourceRoute,
  eventSummary,
  eventTypeLabel,
  formatEventTime,
  resolveEventOperatorLabels,
} from '@/utils/operationLog'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const items = ref([])
const filterKind = ref(undefined)
const filterType = ref(undefined)
const filterOperator = ref('')
const filterActorKind = ref(undefined)
const filterSpaceCode = ref('')
const filterKeywords = ref('')
const filterTimeRange = ref([])
const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const actorKindPreset = computed(() => filterActorKind.value === 'service_account')

const expandable = {
  title: '',
  width: 36,
}

const columns = [
  { title: '时间', slotName: 'time', width: 170 },
  { title: '操作人', slotName: 'operator', width: 110 },
  { title: '操作', slotName: 'type', width: 110 },
  { title: '资源类型', slotName: 'kind', width: 90 },
  { title: '资源 / 说明', slotName: 'resource' },
  { title: '差异', slotName: 'diff', width: 80, align: 'center' },
]

const filteredItems = computed(() => {
  const kw = filterKeywords.value.trim().toLowerCase()
  if (!kw) return items.value
  return items.value.filter((item) => {
    const name = String(item.resource_name || '').toLowerCase()
    const msg = String(item.message || '').toLowerCase()
    return name.includes(kw) || msg.includes(kw)
  })
})

function toDayBoundary(value, endOfDay) {
  if (!value) return ''
  const d = value instanceof Date ? new Date(value) : new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  if (endOfDay) {
    d.setHours(23, 59, 59, 999)
  } else {
    d.setHours(0, 0, 0, 0)
  }
  return d.toISOString()
}

const applyRouteQuery = () => {
  const q = route.query || {}
  if (q.actor_kind) filterActorKind.value = String(q.actor_kind)
  if (q.operator) filterOperator.value = String(q.operator)
  if (q.resource_kind) filterKind.value = String(q.resource_kind)
  if (q.type) filterType.value = String(q.type)
  if (q.space_code) filterSpaceCode.value = String(q.space_code)
  if (q.keywords) filterKeywords.value = String(q.keywords)
}

const loadData = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
      order_by: 'DESC',
    }
    if (filterKind.value) {
      params.resource_kind = filterKind.value
    }
    if (filterType.value) {
      params.type = filterType.value
    }
    const operator = filterOperator.value.trim()
    if (operator) {
      params.operator = operator
    }
    if (filterActorKind.value) {
      params.actor_kind = filterActorKind.value
    }
    if (filterSpaceCode.value.trim()) {
      params.space_code = filterSpaceCode.value.trim()
    }
    const range = filterTimeRange.value || []
    if (range[0]) {
      params.start_time = toDayBoundary(range[0], false)
    }
    if (range[1]) {
      params.end_time = toDayBoundary(range[1], true)
    }
    const resp = await API.flow.EventList(params)
    items.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
    await resolveEventOperatorLabels(items.value)
  } catch {
    items.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadData()
}

const resetFilters = () => {
  filterKind.value = undefined
  filterType.value = undefined
  filterOperator.value = ''
  filterActorKind.value = undefined
  filterSpaceCode.value = ''
  filterKeywords.value = ''
  filterTimeRange.value = []
  handleSearch()
}

const onPageChange = (page) => {
  pagination.current = page
  loadData()
}

const openResource = (record) => {
  const routeLoc = eventResourceRoute(record)
  if (routeLoc) router.push(routeLoc)
}

onMounted(async () => {
  applyRouteQuery()
  await ensureEventCatalog()
  await loadData()
})
</script>

<style scoped>
.search-input {
  width: 240px;
  max-width: 100%;
}

.table-spin {
  display: block;
  width: 100%;
  min-height: 240px;
}

.name-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  min-width: 0;
}

.primary-link,
.primary-text {
  font-weight: 500;
  color: var(--color-text-1);
}

.primary-link {
  color: rgb(var(--link-6));
  text-decoration: none;
}

.primary-link:hover {
  color: rgb(var(--link-5));
}

.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}

.empty-hint {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--color-text-3);
}

:deep(.arco-table-expand-content .arco-table-td) {
  background: var(--color-fill-1);
}
</style>
