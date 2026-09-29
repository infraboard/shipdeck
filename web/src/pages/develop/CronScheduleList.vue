<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">定时任务</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          按 Cron 表达式定时触发 Job 或流水线模板；支持重叠与漏跑策略；运行历史由系统数据保留统一清理
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="flow.crontab:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建定时任务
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
            v-model="filterTargetType"
            placeholder="目标类型"
            allow-clear
            style="width: 160px"
            @change="handleSearch"
          >
            <a-option
              v-for="opt in TARGET_TYPE_OPTIONS"
              :key="opt.value"
              :value="opt.value"
            >
              {{ opt.label }}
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
            <a-table
              :columns="columns"
              :data="list"
              :pagination="false"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.name }}
                  </a>
                  <div class="muted-text">
                    {{ record.cron_expr }}
                    <template v-if="record.namespace && record.namespace !== 'default'">
                      · <code>{{ record.namespace }}</code>
                    </template>
                    <template v-if="record.is_public"> · 公开</template>
                  </div>
                </div>
              </template>
              <template #enabled="{ record }">
                <a-badge
                  :status="record.enabled !== false ? 'success' : 'default'"
                  :text="record.enabled !== false ? '启用' : '禁用'"
                />
              </template>
              <template #target_type="{ record }">
                <a-tag size="small" color="cyan">{{ targetTypeLabel(record.target_type) }}</a-tag>
              </template>
              <template #next="{ record }">
                {{ formatScheduleTime(record.next_triggered_at) }}
              </template>
              <template #last="{ record }">
                {{ formatScheduleTime(record.last_triggered_at) }}
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.crontab:manage">
                      <template #default="{ disabled }">
                        <a-button type="text" size="small" :disabled="disabled" @click="goEdit(record)">
                          <template #icon><icon-edit /></template>
                          编辑
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction code="flow.crontab:manage">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          size="small"
                          :disabled="disabled"
                          :loading="triggeringId === record.id"
                          @click="handleTrigger(record)"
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
                        <PermAction code="flow.crontab:manage">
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
                        <PermAction code="flow.crontab:manage">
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
                <a-empty description="暂无定时任务">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个定时任务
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
  TARGET_TYPE_OPTIONS,
  ensureCrontabCatalog,
  formatScheduleTime,
  targetTypeLabel,
} from '@/utils/crontab'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)
const filterTargetType = ref(undefined)
const triggeringId = ref('')

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 200 },
  { title: '状态', slotName: 'enabled', width: 90 },
  { title: '目标', slotName: 'target_type', width: 120 },
  { title: '时区', dataIndex: 'timezone', width: 130, ellipsis: true },
  { title: '下次触发', slotName: 'next', width: 170 },
  { title: '上次触发', slotName: 'last', width: 170 },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '操作', slotName: 'actions', width: 176, align: 'center' },
]

const loadData = async () => {
  try {
    loading.value = true
    const params = {
      page_number: pagination.current,
      page_size: pagination.pageSize,
    }
    if (searchKey.value.trim()) params.keywords = searchKey.value.trim()
    if (filterEnabled.value !== undefined && filterEnabled.value !== null) {
      params.enabled = filterEnabled.value
    }
    if (filterTargetType.value) params.target_type = filterTargetType.value
    const resp = await API.flow.ScheduleList(params)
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
  filterTargetType.value = undefined
  handleSearch()
}

const goCreate = () => router.push({ name: 'CronScheduleCreate' })
const goDetail = (record) => router.push({ name: 'CronScheduleDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'CronScheduleEdit', params: { id: record.id } })

const handleTrigger = async (record) => {
  try {
    triggeringId.value = record.id
    await API.flow.TriggerSchedule(record.id)
    Message.success('已提交触发，请在详情中查看执行记录')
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
    await API.flow.UpdateSchedule(record.id, {
      ...record,
      enabled,
      target: record.target || {},
    })
    Message.success(enabled ? '已启用' : '已禁用')
    loadData()
  } catch (e) {
    Message.error(e?.message || '更新失败')
  }
}

const confirmDelete = (record) => {
  Modal.confirm({
    title: '删除定时任务',
    content: `确认删除「${record.name}」？将级联删除其触发记录。`,
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      await API.flow.DeleteSchedule(record.id)
      Message.success('已删除')
      loadData()
    },
  })
}

onMounted(async () => {
  await ensureCrontabCatalog()
  await loadData()
})
</script>
