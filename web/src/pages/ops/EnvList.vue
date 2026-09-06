<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">环境管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
    <p class="detail-hero-desc">
      管理部署目标环境；生命周期：筹备中 → 可用 → 即将关闭 → 已关闭 → 已归档
    </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button @click="goDeployUnits">服务部署</a-button>
          <PermAction code="cmdb.env:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建环境
              </a-button>
            </template>
          </PermAction>
        </a-space>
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
            v-for="opt in ENV_STATUS_OPTIONS"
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
            v-model="keywords"
            placeholder="搜索编码、名称或环境公告"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterType"
              placeholder="全部类型"
              allow-clear
              style="width: 130px"
              @change="onTypeFilterChange"
            >
              <a-option
                v-for="opt in ENV_TYPE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterPurpose"
              placeholder="全部用途"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in purposeFilterOptions"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterProvider"
              placeholder="全部平台"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in ENV_PROVIDER_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterVisibility"
              placeholder="全部可见性"
              allow-clear
              style="width: 130px"
              @change="handleSearch"
            >
              <a-option value="public">公开</a-option>
              <a-option value="private">私有</a-option>
            </a-select>
            <a-select
              v-model="filterProduction"
              placeholder="生产级"
              allow-clear
              style="width: 120px"
              @change="handleSearch"
            >
              <a-option :value="true">仅生产级</a-option>
              <a-option :value="false">非生产级</a-option>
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
              :data="items"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ envDisplayTitle(record) }}
                  </a>
                  <span class="muted-text"><code>{{ record.name }}</code></span>
                </div>
              </template>
              <template #type="{ record }">
                <a-space :size="4" wrap>
                  <a-tag size="small" color="arcoblue">{{ envTypeLabel(record.type) }}</a-tag>
                  <a-tag
                    v-if="record.purpose && record.purpose !== 'general'"
                    size="small"
                    color="cyan"
                  >
                    {{ envPurposeLabel(record.purpose) }}
                  </a-tag>
                </a-space>
              </template>
              <template #visibility="{ record }">
                <a-tag
                  size="small"
                  :color="record.visibility === 'public' ? 'green' : 'orangered'"
                >
                  {{ envVisibilityLabel(record.visibility) }}
                </a-tag>
              </template>
              <template #provider="{ record }">
                {{ envProviderLabel(record.provider) }}
              </template>
              <template #status="{ record }">
                <a-badge
                  :status="envStatusBadge(record.status)"
                  :text="envStatusLabel(record.status)"
                />
              </template>
              <template #flags="{ record }">
                <a-space :size="4">
                  <a-tag v-if="record.is_production" size="small" color="orangered">生产级</a-tag>
                  <a-tag v-if="record.require_approval" size="small" color="purple">需审批</a-tag>
                </a-space>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="cmdb.env:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="goEdit(record)">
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
                        <a-doption @click="goDeployUnitsForEnv(record)">
                          <span class="actions-more-item">
                            <icon-apps />
                            查看部署单元
                          </span>
                        </a-doption>
                        <PermAction code="cmdb.env:manage">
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
                <a-empty description="暂无环境">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个环境
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>

          <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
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
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus, IconRefresh, IconEdit, IconMoreVertical, IconDelete, IconApps } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  ENV_PROVIDER_OPTIONS,
  ENV_PURPOSE_OPTIONS,
  ENV_STATUS_OPTIONS,
  ENV_TYPE_OPTIONS,
  ensureEnvironmentCatalog,
  envDisplayTitle,
  envProviderLabel,
  envPurposeLabel,
  envPurposeOptionsForType,
  envStatusBadge,
  envStatusLabel,
  envTypeLabel,
  envVisibilityLabel,
} from '@/utils/environment'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const items = ref([])
const keywords = ref('')
const filterType = ref(undefined)
const filterPurpose = ref(undefined)
const filterProvider = ref(undefined)
const filterStatus = ref(undefined)
const filterVisibility = ref(undefined)
const filterProduction = ref(undefined)
const pagination = reactive({ current: 1, pageSize: 20, total: 0 })

const purposeFilterOptions = computed(() => {
  if (filterType.value) return envPurposeOptionsForType(filterType.value)
  return ENV_PURPOSE_OPTIONS
})

const columns = [
  { title: '环境', slotName: 'name', width: 220, ellipsis: true },
  { title: '类型 / 用途', slotName: 'type', width: 160 },
  { title: '可见性', slotName: 'visibility', width: 80 },
  { title: '平台', slotName: 'provider', width: 110 },
  { title: '地域', dataIndex: 'region', ellipsis: true },
  { title: '状态', slotName: 'status', width: 120 },
  { title: '治理', slotName: 'flags', width: 140 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const loadData = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
    }
    if (keywords.value.trim()) params.keywords = keywords.value.trim()
    if (filterType.value) params.type = filterType.value
    if (filterPurpose.value) params.purpose = filterPurpose.value
    if (filterProvider.value) params.provider = filterProvider.value
    if (filterStatus.value) params.status = filterStatus.value
    if (filterVisibility.value) params.visibility = filterVisibility.value
    if (filterProduction.value !== undefined && filterProduction.value !== null && filterProduction.value !== '') {
      params.is_production = filterProduction.value
    }
    const resp = await API.cmdb.EnvironmentList(params)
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

const onTypeFilterChange = () => {
  if (filterPurpose.value) {
    const allowed = purposeFilterOptions.value.map((o) => o.value)
    if (!allowed.includes(filterPurpose.value)) {
      filterPurpose.value = undefined
    }
  }
  handleSearch()
}

const setStatusFilter = (status) => {
  filterStatus.value = status
  handleSearch()
}

const resetFilters = () => {
  keywords.value = ''
  filterType.value = undefined
  filterPurpose.value = undefined
  filterProvider.value = undefined
  filterStatus.value = undefined
  filterVisibility.value = undefined
  filterProduction.value = undefined
  handleSearch()
}

const onPageChange = (page) => {
  pagination.current = page
  loadData()
}

const goCreate = () => router.push({ name: 'EnvCreate' })
const goDetail = (record) => router.push({ name: 'EnvDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'EnvEdit', params: { id: record.id } })
const goDeployUnits = () => router.push({ name: 'DeployUnitList' })
const goDeployUnitsForEnv = (record) =>
  router.push({ name: 'DeployUnitList', query: { environment_id: String(record.id) } })

const confirmDelete = (record) => {
  Modal.warning({
    title: '删除环境',
    content: `确认删除环境「${envDisplayTitle(record)}」？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.cmdb.DeleteEnvironment(record.id)
      Message.success('已删除')
      loadData()
    },
  })
}

onMounted(async () => {
  await ensureEnvironmentCatalog()
  await loadData()
})
</script>

<style scoped>
.search-input {
  width: 240px;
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
</style>
