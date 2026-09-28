<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">全链路发布</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          同一环境多服务一起发：共用发布标记，各成员在发布会话里部署 / 切流 / 验证；详情页顶部会提示「下一步」（办结；入口 x-release-tag 可选）。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="loadList">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button :disabled="disabled" @click="goTemplates">管理模板</a-button>
          </template>
        </PermAction>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建全链路发布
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
            :class="{ 'is-active': !filterStatus }"
            @click="setStatusFilter(undefined)"
          >
            全部
            <span class="status-chip-count">{{ pagination.total }}</span>
          </button>
          <button
            v-for="opt in RELEASE_PROGRAM_STATUS_OPTIONS"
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
            v-model="searchKey"
            placeholder="搜索名称 / 发布标记 / ID"
            allow-clear
            class="search-input"
            @search="onSearch"
            @press-enter="onSearch"
            @clear="onSearch"
          />
          <EnvSelectField
            v-model="filterEnvironmentId"
            placeholder="环境"
            allow-clear
            style="width: 180px"
            @change="onFilterChange"
          />
          <a-button @click="resetFilters">
            <template #icon><icon-refresh /></template>
            重置
          </a-button>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :data="list"
              :pagination="false"
              row-key="id"
              size="medium"
              :scroll="{ x: 960 }"
            >
              <template #columns>
                <a-table-column title="名称" data-index="name" :width="200">
                  <template #cell="{ record }">
                    <router-link
                      class="primary-link"
                      :to="{ name: 'ReleaseProgramDetail', params: { id: record.id } }"
                    >
                      {{ programDisplayName(record) }}
                    </router-link>
                    <div class="muted-text mono">{{ shortId(record.id) }}</div>
                  </template>
                </a-table-column>
                <a-table-column title="环境" data-index="environment_id" :width="140">
                  <template #cell="{ record }">
                    {{ environmentLabel(record.environment_id) }}
                  </template>
                </a-table-column>
                <a-table-column title="类型" data-index="session_type" :width="100">
                  <template #cell="{ record }">
                    {{ releaseSessionTypeLabel(record.session_type) }}
                  </template>
                </a-table-column>
                <a-table-column :width="160">
                  <template #title>
                    <a-tooltip content="全链路共享的发布标记，用于网关染色与旁路流量识别。">
                      <span>发布标记</span>
                    </a-tooltip>
                  </template>
                  <template #cell="{ record }">
                    <span class="mono">{{ record.release_tag }}</span>
                  </template>
                </a-table-column>
                <a-table-column :width="120">
                  <template #title>
                    <a-tooltip content="已办结成员数 / 总成员数。进行中可点「打开」到工作台看建议下一步。">
                      <span>成员进度</span>
                    </a-tooltip>
                  </template>
                  <template #cell="{ record }">
                    <span>
                      {{ record.summary?.completed_members || 0 }}/{{
                        record.summary?.total_members || 0
                      }}
                    </span>
                    <span
                      v-if="record.status === 'running' && record.summary?.active_members"
                      class="muted-text"
                    >
                      · {{ record.summary.active_members }} 进行中
                    </span>
                  </template>
                </a-table-column>
                <a-table-column title="状态" data-index="status" :width="100">
                  <template #cell="{ record }">
                    <a-tag size="small" :color="releaseProgramStatusColor(record.status)">
                      {{ releaseProgramStatusLabel(record.status) }}
                    </a-tag>
                  </template>
                </a-table-column>
                <a-table-column title="创建时间" data-index="create_at" :width="160">
                  <template #cell="{ record }">
                    {{ formatTime(record.create_at) }}
                  </template>
                </a-table-column>
                <a-table-column title="操作" :width="100" align="center" fixed="right">
                  <template #cell="{ record }">
                    <div class="actions-cell">
                      <a-button type="text" size="small" @click="goDetail(record)">
                        <template #icon><icon-right /></template>
                        打开
                      </a-button>
                    </div>
                  </template>
                </a-table-column>
              </template>
              <template #empty>
                <a-empty description="暂无全链路发布">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个全链路发布
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
          <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
            <a-pagination
              :total="pagination.total"
              :current="pagination.page"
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
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconPlus, IconRefresh, IconRight } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EnvSelectField from '@/components/EnvSelectField.vue'
import { ensureReleaseSessionCatalog, releaseSessionTypeLabel } from '@/utils/releaseSession'
import {
  RELEASE_PROGRAM_STATUS_OPTIONS,
  ensureReleaseProgramCatalog,
  releaseProgramStatusColor,
  releaseProgramStatusLabel,
} from '@/utils/releaseProgram'
import { shortDeployId as shortId } from '@/utils/serviceDeploy'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterEnvironmentId = ref(undefined)
const filterStatus = ref(undefined)
const envNameMap = ref(new Map())
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const environmentLabel = (id) => envNameMap.value.get(id) || shortId(id)

const programDisplayName = (record) => {
  const n = record?.name || ''
  if (!n) return shortId(record?.id)
  const slash = n.indexOf('/')
  if (slash > 0 && slash < n.length - 1) return n.slice(0, slash)
  return n
}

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
    const resp = await API.mdeploy.ReleaseProgramList({
      page_number: pagination.page,
      page_size: pagination.pageSize,
      keywords: searchKey.value || undefined,
      environment_id: filterEnvironmentId.value || undefined,
      status: filterStatus.value || undefined,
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

const onFilterChange = () => {
  pagination.page = 1
  loadList()
}

const setStatusFilter = (status) => {
  filterStatus.value = status
  onFilterChange()
}

const resetFilters = () => {
  searchKey.value = ''
  filterEnvironmentId.value = undefined
  filterStatus.value = undefined
  pagination.page = 1
  loadList()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'ReleaseProgramCreate' })
}

const goTemplates = () => {
  router.push({ name: 'ReleaseProgramLinkTemplateList' })
}

const goDetail = (record) => {
  router.push({ name: 'ReleaseProgramDetail', params: { id: record.id } })
}

onMounted(async () => {
  await Promise.all([ensureReleaseProgramCatalog(), ensureReleaseSessionCatalog(), loadEnvNames()])
  await loadList()
})
</script>

<style scoped>
.mono {
  font-family: var(--font-family-mono, ui-monospace, monospace);
  font-size: 12px;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
  margin-top: 2px;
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

.actions-cell {
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
