<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">项目空间</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          管理研发项目空间，用于资源隔离；default / system（系统空间）为内置空间，不可删除
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="mcenter.namespace:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建空间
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
            placeholder="搜索名称、编码或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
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
              :data="namespaceList"
              :pagination="false"
              row-key="id"
              class="namespace-table"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.name }}
                  </a>
                  <a-tag
                    v-if="namespaceSystemTag(record.code)"
                    size="small"
                    color="orangered"
                  >
                    {{ namespaceSystemTag(record.code) }}
                  </a-tag>
                  <a-tag
                    v-for="(value, key) in visibleNamespaceLabels(record.labels)"
                    :key="key"
                    size="small"
                    color="arcoblue"
                  >
                    {{ key }}={{ value }}
                  </a-tag>
                </div>
              </template>

              <template #code="{ record }">
                <code class="ns-code">{{ record.code }}</code>
              </template>

              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled ? 'success' : 'default'"
                  :text="record.enabled ? '已启用' : '已禁用'"
                />
              </template>

              <template #owner="{ record }">
                {{ record.owner?.nick_name || record.owner?.user_name || record.owner_user_id || '-' }}
              </template>

              <template #created_at="{ record }">
                {{ formatTime(record.created_at) }}
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="mcenter.namespace:manage">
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
                        <PermAction
                          v-if="!isProtectedNamespace(record.code)"
                          code="mcenter.namespace:manage"
                        >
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
                <a-empty description="暂无项目空间">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个空间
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
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus, IconRefresh, IconEdit, IconMoreVertical, IconDelete } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { isProtectedNamespace, namespaceSystemTag, visibleNamespaceLabels } from '@/utils/namespace'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const namespaceList = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 200 },
  { title: '编码', slotName: 'code', width: 140 },
  { title: '状态', slotName: 'enabled', width: 100, align: 'center' },
  { title: '负责人', slotName: 'owner', width: 140 },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '创建时间', slotName: 'created_at', width: 170 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadNamespaces = async () => {
  try {
    loading.value = true
    const params = {
      page_size: pagination.pageSize,
      page_number: pagination.current,
      with_owner: true,
    }
    if (searchKey.value) params.keywords = searchKey.value
    if (filterEnabled.value !== undefined && filterEnabled.value !== null && filterEnabled.value !== '') {
      params.enabled = filterEnabled.value
    }

    const resp = await API.mcenter.NamespaceList(params)
    namespaceList.value = resp?.items || []
    pagination.total = resp?.total || 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadNamespaces()
}

const resetFilters = () => {
  searchKey.value = ''
  filterEnabled.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadNamespaces()
}

const goCreate = () => {
  router.push({ name: 'ProjectCreate' })
}

const goDetail = (record) => {
  router.push({ name: 'ProjectDetail', params: { id: record.id } })
}

const goEdit = (record) => {
  router.push({ name: 'ProjectEdit', params: { id: record.id } })
}

const confirmDelete = (record) => {
  if (isProtectedNamespace(record.code)) {
    Message.warning('系统内置空间不可删除')
    return
  }
  Modal.warning({
    title: '确认删除',
    content: `确定要删除项目空间「${record.name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: () => handleDelete(record.id),
  })
}

const handleDelete = async (id) => {
  await API.mcenter.DeleteNamespace(id)
  Message.success('项目空间已删除')
  await loadNamespaces()
}

onMounted(() => {
  loadNamespaces()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.namespace-table :deep(.arco-table-th:last-child),
.namespace-table :deep(.arco-table-td:last-child) {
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
  flex-wrap: wrap;
}

.ns-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: var(--color-text-2);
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
