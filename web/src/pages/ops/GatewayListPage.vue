<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">网关管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          登记环境南北向入口（默认 APISIX）；按环境共享，不属于空间内的部署业务。切流仍在发布会话中完成。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="mdeploy.gateway:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建网关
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
            :class="{ 'is-active': !filterShareMode }"
            @click="setShareModeFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in GATEWAY_SHARE_MODE_OPTIONS"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterShareMode === opt.value }"
            @click="setShareModeFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索名称或 Admin 地址"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <EnvSelectField
              v-model="environmentId"
              placeholder="全部环境"
              class="env-filter"
            />
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="list" :pagination="false" row-key="facility_id">
              <template #name="{ record }">
                <div class="name-cell">
                  <router-link
                    class="primary-link"
                    :to="{ name: 'GatewayDetail', params: { id: record.facility_id } }"
                  >
                    {{ record.name }}
                  </router-link>
                  <div class="muted-text">{{ record.engine || 'apisix' }}</div>
                </div>
              </template>
              <template #environment="{ record }">
                {{ environmentLabel(record.environment_id) }}
              </template>
              <template #share="{ record }">
                <a-tag :color="gatewayShareModeColor(record.share_mode)" size="small">
                  {{ gatewayShareModeLabel(record.share_mode) }}
                </a-tag>
              </template>
              <template #address="{ record }">
                <code>{{ record.address || '-' }}</code>
              </template>
              <template #status="{ record }">
                <a-tag :color="facilityStatusTagColor(record.status)" size="small">
                  {{ facilityStatusLabel(record.status) }}
                </a-tag>
                <a-tag v-if="record.enabled === false" size="small" color="gray">已停用</a-tag>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <PermAction code="mdeploy.gateway:manage">
                    <template #default="{ disabled }">
                      <a-button type="text" :disabled="disabled" @click="probeRow(record)">
                        <template #icon><icon-check-circle /></template>
                        探测
                      </a-button>
                    </template>
                  </PermAction>
                  <PermAction code="mdeploy.gateway:manage">
                    <template #default="{ disabled }">
                      <a-button type="text" :disabled="disabled" @click="goEdit(record)">
                        <template #icon><icon-edit /></template>
                        编辑
                      </a-button>
                    </template>
                  </PermAction>
                  <a-dropdown>
                    <a-button type="text" class="actions-more-trigger" title="更多">
                      <template #icon><icon-more-vertical /></template>
                    </a-button>
                    <template #content>
                      <PermAction code="mdeploy.gateway:manage">
                        <template #default="{ disabled }">
                          <a-doption
                            :disabled="disabled"
                            class="actions-more-item"
                            @click="toggleEnabled(record)"
                          >
                            {{ record.enabled === false ? '启用' : '停用' }}
                          </a-doption>
                        </template>
                      </PermAction>
                      <PermAction code="mdeploy.gateway:manage">
                        <template #default="{ disabled }">
                          <a-doption
                            :disabled="disabled"
                            class="actions-more-item actions-more-danger"
                            @click="confirmDelete(record)"
                          >
                            <icon-delete />
                            删除
                          </a-doption>
                        </template>
                      </PermAction>
                    </template>
                  </a-dropdown>
                </div>
              </template>
              <template #empty>
                <a-empty description="暂无网关">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个网关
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
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconCheckCircle,
  IconDelete,
  IconEdit,
  IconMoreVertical,
  IconPlus,
  IconRefresh,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EnvSelectField from '@/components/EnvSelectField.vue'
import { facilityStatusLabel, facilityStatusTagColor } from '@/utils/facility'
import {
  GATEWAY_SHARE_MODE_OPTIONS,
  ensureGatewayCatalog,
  gatewayShareModeColor,
  gatewayShareModeLabel,
} from '@/utils/gateway'
import { shortDeployId as shortId } from '@/utils/serviceDeploy'
import PermAction from '@/components/PermAction.vue'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterShareMode = ref(undefined)
const envNameMap = ref(new Map())
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const environmentId = computed({
  get: () => String(route.query.environment_id || ''),
  set: (value) => {
    const query = { ...route.query }
    if (value) query.environment_id = value
    else delete query.environment_id
    router.replace({ query })
  },
})

const environmentLabel = (id) => envNameMap.value.get(id) || shortId(id) || '-'

const columns = [
  { title: '名称', slotName: 'name', width: 200, ellipsis: true },
  { title: '环境', slotName: 'environment', width: 140, ellipsis: true },
  { title: '共享', slotName: 'share', width: 100 },
  { title: 'Admin API', slotName: 'address', ellipsis: true },
  { title: '状态', slotName: 'status', width: 140 },
  { title: '操作', slotName: 'actions', width: 176, align: 'center' },
]

const loadEnvNames = async () => {
  try {
    const resp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    const map = new Map()
    for (const item of resp?.items || []) {
      map.set(item.id, item.display_name || item.name || item.id)
    }
    envNameMap.value = map
  } catch {
    /* ignore */
  }
}

const loadList = async () => {
  loading.value = true
  try {
    const params = {
      page_size: pagination.pageSize,
      page_number: pagination.page,
    }
    if (environmentId.value) params.environment_id = environmentId.value
    if (searchKey.value) params.keywords = searchKey.value
    if (filterShareMode.value) params.share_mode = filterShareMode.value
    const resp = await API.mdeploy.GatewayList(params)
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

const setShareModeFilter = (mode) => {
  filterShareMode.value = mode
  handleSearch()
}

const resetFilters = () => {
  searchKey.value = ''
  filterShareMode.value = undefined
  environmentId.value = ''
  handleSearch()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  const query = environmentId.value ? { environment_id: environmentId.value } : {}
  router.push({ name: 'GatewayCreate', query })
}

const goEdit = (record) => {
  router.push({ name: 'GatewayEdit', params: { id: record.facility_id } })
}

const probeRow = async (record) => {
  try {
    const result = await API.mdeploy.ProbeGatewayById(record.facility_id)
    if (result?.connected) Message.success(result.message || '连通正常')
    else Message.error(result?.message || '探测失败')
  } catch (err) {
    Message.error(err?.message || '探测失败')
  }
}

const toggleEnabled = async (record) => {
  const next = record.enabled === false
  try {
    await API.mdeploy.UpdateGateway(record.facility_id, { enabled: next })
    Message.success(next ? '已启用' : '已停用')
    await loadList()
  } catch (err) {
    Message.error(err?.message || '更新失败')
  }
}

const confirmDelete = (record) => {
  Modal.confirm({
    title: '删除网关',
    content: `确定删除「${record.name}」？有部署单元显式引用或隐式依赖该公共网关时将拒绝删除。`,
    onOk: async () => {
      await API.mdeploy.DeleteGateway(record.facility_id)
      Message.success('已删除')
      await loadList()
    },
  })
}

watch(
  () => route.query.environment_id,
  () => {
    pagination.page = 1
    loadList()
  },
)

onMounted(async () => {
  await Promise.all([ensureGatewayCatalog(), loadEnvNames()])
  await loadList()
})
</script>

<style scoped>
.env-filter {
  width: 260px;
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
</style>
