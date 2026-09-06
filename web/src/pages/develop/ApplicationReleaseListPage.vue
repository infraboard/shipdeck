<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">应用发布</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          跨应用服务发版单：创建后按环境路径推进——绑定制品 → 采基线 →（如需）准入 → 开执行 → 验证 → 通过并推进。详情页顶部会提示「下一步」。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="loadList">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <a-tooltip content="跳转到需要审批才能发布的环境准入工单；审批通过后回发版单详情继续「开执行」。">
          <a-button @click="goApprovals">
            准入待办
          </a-button>
        </a-tooltip>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建发版单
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
            placeholder="搜索名称"
            allow-clear
            class="search-input"
            @search="onSearch"
            @press-enter="onSearch"
            @clear="onSearch"
          />
          <a-select
            v-model="filterStatus"
            placeholder="状态"
            allow-clear
            style="width: 160px"
            @change="onSearch"
          >
            <a-option
              v-for="opt in APPLICATION_RELEASE_STATUS_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-button @click="resetFilters">
            <template #icon><icon-refresh /></template>
            重置
          </a-button>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="list" :pagination="false" row-key="id">
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.name || shortId(record.id) }}
                  </a>
                  <span class="muted-text">{{ shortId(record.id) }}</span>
                </div>
              </template>
              <template #status="{ record }">
                <a-tag size="small" :color="applicationReleaseStatusColor(record.status)">
                  {{ applicationReleaseStatusLabel(record.status) }}
                </a-tag>
              </template>
              <template #path="{ record }">
                <span>{{ applicationReleasePathProfileLabel(record.path_profile) }}</span>
                <span
                  v-if="record.change_kind && record.change_kind !== 'code'"
                  class="is-muted"
                >
                  · {{ applicationReleaseChangeKindLabel(record.change_kind) }}
                </span>
              </template>
              <template #stage="{ record }">
                <span v-if="record.current_stage_key">
                  {{ envLabel(record.current_stage_key) }}
                </span>
                <span v-else class="is-muted">-</span>
              </template>
              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #empty>
                <a-empty description="暂无发版单">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个发版单
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            v-model:current="pagination.page"
            :total="pagination.total"
            :page-size="pagination.pageSize"
            show-total
            show-jumper
            @change="onPageChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconPlus, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  APPLICATION_RELEASE_STATUS_OPTIONS,
  applicationReleaseChangeKindLabel,
  applicationReleasePathProfileLabel,
  applicationReleaseStatusColor,
  applicationReleaseStatusLabel,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterStatus = ref(undefined)
const envNameMap = ref(new Map())
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const columns = [
  { title: '名称', slotName: 'name', width: 200 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '路径档', slotName: 'path', width: 100 },
  { title: '当前阶段', slotName: 'stage' },
  { title: '创建时间', slotName: 'create_at', width: 170 },
]

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')
const envLabel = (id) => envNameMap.value.get(id) || shortId(id)

const formatTime = (v) => {
  if (!v) return '-'
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString()
}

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
    const resp = await API.mdeploy.ApplicationReleaseList({
      page_number: pagination.page,
      page_size: pagination.pageSize,
      keywords: searchKey.value || undefined,
      status: filterStatus.value ? [filterStatus.value] : undefined,
    })
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const onSearch = () => {
  pagination.page = 1
  loadList()
}

const resetFilters = () => {
  searchKey.value = ''
  filterStatus.value = undefined
  pagination.page = 1
  loadList()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'ApplicationReleaseCreate' })
}

const goApprovals = () => {
  router.push({ name: 'ApplicationReleaseApprovalList' })
}

const goDetail = (record) => {
  router.push({ name: 'ApplicationReleaseDetail', params: { id: record.id } })
}

onMounted(async () => {
  await Promise.all([ensureApplicationReleaseCatalog(), loadEnvNames()])
  await loadList()
})
</script>

<style scoped>
.search-input {
  width: 240px;
}
.table-spin {
  width: 100%;
}
.is-muted {
  color: var(--color-text-3);
}
</style>
