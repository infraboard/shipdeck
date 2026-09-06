<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">授权管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          平台级授权策略（跨空间 / 全局角色）。空间内日常加人请用项目详情「项目成员」。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space>
          <a-button type="outline" :loading="membersLinkLoading" @click="goCurrentMembers">
            当前空间成员
          </a-button>
          <PermAction code="mcenter.policy:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建授权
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
            placeholder="搜索用户名或角色名"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterScope"
              placeholder="全部范围"
              allow-clear
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="global">全局授权</a-option>
              <a-option value="namespace">空间授权</a-option>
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
              :data="policyList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
              class="policy-table"
            >
              <template #user="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.user?.user_name || '-' }}
                  </a>
                  <a-tag v-if="record.user?.is_admin" size="small" color="orangered">管理员</a-tag>
                </div>
              </template>

              <template #role="{ record }">
                <a-space v-if="record.roles?.length" wrap>
                  <a-tag
                    v-for="role in record.roles"
                    :key="role.id"
                    size="small"
                    color="arcoblue"
                  >
                    {{ role.display_name || role.name }}
                  </a-tag>
                </a-space>
                <span v-else class="muted">-</span>
              </template>

              <template #namespace="{ record }">
                <code class="ns-code">{{ record.namespace || '*' }}</code>
              </template>

              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled ? 'success' : 'default'"
                  :text="record.enabled ? '已启用' : '已禁用'"
                />
              </template>

              <template #expired_at="{ record }">
                <span v-if="!record.expired_at" class="muted">永久</span>
                <a-tag v-else-if="isExpired(record.expired_at)" size="small" color="red">已过期</a-tag>
                <span v-else>{{ formatTime(record.expired_at) }}</span>
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="mcenter.policy:manage">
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
                        <PermAction code="mcenter.policy:manage">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="confirmDelete(record)">
                              <span class="actions-more-item actions-more-danger">
                                <icon-delete />
                                撤销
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
                <a-empty description="暂无授权记录">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个授权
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
import { goCurrentNamespaceMembers } from '@/utils/namespaceNav'

const router = useRouter()
const loading = ref(false)
const membersLinkLoading = ref(false)
const policyList = ref([])
const allPolicies = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)
const filterScope = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '用户', slotName: 'user', width: 140 },
  { title: '角色', slotName: 'role', width: 140 },
  { title: '空间', slotName: 'namespace', width: 100, align: 'center' },
  { title: '状态', slotName: 'enabled', width: 90, align: 'center' },
  { title: '有效期', slotName: 'expired_at', width: 160 },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const isExpired = (time) => {
  if (!time) return false
  return new Date(time).getTime() <= Date.now()
}

const applyFilters = () => {
  let filtered = [...allPolicies.value]
  if (searchKey.value) {
    const key = searchKey.value.toLowerCase()
    filtered = filtered.filter(
      (item) =>
        item.user?.user_name?.toLowerCase().includes(key) ||
        item.roles?.some(
          (role) =>
            role.name?.toLowerCase().includes(key) ||
            role.display_name?.toLowerCase().includes(key),
        ),
    )
  }
  if (filterScope.value === 'global') {
    filtered = filtered.filter((item) => !item.namespace || item.namespace === '*')
  } else if (filterScope.value === 'namespace') {
    filtered = filtered.filter((item) => item.namespace && item.namespace !== '*')
  }
  if (filterEnabled.value !== undefined && filterEnabled.value !== null && filterEnabled.value !== '') {
    filtered = filtered.filter((item) => item.enabled === filterEnabled.value)
  }
  pagination.total = filtered.length
  const start = (pagination.current - 1) * pagination.pageSize
  policyList.value = filtered.slice(start, start + pagination.pageSize)
}

const loadPolicies = async () => {
  try {
    loading.value = true
    const resp = await API.mcenter.PolicyList({
      page_size: 1000,
      page_number: 1,
      with_role: true,
      with_user: true,
    })
    allPolicies.value = resp?.items || []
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
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  applyFilters()
}

const goCreate = () => router.push({ name: 'PolicyCreate' })
const goDetail = (record) => router.push({ name: 'PolicyDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'PolicyEdit', params: { id: record.id } })

const goCurrentMembers = async () => {
  try {
    membersLinkLoading.value = true
    await goCurrentNamespaceMembers(router)
  } catch {
    Message.error('打开项目成员失败')
    router.push({ name: 'ProjectList' })
  } finally {
    membersLinkLoading.value = false
  }
}

const confirmDelete = (record) => {
  const userName = record.user?.user_name || '该用户'
  const roleName =
    record.roles?.map((r) => r.display_name || r.name).filter(Boolean).join('、') || '相关角色'
  Modal.warning({
    title: '确认撤销',
    content: `确定要撤销「${userName}」的「${roleName}」授权吗？`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.DeletePolicy(record.id)
      Message.success('授权已撤销')
      await loadPolicies()
    },
  })
}

onMounted(() => loadPolicies())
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

.ns-code {
  font-size: 12px;
  color: var(--color-text-2);
}

.muted {
  color: var(--color-text-3);
}
</style>
