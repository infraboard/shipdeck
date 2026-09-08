<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">流水线模板</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          从插件市场挑选步骤编排 DAG；也可从内置 CI 模板快速起步（需先导入对应 Job / Secret）
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-radio-group
          v-model="viewMode"
          type="button"
          class="view-mode-toggle"
          @change="persistViewMode"
        >
          <a-radio value="card">
            <icon-apps />
          </a-radio>
          <a-radio value="table">
            <icon-list />
          </a-radio>
        </a-radio-group>
        <PermAction code="flow.template:manage">
          <template #default="{ disabled }">
            <a-button :disabled="disabled" @click="builtinPickerVisible = true">
              <template #icon><icon-apps /></template>
              从内置创建
            </a-button>
          </template>
        </PermAction>
        <PermAction code="flow.template:manage">
          <template #default="{ disabled }">
            <a-button :disabled="disabled" @click="triggerImport">
              <template #icon><icon-upload /></template>
              导入文件
            </a-button>
          </template>
        </PermAction>
        <PermAction code="flow.template:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建模板
            </a-button>
          </template>
        </PermAction>
        <input
          ref="importInputRef"
          type="file"
          accept="application/json,.json,application/x-yaml,text/yaml,.yaml,.yml"
          class="hidden-file-input"
          @change="handleImportFile"
        />
      </div>
    </section>

    <BuiltinPipelineTemplatePickerModal
      v-model:visible="builtinPickerVisible"
      @select="handleBuiltinImport"
    />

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
          <!-- 卡片货架（默认） -->
          <div v-if="viewMode === 'card'" class="tpl-card-shelf">
            <a-empty v-if="!loading && !list.length" description="暂无流水线模板">
              <a-button type="primary" @click="goCreate">
                <template #icon><icon-plus /></template>
                创建第一个模板
              </a-button>
            </a-empty>
            <div v-else class="tpl-card-grid">
              <article
                v-for="record in list"
                :key="record.id"
                class="tpl-card"
                @click="goDetail(record)"
              >
                <div class="tpl-card-top">
                  <div class="tpl-card-avatar">
                    {{ avatarLetter(record) }}
                  </div>
                  <div class="tpl-card-heading">
                    <h3 class="tpl-card-title" :title="record.name">
                      {{ record.name }}
                    </h3>
                    <span class="tpl-card-meta-line">
                      {{ record.creator || '-' }}
                      <template v-if="record.create_at">
                        · {{ formatTime(record.create_at) }}
                      </template>
                    </span>
                  </div>
                  <a-badge
                    class="tpl-card-status"
                    :status="record.enabled === false ? 'default' : 'success'"
                    :text="record.enabled === false ? '停用' : '启用'"
                  />
                </div>

                <p class="tpl-card-desc">
                  {{ record.description || '暂无描述，进入详情查看编排与运行参数' }}
                </p>

                <div class="tpl-card-tags">
                  <a-tag size="small" color="arcoblue">
                    {{ (record.tasks || []).length }} 步骤
                  </a-tag>
                  <a-tag v-if="record.catalog && record.catalog !== '*'" size="small" color="gray">
                    {{ record.catalog }}
                  </a-tag>
                  <a-tag v-if="record.strict" size="small" color="orangered">
                    严格模式
                  </a-tag>
                  <a-tag v-if="isSystemTemplate(record)" size="small" color="purple">
                    平台货架
                  </a-tag>
                </div>

                <div class="tpl-card-footer" @click.stop>
                  <span class="tpl-card-meta">
                    点击卡片查看详情
                  </span>
                  <a-space :size="0">
                    <PermAction code="flow.pipeline:run">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          :disabled="disabled"
                          @click="goRun(record)"
                        >
                          <template #icon><icon-play-arrow /></template>
                          {{ isSystemTemplate(record) ? '引用运行' : '运行' }}
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction code="flow.template:manage">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          :disabled="disabled"
                          @click="goEdit(record)"
                        >
                          <template #icon><icon-edit /></template>
                          编排
                        </a-button>
                      </template>
                    </PermAction>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <a-doption @click="goRuns(record)">
                          <span class="actions-more-item">
                            <icon-history />
                            运行记录
                          </span>
                        </a-doption>
                        <a-doption @click="handleExport(record, 'json')">
                          <span class="actions-more-item">
                            <icon-export />
                            导出 JSON
                          </span>
                        </a-doption>
                        <a-doption @click="handleExport(record, 'yaml')">
                          <span class="actions-more-item">
                            <icon-export />
                            导出 YAML
                          </span>
                        </a-doption>
                        <PermAction code="flow.template:manage">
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
              </article>
            </div>
          </div>

          <!-- 表格视图 -->
          <div v-else class="list-table-wrap">
            <a-table
              :columns="columns"
              :data="list"
              :pagination="false"
              :table-layout-fixed="true"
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
                          {{ isSystemTemplate(record) ? '引用运行' : '运行' }}
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction code="flow.template:manage">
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
                        <a-doption @click="goRuns(record)">
                          <span class="actions-more-item">
                            <icon-history />
                            运行记录
                          </span>
                        </a-doption>
                        <a-doption @click="handleExport(record, 'json')">
                          <span class="actions-more-item">
                            <icon-export />
                            导出 JSON
                          </span>
                        </a-doption>
                        <a-doption @click="handleExport(record, 'yaml')">
                          <span class="actions-more-item">
                            <icon-export />
                            导出 YAML
                          </span>
                        </a-doption>
                        <PermAction code="flow.template:manage">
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
import { ref, reactive, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconRefresh,
  IconEdit,
  IconPlayArrow,
  IconMoreVertical,
  IconDelete,
  IconUpload,
  IconExport,
  IconApps,
  IconList,
  IconHistory,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  parsePipelineImportText,
  savePipelineImportDraft,
  toPipelineExportPayload,
  downloadPipelineExport,
} from '@/utils/pipelineImportExport'
import { loadBuiltinPipelineTemplate } from '@/utils/pipelineBuiltinTemplates'
import BuiltinPipelineTemplatePickerModal from './pipeline/BuiltinPipelineTemplatePickerModal.vue'

const VIEW_MODE_KEY = 'devops.pipeline-template.view'
const CARD_PAGE_SIZE = 12
const TABLE_PAGE_SIZE = 10

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const filterEnabled = ref(undefined)
const importInputRef = ref(null)
const builtinPickerVisible = ref(false)
const viewMode = ref(readViewMode())

const pagination = reactive({
  current: 1,
  pageSize: viewMode.value === 'card' ? CARD_PAGE_SIZE : TABLE_PAGE_SIZE,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 220, ellipsis: true },
  { title: '步骤', slotName: 'tasks', width: 96, align: 'center' },
  { title: '状态', slotName: 'enabled', width: 96, align: 'center' },
  { title: '创建人', dataIndex: 'creator', width: 120, ellipsis: true, tooltip: true },
  { title: '创建时间', slotName: 'create_at', width: 168 },
  { title: '操作', slotName: 'actions', width: 176, align: 'center' },
]

function readViewMode() {
  try {
    const v = localStorage.getItem(VIEW_MODE_KEY)
    return v === 'table' ? 'table' : 'card'
  } catch {
    return 'card'
  }
}

const persistViewMode = () => {
  try {
    localStorage.setItem(VIEW_MODE_KEY, viewMode.value)
  } catch {
    /* ignore */
  }
}

watch(viewMode, (mode) => {
  pagination.pageSize = mode === 'card' ? CARD_PAGE_SIZE : TABLE_PAGE_SIZE
  pagination.current = 1
  persistViewMode()
  loadList()
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const avatarLetter = (record) => {
  const name = String(record?.name || '').trim()
  return (name[0] || 'P').toUpperCase()
}

const loadList = async () => {
  try {
    loading.value = true
    const resp = await API.flow.PipelineTemplateList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      keywords: searchKey.value || undefined,
      enabled: filterEnabled.value,
      include_system: true,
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
const isSystemTemplate = (record) => String(record?.namespace || '').trim() === 'system'
const goDetail = (record) => {
  const q = {}
  if (String(record?.namespace || '') === 'system') {
    q.source_namespace = 'system'
  }
  router.push({
    name: 'PipelineTemplateDetail',
    params: { id: record.id },
    query: q,
  })
}
const goEdit = (record) =>
  router.push({ name: 'PipelineTemplateEdit', params: { id: record.id } })
const goRun = (record) => {
  if (record.enabled === false) {
    Message.warning('模板已停用，请先启用后再运行')
    return
  }
  const q = {}
  if (String(record?.namespace || '') === 'system') {
    q.source_namespace = 'system'
  }
  router.push({
    name: 'PipelineRun',
    params: { templateId: record.id },
    query: q,
  })
}
const goRuns = (record) =>
  router.push({ name: 'PipelineTaskList', query: { template_id: record.id } })

const triggerImport = () => {
  if (importInputRef.value) {
    importInputRef.value.value = ''
    importInputRef.value.click()
  }
}

const handleImportFile = async (event) => {
  const file = event?.target?.files?.[0]
  if (!file) return
  try {
    const text = await file.text()
    const payload = parsePipelineImportText(text, file.name)
    savePipelineImportDraft(payload)
    Message.success(`已解析 ${payload.name}，请确认编排后保存`)
    router.push({ name: 'PipelineTemplateCreate' })
  } catch (err) {
    Message.error(err?.message || '导入失败')
  }
}

const handleBuiltinImport = (id) => {
  try {
    const payload = loadBuiltinPipelineTemplate(id)
    savePipelineImportDraft(payload)
    Message.success(`已载入内置模板「${payload.name}」。保存前请确认 Job/Secret 已导入，并修改 env_name`)
    router.push({ name: 'PipelineTemplateCreate' })
  } catch (err) {
    Message.error(err?.message || '载入内置模板失败')
  }
}

const handleExport = async (record, format = 'json') => {
  try {
    let tpl = record
    if (!Array.isArray(record?.tasks) || record.tasks.length === 0) {
      tpl = await API.flow.PipelineTemplateDetail(record.id)
    } else if (!Array.isArray(record?.params)) {
      tpl = await API.flow.PipelineTemplateDetail(record.id)
    }
    const payload = toPipelineExportPayload(tpl)
    downloadPipelineExport(payload, format)
    Message.success(format === 'yaml' ? '已导出 YAML' : '已导出 JSON')
  } catch (err) {
    Message.error(err?.message || '导出失败')
  }
}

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

.hidden-file-input {
  display: none;
}

.view-mode-toggle :deep(.arco-radio-button) {
  padding: 0 10px;
}

.view-mode-toggle :deep(.arco-icon) {
  font-size: 16px;
  vertical-align: -3px;
}

.detail-hero-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tpl-card-shelf {
  min-height: 240px;
}

.tpl-card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.tpl-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  background: #fff;
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease;
}

.tpl-card:hover {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 4px 16px rgba(114, 46, 209, 0.08);
  transform: translateY(-1px);
}

.tpl-card-top {
  display: grid;
  grid-template-columns: 48px 1fr auto;
  gap: 12px;
  align-items: start;
}

.tpl-card-avatar {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-1), 0.65);
  border: 1px solid var(--color-border-2);
}

.tpl-card-heading {
  min-width: 0;
}

.tpl-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 22px;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tpl-card-meta-line {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tpl-card-status {
  flex-shrink: 0;
  margin-top: 2px;
}

.tpl-card-desc {
  margin: 0;
  min-height: 40px;
  font-size: 13px;
  line-height: 20px;
  color: var(--color-text-2);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.tpl-card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.tpl-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-1);
}

.tpl-card-meta {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 768px) {
  .tpl-card-grid {
    grid-template-columns: 1fr;
  }
}
</style>
