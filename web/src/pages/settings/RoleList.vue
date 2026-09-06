<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">角色管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          定义平台能力包（角色）。空间内给谁绑哪个角色，请到「项目成员」或「授权管理」。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button type="outline" @click="goPolicyList">授权管理</a-button>
          <PermAction code="mcenter.role:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建角色
              </a-button>
            </template>
          </PermAction>
        </a-space>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索角色名称或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterScope"
              placeholder="全部作用域"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="global">全局角色</a-option>
              <a-option value="namespace">空间角色</a-option>
            </a-select>
            <a-select
              v-model="filterBuiltin"
              placeholder="全部来源"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option :value="true">系统内置</a-option>
              <a-option :value="false">自定义</a-option>
            </a-select>
            <a-select
              v-model="filterEnabled"
              placeholder="全部状态"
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
              :data="roleList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
              class="role-table"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.display_name || record.name }}
                  </a>
                  <a-tag v-if="record.labels?.builtin === 'true'" size="small" color="purple">
                    内置
                  </a-tag>
                  <code
                    v-if="record.display_name && record.display_name !== record.name"
                    class="role-code"
                  >
                    {{ record.name }}
                  </code>
                </div>
              </template>

              <template #scope="{ record }">
                <a-tag :color="record.scope === 'namespace' ? 'orangered' : 'green'" size="small">
                  {{ record.scope === 'namespace' ? '空间角色' : '全局角色' }}
                </a-tag>
              </template>

              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled !== false ? 'success' : 'default'"
                  :text="record.enabled !== false ? '已启用' : '已禁用'"
                />
              </template>

              <template #created_at="{ record }">
                {{ formatTime(record.created_at) }}
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="mcenter.role:manage">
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
                        <PermAction code="mcenter.role:manage">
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
                <a-empty description="暂无角色">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个角色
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
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const roleList = ref([])
const allRoles = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)
const filterScope = ref(undefined)
const filterBuiltin = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '角色', slotName: 'name', width: 220 },
  { title: '作用域', slotName: 'scope', width: 100, align: 'center' },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'enabled', width: 90, align: 'center' },
  { title: '创建时间', slotName: 'created_at', width: 160 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const applyFilters = () => {
  let filtered = [...allRoles.value]
  if (searchKey.value) {
    const key = searchKey.value.toLowerCase()
    filtered = filtered.filter(
      (role) =>
        role.name?.toLowerCase().includes(key) ||
        role.display_name?.toLowerCase().includes(key) ||
        role.description?.toLowerCase().includes(key),
    )
  }
  if (filterScope.value) {
    filtered = filtered.filter((role) => {
      const scope = role.scope === 'namespace' ? 'namespace' : 'global'
      return scope === filterScope.value
    })
  }
  if (filterBuiltin.value !== undefined && filterBuiltin.value !== null && filterBuiltin.value !== '') {
    filtered = filtered.filter((role) => (role.labels?.builtin === 'true') === filterBuiltin.value)
  }
  if (filterEnabled.value !== undefined && filterEnabled.value !== null && filterEnabled.value !== '') {
    filtered = filtered.filter((role) => (role.enabled !== false) === filterEnabled.value)
  }
  pagination.total = filtered.length
  const start = (pagination.current - 1) * pagination.pageSize
  roleList.value = filtered.slice(start, start + pagination.pageSize)
}

const loadRoles = async () => {
  try {
    loading.value = true
    const resp = await API.mcenter.RoleList({ page_size: 1000, page_number: 1 })
    allRoles.value = resp?.items || []
    applyFilters()
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  applyFilters()
}

const resetFilters = () => {
  searchKey.value = ''
  filterEnabled.value = undefined
  filterScope.value = undefined
  filterBuiltin.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  applyFilters()
}

const goCreate = () => router.push({ name: 'RoleCreate' })
const goPolicyList = () => router.push({ name: 'PolicyList' })
const goDetail = (record) => router.push({ name: 'RoleDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'RoleEdit', params: { id: record.id } })

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除',
    content: `确定要删除角色「${record.display_name || record.name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.DeleteRole(record.id)
      Message.success('角色已删除')
      await loadRoles()
    },
  })
}

onMounted(() => loadRoles())
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
}

.role-code {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>
