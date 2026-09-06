<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">用户管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          管理平台账号；创建用户会自动绑定全局角色。开启「接口调用」后用户可发 PAT。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button @click="goRoleList">角色管理</a-button>
          <PermAction code="mcenter.user:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建用户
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
            placeholder="搜索用户名、昵称或邮箱"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterAdmin"
              placeholder="全部类型"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option :value="true">管理员</a-option>
              <a-option :value="false">普通用户</a-option>
            </a-select>
            <a-select
              v-model="filterApi"
              placeholder="接口调用"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option :value="true">已开启</a-option>
              <a-option :value="false">未开启</a-option>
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
              :data="userList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
              class="user-table"
            >
              <template #user_name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.user_name }}
                  </a>
                  <a-tag v-if="record.is_admin" size="small" color="orangered">管理员</a-tag>
                  <a-tag v-if="record.enabled_api" size="small" color="arcoblue">API</a-tag>
                </div>
              </template>

              <template #is_admin="{ record }">
                <a-badge
                  :status="record.is_admin ? 'warning' : 'success'"
                  :text="record.is_admin ? '管理员' : '普通用户'"
                />
              </template>

              <template #enabled_api="{ record }">
                <a-badge
                  :status="record.enabled_api ? 'success' : 'default'"
                  :text="record.enabled_api ? '已开启' : '未开启'"
                />
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="mcenter.user:manage">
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
                        <PermAction code="mcenter.user:manage">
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
                <a-empty description="暂无用户">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个用户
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
const userList = ref([])
const allUsers = ref([])
const searchKey = ref('')
const filterAdmin = ref(undefined)
const filterApi = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '用户名', slotName: 'user_name', width: 200 },
  { title: '昵称', dataIndex: 'nick_name', width: 120, ellipsis: true, tooltip: true },
  { title: '邮箱', dataIndex: 'email', ellipsis: true, tooltip: true },
  { title: '类型', slotName: 'is_admin', width: 110, align: 'center' },
  { title: '接口调用', slotName: 'enabled_api', width: 100, align: 'center' },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const applyFilters = () => {
  let filtered = [...allUsers.value]
  if (searchKey.value) {
    const key = searchKey.value.toLowerCase()
    filtered = filtered.filter(
      (item) =>
        item.user_name?.toLowerCase().includes(key) ||
        item.nick_name?.toLowerCase().includes(key) ||
        item.email?.toLowerCase().includes(key),
    )
  }
  if (filterAdmin.value !== undefined && filterAdmin.value !== null && filterAdmin.value !== '') {
    filtered = filtered.filter((item) => item.is_admin === filterAdmin.value)
  }
  if (filterApi.value !== undefined && filterApi.value !== null && filterApi.value !== '') {
    filtered = filtered.filter((item) => !!item.enabled_api === filterApi.value)
  }
  pagination.total = filtered.length
  const start = (pagination.current - 1) * pagination.pageSize
  userList.value = filtered.slice(start, start + pagination.pageSize)
}

const loadUsers = async () => {
  try {
    loading.value = true
    const resp = await API.mcenter.UserList({ page_size: 1000, page_number: 1 })
    allUsers.value = resp?.items || []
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
  filterAdmin.value = undefined
  filterApi.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  applyFilters()
}

const goCreate = () => router.push({ name: 'UserCreate' })
const goRoleList = () => router.push({ name: 'RoleList' })
const goDetail = (record) => router.push({ name: 'UserDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'UserEdit', params: { id: record.id } })

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除',
    content: `确定要删除用户「${record.user_name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.DeleteUser(record.id)
      Message.success('用户已删除')
      await loadUsers()
    },
  })
}

onMounted(() => loadUsers())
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
}

</style>
