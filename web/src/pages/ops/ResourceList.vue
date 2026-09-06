<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">资源检索</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          多云统一资源池：默认展示可见环境下全部资源（分页）；可按环境 / IP / 标签筛选
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button @click="goEnvManage">环境管理</a-button>
          <a-button type="outline" :loading="loading" @click="loadData">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </a-space>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="status-chips">
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': !filterPhase }"
            @click="setPhaseFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in phaseOptions"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterPhase === opt.value }"
            @click="setPhaseFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="keywords"
            placeholder="名称 / 实例 ID / 描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterEnvId"
              placeholder="全部环境"
              allow-clear
              allow-search
              :loading="envLoading"
              style="width: 200px"
              @change="handleSearch"
            >
              <a-option
                v-for="env in envOptions"
                :key="env.id"
                :value="env.id"
                :label="envDisplayTitle(env)"
              >
                {{ envDisplayTitle(env) }}
              </a-option>
            </a-select>
            <a-input
              v-model="filterIP"
              placeholder="IP 精确匹配"
              allow-clear
              style="width: 150px"
              @press-enter="handleSearch"
              @clear="handleSearch"
            />
            <a-select
              v-model="filterVendor"
              placeholder="厂商"
              allow-clear
              style="width: 120px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in vendorOptions"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterType"
              placeholder="类型"
              allow-clear
              style="width: 110px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in typeOptions"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-input
              v-model="filterCategory"
              placeholder="产品细分"
              allow-clear
              style="width: 120px"
              @press-enter="handleSearch"
              @clear="handleSearch"
            />
            <a-input
              v-model="filterLabelPairs"
              placeholder="标签 app=foo,owner=ops"
              allow-clear
              style="width: 200px"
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
              :data="items"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
              class="table-scroll-x"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ resourceDisplayName(record) }}
                  </a>
                  <span class="muted-text"><code>{{ record.external_id }}</code></span>
                </div>
              </template>
              <template #vendor="{ record }">
                {{ resourceVendorLabel(record.vendor) }}
              </template>
              <template #type="{ record }">
                <a-tag size="small" color="arcoblue">
                  {{ resourceTypeLabel(record.type) }}
                </a-tag>
                <span v-if="record.category" class="muted-text cat">{{ record.category }}</span>
              </template>
              <template #phase="{ record }">
                <a-badge
                  :status="resourcePhaseBadge(record.phase)"
                  :text="resourcePhaseLabel(record.phase)"
                />
              </template>
              <template #ip="{ record }">
                <code v-if="resourcePrimaryIP(record)">{{ resourcePrimaryIP(record) }}</code>
                <span v-else class="muted-text">-</span>
              </template>
              <template #alloc="{ record }">
                <a-tag size="small">{{ resourceAllocLabel(record.alloc_mode) }}</a-tag>
                <span v-if="record.namespace" class="muted-text cat">{{ record.namespace }}</span>
              </template>
              <template #source="{ record }">
                {{ resourceSourceLabel(record.source) }}
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="cmdb.resource:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="openAssign(record)">
                          <template #icon><icon-apps /></template>
                          {{ isResourceAssigned(record) ? '改分配' : '分配' }}
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction v-if="canSyncResource(record)" code="cmdb.resource:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="openSync(record)">
                          <template #icon><icon-sync /></template>
                          同步
                        </a-button>
                      </template>
                    </PermAction>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <PermAction
                          v-if="isResourceAssigned(record)"
                          code="cmdb.resource:manage"
                        >
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="confirmUnassign(record)">
                              <span class="actions-more-item">
                                <icon-undo />
                                取消分配
                              </span>
                            </a-doption>
                          </template>
                        </PermAction>
                        <PermAction code="cmdb.resource:manage">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="reallocateOne(record)">
                              <span class="actions-more-item">
                                <icon-refresh />
                                重算分配
                              </span>
                            </a-doption>
                          </template>
                        </PermAction>
                        <PermAction code="cmdb.resource:manage">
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
                <a-empty description="暂无匹配资源" />
              </template>
            </a-table>
          </div>

          <div v-if="pagination.total > 0" class="list-pagination">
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

    <a-modal
      v-model:visible="assignVisible"
      :title="assignRecord && isResourceAssigned(assignRecord) ? '改分配到空间' : '分配到空间'"
      :footer="false"
      unmount-on-close
      @cancel="closeAssign"
    >
      <p class="assign-hint">
        将资源
        <strong>{{ resourceDisplayName(assignRecord) }}</strong>
        手动分配到目标空间（alloc_mode=manual）。
      </p>
      <a-form :model="assignForm" layout="vertical">
        <a-form-item label="目标空间" required>
          <a-select
            v-model="assignForm.namespace"
            placeholder="选择空间"
            allow-search
            :loading="nsLoading"
          >
            <a-option
              v-for="ns in nsOptions"
              :key="ns.code"
              :value="ns.code"
              :label="ns.name || ns.code"
            >
              {{ ns.name || ns.code }}
              <span v-if="ns.name && ns.name !== ns.code" class="muted-text">（{{ ns.code }}）</span>
            </a-option>
          </a-select>
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        :ok-text="assignRecord && isResourceAssigned(assignRecord) ? '确认改分配' : '确认分配'"
        :loading="assignSubmitting"
        :block-reason="assignBlockReason"
        @cancel="closeAssign"
        @ok="submitAssign"
      />
    </a-modal>

    <ResourceSyncModal
      v-model:visible="syncModalVisible"
      :resource="syncRecord"
      @success="loadData"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconApps,
  IconDelete,
  IconMoreVertical,
  IconRefresh,
  IconSync,
  IconUndo,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import ResourceSyncModal from '@/components/ResourceSyncModal.vue'
import PermAction from '@/components/PermAction.vue'
import { envDisplayTitle } from '@/utils/environment'
import {
  canSyncResource,
  ensureResourceCatalog,
  isResourceAssigned,
  resourceAllocLabel,
  resourceDisplayName,
  resourcePhaseBadge,
  resourcePhaseLabel,
  resourcePhaseOptions,
  resourcePrimaryIP,
  resourceSourceLabel,
  resourceTypeLabel,
  resourceTypeOptions,
  resourceVendorLabel,
  resourceVendorOptions,
} from '@/utils/resource'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const envLoading = ref(false)
const items = ref([])
const envOptions = ref([])
const vendorOptions = ref([])
const typeOptions = ref([])
const phaseOptions = ref([])
const keywords = ref('')
const filterEnvId = ref(undefined)
const filterIP = ref('')
const filterVendor = ref(undefined)
const filterType = ref(undefined)
const filterPhase = ref(undefined)
const filterCategory = ref('')
const filterLabelPairs = ref('')
const pagination = reactive({ current: 1, pageSize: 20, total: 0 })

const columns = [
  { title: '资源', slotName: 'name', width: 200, ellipsis: true },
  { title: '厂商', slotName: 'vendor', width: 90 },
  { title: '类型', slotName: 'type', width: 130 },
  { title: '地域', dataIndex: 'region', width: 120, ellipsis: true },
  { title: '运行态', slotName: 'phase', width: 110 },
  { title: '主 IP', slotName: 'ip', width: 140 },
  { title: '分配', slotName: 'alloc', width: 140 },
  { title: '来源', slotName: 'source', width: 70 },
  { title: '操作', slotName: 'actions', width: 200, align: 'center' },
]

const syncModalVisible = ref(false)
const syncRecord = ref(null)
const assignVisible = ref(false)
const assignSubmitting = ref(false)
const assignRecord = ref(null)
const assignForm = reactive({ namespace: undefined })
const nsOptions = ref([])
const nsLoading = ref(false)

const loadEnvs = async () => {
  try {
    envLoading.value = true
    const resp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
    envOptions.value = resp?.items || []
  } catch {
    envOptions.value = []
  } finally {
    envLoading.value = false
  }
}

const loadData = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
    }
    if (filterEnvId.value) params.environment_id = filterEnvId.value
    if (filterIP.value.trim()) params.ip = filterIP.value.trim()
    if (filterLabelPairs.value.trim()) params.label_pairs = filterLabelPairs.value.trim()
    if (keywords.value.trim()) params.keywords = keywords.value.trim()
    if (filterVendor.value) params.vendor = filterVendor.value
    if (filterType.value) params.type = filterType.value
    if (filterPhase.value) params.phase = filterPhase.value
    if (filterCategory.value.trim()) params.category = filterCategory.value.trim()

    const resp = await API.cmdb.ResourceList(params)
    items.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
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

const setPhaseFilter = (phase) => {
  filterPhase.value = phase
  handleSearch()
}

const resetFilters = () => {
  keywords.value = ''
  filterEnvId.value = undefined
  filterIP.value = ''
  filterVendor.value = undefined
  filterType.value = undefined
  filterPhase.value = undefined
  filterCategory.value = ''
  filterLabelPairs.value = ''
  handleSearch()
}

const goEnvManage = () => router.push({ name: 'EnvManage' })

const assignBlockReason = computed(() => {
  if (!String(assignForm.namespace || '').trim()) return '请选择目标空间'
  return ''
})

const onPageChange = (page) => {
  pagination.current = page
  loadData()
}

const goDetail = (record) => {
  router.push({ name: 'ResourceDetail', params: { id: record.id } })
}

const openSync = (record) => {
  syncRecord.value = record
  syncModalVisible.value = true
}

const loadNamespaces = async () => {
  try {
    nsLoading.value = true
    const resp = await API.mcenter.MyNamespaceList()
    nsOptions.value = resp?.items || []
  } catch {
    nsOptions.value = []
  } finally {
    nsLoading.value = false
  }
}

const openAssign = async (record) => {
  assignRecord.value = record
  assignForm.namespace = record?.namespace || undefined
  assignVisible.value = true
  await loadNamespaces()
}

const closeAssign = () => {
  assignVisible.value = false
  assignRecord.value = null
  assignForm.namespace = undefined
}

const submitAssign = async () => {
  if (assignBlockReason.value) {
    Message.warning(assignBlockReason.value)
    return
  }
  const ns = String(assignForm.namespace || '').trim()
  try {
    assignSubmitting.value = true
    await API.cmdb.AssignResource(assignRecord.value.id, { namespace: ns, usage: 'shared' })
    Message.success('分配成功')
    closeAssign()
    await loadData()
  } catch (e) {
    Message.error(e?.message || '分配失败')
  } finally {
    assignSubmitting.value = false
  }
}

const confirmUnassign = (record) => {
  Modal.warning({
    title: '取消分配',
    content: `确认取消资源「${resourceDisplayName(record)}」的空间分配（回环境池）？`,
    hideCancel: false,
    onOk: async () => {
      await API.cmdb.UnassignResource(record.id)
      Message.success('已取消分配')
      loadData()
    },
  })
}

const reallocateOne = async (record) => {
  try {
    await API.cmdb.ReallocateResource(record.id)
    Message.success('已重算分配')
    await loadData()
  } catch (e) {
    Message.error(e?.message || '重算分配失败')
  }
}

const confirmDelete = (record) => {
  Modal.warning({
    title: '删除资源',
    content: `确认软删资源「${resourceDisplayName(record)}」？`,
    hideCancel: false,
    onOk: async () => {
      await API.cmdb.DeleteResource(record.id)
      Message.success('已删除')
      loadData()
    },
  })
}

onMounted(async () => {
  await ensureResourceCatalog()
  vendorOptions.value = resourceVendorOptions()
  typeOptions.value = resourceTypeOptions()
  phaseOptions.value = resourcePhaseOptions()
  await loadEnvs()
  const qEnv = route.query.environment_id
  if (qEnv) filterEnvId.value = String(qEnv)
  if (route.query.ip) filterIP.value = String(route.query.ip)
  await loadData()
})
</script>

<style scoped>
.search-input {
  width: 220px;
  max-width: 100%;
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

.table-spin {
  display: block;
  width: 100%;
  min-height: 240px;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.muted-text {
  font-size: 12px;
  color: var(--color-text-3);
}

.muted-text code {
  font-size: 12px;
}

.cat {
  margin-left: 6px;
}

.assign-hint {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
}
</style>
