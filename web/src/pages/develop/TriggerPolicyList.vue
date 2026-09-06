<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">Webhook 触发</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          策略绑定服务；Webhook 按变更路径命中服务 Path 后派发流水线，支持 monorepo 多服务 fan-out
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="flow.trigger:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建触发策略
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
            placeholder="搜索名称或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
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
          <a-select
            v-model="filterProvider"
            placeholder="事件提供方"
            allow-clear
            style="width: 160px"
            @change="handleSearch"
          >
            <a-option
              v-for="opt in EVENT_PROVIDER_OPTIONS"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
            </a-option>
          </a-select>
          <a-select
            v-model="filterServiceId"
            placeholder="绑定服务"
            allow-clear
            allow-search
            style="width: 220px"
            :loading="serviceFilterLoading"
            @change="handleSearch"
          >
            <a-option v-for="svc in serviceFilterOptions" :key="svc.id" :value="svc.id">
              {{ svc.label }}
            </a-option>
          </a-select>
          <a-space :size="12">
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="list" :pagination="false" row-key="id">
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.name }}
                  </a>
                  <div class="muted-text">{{ eventTypeLabel(record.event_type) }}</div>
                </div>
              </template>
              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled !== false ? 'success' : 'default'"
                  :text="record.enabled !== false ? '启用' : '禁用'"
                />
              </template>
              <template #provider="{ record }">
                <a-tag size="small" color="cyan">{{ eventProviderLabel(record.event_provider) }}</a-tag>
              </template>
              <template #scope="{ record }">
                <div v-if="serviceCount(record)" class="scope-cell">
                  <div>{{ formatServiceLabels(record) }}</div>
                  <div v-if="serviceCount(record) > 2" class="muted-text">
                    共 {{ serviceCount(record) }} 个
                  </div>
                </div>
                <span v-else class="muted-text">未绑定服务</span>
              </template>
              <template #template="{ record }">
                <a
                  v-if="record.pipeline_template_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goTemplate(record.pipeline_template_id)"
                >
                  {{ record.pipeline_template?.name || record.pipeline_template_id }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.trigger:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="goEdit(record)">
                          <template #icon><icon-edit /></template>
                          编辑
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction code="flow.trigger:manage">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          size="small"
                          :disabled="disabled"
                          :loading="triggeringId === record.id"
                          @click="handleManual(record)"
                        >
                          <template #icon><icon-play-arrow /></template>
                          触发
                        </a-button>
                      </template>
                    </PermAction>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <PermAction code="flow.trigger:manage">
                          <template #default="{ disabled }">
                            <a-doption :disabled="disabled" @click="toggleEnabled(record)">
                              <span class="actions-more-item">
                                <icon-play-arrow v-if="record.enabled === false" />
                                <icon-pause v-else />
                                {{ record.enabled !== false ? '禁用' : '启用' }}
                              </span>
                            </a-doption>
                          </template>
                        </PermAction>
                        <PermAction code="flow.trigger:manage">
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
                <a-empty description="暂无触发策略">
                  <PermAction code="flow.trigger:manage">
                    <template #default="{ disabled }">
                      <a-button type="primary" :disabled="disabled" @click="goCreate">
                        <template #icon><icon-plus /></template>
                        创建第一个触发策略
                      </a-button>
                    </template>
                  </PermAction>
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
import {
  IconPlus,
  IconRefresh,
  IconEdit,
  IconMoreVertical,
  IconDelete,
  IconPlayArrow,
  IconPause,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  EVENT_PROVIDER_OPTIONS,
  ensureTriggerCatalog,
  eventProviderLabel,
  eventTypeLabel,
} from '@/utils/trigger'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)
const filterProvider = ref(undefined)
const filterServiceId = ref(undefined)
const triggeringId = ref('')
const serviceFilterOptions = ref([])
const serviceFilterLoading = ref(false)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 200 },
  { title: '状态', slotName: 'enabled', width: 90 },
  { title: '优先级', dataIndex: 'priority', width: 80, align: 'right' },
  { title: '提供方', slotName: 'provider', width: 100 },
  { title: '绑定服务', slotName: 'scope', width: 180, ellipsis: true, tooltip: true },
  { title: '流水线模板', slotName: 'template', width: 160, ellipsis: true, tooltip: true },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'actions', width: 176, align: 'center' },
]

const serviceCount = (record) =>
  (record?.services || []).length || (record?.service_ids || []).length || 0

const formatServiceLabels = (record) => {
  const refs = record?.services || []
  if (refs.length) {
    const names = refs.map((s) => s.display_name || s.name || s.id?.slice(0, 8) || '-')
    if (names.length <= 2) return names.join('、')
    return `${names.slice(0, 2).join('、')}…`
  }
  const ids = record?.service_ids || []
  if (!ids.length) return '-'
  if (ids.length <= 2) return ids.map((id) => id.slice(0, 8)).join('、')
  return `${ids.slice(0, 2).map((id) => id.slice(0, 8)).join('、')}…`
}

const loadServiceFilterOptions = async () => {
  try {
    serviceFilterLoading.value = true
    const apps = await API.flow.ApplicationList({ page_size: 200, page_number: 1, status: 'active' })
    const appItems = apps?.items || []
    const lists = await Promise.all(
      appItems.map((app) =>
        API.flow.AppServiceList(app.id, { page_size: 200, page_number: 1 }),
      ),
    )
    const options = []
    lists.forEach((resp, idx) => {
      const appName = appItems[idx]?.display_name || appItems[idx]?.name || ''
      for (const svc of resp?.items || []) {
        if (!svc?.id) continue
        const name = svc.display_name || svc.name || svc.id
        options.push({
          id: svc.id,
          label: appName ? `${appName} / ${name}` : name,
        })
      }
    })
    serviceFilterOptions.value = options
  } catch {
    serviceFilterOptions.value = []
  } finally {
    serviceFilterLoading.value = false
  }
}

const loadData = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
      with_template: true,
      with_services: true,
    }
    if (searchKey.value.trim()) params.keywords = searchKey.value.trim()
    if (filterEnabled.value !== undefined && filterEnabled.value !== null) {
      params.enabled = filterEnabled.value
    }
    if (filterProvider.value) params.event_provider = filterProvider.value
    if (filterServiceId.value) params.service_id = filterServiceId.value
    const resp = await API.flow.TriggerPolicyList(params)
    list.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } catch {
    list.value = []
    pagination.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadData()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadData()
}

const resetFilters = () => {
  searchKey.value = ''
  filterEnabled.value = undefined
  filterProvider.value = undefined
  filterServiceId.value = undefined
  handleSearch()
}

const goCreate = () => router.push({ name: 'TriggerPolicyCreate' })
const goDetail = (record) => router.push({ name: 'TriggerPolicyDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'TriggerPolicyEdit', params: { id: record.id } })
const goTemplate = (id) => router.push({ name: 'PipelineTemplateDetail', params: { id } })

const buildPolicyUpdatePayload = (record, patch = {}) => ({
  name: record.name,
  description: record.description || '',
  enabled: record.enabled !== false,
  is_public: !!record.is_public,
  priority: Number(record.priority || 0),
  event_provider: record.event_provider,
  event_type: record.event_type,
  sub_event_types: record.sub_event_types || [],
  pipeline_template_id: record.pipeline_template_id,
  service_ids: record.service_ids || [],
  branch_patterns: record.branch_patterns || [],
  tag_patterns: record.tag_patterns || [],
  path_patterns: record.path_patterns || [],
  path_ignore_patterns: record.path_ignore_patterns || [],
  custom_labels: record.custom_labels || {},
  ...patch,
})

const handleManual = async (record) => {
  const serviceIds = record.service_ids || []
  if (!serviceIds.length) {
    Message.warning('策略未绑定服务，请先编辑补全')
    goEdit(record)
    return
  }
  if (serviceIds.length > 1) {
    Message.info('该策略绑定多个服务，请在详情页选择服务后触发')
    goDetail(record)
    return
  }
  try {
    triggeringId.value = record.id
    await API.flow.ManualTriggerPolicy({
      policy_id: record.id,
      service_id: serviceIds[0],
    })
    Message.success('已提交触发，请在详情中查看触发记录')
    loadData()
  } catch (e) {
    Message.error(e?.message || '触发失败')
  } finally {
    triggeringId.value = ''
  }
}

const toggleEnabled = async (record) => {
  try {
    const enabled = record.enabled === false
    await API.flow.UpdateTriggerPolicy(record.id, buildPolicyUpdatePayload(record, { enabled }))
    Message.success(enabled ? '已启用' : '已禁用')
    loadData()
  } catch (e) {
    Message.error(e?.message || '更新失败')
  }
}

const confirmDelete = (record) => {
  Modal.confirm({
    title: '删除触发策略',
    content: `确认删除「${record.name}」？历史触发记录仍保留。`,
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      await API.flow.DeleteTriggerPolicy(record.id)
      Message.success('已删除')
      loadData()
    },
  })
}

onMounted(async () => {
  await ensureTriggerCatalog()
  await Promise.all([loadServiceFilterOptions(), loadData()])
})
</script>

<style scoped>
.scope-cell {
  line-height: 1.4;
}
.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}
</style>

