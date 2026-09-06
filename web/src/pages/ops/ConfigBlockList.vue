<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">公共配置</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          按环境隔离维护可共享的 env / 文件配置块；仅展示你有权限的环境，切换环境后查看对应配置
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction
          code="mdeploy.deploy:write"
          :disabled="!filterEnvId"
          block-reason="请先选择环境"
        >
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建公共配置
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="env-scope-bar">
          <div class="env-scope-main">
            <div class="env-scope-label">当前环境</div>
            <a-select
              v-model="filterEnvId"
              placeholder="选择环境"
              allow-search
              :loading="envsLoading"
              :disabled="!envOptions.length"
              class="env-scope-select"
              @change="onEnvChange"
            >
              <a-option
                v-for="env in envOptions"
                :key="env.id"
                :value="env.id"
                :label="env.display_name || env.name"
              >
                <div class="env-option">
                  <span>{{ env.display_name || env.name }}</span>
                  <span class="option-muted">{{ env.name }}</span>
                  <a-tag
                    v-if="env.visibility === 'private'"
                    size="small"
                    color="orangered"
                    style="margin-left: 8px"
                  >
                    私有
                  </a-tag>
                </div>
              </a-option>
            </a-select>
          </div>
          <p class="env-scope-hint">
            列表仅展示当前环境的公共配置；下拉选项来自你有权限访问的环境（含授权给你的私有环境）
          </p>
        </div>

        <div v-if="filterEnvId" class="status-chips">
          <button
            type="button"
            class="status-chip"
            :class="{ 'is-active': !filterStatus }"
            :disabled="!filterEnvId"
            @click="setStatusFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in CONFIG_BLOCK_STATUS_OPTIONS"
            :key="opt.value"
            type="button"
            class="status-chip"
            :class="{ 'is-active': filterStatus === opt.value }"
            :disabled="!filterEnvId"
            @click="setStatusFilter(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索名称或描述"
            allow-clear
            class="search-input"
            :disabled="!filterEnvId"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12" wrap>
            <a-select
              v-model="filterKind"
              placeholder="全部类型"
              allow-clear
              style="width: 130px"
              :disabled="!filterEnvId"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in CONFIG_BLOCK_KIND_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-button :disabled="!filterEnvId" @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading || envsLoading" class="table-spin">
          <a-empty
            v-if="!envsLoading && !envOptions.length"
            description="暂无可用环境：请确认当前空间是否有公共环境，或私有环境是否已授权给你"
          />
          <div v-else class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="list"
              :pagination="false"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.display_name || record.name }}
                  </a>
                  <span class="muted-text"><code>{{ record.name }}</code></span>
                </div>
              </template>
              <template #kind="{ record }">
                <a-space :size="4">
                  <a-tag size="small" color="cyan">{{ configBlockKindLabel(record.kind) }}</a-tag>
                  <a-tooltip
                    v-if="record.kind === 'file' && configBlockFileCount(record) > 1"
                    :content="configBlockFilePathsTooltip(record)"
                  >
                    <a-tag size="small" color="arcoblue">{{ configBlockFileCount(record) }} 个文件</a-tag>
                  </a-tooltip>
                </a-space>
              </template>
              <template #share="{ record }">
                {{ configBlockShareScopeLabel(record.share_scope) }}
              </template>
              <template #revision="{ record }">
                {{ formatConfigBlockRevision(record.revision) }}
              </template>
              <template #status="{ record }">
                <a-tag size="small" :color="configBlockStatusColor(record.status)">
                  {{ configBlockStatusLabel(record.status) }}
                </a-tag>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="mdeploy.deploy:write">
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
                        <PermAction v-if="record.status === 'active'" code="mdeploy.deploy:write">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="confirmDisable(record)">
                              <span class="actions-more-item">停用</span>
                            </a-doption>
                          </template>
                        </PermAction>
                        <PermAction code="mdeploy.deploy:write">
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
                <a-empty description="暂无公共配置">
                  <a-button type="primary" :disabled="!filterEnvId" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个公共配置
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
          <div v-if="filterEnvId && pagination.total > pagination.pageSize" class="list-pagination">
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
import { reactive, ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconRefresh,
  IconEdit,
  IconMoreVertical,
  IconDelete,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  CONFIG_BLOCK_KIND_OPTIONS,
  CONFIG_BLOCK_STATUS_OPTIONS,
  configBlockKindLabel,
  configBlockShareScopeLabel,
  configBlockStatusColor,
  configBlockStatusLabel,
  ensureDeployConfigCatalog,
  formatConfigBlockRevision,
  resolveConfigBlockFileEntries,
} from '@/utils/deployConfig'
import PermAction from '@/components/PermAction.vue'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const envsLoading = ref(false)
const list = ref([])
const envOptions = ref([])
const searchKey = ref('')
const filterEnvId = ref(undefined)
const filterKind = ref(undefined)
const filterStatus = ref(undefined)
const pagination = reactive({ current: 1, pageSize: 20, total: 0 })

const columns = [
  { title: '名称', slotName: 'name', width: 220, ellipsis: true },
  { title: '类型', slotName: 'kind', width: 140 },
  { title: '共享范围', slotName: 'share', width: 140 },
  { title: '版本', slotName: 'revision', width: 80 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const configBlockFileCount = (record) => resolveConfigBlockFileEntries(record).length

const configBlockFilePathsTooltip = (record) => {
  const paths = resolveConfigBlockFileEntries(record)
    .map((e) => e.mount_path)
    .filter(Boolean)
  return paths.length ? paths.join('\n') : '多文件配置块'
}

const syncEnvToRoute = (envId) => {
  const next = envId || undefined
  const cur = route.query.environment_id ? String(route.query.environment_id) : undefined
  if (next === cur) return
  const query = { ...route.query }
  if (next) query.environment_id = next
  else delete query.environment_id
  router.replace({ query })
}

const pickDefaultEnv = () => {
  const fromQuery = route.query.environment_id ? String(route.query.environment_id) : ''
  if (fromQuery && envOptions.value.some((e) => e.id === fromQuery)) {
    return fromQuery
  }
  return envOptions.value[0]?.id
}

const loadEnvs = async () => {
  envsLoading.value = true
  try {
    // 后端按当前空间可见性过滤：public + 授权给你的 private
    const resp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
    envOptions.value = resp?.items || []
    const next = pickDefaultEnv()
    filterEnvId.value = next
    syncEnvToRoute(next)
  } catch {
    envOptions.value = []
    filterEnvId.value = undefined
  } finally {
    envsLoading.value = false
  }
}

const loadList = async () => {
  if (!filterEnvId.value) {
    list.value = []
    pagination.total = 0
    return
  }
  loading.value = true
  try {
    const params = {
      page_size: pagination.pageSize,
      page_number: pagination.current,
      environment_id: filterEnvId.value,
      visibility: 'public',
    }
    if (searchKey.value) params.keywords = searchKey.value
    if (filterKind.value) params.kind = filterKind.value
    if (filterStatus.value) params.status = filterStatus.value
    const resp = await API.mdeploy.ConfigBlockList(params)
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载失败')
    list.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

const onEnvChange = (id) => {
  syncEnvToRoute(id)
  pagination.current = 1
  loadList()
}

const handleSearch = () => {
  pagination.current = 1
  loadList()
}

const setStatusFilter = (status) => {
  filterStatus.value = status
  handleSearch()
}

const resetFilters = () => {
  searchKey.value = ''
  filterKind.value = undefined
  filterStatus.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadList()
}

const goCreate = () => {
  if (!filterEnvId.value) {
    Message.warning('请先选择环境')
    return
  }
  router.push({
    name: 'ConfigBlockCreate',
    query: { environment_id: filterEnvId.value },
  })
}

const goDetail = (record) => {
  router.push({ name: 'ConfigBlockDetail', params: { id: record.id } })
}

const goEdit = (record) => {
  router.push({ name: 'ConfigBlockEdit', params: { id: record.id } })
}

const confirmDisable = (record) => {
  Modal.confirm({
    title: '停用配置块',
    content: `确定停用「${record.display_name || record.name}」？已关联单元需重新发布。`,
    onOk: async () => {
      try {
        await API.mdeploy.DisableConfigBlock(record.id)
        Message.success('已停用')
        await loadList()
      } catch (e) {
        Message.error(e?.message || '停用失败')
      }
    },
  })
}

const confirmDelete = (record) => {
  Modal.confirm({
    title: '删除配置块',
    content: `确定删除「${record.display_name || record.name}」？有启用关联时将拒绝删除。`,
    onOk: async () => {
      try {
        await API.mdeploy.DeleteConfigBlock(record.id)
        Message.success('已删除')
        await loadList()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      }
    },
  })
}

watch(
  () => route.query.environment_id,
  (raw) => {
    const id = raw ? String(raw) : ''
    if (!id || id === filterEnvId.value) return
    if (!envOptions.value.some((e) => e.id === id)) return
    filterEnvId.value = id
    pagination.current = 1
    loadList()
  },
)

onMounted(async () => {
  await ensureDeployConfigCatalog()
  await loadEnvs()
  await loadList()
})
</script>

<style scoped>
.env-scope-bar {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.env-scope-main {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.env-scope-label {
  flex: 0 0 auto;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.env-scope-select {
  width: min(420px, 100%);
}
.env-scope-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.env-option {
  display: flex;
  align-items: center;
  gap: 4px;
}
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

.status-chip:hover:not(:disabled) {
  border-color: var(--color-primary-light-3);
  color: var(--color-text-1);
}

.status-chip:disabled {
  opacity: 0.5;
  cursor: not-allowed;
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

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
</style>
