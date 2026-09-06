<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">任务执行</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看独立调试与流水线产生的任务运行记录
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goJobs">
          <template #icon><icon-bug /></template>
          去调试
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="filterRefJob"
            placeholder="按关联 Job 名称过滤"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-select
              v-model="filterStatus"
              placeholder="全部状态"
              allow-clear
              style="width: 160px"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in TASK_STATUS_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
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
              :data="taskList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.ref_job_name || record.name }}
                  </a>
                  <span class="muted-text">{{ record.name }}</span>
                </div>
              </template>
              <template #pipeline="{ record }">
                <a
                  v-if="record.pipeline_task_id"
                  class="primary-link"
                  href="javascript:;"
                  @click.prevent="goPipeline(record.pipeline_task_id)"
                >
                  {{ shortPipelineId(record.pipeline_task_id) }}
                </a>
                <span v-else class="muted-text">-</span>
              </template>
              <template #status="{ record }">
                <a-badge :status="statusBadge(record.status)" :text="record.status || '-'" />
              </template>
              <template #agent="{ record }">
                {{ record.scheduled_agent || '-' }}
              </template>
              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #empty>
                <a-empty description="暂无任务执行记录">
                  <a-button type="primary" @click="goJobs">
                    <template #icon><icon-bug /></template>
                    去 Job 管理调试运行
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
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { IconBug, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { shortPipelineId } from '@/utils/pipelineTask'
import { TASK_STATUS_OPTIONS, ensureTaskCatalog } from '@/utils/task'

const router = useRouter()
const loading = ref(false)
const taskList = ref([])
const filterStatus = ref(undefined)
const filterRefJob = ref('')

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '任务', slotName: 'name' },
  { title: '所属流水线', slotName: 'pipeline', width: 120 },
  { title: '状态', slotName: 'status', width: 120, align: 'center' },
  { title: 'Agent', slotName: 'agent', width: 180 },
  { title: '创建时间', slotName: 'create_at', width: 170 },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const statusBadge = (status) => {
  if (status === '成功') return 'success'
  if (status === '失败') return 'danger'
  if (status === '运行中') return 'processing'
  if (status === '取消' || status === '忽略执行') return 'warning'
  return 'normal'
}

const loadTasks = async () => {
  try {
    loading.value = true
    const resp = await API.flow.TaskList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      status: filterStatus.value || undefined,
      ref_job_name: filterRefJob.value.trim() || undefined,
    })
    taskList.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadTasks()
}

const resetFilters = () => {
  filterStatus.value = undefined
  filterRefJob.value = ''
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadTasks()
}

const goDetail = (record) => router.push({ name: 'TaskDetail', params: { id: record.id } })
const goPipeline = (id) => router.push({ name: 'PipelineTaskDetail', params: { id } })
const goJobs = () => router.push({ name: 'JobList' })

onMounted(async () => {
  await ensureTaskCatalog()
  loadTasks()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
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
