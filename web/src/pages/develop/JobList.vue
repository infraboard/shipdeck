<template>
  <div class="list-hero-page page-container plugin-market-page">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">插件市场</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          按能力分类挑选可复用插件；「从内置导入」会批量上架并自动发布 CI Job，供流水线模板引用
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
        <a-button @click="goHandbook">
          <template #icon><icon-book /></template>
          开发手册
        </a-button>
        <PermAction code="flow.job:manage">
          <template #default="{ disabled }">
            <a-dropdown trigger="click" position="br" :disabled="disabled || builtinImporting">
              <a-button :disabled="disabled || builtinImporting" :loading="builtinImporting">
                <template #icon><icon-apps /></template>
                从内置导入
                <icon-down style="margin-left: 4px" />
              </a-button>
              <template #content>
                <a-doption
                  v-for="pack in builtinPacks"
                  :key="pack.id"
                  @click="handleBuiltinPackImport(pack.id)"
                >
                  <div class="builtin-option">
                    <div class="builtin-option-title">{{ pack.title }}</div>
                    <div class="builtin-option-hint">
                      {{ pack.hint }} · {{ pack.jobNames.length }} 个
                    </div>
                  </div>
                </a-doption>
              </template>
            </a-dropdown>
          </template>
        </PermAction>
        <a-button @click="triggerImport">
          <template #icon><icon-upload /></template>
          导入文件
        </a-button>
        <PermAction code="flow.job:manage">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              上架插件
            </a-button>
          </template>
        </PermAction>
        <input
          ref="importInputRef"
          type="file"
          accept="application/json,.json"
          class="hidden-file-input"
          @change="handleImportFile"
        />
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel market-panel">
        <!-- 一级：货架导航 -->
        <nav class="market-nav" aria-label="能力分类">
          <button
            type="button"
            class="market-nav-item"
            :class="{ active: !filterCategory }"
            @click="selectCategory(undefined)"
          >
            全部
          </button>
          <button
            v-for="opt in JOB_CATEGORY_OPTIONS"
            :key="opt.value"
            type="button"
            class="market-nav-item"
            :class="{ active: filterCategory === opt.value }"
            :title="opt.hint || opt.label"
            @click="selectCategory(opt.value)"
          >
            {{ opt.label }}
          </button>
        </nav>

        <!-- 二级：细分条（选中一级且有选项时） -->
        <div
          v-if="filterCategory && subcategoryChipOptions.length"
          class="market-subnav"
        >
          <span class="market-subnav-label">细分</span>
          <div class="market-subnav-items">
            <button
              type="button"
              class="market-subnav-item"
              :class="{ active: !filterSubcategory }"
              @click="selectSubcategory(undefined)"
            >
              全部
            </button>
            <button
              v-for="opt in subcategoryChipOptions"
              :key="opt.value"
              type="button"
              class="market-subnav-item"
              :class="{ active: filterSubcategory === opt.value }"
              @click="selectSubcategory(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <!-- 搜索左 | 辅筛右 -->
        <div class="market-toolbar">
          <div class="market-toolbar-left">
            <a-input-search
              v-model="searchKey"
              placeholder="搜索插件名称或描述"
              allow-clear
              class="market-search"
              @search="handleSearch"
              @press-enter="handleSearch"
              @clear="handleSearch"
            />
            <span class="market-result-count">
              共 <em>{{ pagination.total }}</em> 个插件
            </span>
          </div>
          <div class="market-toolbar-right">
            <a-select
              v-model="filterStatus"
              placeholder="状态"
              allow-clear
              class="market-filter-select"
              @change="handleSearch"
            >
              <a-option value="draft">草案</a-option>
              <a-option value="published">已发布</a-option>
              <a-option value="deprecated">已废弃</a-option>
            </a-select>
            <a-select
              v-model="filterPurpose"
              placeholder="适用场景"
              allow-clear
              class="market-filter-select"
              @change="handleSearch"
            >
              <a-option
                v-for="opt in JOB_PURPOSE_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </a-option>
            </a-select>
            <a-select
              v-model="filterRunnerType"
              placeholder="执行器"
              allow-clear
              class="market-filter-select"
              @change="handleSearch"
            >
              <a-option value="docker_runner">Docker</a-option>
              <a-option value="k8s_runner">Kubernetes</a-option>
            </a-select>
            <a-button
              v-if="hasSecondaryFilters"
              type="text"
              class="market-reset-btn"
              @click="resetSecondaryFilters"
            >
              清除条件
            </a-button>
          </div>
        </div>

        <a-spin :loading="loading" class="market-spin">
          <!-- 卡片货架（默认） -->
          <div v-if="viewMode === 'card'" class="plugin-card-shelf">
            <a-empty v-if="!loading && !jobList.length" description="暂无插件">
              <a-button type="primary" @click="goCreate">
                <template #icon><icon-plus /></template>
                创建第一个插件
              </a-button>
            </a-empty>
            <div v-else class="plugin-card-grid">
              <article
                v-for="record in jobList"
                :key="record.id"
                class="plugin-card"
                @click="goDetail(record)"
              >
                <div class="plugin-card-top">
                  <div
                    class="plugin-card-avatar"
                    :style="{ background: avatarBg(record.category) }"
                  >
                    <img
                      v-if="record.logo || record.icon"
                      :src="record.logo || record.icon"
                      alt=""
                      class="plugin-card-logo"
                    />
                    <span v-else>{{ avatarLetter(record) }}</span>
                  </div>
                  <div class="plugin-card-heading">
                    <h3 class="plugin-card-title" :title="record.display_name || record.name">
                      {{ record.display_name || record.name }}
                    </h3>
                    <code class="plugin-card-code">{{ record.name }}</code>
                  </div>
                  <a-badge
                    class="plugin-card-status"
                    :status="jobStatusBadge(record.status)"
                    :text="jobStatusLabel(record.status)"
                  />
                </div>

                <p class="plugin-card-desc">
                  {{ record.description || '暂无描述，进入详情查看参数与说明' }}
                </p>

                <div class="plugin-card-tags">
                  <a-tag size="small" :color="jobCategoryTagColor(record.category)">
                    {{ jobCategoryLabel(record.category) }}
                  </a-tag>
                  <a-tag v-if="record.subcategory" size="small" color="gray">
                    {{ jobSubcategoryLabel(record.category, record.subcategory) }}
                  </a-tag>
                  <a-tag size="small" :color="jobPurposeTagColor(record.purpose)">
                    {{ jobPurposeLabel(record.purpose) }}
                  </a-tag>
                  <a-tag size="small" color="arcoblue">
                    {{ runnerTypeLabel(record.runner_type) }}
                  </a-tag>
                  <a-tag
                    v-if="isJobPublic(record.is_public)"
                    size="small"
                    :color="jobPublicTagColor(record.is_public)"
                  >
                    公开
                  </a-tag>
                </div>

                <div class="plugin-card-footer" @click.stop>
                  <span class="plugin-card-meta">
                    {{ record.namespace || 'default' }}
                    <template v-if="record.create_by"> · {{ record.create_by }}</template>
                  </span>
                  <a-space :size="0">
                    <a-button type="text" @click="goDebug(record)">
                      <template #icon><icon-bug /></template>
                      调试
                    </a-button>
                    <a-button
                      v-if="isOwnedJob(record) && canEditJobDefinition(record.status)"
                      type="text"
                      @click="goEdit(record)"
                    >
                      <template #icon><icon-edit /></template>
                      编辑
                    </a-button>
                    <a-dropdown trigger="click" position="br">
                      <a-button type="text" class="actions-more-trigger" title="更多">
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <a-doption @click="goDetail(record)">查看详情</a-doption>
                        <a-doption @click="handleExport(record)">
                          <span class="actions-more-item">
                            <icon-export />
                            导出
                          </span>
                        </a-doption>
                        <a-doption
                          v-if="isOwnedJob(record) && canDeleteJob(record.status)"
                          @click="confirmDelete(record)"
                        >
                          <span class="actions-more-item actions-more-danger">
                            <icon-delete />
                            删除
                          </span>
                        </a-doption>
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
              :data="jobList"
              :pagination="false"
              :table-layout-fixed="true"
              row-key="id"
              class="job-table"
            >
              <template #name="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goDetail(record)">
                    {{ record.display_name || record.name }}
                  </a>
                  <span v-if="record.display_name" class="muted-text">{{ record.name }}</span>
                </div>
              </template>

              <template #category="{ record }">
                <div class="category-cell">
                  <a-tag size="small" :color="jobCategoryTagColor(record.category)">
                    {{ jobCategoryLabel(record.category) }}
                  </a-tag>
                  <span v-if="record.subcategory" class="muted-text">
                    {{ jobSubcategoryLabel(record.category, record.subcategory) }}
                  </span>
                </div>
              </template>

              <template #runner_type="{ record }">
                <a-tag size="small" color="arcoblue">
                  {{ runnerTypeLabel(record.runner_type) }}
                </a-tag>
              </template>

              <template #purpose="{ record }">
                <a-tag size="small" :color="jobPurposeTagColor(record.purpose)">
                  {{ jobPurposeLabel(record.purpose) }}
                </a-tag>
              </template>

              <template #is_public="{ record }">
                <a-tag size="small" :color="jobPublicTagColor(record.is_public)">
                  {{ jobPublicLabel(record.is_public) }}
                </a-tag>
              </template>

              <template #namespace="{ record }">
                <code>{{ record.namespace || 'default' }}</code>
              </template>

              <template #status="{ record }">
                <a-badge
                  :status="jobStatusBadge(record.status)"
                  :text="jobStatusLabel(record.status)"
                />
              </template>

              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>

              <template #actions="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="flow.job:manage">
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          size="small"
                          :disabled="disabled"
                          @click="goDebug(record)"
                        >
                          <template #icon><icon-bug /></template>
                          调试
                        </a-button>
                      </template>
                    </PermAction>
                    <PermAction
                      v-if="isOwnedJob(record) && canEditJobDefinition(record.status)"
                      code="flow.job:manage"
                    >
                      <template #default="{ disabled }">
                        <a-button
                          type="text"
                          size="small"
                          :disabled="disabled"
                          @click="goEdit(record)"
                        >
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
                        <a-doption @click="handleExport(record)">
                          <span class="actions-more-item">
                            <icon-export />
                            导出
                          </span>
                        </a-doption>
                        <PermAction
                          v-if="isOwnedJob(record) && canDeleteJob(record.status)"
                          code="flow.job:manage"
                        >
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
                <a-empty description="暂无插件">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个插件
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
import { computed, ref, reactive, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconUpload,
  IconBug,
  IconEdit,
  IconMoreVertical,
  IconExport,
  IconDelete,
  IconApps,
  IconList,
  IconBook,
  IconDown,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import token from '@/stores/token'
import {
  JOB_CATEGORY_OPTIONS,
  JOB_PURPOSE_OPTIONS,
  canDeleteJob,
  canEditJobDefinition,
  ensureJobEnumCatalog,
  isJobPublic,
  jobCategoryLabel,
  jobCategoryTagColor,
  jobPublicLabel,
  jobPublicTagColor,
  jobPurposeLabel,
  jobPurposeTagColor,
  jobStatusBadge,
  jobStatusLabel,
  jobSubcategoryLabel,
  mergeSubcategoryOptions,
} from '@/utils/job'
import {
  parseJobImportJson,
  saveJobImportDraft,
  toJobExportPayload,
  downloadJobJson,
} from '@/utils/jobImportExport'
import { JOB_BUILTIN_PACKS, loadBuiltinJobPack } from '@/utils/jobBuiltinPacks'

const VIEW_MODE_KEY = 'devops.plugin-market.view'
const CARD_PAGE_SIZE = 12
const TABLE_PAGE_SIZE = 10

const router = useRouter()
const loading = ref(false)
const builtinImporting = ref(false)
const builtinPacks = JOB_BUILTIN_PACKS
const jobList = ref([])
const searchKey = ref('')
const filterStatus = ref(undefined)
const filterPurpose = ref(undefined)
const filterRunnerType = ref(undefined)
const filterCategory = ref(undefined)
const filterSubcategory = ref(undefined)
const dynamicSubcategories = ref([])
const importInputRef = ref(null)
const viewMode = ref(readViewMode())
const currentNamespace = computed(() => token.value?.namespace_name || 'default')

const subcategoryChipOptions = computed(() =>
  mergeSubcategoryOptions(filterCategory.value, dynamicSubcategories.value),
)

const hasSecondaryFilters = computed(
  () =>
    !!(
      searchKey.value ||
      filterStatus.value ||
      filterPurpose.value ||
      filterRunnerType.value
    ),
)

const pagination = reactive({
  current: 1,
  pageSize: viewMode.value === 'card' ? CARD_PAGE_SIZE : TABLE_PAGE_SIZE,
  total: 0,
})

const columns = [
  { title: '名称', slotName: 'name', width: 200, ellipsis: true },
  { title: '分类', slotName: 'category', width: 150 },
  { title: '适用场景', slotName: 'purpose', width: 100, align: 'center' },
  { title: '执行器', slotName: 'runner_type', width: 110, align: 'center' },
  { title: '公开', slotName: 'is_public', width: 90, align: 'center' },
  { title: '归属空间', slotName: 'namespace', width: 110 },
  { title: '状态', slotName: 'status', width: 100, align: 'center' },
  { title: '创建人', dataIndex: 'create_by', ellipsis: true },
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
  loadJobs()
})

let searchTimer = null
watch(searchKey, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    pagination.current = 1
    loadJobs()
  }, 320)
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const runnerTypeLabel = (type) => {
  if (type === 'k8s_runner') return 'Kubernetes'
  if (type === 'docker_runner') return 'Docker'
  return type || '-'
}

const avatarLetter = (record) => {
  const title = String(record?.display_name || record?.name || 'P').trim()
  return title.slice(0, 1).toUpperCase()
}

const avatarBg = (category) => {
  const map = {
    source: 'linear-gradient(135deg, #e8f3ff 0%, #bedaff 100%)',
    artifact: 'linear-gradient(135deg, #f0f5ff 0%, #adc6ff 100%)',
    build: 'linear-gradient(135deg, #f5e8ff 0%, #d3adf7 100%)',
    test: 'linear-gradient(135deg, #e8fffb 0%, #87e8de 100%)',
    security: 'linear-gradient(135deg, #fff3e8 0%, #ffbb96 100%)',
    deploy: 'linear-gradient(135deg, #e8ffea 0%, #95de64 100%)',
    notify: 'linear-gradient(135deg, #f9f0ff 0%, #b37feb 100%)',
    ops: 'linear-gradient(135deg, #fffbe6 0%, #ffe58f 100%)',
    utility: 'linear-gradient(135deg, #f5f5f5 0%, #d9d9d9 100%)',
    other: 'linear-gradient(135deg, #fafafa 0%, #bfbfbf 100%)',
  }
  return map[category] || map.utility
}

const isOwnedJob = (record) => {
  const owner = String(record?.namespace || 'default').trim() || 'default'
  return owner === currentNamespace.value
}

const loadSubcategories = async () => {
  if (!filterCategory.value) {
    dynamicSubcategories.value = []
    return
  }
  try {
    const resp = await API.flow.JobSubcategories({ category: filterCategory.value })
    dynamicSubcategories.value = resp?.items || []
  } catch {
    dynamicSubcategories.value = []
  }
}

const loadJobs = async () => {
  try {
    loading.value = true
    const resp = await API.flow.JobList({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      keywords: searchKey.value || undefined,
      status: filterStatus.value || undefined,
      purpose: filterPurpose.value || undefined,
      runner_type: filterRunnerType.value || undefined,
      category: filterCategory.value || undefined,
      subcategory: filterSubcategory.value || undefined,
    })
    jobList.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.current = 1
  loadJobs()
}

const selectCategory = async (value) => {
  filterCategory.value = value
  filterSubcategory.value = undefined
  await loadSubcategories()
  handleSearch()
}

const selectSubcategory = (value) => {
  filterSubcategory.value = value
  handleSearch()
}

const resetSecondaryFilters = () => {
  searchKey.value = ''
  filterStatus.value = undefined
  filterPurpose.value = undefined
  filterRunnerType.value = undefined
  handleSearch()
}

const resetFilters = async () => {
  searchKey.value = ''
  filterStatus.value = undefined
  filterPurpose.value = undefined
  filterRunnerType.value = undefined
  filterCategory.value = undefined
  filterSubcategory.value = undefined
  dynamicSubcategories.value = []
  handleSearch()
}

const handlePageChange = (page) => {
  pagination.current = page
  loadJobs()
}

const goCreate = () => router.push({ name: 'JobCreate' })
const goHandbook = () => router.push({ name: 'JobPluginHandbook' })
const goDetail = (record) => router.push({ name: 'JobDetail', params: { id: record.id } })
const goEdit = (record) => router.push({ name: 'JobEdit', params: { id: record.id } })
const goDebug = (record) => router.push({ name: 'JobDebug', params: { id: record.id } })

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
    const payload = parseJobImportJson(text)
    saveJobImportDraft(payload)
    Message.success(`已解析 ${payload.name}，请确认后提交上架`)
    router.push({ name: 'JobCreate' })
  } catch (err) {
    Message.error(err?.message || '导入失败')
  }
}

const isConflictError = (err) => {
  const status = err?.response?.status || err?.status
  if (status === 409) return true
  const msg = String(err?.response?.data?.message || err?.message || '')
  return /exist|已存在|duplicate|冲突|conflict/i.test(msg)
}

const BUILTIN_JOB_VERSION = 'builtin-1.0.0'

/** 流水线只能引用已发布 Job；内置包导入后自动发布。 */
const publishJobIfNeeded = async (job) => {
  const id = job?.id
  if (!id) return false
  const st = String(job.status || 'draft').toLowerCase()
  if (st === 'published') return false
  await API.flow.ChangeJobStatus(id, {
    id,
    status: 'published',
    version: String(job.version || '').trim() || BUILTIN_JOB_VERSION,
    change_describe: '内置插件包导入自动发布',
  })
  return true
}

const handleBuiltinPackImport = async (packId) => {
  const pack = builtinPacks.find((p) => p.id === packId)
  if (!pack) return
  let payloads
  try {
    payloads = loadBuiltinJobPack(packId)
  } catch (err) {
    Message.error(err?.message || '载入内置包失败')
    return
  }
  builtinImporting.value = true
  let created = 0
  let published = 0
  let skipped = 0
  const failed = []
  try {
    /** @type {Map<string, { id: string, status: string, version?: string }>} */
    const existingByName = new Map()
    try {
      const resp = await API.flow.JobList({ page_size: 200, page_number: 1 })
      for (const item of resp?.items || []) {
        if (item?.name) {
          existingByName.set(String(item.name), {
            id: item.id,
            status: item.status,
            version: item.version,
          })
        }
      }
    } catch {
      /* 仍尝试创建 */
    }
    for (const payload of payloads) {
      const name = String(payload.name || '').trim()
      if (!name) continue
      let job = existingByName.get(name)
      let justCreated = false
      if (!job) {
        try {
          const createdJob = await API.flow.CreateJob(payload)
          created += 1
          justCreated = true
          job = {
            id: createdJob?.id,
            status: createdJob?.status || 'draft',
            version: createdJob?.version,
          }
          existingByName.set(name, job)
        } catch (err) {
          if (isConflictError(err)) {
            skipped += 1
            continue
          }
          failed.push(`${name}: ${err?.response?.data?.message || err?.message || '创建失败'}`)
          continue
        }
      } else if (String(job.status || '').toLowerCase() === 'published') {
        skipped += 1
        continue
      }
      // 新建或已有草案：发布以便流水线可引用
      try {
        if (await publishJobIfNeeded(job)) {
          published += 1
          existingByName.set(name, { ...job, status: 'published' })
        } else if (!justCreated) {
          skipped += 1
        }
      } catch (err) {
        failed.push(`${name}: ${err?.response?.data?.message || err?.message || '发布失败'}`)
      }
    }
    const summary = `「${pack.title}」：新建 ${created}，发布 ${published}，跳过 ${skipped}`
    if (failed.length) {
      Message.warning(`${summary}，失败 ${failed.length}（${failed[0]}）`)
    } else {
      Message.success(summary)
    }
    await loadJobs()
  } finally {
    builtinImporting.value = false
  }
}

const handleExport = async (record) => {
  try {
    let job = record
    if (!Array.isArray(record?.runner_spec) || !Array.isArray(record?.input_params)) {
      job = await API.flow.JobDetail(record.id)
    }
    const payload = toJobExportPayload(job)
    downloadJobJson(payload, `${payload.name || 'job'}.json`)
    Message.success('已导出 JSON')
  } catch (err) {
    Message.error(err?.message || '导出失败')
  }
}

const confirmDelete = (record) => {
  if (!canDeleteJob(record.status)) {
    Message.warning('已发布的插件请先撤回或废弃后再删除')
    return
  }
  Modal.warning({
    title: '确认删除',
    content: `确定要删除插件「${record.display_name || record.name}」吗？此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.flow.DeleteJob(record.id)
      Message.success('插件已删除')
      await loadJobs()
    },
  })
}

onMounted(async () => {
  await ensureJobEnumCatalog()
  await loadJobs()
})
</script>

<style scoped>
.market-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.hidden-file-input {
  display: none;
}

.market-panel {
  padding-top: 0;
}

/* —— 一级货架导航：下划线 Tab —— */
.market-nav {
  display: flex;
  flex-wrap: nowrap;
  gap: 0;
  margin: 0 -24px;
  padding: 0 16px;
  overflow-x: auto;
  border-bottom: 1px solid var(--color-border-2);
}

.market-nav-item {
  appearance: none;
  flex: 0 0 auto;
  position: relative;
  border: none;
  background: transparent;
  color: var(--color-text-2);
  padding: 14px 14px 12px;
  font-size: 14px;
  line-height: 22px;
  cursor: pointer;
  white-space: nowrap;
  border-radius: 0;
  transition: color 0.15s ease;
}

.market-nav-item:hover {
  color: rgb(var(--primary-6));
}

.market-nav-item.active {
  color: rgb(var(--primary-6));
  font-weight: 600;
}

.market-nav-item.active::after {
  content: '';
  position: absolute;
  left: 14px;
  right: 14px;
  bottom: 0;
  height: 2px;
  background: rgb(var(--primary-6));
}

/* —— 二级细分：浅底辅助条 —— */
.market-subnav {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin: 0 -24px;
  padding: 12px 24px;
  background: var(--color-fill-1);
  border-bottom: 1px solid var(--color-border-1);
}

.market-subnav-label {
  flex-shrink: 0;
  margin-top: 4px;
  font-size: 12px;
  line-height: 22px;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
}

.market-subnav-items {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.market-subnav-item {
  appearance: none;
  border: 1px solid transparent;
  background: #fff;
  color: var(--color-text-2);
  padding: 2px 12px;
  font-size: 13px;
  line-height: 22px;
  cursor: pointer;
  border-radius: 0;
}

.market-subnav-item:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}

.market-subnav-item.active {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  color: rgb(var(--primary-6));
  font-weight: 500;
}

/* —— 搜索左 | 辅筛右（同一行） —— */
.market-toolbar {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 0 20px;
}

.market-toolbar-left {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1 1 auto;
  min-width: 0;
}

.market-search {
  width: 280px;
  max-width: 100%;
  flex-shrink: 1;
}

.market-toolbar-right {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex: 0 0 auto;
}

.market-filter-select {
  width: 128px !important;
  flex: 0 0 128px;
}

.market-filter-select :deep(.arco-select-view-single) {
  width: 100%;
}

.market-result-count {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--color-text-3);
  white-space: nowrap;
}

.market-result-count em {
  font-style: normal;
  font-weight: 600;
  color: var(--color-text-1);
}

.market-reset-btn {
  color: var(--color-text-3);
  padding: 0 4px;
}

.market-reset-btn:hover {
  color: rgb(var(--primary-6));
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

.builtin-option {
  max-width: 320px;
  padding: 2px 0;
}

.builtin-option-title {
  font-size: 13px;
  line-height: 20px;
  color: var(--color-text-1);
}

.builtin-option-hint {
  margin-top: 2px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
  white-space: normal;
}

.plugin-card-shelf {
  min-height: 240px;
}

.plugin-card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.plugin-card {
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

.plugin-card:hover {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 4px 16px rgba(114, 46, 209, 0.08);
  transform: translateY(-1px);
}

.plugin-card-top {
  display: grid;
  grid-template-columns: 48px 1fr auto;
  gap: 12px;
  align-items: start;
}

.plugin-card-avatar {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid var(--color-border-2);
  overflow: hidden;
}

.plugin-card-logo {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.plugin-card-heading {
  min-width: 0;
}

.plugin-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 22px;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-card-code {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-card-status {
  flex-shrink: 0;
  margin-top: 2px;
}

.plugin-card-desc {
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

.plugin-card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.plugin-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-1);
}

.plugin-card-meta {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.category-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  align-items: flex-start;
}

@media (max-width: 900px) {
  .market-toolbar {
    flex-wrap: wrap;
  }

  .market-toolbar-right {
    width: 100%;
    justify-content: flex-start;
  }
}

@media (max-width: 768px) {
  .market-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .market-toolbar-left {
    flex-direction: column;
    align-items: stretch;
  }

  .market-search {
    width: 100%;
  }

  .market-toolbar-right {
    flex-wrap: wrap;
    justify-content: flex-start;
    width: 100%;
  }

  .market-filter-select {
    flex: 1 1 calc(33.33% - 8px);
    width: auto !important;
    min-width: 100px;
  }

  .plugin-card-grid {
    grid-template-columns: 1fr;
  }
}
</style>
