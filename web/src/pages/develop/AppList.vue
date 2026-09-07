<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">应用管理</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          管理代码仓库与可部署服务；应用绑定仓库，服务对应仓内路径
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-space :size="12">
          <PermAction code="flow.application:manage">
            <template #default="{ disabled }">
              <a-tooltip v-if="disabled" content="无应用管理权限">
                <span class="disabled-btn-wrap">
                  <a-button :disabled="true">
                    <template #icon><icon-upload /></template>
                    导入
                  </a-button>
                </span>
              </a-tooltip>
              <a-button v-else @click="triggerImport">
                <template #icon><icon-upload /></template>
                导入
              </a-button>
            </template>
          </PermAction>
          <a-tooltip v-if="exportBlockReason" :content="exportBlockReason">
            <span class="disabled-btn-wrap">
              <a-button :disabled="true">
                <template #icon><icon-download /></template>
                导出
              </a-button>
            </span>
          </a-tooltip>
          <a-dropdown v-else trigger="click" position="br" :disabled="exporting">
            <a-button :loading="exporting">
              <template #icon><icon-download /></template>
              导出
            </a-button>
            <template #content>
              <a-doption
                v-for="fmt in TABLE_FILE_FORMATS"
                :key="fmt.value"
                @click="handleExport(fmt.value)"
              >
                <span class="actions-more-item">
                  <icon-export />
                  导出为 {{ fmt.label }}
                </span>
              </a-doption>
            </template>
          </a-dropdown>
          <PermAction code="flow.application:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建应用
              </a-button>
            </template>
          </PermAction>
        </a-space>
        <input
          ref="importInputRef"
          type="file"
          accept=".json,.csv,.xlsx,.xls,application/json,text/csv,application/vnd.ms-excel,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
          class="hidden-file-input"
          @change="handleImportFile"
        />
      </div>
    </section>
    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索名称、展示名或描述"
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
              style="width: 140px"
              @change="handleSearch"
            >
              <a-option value="active">启用</a-option>
              <a-option value="disabled">停用</a-option>
            </a-select>
            <TableColumnSetting
              :options="settingOptions"
              @toggle="toggleColumn"
              @reset="resetColumns"
            />
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              :columns="arcoColumns"
              :data="appList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.display_name || record.name }}
                  </a>
                  <span v-if="record.display_name" class="muted-text">{{ record.name }}</span>
                </div>
              </template>
              <template #repo="{ record }">
                <div class="name-cell">
                  <span class="primary-text repo-url">{{ record.repo_url || '-' }}</span>
                  <span class="muted-text">{{ record.repo_branch || 'main' }}</span>
                </div>
              </template>
              <template #status="{ record }">
                <a-badge
                  :status="record.status === 'active' ? 'success' : 'default'"
                  :text="formatAppStatus(record.status)"
                />
              </template>
              <template #create_at="{ record }">
                {{ formatAppTime(record.create_at) }}
              </template>
              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.application:manage">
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
                        <PermAction code="flow.application:manage">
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
                <a-empty description="暂无应用">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个应用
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

    <a-modal
      v-model:visible="importPreviewVisible"
      title="确认导入应用"
      :width="720"
      :footer="false"
      unmount-on-close
    >
      <p class="import-preview-desc">
        将创建 {{ importPreviewRows.length }} 个应用。
        <template v-if="importHasServices">
          含多服务 monorepo 载荷时，会按 JSON 中的 <code>services</code> 一并创建（不再自动建默认服务）。
        </template>
        <template v-else>
          表格模版导入须含「应用标识」与「仓库地址」；导入后会为每条创建默认服务。
        </template>
      </p>
      <a-table
        :columns="importPreviewColumns"
        :data="importPreviewRows"
        :pagination="importPreviewRows.length > 8 ? { pageSize: 8 } : false"
        :scroll="{ y: 320 }"
        row-key="_idx"
        size="small"
      />
      <div class="import-preview-footer">
        <ModalSubmitFooter
          ok-text="开始导入"
          cancel-text="取消"
          :disabled="!canImport"
          :block-reason="importBlockReason"
          :loading="importing"
          @cancel="importPreviewVisible = false"
          @ok="confirmImport"
        />
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconRefresh,
  IconEdit,
  IconMoreVertical,
  IconDelete,
  IconUpload,
  IconDownload,
  IconExport,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import TableColumnSetting from '@/components/TableColumnSetting.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import { useTableColumnVisibility } from '@/composables/useTableColumnVisibility'
import {
  APP_LIST_COLUMN_DEFS,
  fetchAllApplications,
  formatAppStatus,
  formatAppTime,
  importApplicationsFromRows,
  parseApplicationImportJSON,
  recordsToExportRows,
  resolveExportFields,
  resolveImportFields,
} from '@/utils/appListIO'
import { TABLE_FILE_FORMATS, exportTableFile, parseTableFile } from '@/utils/tableFileIO'

const COLUMN_STORAGE_KEY = 'devops.app-list.visible-columns'

const router = useRouter()
const loading = ref(false)
const exporting = ref(false)
const importing = ref(false)
const appList = ref([])
const searchKey = ref('')
const filterStatus = ref(undefined)
const importInputRef = ref(null)
const importPreviewVisible = ref(false)
const importPreviewRows = ref([])

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
})

const {
  tableColumns,
  settingOptions,
  visibleKeys,
  toggleColumn,
  resetColumns,
} = useTableColumnVisibility({
  storageKey: COLUMN_STORAGE_KEY,
  columns: APP_LIST_COLUMN_DEFS,
})

const arcoColumns = computed(() =>
  tableColumns.value.map((col) => {
    const base = {
      title: col.title,
      width: col.width,
      align: col.align,
      ellipsis: col.ellipsis,
      dataIndex: col.dataIndex,
      slotName: col.slotName,
    }
    return Object.fromEntries(Object.entries(base).filter(([, v]) => v !== undefined))
  }),
)

const exportFieldColumns = computed(() => resolveExportFields(APP_LIST_COLUMN_DEFS, visibleKeys.value))

const exportBlockReason = computed(() => {
  if (!pagination.total) {
    if (searchKey.value.trim() || filterStatus.value) {
      return '当前筛选下没有应用，请清除筛选或新建后再导出'
    }
    return '暂无应用可导出，请先创建应用'
  }
  if (!exportFieldColumns.value.length) {
    return '请先在列设置中勾选至少一列可导出字段'
  }
  return ''
})

const importFieldColumns = computed(() => resolveImportFields(APP_LIST_COLUMN_DEFS))

const importPreviewColumns = [
  { title: '#', dataIndex: '_idx', width: 48 },
  { title: '应用标识', dataIndex: 'name', width: 140, ellipsis: true },
  { title: '展示名称', dataIndex: 'display_name', width: 140, ellipsis: true },
  { title: '服务数', dataIndex: 'service_count', width: 80, align: 'right' },
  { title: '描述', dataIndex: 'description', ellipsis: true },
  { title: '仓库地址', dataIndex: 'repo_url', ellipsis: true },
  { title: '分支', dataIndex: 'repo_branch', width: 100 },
]

const importHasServices = computed(() =>
  importPreviewRows.value.some((r) => Number(r.service_count) > 0),
)

const importBlockReason = computed(() => {
  if (!importPreviewRows.value.length) return '没有可导入的数据行'
  return ''
})
const canImport = computed(() => !importBlockReason.value)

const loadApps = async () => {
  try {
    loading.value = true
    const resp = await API.flow.ApplicationList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      keywords: searchKey.value.trim() || undefined,
      status: filterStatus.value || undefined,
    })
    appList.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadApps()
}

const resetFilters = () => {
  searchKey.value = ''
  filterStatus.value = undefined
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadApps()
}

const goCreate = () => router.push({ name: 'AppCreate' })
const goDetail = (record) =>
  router.push({
    name: 'AppDetail',
    params: { id: record.id },
  })
const goEdit = (record) => router.push({ name: 'AppEdit', params: { id: record.id } })

const buildExportFilenameBase = () => {
  const stamp = new Date().toISOString().slice(0, 10)
  return `applications_${stamp}`
}

/** 导出 = 当前筛选下全部分页 + 当前可见列（与表格同源映射） */
const handleExport = async (format) => {
  const fields = exportFieldColumns.value
  if (!fields.length) {
    Message.warning('请先在列设置中勾选至少一列可导出字段')
    return
  }
  try {
    exporting.value = true
    const records = await fetchAllApplications({
      keywords: searchKey.value.trim() || undefined,
      status: filterStatus.value || undefined,
    })
    const rows = recordsToExportRows(records, fields)
    const filename = exportTableFile({
      columns: fields,
      rows,
      format,
      filenameBase: buildExportFilenameBase(),
      sheetName: '应用',
    })
    Message.success(`已导出 ${rows.length} 条（${filename}），列与表格一致`)
  } catch (err) {
    Message.error(err?.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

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
    const lower = String(file.name || '').toLowerCase()
    if (lower.endsWith('.json')) {
      const text = await file.text()
      const payloads = parseApplicationImportJSON(text)
      if (!payloads.length) {
        Message.warning('文件中没有有效应用')
        return
      }
      importPreviewRows.value = payloads.map((payload, idx) => ({
        _idx: idx + 1,
        name: payload.name,
        display_name: payload.display_name,
        description: payload.description,
        repo_url: payload.repo_url,
        repo_branch: payload.repo_branch || 'main',
        service_count: (payload.services || []).length,
        __payload: payload,
      }))
      importPreviewVisible.value = true
      return
    }

    const rows = await parseTableFile(file, importFieldColumns.value)
    if (!rows.length) {
      Message.warning('文件中没有有效数据行')
      return
    }
    importPreviewRows.value = rows.map((row, idx) => ({
      ...row,
      _idx: idx + 1,
      repo_branch: row.repo_branch || 'main',
      service_count: 0,
    }))
    importPreviewVisible.value = true
  } catch (err) {
    Message.error(err?.message || '解析导入文件失败')
  }
}

const confirmImport = async () => {
  if (!canImport.value) return
  try {
    importing.value = true
    const result = await importApplicationsFromRows(importPreviewRows.value)
    if (result.ok) {
      Message.success(`成功导入 ${result.ok} 个应用${result.fail ? `，失败 ${result.fail} 个` : ''}`)
    }
    if (result.fail) {
      const sample = result.errors
        .slice(0, 3)
        .map((e) => `第${e.index}行 ${e.name}: ${e.message}`)
        .join('；')
      Message.warning(`部分失败：${sample}${result.errors.length > 3 ? '…' : ''}`)
    }
    if (!result.ok && result.fail) {
      Message.error('导入全部失败')
    } else {
      importPreviewVisible.value = false
      await loadApps()
    }
  } catch (err) {
    Message.error(err?.message || '导入失败')
  } finally {
    importing.value = false
  }
}

const confirmDelete = (record) => {
  Modal.warning({
    title: '确认删除应用',
    content: `将删除应用「${record.display_name || record.name}」及其下全部服务，此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.flow.DeleteApplication(record.id)
      Message.success('已删除')
      await loadApps()
    },
  })
}

onMounted(() => loadApps())
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.hidden-file-input {
  display: none;
}

.disabled-btn-wrap {
  display: inline-block;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.primary-text {
  font-weight: 500;
  color: var(--color-text-1);
}

.repo-url {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
}

.import-preview-desc {
  margin: 0 0 12px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}

.import-preview-footer {
  margin-top: 16px;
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
