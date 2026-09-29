<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">域名管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          平台级 DNS Zone：纳管根域名、Pull 解析镜像、供网关 Host 对账；云同步走插件 Job，不在网关内改 RR。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="cmdb.domain:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              纳管 Zone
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
            :class="{ 'is-active': !filterSyncStatus }"
            @click="setSyncFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in syncStatusOptions"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterSyncStatus === opt.value }"
            @click="setSyncFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="keywords"
            placeholder="搜索根域名 / 备注"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterProvider"
              placeholder="全部提供商"
              allow-clear
              style="width: 180px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in providerOptions"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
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
              <template #apex="{ record }">
                <div class="name-cell">
                  <router-link
                    class="primary-link"
                    :to="{ name: 'DomainZoneDetail', params: { id: record.id } }"
                  >
                    {{ record.apex }}
                  </router-link>
                  <div class="muted-text">{{ domainProviderLabel(record.provider) }}</div>
                </div>
              </template>
              <template #sync="{ record }">
                <a-tag :color="domainSyncStatusColor(record.sync_status)" size="small">
                  {{ domainSyncStatusLabel(record.sync_status) }}
                </a-tag>
                <div v-if="record.last_sync_at" class="muted-text">
                  {{ formatDomainTime(record.last_sync_at) }}
                </div>
              </template>
              <template #records="{ record }">
                <span class="tabular-nums">{{ record.record_count ?? 0 }}</span>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <PermAction code="cmdb.domain:manage">
                    <template #default="{ disabled }">
                      <a-button type="text" :disabled="disabled" @click="openSync(record)">
                        <template #icon><icon-sync /></template>
                        同步
                      </a-button>
                    </template>
                  </PermAction>
                  <a-dropdown>
                    <a-button type="text" class="actions-more-trigger" title="更多">
                      <template #icon><icon-more-vertical /></template>
                    </a-button>
                    <template #content>
                      <PermAction code="cmdb.domain:manage">
                        <template #default="{ disabled }">
                          <a-doption
                            :disabled="disabled"
                            class="actions-more-item actions-more-danger"
                            @click="confirmDelete(record)"
                          >
                            <icon-delete />
                            取消纳管
                          </a-doption>
                        </template>
                      </PermAction>
                    </template>
                  </a-dropdown>
                </div>
              </template>
              <template #empty>
                <a-empty description="暂无域名 Zone">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    纳管第一个 Zone
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            :total="pagination.total"
            :current="pagination.page"
            :page-size="pagination.pageSize"
            show-total
            @change="onPageChange"
          />
        </div>
      </div>
    </div>

    <DomainSyncModal
      v-model:visible="syncModalVisible"
      :zone="syncZone"
      @success="loadList"
    />
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconDelete,
  IconMoreVertical,
  IconPlus,
  IconRefresh,
  IconSync,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DomainSyncModal from '@/components/DomainSyncModal.vue'
import PermAction from '@/components/PermAction.vue'
import {
  domainProviderLabel,
  domainProviderOptions,
  domainSyncStatusColor,
  domainSyncStatusLabel,
  domainSyncStatusOptions,
  ensureDomainCatalog,
  formatDomainTime,
} from '@/utils/domain'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const list = ref([])
const keywords = ref(String(route.query.keywords || ''))
const filterSyncStatus = ref(undefined)
const filterProvider = ref(undefined)
const providerOptions = ref([])
const syncStatusOptions = ref([])
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })
const syncModalVisible = ref(false)
const syncZone = ref(null)

const columns = [
  { title: '根域名', slotName: 'apex', width: 240, ellipsis: true },
  { title: '记录数', slotName: 'records', width: 90 },
  { title: '同步', slotName: 'sync', width: 180 },
  { title: 'DNS Facility', dataIndex: 'facility_ref', ellipsis: true },
  { title: '备注', dataIndex: 'note', ellipsis: true },
  { title: '操作', slotName: 'actions', width: 140, align: 'center' },
]

const loadList = async () => {
  loading.value = true
  try {
    const params = {
      page_size: pagination.pageSize,
      page_number: pagination.page,
    }
    if (keywords.value) params.keywords = keywords.value
    if (filterSyncStatus.value) params.sync_status = filterSyncStatus.value
    if (filterProvider.value) params.provider = filterProvider.value
    const resp = await API.cmdb.DomainZoneList(params)
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch {
    list.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.page = 1
  loadList()
}

const setSyncFilter = (status) => {
  filterSyncStatus.value = status
  handleSearch()
}

const resetFilters = () => {
  keywords.value = ''
  filterSyncStatus.value = undefined
  filterProvider.value = undefined
  handleSearch()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'DomainZoneCreate' })
}

const openSync = (record) => {
  syncZone.value = record
  syncModalVisible.value = true
}

const confirmDelete = (record) => {
  Modal.warning({
    title: '取消纳管 Zone',
    content: `仅删除本地纳管与镜像记录，不会删除云侧域名「${record.apex}」。确认继续？`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.cmdb.DeleteDomainZone(record.id)
        Message.success('已取消纳管')
        await loadList()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      }
    },
  })
}

onMounted(async () => {
  await ensureDomainCatalog()
  providerOptions.value = domainProviderOptions()
  syncStatusOptions.value = domainSyncStatusOptions()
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
  appearance: none;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 6px 12px;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  background: var(--color-bg-2);
  color: var(--color-text-2);
  font: inherit;
  font-size: 13px;
  line-height: 1.4;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease, background 0.15s ease;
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

.status-chip:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}

.status-chip-count {
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-3);
}

.status-chip.is-active .status-chip-count {
  color: rgb(var(--primary-6));
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}
</style>
