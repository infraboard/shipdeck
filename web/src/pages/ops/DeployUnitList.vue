<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">服务部署</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          管理部署单元：服务在某环境下的运行载体。列表可看健康、最近发布、是否承接流量；详情里改配置、看实例与部署记录。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="mdeploy.deploy:write">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建部署单元
            </a-button>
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
            :class="{ 'is-active': !filterStatus && !filterUnhealthy }"
            @click="setStatusFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in DEPLOY_UNIT_STATUS_OPTIONS"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterStatus === opt.value }"
            @click="setStatusFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterUnhealthy, 'is-alert': filterUnhealthy }"
            @click="toggleUnhealthy"
          >
            不健康
          </button>
        </div>

        <div v-if="hasScopeFilter" class="scope-chips">
          <a-tag v-if="filterServiceId" closable @close="clearServiceFilter">
            服务：{{ filterServiceLabel || '已筛选' }}
          </a-tag>
          <a-tag v-if="filterEnvironmentId" closable @close="clearEnvironmentFilter">
            环境：{{ environmentFilterLabel }}
          </a-tag>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索部署单元名称"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterPlatform"
              placeholder="全部平台"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="k8s">K8s</a-option>
              <a-option value="vm">虚拟机</a-option>
              <a-option value="aws">AWS</a-option>
            </a-select>
            <a-select
              v-model="filterCapacityClass"
              placeholder="容量类型"
              allow-clear
              style="width: 120px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label"
              />
            </a-select>
            <a-select
              v-model="filterReleaseShape"
              placeholder="发布形态"
              allow-clear
              style="width: 120px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label"
              />
            </a-select>
            <a-input
              v-model="filterLaneId"
              placeholder="泳道 ID"
              allow-clear
              style="width: 140px"
              @press-enter="handleSearch"
              @clear="handleSearch"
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
              :data="list"
              :pagination="false"
              row-key="id"
            >
              <template #empty>
                <a-empty :description="emptyDescription">
                  <a-button v-if="showCreateEmptyCta" type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个部署单元
                  </a-button>
                  <a-button v-else-if="filterUnhealthy" @click="toggleUnhealthy">
                    清除「不健康」筛选
                  </a-button>
                  <a-button v-else-if="filterServiceId" @click="clearServiceFilter">
                    清除服务筛选
                  </a-button>
                  <a-button v-else-if="filterEnvironmentId" @click="clearEnvironmentFilter">
                    清除环境筛选
                  </a-button>
                </a-empty>
              </template>
              <template #name="{ record }">
                <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                  {{ record.name }}
                </a>
              </template>
              <template #health="{ record }">
                <a-tag size="small" :color="deployUnitHealthColor(record.health)">
                  {{ deployUnitHealthLabel(record.health) }}
                </a-tag>
              </template>
              <template #platform="{ record }">
                <a-tag>{{ record.platform }}</a-tag>
                <a-tag color="arcoblue" style="margin-left: 4px">{{ record.kind }}</a-tag>
              </template>
              <template #spec_profile="{ record }">
                <span>{{ record.spec_profile ? dsProfileLabel(record.spec_profile) : '-' }}</span>
              </template>
              <template #release_profile="{ record }">
                <div class="release-profile-cell">
                  <a-tag size="small" color="purple">
                    {{ deployUnitCapacityClassLabel(record.capacity_class) }}
                  </a-tag>
                  <a-tag size="small">{{ deployUnitReleaseShapeLabel(record.release_shape) }}</a-tag>
                  <a-tag
                    v-if="record.lane_integrity && !record.lane_integrity.complete"
                    size="small"
                    color="orangered"
                  >
                    泳道未齐
                  </a-tag>
                  <div v-if="record.lane_id || record.slot_role" class="muted-text">
                    {{ record.lane_id || '-' }}
                    <span v-if="record.slot_role"> · {{ deployUnitSlotRoleLabel(record.slot_role) }}</span>
                  </div>
                </div>
              </template>
              <template #status="{ record }">
                <a-space :size="4">
                  <a-tag size="small" :color="deployUnitPhaseColor(record.phase || 'pending')">
                    {{ deployUnitPhaseLabel(record.phase || 'pending') }}
                  </a-tag>
                  <a-badge
                    :status="record.status === 'active' ? 'success' : record.status === 'deleting' ? 'warning' : 'default'"
                    :text="deployUnitStatusLabel(record.status)"
                  />
                </a-space>
              </template>
              <template #replicas="{ record }">
                {{ record.ready_replicas ?? 0 }} / {{ record.desired_replicas ?? 0 }}
              </template>
              <template #traffic="{ record }">
                <a-tag
                  v-if="record.traffic_binding || record.lane_id"
                  size="small"
                  :color="record.traffic_binding?.is_active ? 'green' : 'gray'"
                >
                  {{ record.traffic_binding?.is_active ? '承接' : '未承接' }}
                </a-tag>
                <span v-else class="muted-text">—</span>
              </template>
              <template #last_release="{ record }">
                <a
                  v-if="record.last_release"
                  class="last-release-cell"
                  href="javascript:;"
                  @click.prevent="goLastRelease(record)"
                >
                  <a-tag size="small" :color="deployUnitLastReleaseColor(record.last_release.outcome)">
                    {{ deployUnitLastReleaseLabel(record.last_release.outcome) }}
                  </a-tag>
                  <div
                    v-if="record.last_release.completed_at"
                    class="muted-text"
                  >
                    {{ formatDeployUnitRelativeTime(record.last_release.completed_at) }}
                  </div>
                </a>
                <span v-else class="muted-text">尚未发布</span>
              </template>
              <template #ops="{ record }">
                <div class="actions-cell">
                  <a-button
                    v-if="record.lane_integrity && !record.lane_integrity.complete"
                    type="text"
                    size="small"
                    @click="goCompleteSibling(record)"
                  >
                    <template #icon><icon-plus /></template>
                    补齐
                  </a-button>
                  <a-dropdown trigger="click" position="br">
                    <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                      <template #icon><icon-more-vertical /></template>
                    </a-button>
                    <template #content>
                      <PermAction code="mdeploy.deploy:write">
                        <template #default="{ disabled }">
                          <a-doption
                            class="actions-more-item actions-more-danger"
                            :disabled="disabled || record.status === 'deleting'"
                            @click="confirmDelete(record)"
                          >
                            <icon-delete /> 删除
                          </a-doption>
                        </template>
                      </PermAction>
                    </template>
                  </a-dropdown>
                </div>
              </template>
            </a-table>
          </div>
          <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
            <a-pagination
              :total="pagination.total"
              :current="pagination.current"
              :page-size="pagination.pageSize"
              show-total
              @change="handlePageChange"
            />
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconDelete, IconMoreVertical, IconPlus, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { dsProfileLabel, ensureDeploySpecCatalog } from '@/utils/deploySpec'
import {
  DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS,
  DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS,
  DEPLOY_UNIT_STATUS_OPTIONS,
  deployUnitCapacityClassLabel,
  deployUnitHealthColor,
  deployUnitHealthLabel,
  deployUnitLastReleaseColor,
  deployUnitLastReleaseLabel,
  deployUnitPhaseColor,
  deployUnitPhaseLabel,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
  deployUnitStatusLabel,
  ensureDeployUnitCatalog,
  formatDeployUnitRelativeTime,
  lastReleaseListRoute,
} from '@/utils/deployUnit'
import PermAction from '@/components/PermAction.vue'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterPlatform = ref(undefined)
const filterStatus = ref(undefined)
const filterCapacityClass = ref(undefined)
const filterReleaseShape = ref(undefined)
const filterLaneId = ref('')
const filterEnvironmentId = ref('')
const filterServiceId = ref('')
const filterServiceLabel = ref('')
const filterUnhealthy = ref(false)
const pagination = reactive({ current: 1, pageSize: 20, total: 0 })

const hasScopeFilter = computed(
  () => Boolean(filterServiceId.value?.trim() || filterEnvironmentId.value?.trim()),
)

const environmentFilterLabel = computed(() => {
  const id = filterEnvironmentId.value?.trim()
  if (!id) return ''
  const hit = (list.value || []).find((row) => row.environment_id === id)
  return hit?.env_name || id
})

const emptyDescription = computed(() => {
  if (filterUnhealthy.value) return '没有不健康的部署单元'
  if (filterServiceId.value) return '该服务没有部署单元'
  if (filterEnvironmentId.value) return '该环境没有部署单元'
  return '暂无部署单元'
})

const showCreateEmptyCta = computed(
  () => !filterUnhealthy.value && !filterServiceId.value && !filterEnvironmentId.value,
)

const columns = [
  { title: '名称', dataIndex: 'name', slotName: 'name', width: 168 },
  { title: '健康', slotName: 'health', width: 88 },
  { title: '就绪', slotName: 'replicas', width: 80 },
  { title: '流量', slotName: 'traffic', width: 80 },
  { title: '最近发布', slotName: 'last_release', width: 132 },
  { title: '运行态', slotName: 'status', width: 168 },
  { title: '环境', dataIndex: 'env_name', width: 100, ellipsis: true, tooltip: true },
  { title: '平台 / 形态', slotName: 'platform', width: 148 },
  { title: '发布档案', slotName: 'release_profile', width: 176 },
  { title: '规格类型', slotName: 'spec_profile', width: 92 },
  { title: '操作', slotName: 'ops', width: 112, align: 'center' },
]

const loadList = async () => {
  loading.value = true
  try {
    const params = {
      page_size: pagination.pageSize,
      page_number: pagination.current,
    }
    if (searchKey.value) params.keywords = searchKey.value
    if (filterPlatform.value) params.platform = filterPlatform.value
    if (filterStatus.value) params.status = filterStatus.value
    if (filterCapacityClass.value) params.capacity_class = filterCapacityClass.value
    if (filterReleaseShape.value) params.release_shape = filterReleaseShape.value
    if (filterLaneId.value?.trim()) params.lane_id = filterLaneId.value.trim()
    if (filterEnvironmentId.value?.trim()) params.environment_id = filterEnvironmentId.value.trim()
    if (filterServiceId.value?.trim()) params.service_id = filterServiceId.value.trim()
    if (filterUnhealthy.value) params.unhealthy = true
    const resp = await API.mdeploy.DeployUnitList(params)
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  persistListQuery()
  loadList()
}

const persistListQuery = () => {
  const q = { ...route.query }
  const put = (key, val) => {
    const v = String(val || '').trim()
    if (v) q[key] = v
    else delete q[key]
  }
  put('service_id', filterServiceId.value)
  if (filterServiceId.value?.trim() && filterServiceLabel.value?.trim()) {
    q.service = filterServiceLabel.value.trim()
  } else {
    delete q.service
  }
  put('environment_id', filterEnvironmentId.value)
  put('lane_id', filterLaneId.value)
  if (filterUnhealthy.value) q.unhealthy = '1'
  else delete q.unhealthy
  const same =
    String(route.query.service_id || '') === String(q.service_id || '') &&
    String(route.query.service || '') === String(q.service || '') &&
    String(route.query.environment_id || '') === String(q.environment_id || '') &&
    String(route.query.lane_id || '') === String(q.lane_id || '') &&
    Boolean(route.query.unhealthy === '1' || route.query.unhealthy === 'true') ===
      Boolean(q.unhealthy)
  if (same) return
  router.replace({ query: q })
}

const setStatusFilter = (status) => {
  filterStatus.value = status
  if (status === undefined) filterUnhealthy.value = false
  handleSearch()
}

const toggleUnhealthy = () => {
  filterUnhealthy.value = !filterUnhealthy.value
  handleSearch()
}

const clearServiceFilter = () => {
  filterServiceId.value = ''
  filterServiceLabel.value = ''
  handleSearch()
}

const clearEnvironmentFilter = () => {
  filterEnvironmentId.value = ''
  handleSearch()
}

const resetFilters = () => {
  searchKey.value = ''
  filterPlatform.value = undefined
  filterStatus.value = undefined
  filterCapacityClass.value = undefined
  filterReleaseShape.value = undefined
  filterLaneId.value = ''
  filterEnvironmentId.value = ''
  filterServiceId.value = ''
  filterServiceLabel.value = ''
  filterUnhealthy.value = false
  handleSearch()
}

const applyRouteFilters = () => {
  const q = route.query || {}
  if (typeof q.lane_id === 'string' && q.lane_id.trim()) {
    filterLaneId.value = q.lane_id.trim()
  }
  if (typeof q.environment_id === 'string' && q.environment_id.trim()) {
    filterEnvironmentId.value = q.environment_id.trim()
  }
  if (typeof q.service_id === 'string' && q.service_id.trim()) {
    filterServiceId.value = q.service_id.trim()
  }
  if (typeof q.service === 'string' && q.service.trim()) {
    filterServiceLabel.value = q.service.trim()
  }
  const uh = q.unhealthy
  filterUnhealthy.value = uh === '1' || uh === 'true' || uh === true
}

const handlePageChange = (page) => {
  pagination.current = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'DeployUnitCreate' })
}

const goDetail = (record) => {
  router.push({ name: 'DeployUnitDetail', params: { id: record.id } })
}

const goLastRelease = (record) => {
  const loc = lastReleaseListRoute(record)
  if (!loc) {
    goDetail(record)
    return
  }
  router.push(loc)
}

/** 列表「补齐」：跳创建向导，仅创建缺少槽位 */
const goCompleteSibling = (record) => {
  if (!record?.lane_id) return
  const shape = record.release_shape || 'blue_green'
  const sessionType =
    shape === 'multi_slot' ? 'canary' : shape === 'gray' ? 'gray' : shape === 'blue_green' ? 'blue_green' : 'rolling'
  const name = record.platform === 'vm' ? 'DeployUnitCreateVm' : 'DeployUnitCreateK8s'
  const missing = (record.lane_integrity?.missing || [])[0] || ''
  router.push({
    name,
    query: {
      session_type: sessionType,
      lane_id: record.lane_id || '',
      service_id: record.service_id || '',
      environment_id: record.environment_id || '',
      app_id: record.app_id || '',
      capacity_class: record.capacity_class || '',
      release_shape: shape,
      slot_role: missing,
    },
  })
}

const confirmDelete = (record) => {
  if (!record?.id || record.status === 'deleting') return
  Modal.confirm({
    title: '删除部署单元',
    content: `确认删除「${record.name}」？部署单元及其配置关联将被移除，此操作不可恢复。`,
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      try {
        await API.mdeploy.DeleteDeployUnit(record.id)
        Message.success('已删除')
        await loadList()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      }
    },
  })
}

onMounted(async () => {
  applyRouteFilters()
  await Promise.all([ensureDeploySpecCatalog(), ensureDeployUnitCatalog()])
  await loadList()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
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

.status-chip.is-alert.is-active {
  border-color: rgb(var(--orange-6));
  background: rgba(var(--orange-1), 0.55);
  color: rgb(var(--orange-6));
}

.status-chip-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.status-chip.is-active .status-chip-count {
  color: rgb(var(--primary-6));
}

.scope-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: -6px 0 14px;
}

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}
.release-profile-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.last-release-cell {
  display: inline-flex;
  flex-direction: column;
  gap: 4px;
  text-decoration: none;
}
.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
