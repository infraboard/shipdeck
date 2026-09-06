<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">流水线模板</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          从插件市场挑选步骤，拖拽连线编排可复用的流水线 DAG
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="flow.pipeline:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建模板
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
            placeholder="搜索模板名称或描述"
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
              <a-option :value="false">已停用</a-option>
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
              :data="list"
              :pagination="false"
              :scroll="{ x: 'max-content' }"
              row-key="id"
            >
            <template #name="{ record }">
              <div class="name-cell">
                <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                  {{ record.name }}
                </a>
                <span v-if="record.description" class="muted-text">{{ record.description }}</span>
              </div>
            </template>
            <template #tasks="{ record }">
              <a-tag size="small" color="arcoblue">
                {{ (record.tasks || []).length }} 步骤
              </a-tag>
            </template>
            <template #enabled="{ record }">
              <a-badge
                :status="record.enabled === false ? 'default' : 'success'"
                :text="record.enabled === false ? '停用' : '启用'"
              />
            </template>
            <template #create_at="{ record }">
              {{ formatTime(record.create_at) }}
            </template>
            <template #actions="{ record }">
              <div class="actions-cell">
                <a-space :size="4">
                  <PermAction code="flow.pipeline:run">
                    <template #default="{ disabled }">
                      <a-button
                        type="text"
                        size="small"
                        :disabled="disabled"
                        @click="goRun(record)"
                      >
                        <template #icon><icon-play-arrow /></template>
                        运行
                      </a-button>
                    </template>
                  </PermAction>
                  <a-button type="text" size="small" @click="goRuns(record)">
                    记录
                  </a-button>
                  <PermAction code="flow.pipeline:manage">
                    <template #default="{ disabled }">
                      <a-button
                        type="text"
                        size="small"
                        :disabled="disabled"
                        @click="goEdit(record)"
                      >
                        <template #icon><icon-edit /></template>
                        编排
                      </a-button>
                    </template>
                  </PermAction>
                  <a-dropdown trigger="click" position="br">
                    <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                      <template #icon><icon-more-vertical /></template>
                    </a-button>
                    <template #content>
                      <PermAction code="flow.pipeline:manage">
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
              <a-empty description="暂无流水线模板">
                <a-button type="primary" @click="goCreate">
                  <template #icon><icon-plus /></template>
                  创建第一个模板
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
  IconPlayArrow,
  IconMoreVertical,
  IconDelete,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', ellipsis: true, tooltip: true },
  { title: '步骤', slotName: 'tasks', width: 96, align: 'center' },
  { title: '状态', slotName: 'enabled', width: 96, align: 'center' },
  { title: '创建人', dataIndex: 'creator', width: 120, ellipsis: true, tooltip: true },
  { title: '创建时间', slotName: 'create_at', width: 168 },
  { title: '操作', slotName: 'actions', width: 220, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadList = async () => {
  try {
    loading.value = true
    const resp = await API.flow.PipelineTemplateList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      keywords: searchKey.value || undefined,
      enabled: filterEnabled.value,
    })
    list.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadList()
}

const resetFilters = () => {
  searchKey.value = ''
  filterEnabled.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadList()
}

const goCreate = () => router.push({ name: 'PipelineTemplateCreate' })
const goDetail = (record) =>
  router.push({ name: 'PipelineTemplateDetail', params: { id: record.id } })
const goEdit = (record) =>
  router.push({ name: 'PipelineTemplateEdit', params: { id: record.id } })
const goRun = (record) => {
  if (record.enabled === false) {
    Message.warning('模板已停用，请先启用后再运行')
    return
  }
  router.push({ name: 'PipelineRun', params: { templateId: record.id } })
}
const goRuns = (record) =>
  router.push({ name: 'PipelineTaskList', query: { template_id: record.id } })

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除',
    content: `确定删除模板「${record.name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.flow.DeletePipelineTemplate(record.id)
      Message.success('已删除')
      await loadList()
    },
  })
}

onMounted(loadList)
</script>

<style scoped>
.table-spin {
  display: block;
  min-height: 240px;
}
</style>
